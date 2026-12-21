---
id: sd-design-news-feed
title: "Design a news feed"
track: system-design
level: 3
minutes: 75
prerequisites: [sd-caching, sd-databases-at-scale, sd-queues-async, sd-api-design]
skills: [fan-out-on-write, fan-out-on-read, hybrid-fan-out, celebrity-problem, timeline-cache, feed-hydration, feed-ranking, cursor-pagination]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Design the Twitter / Instagram home feed" is a classic because one design
choice decides everything: do you do the work when someone **posts** or when
someone **reads**? Pick wrong and either the feed is slow to open, or one food
blogger with 2 million followers makes 2 million writes every time they share a
dosa photo. Interviewers wait for you to find that "celebrity problem" yourself
and fix it with the hybrid. This lesson designs TiffinBox's food-posts feed
(restaurants and food bloggers post, users follow them) at a much bigger scale
than TiffinBox has today, with all the fan-out arithmetic. In the lab you build
the hybrid feed and prove that a celebrity post costs zero timeline writes.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of an **apartment building with letter boxes**.
Every resident has their own **letter box** at the gate. When a small local
restaurant prints a flyer, its delivery boy **puts one copy in the box of each
resident who follows it**: 2 followers, 2 copies. When you come home, you just
open your box: everything is already there, newest on top. But a famous food
blogger has 2 million followers. Printing and stuffing 2 million copies for each
post would take the delivery boys all day. So the blogger instead **pins one
copy on the notice board** in the lobby. When you come home, you open your box
**and** glance at the notice board for the famous people you follow, and put the
two piles together by date. Your box only fits **500 flyers**; the oldest fall
out. A flyer in the box is just a **slip with a number**; the real glossy flyer
is fetched from the **flyer cupboard** when you want to read it.

- letter box per resident = the **timeline cache** (a Redis list of post ids per user)
- putting a copy in each follower's box = **fan-out on write** (push at post time)
- notice board = the **celebrity's own post list** (pulled at read time: **fan-out on read**)
- box plus notice board, sorted by date = the **hybrid merge** in the feed service
- the 2-million-follower blogger = the **celebrity problem** (one post, millions of writes)
- 500 flyers, oldest fall out = the **timeline cap** (`LTRIM tl:{user} 0 499`)
- slip with a number = a **post id** (8 bytes), not the whole post
- fetching the glossy flyer from the cupboard = **hydration** (look up post bodies by id, cached)
- "I read up to the flyer from Tuesday 7 p.m." = the **cursor** for the next page

Ways to build the feed:

```
approach          work at POST time                 work at READ time                    breaks when
----------------  --------------------------------  -----------------------------------  ---------------------------------
fan-out on write  write the post id into every      read one list: fast (one Redis       an author has millions of
(push)            follower's timeline               LRANGE)                              followers: millions of writes
fan-out on read   store the post once in the        fetch posts of everyone you follow   you follow 500 accounts: 500
(pull)            author's list                     and merge them: slow                 reads for every feed load
hybrid            push for normal authors,          read your timeline + pull the few    the threshold is badly chosen
(default)         nothing for celebrities           celebrities you follow, then merge
```

🎬 **What the system does, step by step.** Celebrity threshold 3 followers (tiny,
so the trace is short; real systems use tens of thousands). Meghana Foods is a
normal author; food blogger Raj is a celebrity.

```
event                                       state after it
------------------------------------------  ---------------------------------------------------------------
follow: anu, kumar -> meghana               followers meghana: {anu, kumar}  (2 < 3: normal)
follow: anu, kumar, ravi -> raj             followers raj: {anu, kumar, ravi} (3 >= 3: celebrity)
t=100  meghana posts m1                     push: tl anu [m1], tl kumar [m1] | fanout_writes=2
t=105  raj posts r1                         celebrity: no push | raj's list [r1] | fanout_writes=2
t=110  meghana posts m2                     tl anu [m2, m1], tl kumar [m2, m1] | fanout_writes=4
t=115  raj posts r2                         raj's list [r2, r1] | fanout_writes=4
t=120  anu opens her feed, limit 3          her timeline: [m2(110), m1(100)]
                                            pull raj:     [r2(115), r1(105)]
         merge round 1: m2 110 vs r2 115    take r2 -> result [r2]
         merge round 2: m2 110 vs r1 105    take m2 -> result [r2, m2]
         merge round 3: m1 100 vs r1 105    take r1 -> result [r2, m2, r1]
         merge round 4: result has 3        limit reached -> stop (m1 stays for the next page)
         hydrate r2, m2, r1                 post cache: 3 hits -> 3 cards on screen
         next cursor                        (105, r1)
t=125  ravi opens his feed, limit 3         his timeline: [] | pull raj: [r2, r1]
         merge round 1                      take r2 -> [r2]
         merge round 2                      take r1 -> [r2, r1]
         merge round 3: both piles empty    stop -> 2 posts
t=130  meghana deletes m2                   deleted: {m2} | timelines unchanged (cleaned lazily)
t=131  kumar opens his feed, limit 3        timeline [m2, m1] -> m2 is deleted, skip -> [m1]
```

What if Raj's posts were pushed like everyone else's? With 2 million real
followers, each post would mean 2,000,000 timeline writes; with timeline workers
doing 40,000 writes a second in total, his last followers would see the post
50 seconds later, and every other author's posts would wait in the same queue.

## Learn

### 1. Requirements

1. **Functional:** users follow restaurants, bloggers and friends; authors post
   (photo plus text); the home feed shows posts from followed accounts, newest
   first with light ranking; infinite scroll; delete a post.
2. **Non-functional:** the feed opens fast (target p99 under about 300 ms); a new
   post reaches followers within seconds (eventual consistency is fine); very
   read-heavy (people scroll far more than they post).
3. **Out of scope:** comments, likes pipeline, ads, the ML ranking model.

TiffinBox today has 2 million users, where plain push is enough. The interviewer
then says: "assume it grows into a real social feed". Now the numbers below.

### 2. Estimates (all estimates)

1. 100 million DAU, 2 posts a day each: 200 million posts a day, about 2,300 a
   second on average, **5,000 posts/s at peak**.
2. Feed loads: 10 a day each = 1 billion a day, about 11,600/s average, **50,000/s
   at the evening peak**.
3. Followers: normal authors average 200. 50 of the 5,000 peak posts per second
   come from celebrities averaging 2,000,000 followers.
4. **Pure push:** `4,950 x 200 + 50 x 2,000,000 = 990,000 + 100,000,000 =
   100,990,000` timeline writes a second. Impossible.
5. **Hybrid:** only `990,000` writes a second, about **100 times fewer**. The cost
   moves to reads: if a user follows 10 celebrities on average, `50,000 x 10 =
   500,000` extra reads a second of celebrity post lists, which are tiny, hot and
   cache well.
6. **Timeline memory:** `100,000,000 x 500 ids x 8 bytes = 400 GB` before Redis
   overhead, so the timeline cache is a sharded Redis cluster. Keep timelines only
   for users active in the last 30 days.

### 3. API

```
POST   /v1/posts                          {"text": "...", "media_id": "..."} -> 201 {post_id}
DELETE /v1/posts/{post_id}
POST   /v1/follows                        {"author_id": "..."}
GET    /v1/feed?limit=20&cursor=eyJ0cyI6MTA1LCJpZCI6InIxIn0
       -> {"items": [{post_id, author, text, media_url, likes, ts}, ...],
           "next_cursor": "..." or null}
```

The cursor is opaque to the app (base64 of `(ts, post_id)` of the last item).

### 4. Data model

```
posts         post_id (Snowflake id: time-sortable), author_id, text, media_url,
              created_at, deleted        -- sharded by post_id
followers     (author_id, follower_id)   -- "who must get my post"
following     (user_id, author_id)       -- "whom do I pull from"
Redis         tl:{user_id}       list of post ids, newest first, capped at 500
              posts:{author_id}  recent post ids of a celebrity (pulled at read)
              post:{post_id}     hash with the post body (hydration cache)
```

Store the follow graph twice, once per direction, because the write path asks
"followers of X" and the read path asks "whom does Y follow".

### 5. Write path, step by step

1. Raj or Meghana calls `POST /v1/posts`. The post service writes the row and
   returns 201. The author sees their own post at once (the app inserts it locally:
   read-your-writes).
2. It publishes `post_created {post_id, author_id, ts}` to Kafka.
3. A **fan-out worker** reads the event and checks the author's follower count.
4. Celebrity (over the threshold, say 10,000 followers): add the id to
   `posts:{author}` only. Done.
5. Normal author: page through the followers (1,000 at a time) and for each one
   run `LPUSH tl:{follower} post_id` then `LTRIM tl:{follower} 0 499`, pipelined
   per Redis shard.
6. Skip followers who have been inactive for 30 days; their timeline is rebuilt
   by pulling when they come back.

### 6. Read path, step by step

1. `LRANGE tl:{user} 0 199`: up to 200 candidate ids from the timeline.
2. Look up which accounts the user follows that are celebrities (cached) and read
   each `posts:{author}` list.
3. Merge by `(ts, post_id)` descending, remove duplicates (an author who crossed
   the threshold has old posts in both places), drop deleted ids.
4. **Rank** (basic version): score = recency, boosted by simple signals like likes
   in the last hour and whether the user ordered from that restaurant. Start
   chronological; add ranking once it works. A worked example with a simple
   score `= 100 / (1 + age_hours) + likes_last_hour / 10 + 20 if ordered there`:
   Raj's post, 2 hours old with 300 recent likes, scores `33.3 + 30 = 63.3`;
   Meghana's post, 5 hours old with 10 likes, but Anu orders there weekly, scores
   `16.7 + 1 + 20 = 37.7`; a 1-hour-old post from a friend with 5 likes scores
   `50 + 0.5 = 50.5`. Order: Raj, friend, Meghana. Rank only the ~200 candidates
   from steps 1-3, never the whole history.
5. **Hydrate** the top 20: `MGET`/pipelined `HGETALL post:{id}` from the post cache,
   author names from the user cache, misses from the posts DB.
6. Return the 20 items and the cursor of the last one.

### 7. Why ids, not whole posts, in timelines

An id is 8 bytes; a post with text and a media URL is about 1 KB. Ids keep the
400 GB cache from becoming 50 TB, and an edit or delete changes one row instead of
millions of copies. The price is the hydration step, which a hot post cache makes
cheap (a viral post is read from cache, not from the DB, every time).

### 8. Pagination: cursor, not offset

With `?offset=20`, a new post arriving while you scroll pushes every item down by
one, so page 2 repeats the last item of page 1. A cursor says "older than
`(105, r1)`", which does not move when new posts arrive on top. Use `(ts, post_id)`,
not `ts` alone: two posts in the same millisecond would otherwise lose one at the
page boundary (the lab tests both cases). New posts on top are shown with a "3 new
posts" button that loads `newer than` the first item's cursor.

### 9. Deletes, unfollows and edge cases

1. **Delete:** mark the post deleted in the DB and the post cache; the read path
   filters it. Timelines are cleaned lazily (or by a background job), never by
   writing to millions of lists on the spot.
2. **Unfollow:** stop pulling at once (the `following` set changed); pushed ids
   from that author are filtered at read time or removed by a background job.
3. **Crossing the threshold:** old posts sit in timelines, new ones in the pulled
   list. Dedupe in the merge.
4. **New follow:** backfill the author's last few posts into the new follower's
   timeline, or rely on pull for the first page.

### 10. Failures

| What fails | Effect | Answer |
|---|---|---|
| Fan-out workers lag (Kafka lag) | posts appear late | autoscale workers on lag; feed is eventually consistent anyway |
| A Redis timeline shard dies | those users' timelines are empty | fall back to fan-out on read for them, rebuild in the background; replicas |
| Viral post | one `post:{id}` key gets 100k reads/s | in-process cache in front of Redis, replicate the hot key |
| Posts DB slow | hydration misses are slow | post cache, timeouts, return the cached items and skip the rest |

### 11. Trade-offs

| Choice | Fan-out on write | Fan-out on read | Hybrid |
|---|---|---|---|
| Post cost | followers x 1 write | 1 write | 1 write for celebrities, followers x 1 otherwise |
| Feed load cost | 1 list read | 1 read per followed account | 1 list + 1 per followed celebrity |
| Feed latency | lowest | highest | low |
| Freshness | after fan-out finishes | always fresh | fresh for celebrities |
| Memory | a timeline per user | none | a timeline per active user |
| Best for | most authors | celebrities, inactive users | real systems |

### 12. How to talk about it in the round

State both approaches, run the arithmetic out loud (100,990,000 vs 990,000 writes
a second), and let the numbers pick the hybrid. Then cover: ids not posts in a
capped Redis list, hydration with a post cache, merge plus dedupe at read time,
cursor pagination with `(ts, post_id)`, lazy deletes, and what you do when a
timeline shard is lost (pull for those users). Mention that the threshold is a
tuning knob you would set from the follower-count distribution, not a magic number.

## Do it
Open the lab: you build the feed service in Python. Push fan-out with a 500-entry
timeline cap, then the celebrity threshold with pull and merge, then dedupe and
deletes, then cursor pagination that survives new posts and equal timestamps.
Finally you run the fan-out arithmetic that justifies the hybrid.

## Check yourself
Take the quiz: fan-out arithmetic, which approach suits which author, why
timelines hold ids, offset vs cursor pagination, and the merge after a user
crosses the threshold.

## Interview angle
The interviewer is waiting for one moment: you notice that pushing a celebrity's
post to millions of timelines does not work, and you fix it with the hybrid,
backed by numbers. After that they probe the read path (merge, dedupe, hydration,
ranking), pagination and failures. Say "timelines hold ids, capped at 500", "cursor
of (ts, post_id)" and "fall back to pull when a timeline is missing", and you have
covered what most candidates miss.
