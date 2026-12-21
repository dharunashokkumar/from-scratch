### Q: How would you monitor TiffinBox's order service? What would you alert on?
**Mode:** no-ai

1. RED per endpoint from orders-svc as Prometheus histograms: request rate, 5xx rate, p50/p95/p99 latency, with bucket boundaries near the SLO (100, 250, 300, 500 ms, 1 s, 2.5 s). Labels: service, route template, method, status code, region. No user or order ids.
2. USE for what it depends on: Postgres (connections used vs pool size, pool wait time, replication lag, slow queries), Redis (memory, evictions, hit ratio), the queue (depth, age of the oldest message, consumer lag), pods (CPU throttling, memory, restarts).
3. Business metrics: orders placed per minute, payment success rate by provider. A drop in orders per minute catches failures that return 200 by mistake.
4. Logs: structured JSON with request_id and trace_id, no secrets, error lines kept in full, info sampled.
5. Traces: OpenTelemetry with traceparent through HTTP and the queue; tail sampling keeps every error and every trace over 1 s.
6. Alerts (symptoms, with runbooks): availability SLI below target burning error budget fast (e.g. 5xx over 2% for 5 minutes), p99 over 800 ms for 10 minutes, orders per minute 50% below the same time last week. Causes like CPU go to dashboards and tickets.

**Follow-ups:**
- Why also alert on orders per minute? (A bug can return 200 with an empty cart; error rate stays perfect while revenue stops.)
- How do you avoid alert fatigue? (Only actionable symptom alerts page; for: durations; every page reviewed weekly; delete alerts nobody acts on.)

### Q: Why are averages a bad latency metric, and why can you not average p99 across servers?
**Mode:** no-ai

An average mixes fast and slow requests into one number that describes no user: 9 requests at 80 ms and one at 2.4 s average 312 ms, while 90% of users saw 80 ms and one waited 2.4 s. Percentiles show the shape: p50 for the typical user, p99 for the tail. The tail matters because a page makes many calls (10 calls at 1% each means about 10% of pages hit at least one slow call).

Percentiles do not add up. Two pods with p99 100 ms and 1,000 ms say nothing about the combined p99 unless you know how many requests each served and how their latencies were spread. The fix is to record histograms (bucket counts), add the counts across pods, and compute the percentile from the merged histogram, e.g. `histogram_quantile(0.99, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))`.

**Follow-ups:**
- What is the cost of histograms? (Precision depends on bucket boundaries; the estimate is interpolated inside a bucket. Place buckets near the SLO.)
- What about Prometheus summaries? (They compute quantiles inside each pod, so they cannot be merged across pods.)

### Q: A user says "my order failed at 1:05 pm". Walk through how you find out why.
**Mode:** no-ai

1. Get an identifier: the request id the app showed or sent to support, or search logs by user id and time window (`{service="orders-svc"} | json | user_id="u_1971"` in Loki around 13:05).
2. The log line gives the trace_id. Open the trace in Tempo/Jaeger: gateway 30 s, orders-svc waiting, payments-svc calling the UPI provider, which timed out after 30 s.
3. Check whether it was one user or many: metrics for payment errors by provider around 13:05. If many, it is an incident: mitigate (switch to the backup provider, raise a status page), not a one-off.
4. Follow up for the user: was the payment taken? Check the provider's status using our idempotency key / order id, and either complete or refund.
5. Afterwards: was there an alert? If many users were hit and nobody was paged, add a symptom alert on payment success rate.

**Follow-ups:**
- What if the request never reached our servers? (No logs with that id: check the CDN or load balancer logs and the app's own error reporting.)
- How long do you keep logs? (Hot 7-30 days, cheaper archive for months if audits need it; never secrets.)

### Q: What is distributed tracing and how does context get from one service to the next, including through a queue?
**Mode:** no-ai

A trace is the full path of one request. It has a 16-byte trace id; each step is a span with its own id, a parent id, a service name, start time and duration. When orders-svc calls payments-svc, its tracing library adds the W3C header `traceparent: 00-<trace id>-<current span id>-<flags>`; payments-svc reads it and creates a child span with that parent. For a queue, the producer writes the same value into the message headers (Kafka record headers, SQS message attributes), and the consumer starts its span from it, usually as a link because the work happens later. Sampling decides which traces are kept: head sampling at the start (cheap, loses most rare errors) or tail sampling in the OpenTelemetry Collector after the trace finishes (keeps all errors and slow traces).

**Follow-ups:**
- How do you find the culprit span? (Largest self time: duration minus direct children, not the longest span.)
- What breaks propagation most often? (A hop that does not forward headers: a custom HTTP client, a proxy, or a queue message without the header.)

### Q: An AI assistant added this instrumentation to orders-svc. Review it.
**Mode:** ai-pair

```python
REQS = Counter("orders_requests_total", "orders", ["user_id", "path", "status"])
LAT  = Summary("orders_latency_ms", "latency")

def handle(req):
    start = time.time()
    resp = process(req)
    REQS.labels(req.user_id, req.path, resp.status).inc()
    LAT.observe((time.time() - start) * 1000)
    log.info(f"order {req.body} done for {req.user.phone} token={req.headers['Authorization']}")
    return resp

# alert: avg(orders_latency_ms) > 300 for 1m  -> page
```

Flaws:
1. `user_id` label: 2 million users times paths times statuses creates millions of series and will take down Prometheus. `req.path` is the raw path (`/orders/41`), another unbounded label. Use the route template and drop user_id.
2. `Summary` computes quantiles per pod; they cannot be merged across pods. Use a Histogram with buckets near the SLO, in seconds (the Prometheus convention).
3. `time.time()` can jump (NTP); use `time.monotonic()`. Errors raised by `process` are never counted or timed; wrap in try/finally and count exceptions as 5xx.
4. The log line writes the whole body, the user's phone number and the bearer token: personal data and a credential leak into every log copy. Log ids, not secrets, and use structured JSON with trace_id and request_id.
5. The alert pages on the average (hides the tail), over 1 minute (one slow scrape pages someone). Alert on p99 from the merged histogram or on an SLO burn rate, with a `for:` of 5-10 minutes and a runbook.

How I verify: count series with `count({__name__="orders_requests_total"})` before and after; check `/metrics` output shows bucket lines; grep a day of logs for `Bearer` and phone-number patterns (expect zero); replay the lab's access log and compare the alert's p99 with the nearest-rank value.

**Follow-ups:**
- How would you still answer "is user u_1971 having a bad time?" (Search logs and traces by user_id; that is what high-cardinality detail is for.)
- How do you stop secrets reaching logs in future? (A logging filter that redacts known header and field names, plus a CI test with a fake token.)
