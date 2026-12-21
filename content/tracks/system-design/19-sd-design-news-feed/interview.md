### Q: Design the home feed for a social app (posts from accounts you follow).
**Mode:** no-ai

1. **Requirements:** follow, post, home feed newest first with light ranking, infinite scroll, delete. Feed p99 under ~300 ms; new posts visible within seconds (eventual is fine); read-heavy.
2. **Estimates:** 100M DAU x 2 posts = 200M posts/day, ~2,300/s average, 5,000/s peak. 1B feed loads/day, ~50,000/s peak. Normal authors ~200 followers; 50 posts/s from celebrities with ~2M followers.
3. **The key choice:** push everything = 4,950 x 200 + 50 x 2,000,000 = ~101M timeline writes/s: impossible. Pull everything = every feed load reads hundreds of author lists: slow. **Hybrid:** push for authors under a threshold (~10k followers), pull for celebrities: 990k writes/s, plus ~500k cheap reads/s of hot celebrity lists.
4. **Data:** posts sharded by Snowflake post_id; follow graph stored both directions; Redis `tl:{user}` lists of ids capped at 500 (~400 GB, sharded, active users only); `posts:{celebrity}` lists; `post:{id}` cache.
5. **Write path:** post service -> DB -> Kafka -> fan-out workers -> `LPUSH` + `LTRIM` per follower, skipped for celebrities and inactive followers.
6. **Read path:** timeline ids + pulled celebrity ids -> merge by (ts, post_id), dedupe, drop deleted -> rank ~200 candidates -> hydrate top 20 from the post cache -> return with a cursor.
7. **Failures:** worker lag (eventual, autoscale on Kafka lag); lost timeline shard (fall back to pull, rebuild); viral post (hot-key cache).

**Follow-ups:**
- How do you choose the threshold? (From the follower-count distribution and measured costs: where one post's write cost exceeds the extra read cost across that author's active followers.)
- What about a user who logs in after 60 days? (No timeline kept; build their first page by pulling, then start pushing again.)
- How does the author see their own post at once? (The app inserts it locally / the read path merges the author's own recent posts: read-your-writes.)

### Q: Compare fan-out on write and fan-out on read. When is each one right?
**Mode:** no-ai

Fan-out on write does the work once per post, per follower: feed loads are one list read, so they are fast and cheap, which suits read-heavy systems and authors with modest audiences. It breaks for authors with millions of followers (millions of writes per post, minutes of delay) and wastes work on followers who never log in. Fan-out on read stores each post once and builds the feed at read time: always fresh, no wasted writes, but each load reads every followed author, which is slow for users who follow hundreds of accounts. Real systems mix them: push for most authors, pull for celebrities, and pull for inactive users who have no timeline.

**Follow-ups:**
- Which one needs more memory? (Fan-out on write: a timeline per user. That is why timelines hold 8-byte ids, capped at 500.)
- Which one is fresher? (Pull: there is no fan-out delay.)

### Q: How do you paginate the feed so infinite scroll never repeats or skips posts?
**Mode:** no-ai

Use a cursor, not an offset. Each page returns `next_cursor` = the `(ts, post_id)` of its last item, encoded opaquely (base64). The next request returns items strictly older than that pair. New posts arriving on top do not change what is older than the cursor, so nothing repeats; including post_id breaks ties when two posts share a timestamp, so nothing is skipped. New posts are offered with a "new posts" button that fetches items newer than the first item. With ranking, I would rank a candidate set once per session and page through that cached ranked list with an index cursor, so the order does not reshuffle between pages.

**Follow-ups:**
- What breaks with `ts` alone in the cursor? (Two posts in the same millisecond: the page boundary between them drops one.)
- How long is a cursor valid? (As long as the data it points at exists; for ranked sessions, give the snapshot a TTL like 30 minutes.)

### Q: A Redis shard holding 5 million users' timelines fails at 9 p.m. What happens and what do you do?
**Mode:** no-ai

Those users' feeds come back empty from the timeline step. The read path should notice the error (not just an empty list) and fall back to fan-out on read for them: fetch the recent posts of the accounts they follow, merge, rank, hydrate. That is slower and costs more reads, so protect the posts store with the post cache and a rate limit, and maybe shorten the page. Meanwhile the replica is promoted (Redis Cluster or Sentinel failover), or the shard is rebuilt in the background from the follow graph and recent posts. Fan-out workers keep writing to the new primary. Alert on timeline error rate and fallback rate.

**Follow-ups:**
- Why not just show an empty feed? (Users see a broken app at the busiest hour; pull is a correct, slower answer.)
- Is the timeline cache the source of truth? (No: posts and the follow graph are. Timelines can always be rebuilt.)

### Q: An AI assistant wrote this feed code. Review it.
**Mode:** ai-pair

```python
def on_post(author, post):
    for f in db.followers(author):                 # every follower, every author
        redis.lpush(f"tl:{f}", json.dumps(post))   # whole post body

def get_feed(user, page):
    items = [json.loads(x) for x in redis.lrange(f"tl:{user}", 0, -1)]
    items.sort(key=lambda p: p["ts"], reverse=True)
    return items[page * 20:(page + 1) * 20]
```

Flaws I would point out:
1. **Pushes for every author.** A 2M-follower celebrity makes 2M writes per post. Fix: check the follower count; above the threshold store the post once and pull it at read time.
2. **Stores whole post bodies.** ~1 KB instead of 8 bytes per entry (about 125x more memory), and edits or deletes must touch millions of copies. Fix: store post ids, hydrate from a post cache.
3. **No cap on the list.** Timelines grow forever. Fix: `LTRIM tl:{f} 0 499` after each push.
4. **Reads the whole list (`0, -1`) and sorts it on every request.** Fix: the list is already newest first; read only what the page needs.
5. **Offset pagination by page number.** New posts shift pages: repeats and gaps. Fix: cursor of `(ts, post_id)`.
6. **No celebrity merge, no dedupe, no delete filter.** Fix: merge timeline ids with pulled celebrity ids, dedupe by id, skip deleted posts before applying the limit.
7. **Fan-out inside the request.** The author waits for every follower write. Fix: publish to Kafka and fan out in workers.

How I would verify: tests with a fake Redis and a counter of timeline writes: a post by an author over the threshold must cause 0 writes; a normal post exactly one per follower; 600 posts leave 500 entries; a deleted post never shows; paging with a new post inserted between pages yields no repeats; two posts with the same ts both appear. These are the lab's checks.

**Follow-ups:**
- How would you measure the fix in production? (Fan-out writes/s, Kafka lag, feed p99, hydration cache hit ratio, Redis memory.)
- What if the threshold changes later? (Authors move between modes; the merge dedupes, so no feed shows a post twice.)
