---
id: sd-scaling
title: Scaling up and scaling out
track: system-design
level: 1
minutes: 45
prerequisites: [sd-estimation, sd-latency-numbers]
skills: [vertical-scaling, horizontal-scaling, stateless-services, sticky-sessions, autoscaling, capacity-planning, n-plus-2-redundancy]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every design round reaches the same moment: "Traffic grows 10x. What do you
do?" A weak answer is "add more servers". A strong answer says which part
can grow by adding servers, which part cannot, how many servers you need with
real arithmetic, how they come and go automatically, and what has to change in
the code first so that adding a server actually helps. The usual blocker is
**state**: a cart or a login kept in one server's memory. In this lesson you
learn vertical and horizontal scaling, stateless servers, autoscaling and
capacity math, and in the lab you fix a cart service that breaks the moment it
runs on two servers.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's TiffinBox started as one food counter with one
cook. Orders grow. He has two choices. He can give the cook a **bigger stove
and a faster helper** (one counter, more power), or he can open **more
counters with identical cooks** and put a **doorman** at the entrance who
sends each customer to a free counter. With many counters there is a catch:
if a cook keeps a customer's order **in his head**, the customer must come
back to the same counter, or the order is lost. So Ravi puts a **whiteboard on
the wall** that every counter can read and write. Now any cook can serve any
customer. A **manager** watches the queue: when it gets long he opens more
counters (a new cook needs **10 minutes to set up**), and when it gets short he
waits a while before closing counters, so he does not open and close them
every minute. All counters still share **one storeroom ledger** of stock and
money, and that ledger is the hardest thing to split.

- one counter, bigger stove = **vertical scaling** (scale up: a bigger machine)
- more identical counters = **horizontal scaling** (scale out: more machines)
- doorman = **load balancer** (sends each request to one healthy server)
- order kept in the cook's head = **state in server memory** (lost if that server goes)
- whiteboard on the wall = **shared state store** (Redis or the database)
- cook who keeps nothing in his head = **stateless server** (any server can answer any request)
- "always go back to counter 2" = **sticky session** (works, but a crutch)
- manager opening and closing counters = **autoscaler**
- 10 minutes to set up = **warm-up** (a new server is not useful at once)
- waiting before closing counters = **cool-down / stabilization window**
- fewest and most counters allowed = **min and max instances**
- the one storeroom ledger = **the primary database** (scaled last and hardest)

Ways to grow:

```
option                 what you do                          good                              catch
---------------------  -----------------------------------  --------------------------------  ----------------------------------------
vertical (scale up)    move to a bigger machine             no code change, simple            hard ceiling, resize = restart, one box = one failure
horizontal (scale out) add more identical machines + LB     near-linear growth, survives      servers must be stateless; needs LB, deploy tooling
                                                            a dead server
sticky sessions        LB pins a user to one server         quick fix for stateful apps       uneven load, user loses state when that server dies
read replicas          copies of the DB that serve reads    more read capacity for the DB     replication lag; writes still go to one primary
autoscaling            add/remove servers from a metric     pay for what you use              warm-up delay, flapping if no cool-down
scheduled scaling      add servers before a known peak      ready before the IPL final        you must know the peak time in advance
```

🎬 **What the system does, step by step.** Part 1: TiffinBox's cart on two
app servers, A and B, behind a round-robin load balancer. First with the cart
in each server's memory, then with the cart in Redis.

```
STATEFUL (cart in a Python dict inside each server)
event                                          A memory      B memory      Ravi sees
---------------------------------------------  ------------  ------------  ----------------------------
1  POST add masala dosa    -> LB -> A          {ravi: 1}     {}            "1 item"
2  POST add filter coffee  -> LB -> B          {ravi: 1}     {ravi: 1}     "1 item"   (wrong, he added 2)
3  GET cart                -> LB -> A          {ravi: 1}     {ravi: 1}     "1 item"   (wrong)
4  autoscaler removes A at 23:00               (gone)        {ravi: 1}     masala dosa is lost

STATELESS (cart in Redis, servers keep nothing between requests)
event                                          A memory  B memory  Redis           Ravi sees
---------------------------------------------  --------  --------  --------------  -----------
1  POST add masala dosa    -> LB -> A          -         -         cart:ravi = 1   "1 item"
2  POST add filter coffee  -> LB -> B          -         -         cart:ravi = 2   "2 items"
3  GET cart                -> LB -> A          -         -         cart:ravi = 2   "2 items"
4  autoscaler removes A at 23:00               (gone)    -         cart:ravi = 2   nothing lost
5  autoscaler adds C, GET cart -> LB -> C      -         -         cart:ravi = 2   "2 items"
```

Part 2: the autoscaler on a dinner rush. Rule: one server handles 500 rps at
the target CPU, so `desired = ceil(rps / 500)`, min 3, max 30. New servers
take 3 minutes to warm up. Scale down only after the lower number has held
for 10 minutes.

```
time   rps    desired  running  ready  rps per ready server  what the autoscaler does
-----  -----  -------  -------  -----  --------------------  ------------------------------------------
19:00  1,400  3        3        3      467                   nothing (at min)
19:05  2,900  6        6        3      967  (slow!)          launch 3, they warm up until 19:08
19:08  2,900  6        6        6      483                   nothing, new servers now take traffic
19:10  6,000  12       12       6      1,000 (very slow)     launch 6, they warm up until 19:13
19:13  6,000  12       12       12     500                   nothing, at target
20:30  3,000  6        12       12     250                   lower since 20:30, wait (cool-down)
20:35  2,800  6        12       12     233                   still waiting
20:40  2,600  6        6        6      433                   lower for 10 min -> remove 6
22:00  900    3 (2,    6        6      150                   lower since 22:00, wait
              min 3)
22:10  900    3        3        3      300                   lower for 10 min -> remove 3, at min
22:20  900    3        3        3      300                   nothing changes: loop is stable, stops acting
```

What if the cart stays in each server's memory and you simply add servers?
Ravi's second item lands on server B, his cart shows 1 item instead of 2, and
the night scale-down deletes every cart that lived on the removed server.

## Learn

### 1. What "scaling" means, in numbers

**Scaling** means handling more work by adding resources, without the
response time getting worse. You measure the work as requests per second
(rps), users online, or data stored. TiffinBox has 2 million users. The
estimation lesson works out a normal dinner peak of about 1,200 rps. On a
Diwali-sale or IPL-final night Kumar plans for 5x that, about 6,000 rps (an
estimate), and that is the number this lesson sizes for.

There are two directions:
1. **Vertical scaling (scale up):** the same one server, made bigger: more
   CPU cores, more RAM, faster disks.
2. **Horizontal scaling (scale out):** more servers of the same size, with a
   load balancer in front that spreads requests across them.

### 2. Vertical scaling: simple, until it is not

Walkthrough of scaling up an app server on a cloud VM:
1. Stop the VM (on AWS EC2, changing the instance type of an EBS-backed
   instance needs a stop and start).
2. Change the type, for example from 4 vCPUs / 16 GB to 16 vCPUs / 64 GB.
3. Start it. Minutes of downtime unless another server covers for it.

The limits:
- **Ceiling.** The largest cloud machines have a few hundred vCPUs and a few
  TB of RAM (some special memory machines go higher). After that there is no
  bigger box to buy.
- **Cost.** Inside one instance family, double the size costs about double
  the price, so scaling up does not save money; the biggest special machines
  cost more per core.
- **One box = one failure.** If that one server dies, the whole service is
  down, however big it is.
- **Software limits.** A single Python process uses about one core at a time
  for Python code (the GIL), so a 64-core box does not make one process 64x
  faster. You would run many processes anyway.

Vertical scaling is still the right first move for the **database**, because
splitting a database is hard (section 8). Scaling Postgres from 8 to 32 vCPUs
is often the cheapest fix you will ever make.

### 3. Horizontal scaling: what it needs

To add servers and have each one help, you need:
1. **Identical servers** built from the same image or container, configured
   by environment variables, not by hand.
2. **A load balancer** in front (lesson 05) that health-checks servers and
   sends each request to a healthy one.
3. **Stateless servers**: no data that must survive between requests lives
   only inside one server.
4. **Automation** to add and remove servers (an autoscaling group, a
   Kubernetes Deployment with a HorizontalPodAutoscaler).

Then capacity grows almost linearly: 12 servers do about 12 times the work of
one, until a shared part (usually the database) becomes the bottleneck.

### 4. Stateless servers: move the state out

**State** is anything one request leaves behind for a later request: the
logged-in session, the cart, an uploaded file on local disk, a counter in a
global variable. If it lives in one server's memory, the next request (which
may land on another server) cannot see it.

Where each kind of state should go:

| State | Bad place | Good place |
|---|---|---|
| Login session | dict in app memory | Redis (`session:<id>`, TTL 30 min) or a signed token (JWT) the client sends back |
| Cart | dict in app memory | Redis hash `cart:<user>`, or a `carts` table in Postgres |
| Uploaded photo | `/var/uploads` on one server | object storage (S3, GCS) |
| Rate-limit counter | per-process counter | Redis `INCR` with expiry |
| Hot read-only data | (this is fine) | in-process cache, because losing it costs only a reload |

Walkthrough of one stateless cart request:
1. Ravi's phone sends `POST /cart/add` with a session token.
2. The load balancer picks server B.
3. B reads `session:<token>` from Redis and finds user id `ravi`.
4. B runs `HINCRBY cart:ravi masala_dosa 1` in Redis.
5. B returns the cart. B keeps nothing; the next request can go anywhere.

The extra Redis call costs about 0.5 ms inside one zone, which is a good trade
for being able to add, remove or restart any server at any time.

### 5. Sticky sessions: the crutch

A **sticky session** (session affinity) tells the load balancer to send a user
to the same server every time, using a cookie (AWS ALB uses the `AWSALB`
cookie) or the client IP (nginx `ip_hash`). It makes a stateful app work on
many servers without code changes. The problems:
1. **Uneven load.** A few heavy users or a big office behind one IP pin to one
   server, which runs hot while others idle.
2. **State still dies with the server.** A crash, a deploy or a scale-down
   loses every session on it.
3. **Autoscaling helps less.** New servers get only new users, so the hot
   servers stay hot.

Use stickiness only as a short bridge while you move state to Redis, or where
it is a performance hint (a local cache warmed for that user), never as the
only copy of data.

### 6. Capacity math, worked

Kumar on the SRE team sizes TiffinBox's API tier. Load testing shows one
server handles **500 rps at 60% CPU**. Why plan at 60% and not 100%? Waiting
time grows sharply as a server gets busy. In the simple single-queue model,
the time spent waiting is `u / (1 - u)` service times at utilization `u`: 1.5
at 60%, 4 at 80%, 9 at 90%. So 60% keeps latency flat and leaves room for
spikes.

1. Peak load: 6,000 rps.
2. Servers for the peak: `6,000 / 500 = 12`.
3. **N+2**: one server may be down for a deploy and one may fail at the same
   time, so run `12 + 2 = 14`.
4. **One zone down**: spread servers over 3 availability zones. If a whole
   zone fails, the other 2 zones must carry 6,000 rps, so they need 12 servers
   between them: 6 per zone, `6 x 3 = 18` in total. (If you also want deploy
   headroom while a zone is down, 7 per zone = 21.)
5. Night: 900 rps needs `ceil(900 / 500) = 2`, but you keep at least one per
   zone, so the minimum is 3.

Always round **up**: 11.2 servers means 12.

### 7. Autoscaling

An **autoscaler** checks a metric every few seconds and changes the number of
servers. The pieces:
1. **Metric and target.** CPU at 60%, or requests per server at 500. Requests
   per second is better when the work is I/O-bound and CPU stays low.
2. **The formula.** Kubernetes' HorizontalPodAutoscaler uses
   `desired = ceil(current x current_metric / target_metric)`, and by default
   does nothing when the ratio is within 10% of 1.0 (its tolerance). Example:
   6 pods at 90% CPU with a 60% target: `ceil(6 x 90 / 60) = 9`.
3. **Min and max.** Min keeps one server per zone and covers sudden spikes;
   max protects the database and your bill from a runaway loop or an attack.
4. **Warm-up.** A new server must boot, pull the image, start the app and
   fill its caches. During that time (often 1-5 minutes) it does not help.
5. **Cool-down / stabilization.** Scale up fast, scale down slowly. The
   Kubernetes HPA, by default, scales down only to the highest recommendation
   seen in the last 300 seconds. Without this, traffic that wobbles around a
   boundary makes servers start and stop every minute (**flapping**).
6. **Scheduled and predictive scaling.** Warm-up means a sudden spike (the IPL
   toss, a Diwali sale at 12:00) arrives faster than new servers. Scale up 30
   minutes before the known event.

### 8. The database is scaled last, and it is the hardest

App servers are easy to copy because they hold nothing. The database holds
everything, and every app server talks to it. Problems appear in this order:
1. **Connections.** 18 servers x 4 worker processes x a pool of 10 = 720
   connections. Postgres's default `max_connections` is 100, and each
   connection is a process using memory. Fix: a connection pooler (PgBouncer,
   lesson 07).
2. **Reads.** Add a cache (lesson 06), then **read replicas**: copies of the
   database that receive every change and serve reads (lesson 07).
3. **Writes.** All writes still go to one primary. Scale it vertically first.
   When that is not enough, **shard**: split the data across several
   databases by a key such as `user_id` (lesson 07). This is a big project,
   so you do it last.

### 9. Trade-offs in one table

| | Vertical | Horizontal |
|---|---|---|
| Code change | none | must be stateless |
| Limit | biggest machine you can buy | usually the shared database |
| Failure | one box, one outage | one server dies, others carry on |
| Change capacity | restart, minutes of downtime | add or remove with no downtime |
| Cost | roughly linear, then expensive at the top | linear, pay per server, can shrink at night |
| Best for | databases, early-stage apps | stateless web and API tiers |

### 10. How to talk about scaling in a design round

Say these out loud when traffic grows:
1. "The API tier is **stateless**; sessions and carts are in Redis, files in
   object storage, so I scale it horizontally behind a load balancer."
2. The **math**: "one server does 500 rps at 60% CPU, peak 6,000 rps, so 12;
   I run 18 across 3 zones so a zone can fail."
3. **Autoscaling**: metric, target, min, max, warm-up, scale-down window, and
   scheduled scale-up before known peaks.
4. **What breaks next**: "the database. First vertical, a pooler, cache and
   read replicas; sharding only if writes outgrow one primary."

## Do it
Open the lab: you run TiffinBox's cart server twice and watch the cart break,
move the cart to a shared SQLite file so both servers agree, add a health
endpoint that checks the database, write the autoscaler's formula and its
scale-down window, and do the capacity math for the dinner peak.

## Check yourself
Take the quiz: stateful vs stateless, sticky sessions, the autoscaling formula,
warm-up and cool-down, and server counts with N+2 and a zone down.

## Interview angle
Interviewers listen for three things: that you make the app tier stateless
before you scale it out, that your server count comes from arithmetic with
headroom (N+2, a zone down, a 60% target), and that you know the database is
the part that does not scale by adding boxes. Name warm-up and scale-down
windows when you mention autoscaling, and pre-scale for known spikes.
