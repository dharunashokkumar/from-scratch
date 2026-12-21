### Q: TiffinBox's dinner traffic will be 5x higher during the Diwali sale. How do you scale the backend?
**Mode:** no-ai

I split the answer by tier, because each tier scales differently.
1. **API tier.** Make it stateless first: sessions and carts go to Redis, uploads to object storage, no local files that matter. Then scale it horizontally behind a load balancer in an autoscaling group across 3 zones.
2. **Numbers.** Today's dinner peak is about 1,200 rps; 5x is 6,000 rps (an estimate from the event plan). Load tests show one server does 500 rps at 60% CPU, so 12 servers for the peak. To survive a zone failure, the 2 surviving zones must hold 12, so 6 per zone, 18 in total.
3. **Autoscaling.** Target 500 rps per server (or 60% CPU), min 3 (one per zone), max 30, scale-down window 10 minutes, and a scheduled scale-up to 18 an hour before the sale opens, because warm-up (about 3 minutes) is slower than the spike.
4. **Database.** It does not scale by adding boxes. Before the sale: move the primary to a bigger instance, put PgBouncer in front (18 servers x 40 connections would be 720 direct connections), cache menus in Redis, send menu and history reads to read replicas. Orders and payments stay on the primary.
5. **Prove it.** Load test at 1.5x the expected peak a week before, and watch p99 latency, error rate and database CPU.

**Follow-ups:**
- Why plan at 60% CPU and not 90%? (Queueing delay rises steeply near saturation: about 1.5 service times of waiting at 60%, 9 at 90% in the simple model; 60% also absorbs a lost server.)
- What if Redis, holding the carts, fails? (Run it with a replica and automatic failover; the cart is also worth persisting to Postgres at checkout so a Redis loss costs at most an unsaved cart.)

### Q: What is the difference between vertical and horizontal scaling, and when would you choose each?
**Mode:** no-ai

Vertical means a bigger machine; horizontal means more machines behind a load balancer.
- Vertical: no code changes, but a hard ceiling (the biggest instance on offer), a restart to resize, and one machine is one point of failure. Within a family, doubling size roughly doubles price.
- Horizontal: near-linear growth and no single point of failure, but the app must be stateless and you need a load balancer, health checks and deploy automation.
I choose horizontal for stateless web and API tiers, and vertical first for the database, because splitting a database (sharding) is the most expensive change in the system. A startup with one app server and 50 rps can simply scale up until it is worth the work to scale out.

**Follow-ups:**
- Can a single Python process use a 64-core machine? (Not for Python code: the GIL runs one thread of Python at a time; you run many worker processes, which is already horizontal scaling inside one box.)
- What is "diagonal" scaling? (Scale up each node to a sensible size, then scale out with many of them.)

### Q: Explain how an autoscaler decides how many servers to run.
**Mode:** no-ai

It reads a metric (CPU, requests per server, queue length) every few seconds and compares it with a target. Kubernetes' HPA uses `desired = ceil(current x metric / target)`: 6 pods at 90% CPU with a 60% target gives 9. It ignores ratios within 10% of 1.0 to avoid noise, clamps to min and max, and by default scales down only to the highest recommendation of the last 300 seconds, so short dips do not remove pods. The two delays that matter in design: **warm-up** (a new server is useless until it has booted and warmed caches) and **cool-down** (do not remove servers on a dip). For spikes faster than warm-up (an IPL final, a sale at 12:00) you add scheduled scaling before the event.

**Follow-ups:**
- Which metric for an I/O-bound API? (Requests per server or latency; CPU can stay at 20% while the service is overloaded waiting on the database.)
- Which metric for queue workers? (Queue length or age of the oldest message divided by the rate one worker can drain.)

### Q: Kumar sees that after every deploy some users are logged out, and one app server always runs at 90% CPU while others sit at 30%. What is going on?
**Mode:** no-ai

Both point to sticky sessions with sessions kept in server memory. A deploy restarts servers one by one, and every session living on a restarted server is gone, so those users are logged out. Stickiness pins users to one server; a few heavy users or a big office behind one IP (with IP-hash stickiness) pin to the same server, which runs hot while others idle, and autoscaling cannot help because new servers get only new users. Fix: move sessions to Redis (or use signed tokens), turn stickiness off, and let the load balancer use round robin or least connections. Verify by deploying with a test user logged in and checking that the session survives, and by watching CPU spread evenly across servers.

**Follow-ups:**
- Is stickiness ever acceptable? (As a performance hint, for example a per-server warm cache or a WebSocket that must stay on one server, but never as the only copy of data.)
- How do you drain a server before a deploy? (Mark it unhealthy at the load balancer, let in-flight requests finish within a timeout, then stop it.)

### Q: An AI assistant wrote this autoscaling setup for TiffinBox. Review it.
**Mode:** ai-pair

```yaml
# AI-generated
api:
  replicas_min: 1
  replicas_max: 1000
  metric: cpu
  target: 95
  scale_down_window_seconds: 0
  session_store: memory      # fastest option
  health_check: "GET /"      # returns the home page
```

Problems I would flag, with fixes:
1. `replicas_min: 1` puts everything in one zone and one server: a single failure is an outage. Fix: min 3, one per zone.
2. `replicas_max: 1000` has no cost or database guard: a bug or a bot attack can launch 1,000 servers and 1,000 connection pools against Postgres. Fix: max from the capacity math (30) plus an alert when it is hit.
3. `target: 95` leaves no headroom: latency is already high and a lost server pushes the rest over 100%. Fix: 60%.
4. `scale_down_window_seconds: 0` causes flapping on wobbly traffic. Fix: 300-600 s.
5. `session_store: memory` makes the service stateful, so scaling and scale-downs log users out. Fix: Redis.
6. `health_check: GET /` checks only that the process answers, not that it can reach its database. Fix: `/healthz` that runs a cheap query (with a short timeout), like the lab's step 2.
How I would verify: a load test that ramps to 1.5x peak and back down, checking the server count follows without flapping, p99 stays flat, a test user's cart survives scale-down, and killing one zone's servers keeps the error rate under the SLO.

**Follow-ups:**
- Should the health check fail when the database is down? (For readiness yes, so the load balancer stops sending traffic; but liveness should not, or every server restarts at once during a database blip.)
- What else would you add? (Scheduled scaling before known peaks, and a warm-up period so new servers are not counted until they are ready.)
