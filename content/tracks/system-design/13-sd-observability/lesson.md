---
id: sd-observability
title: "Observability: metrics, logs and traces"
track: system-design
level: 2
minutes: 50
prerequisites: [sd-api-design, sd-queues-async, linux-logs]
skills: [metrics, structured-logging, distributed-tracing, red-use-methods, percentiles, histograms, sli, alerting, cardinality, opentelemetry]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A system you cannot see is a system you cannot fix. At 1 pm on a Friday,
TiffinBox orders start failing for some users. Without numbers, Kumar on the
SRE team guesses, restarts things and hopes. With good **metrics** he sees
within a minute that 5xx errors on `POST /api/orders` jumped from 0.2% to 6%;
the **traces** of the slow requests show the time goes into the UPI payment
provider; the **logs** with the same trace id show its error message. In
design rounds, and above all in SRE and DevOps loops, interviewers ask "how
would you know it is broken?" and "what would you alert on?". They want
percentiles instead of averages, symptoms instead of causes, and someone who
knows why `user_id` must never be a metric label. In the lab you compute real
percentiles from 20,000 log lines, find the guilty span in a trace, and read a
load test like an SRE.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a busy hospital. Next to each bed is a
**monitor** showing a few numbers every second: heart rate, oxygen, blood
pressure. The nurses write **notes in the patient's register**: "11:42 gave
paracetamol 500 mg", "12:05 patient dizzy". Each patient also has a **file
with one number on the cover** that travels with them from reception to x-ray
to the lab; every department writes its own start and end time in it. Every
department counts three things: **how many patients came, how many were sent
back wrong, and how long they waited**. For machines like the x-ray, the
hospital asks: **how busy is it, how long is the queue in front of it, does it
break**. The board in the office says "average wait 10 minutes", but the
manager asks "how long did the slowest 1 in 100 wait?", because one patient
waiting 3 hours is a disaster the average hides. And the doctor on night duty
is woken when **patients wait too long**, not when the x-ray machine feels warm.

- bedside monitor numbers = **metrics** (numbers over time: cheap, always on, show "how much" and "is it bad")
- register notes = **logs** (one line per event, with details: "what exactly happened")
- the patient file with one number = a **trace** with a **trace id** (one request across all services)
- each department's start and end time in the file = a **span** (one step: service, start, duration, parent)
- passing the file to the next department = **context propagation** (the `traceparent` HTTP header)
- came / sent back / waited = **RED**: Rate, Errors, Duration (for services)
- busy / queue / breaks = **USE**: Utilization, Saturation, Errors (for resources: CPU, disk, pool)
- "slowest 1 in 100" = the **p99** latency (99% of requests were faster than this)
- wake the doctor when patients wait = **alert on symptoms** (what users feel), not causes

The three signals side by side:

```
signal   one entry looks like                                   answers                          cost
-------  -----------------------------------------------------  -------------------------------  -----------------------------
metric   http_requests_total{path="/api/orders",code="503"} 17  how many, how fast, is it worse?  tiny: counters, any traffic
log      {"ts":..,"level":"error","trace_id":"4bf9..","msg":..}  what happened to THIS request?   grows with traffic: GB per day
trace    spans: gateway 2.5 s > orders 2.4 s > upi-psp 2.3 s    where did the time go?           big: usually sampled
```

🎬 **What the system does, step by step.** Ten `POST /api/orders` requests
reach orders-svc. It counts them and puts each latency into a histogram with
buckets `le=100`, `le=250`, `le=1000`, `le=+Inf` ms (each bucket counts
requests at or under that limit, so the counts only grow left to right).

```
request  latency  status   requests  errors  le=100  le=250  le=1000  le=+Inf  sum_ms
-------  -------  ------   --------  ------  ------  ------  -------  -------  ------
#1         80 ms  201          1        0       1       1       1        1        80
#2         95 ms  201          2        0       2       2       2        2       175
#3         70 ms  200          3        0       3       3       3        3       245
#4        120 ms  201          4        0       3       4       4        4       365
#5         60 ms  200          5        0       4       5       5        5       425
#6         90 ms  503          6        1       5       6       6        6       515
#7       2400 ms  201          7        1       5       6       6        7      2915
#8         85 ms  201          8        1       6       7       7        8      3000
#9        110 ms  200          9        1       6       8       8        9      3110
#10        75 ms  201         10        1       7       9       9       10      3185
(no request #11: the window ends, Prometheus scrapes these numbers)

sorted latencies: 60 70 75 80 85 90 95 110 120 2400
average  = 3185 / 10 = 318.5 ms   (looks like "everything is a bit slow": wrong story)
p50      = rank ceil(0.50 x 10) = 5  -> 85 ms
p90      = rank ceil(0.90 x 10) = 9  -> 120 ms
p99      = rank ceil(0.99 x 10) = 10 -> 2400 ms (one customer waited 2.4 s)
errors   = 1 / 10 = 10%  (the 503 at #6)
histogram estimate of p90 = 100 + (250 - 100) x (9 - 7) / (9 - 7) = 250 ms (true 120: buckets are coarse)

request #7 across services (traceparent = 00-<trace id>-<parent span id>-01):
gateway       gets no traceparent -> new trace id 4bf92f35...4736, span A, 0..2500 ms
  -> orders   header 00-4bf92f35...4736-<A>-01 -> span B (parent A), 20..2480 ms
    -> upi    header 00-4bf92f35...4736-<B>-01 -> span C (parent B), 150..2450 ms
log line      {"level":"warn","trace_id":"4bf92f35...4736","msg":"upi collect slow","ms":2300}
self time:    A = 2500 - 2460 = 40 ms, B = 2460 - 2300 = 160 ms, C = 2300 ms  -> the UPI call is the culprit
```

What if Kumar adds `user_id` as a label on this histogram? Each of TiffinBox's
2 million users gets their own 6 series (4 buckets + sum + count): 12 million
time series instead of 6, and Prometheus runs out of memory.

## Learn

### 1. Metrics, logs and traces: what each answers

| | Metrics | Logs | Traces |
|---|---|---|---|
| What | numbers over time, with labels | one record per event | the path of one request through services |
| Answers | is it broken? how much? since when? | what exactly happened to this request? | which service made it slow or failed? |
| Cost | small, does not grow with traffic | grows with every request | large, so usually sampled |
| Example tool | Prometheus | Loki, Elasticsearch | Tempo, Jaeger |

You use them in this order during an incident: **metrics** tell you
something is wrong and where (which service, which endpoint, since 13:02);
**traces** show which hop takes the time; **logs** of those exact requests
(found by trace id) give the error message.

### 2. What to measure: RED and USE

1. **RED, for every service and endpoint**: **Rate** (requests per second),
   **Errors** (failed requests per second, or the share that failed),
   **Duration** (latency percentiles). For TiffinBox's orders-svc:
   `POST /api/orders` at 350 req/s, 0.2% 5xx, p99 400 ms.
2. **USE, for every resource**: **Utilization** (how busy: CPU 70%, disk 40%),
   **Saturation** (work waiting: run queue length, DB connection pool wait
   time, queue depth), **Errors** (disk errors, dropped packets, failed
   connections).
3. Google's SRE book calls these the four **golden signals**: latency,
   traffic, errors, saturation.
4. Count errors honestly: a 404 for a wrong URL or a 422 for qty 0 is the
   client's mistake, not your outage. Most teams count 5xx (and timeouts) as
   service errors and track 4xx separately, because a sudden jump in 4xx can
   still mean a broken app release.

### 3. Percentiles beat averages

Averages hide the slow users. In the 10-request trace above, the average was
318.5 ms, which describes nobody: nine requests took 60-120 ms and one took
2.4 seconds.

1. **pN** = the latency that N% of requests are at or under. p50 is the
   median (a typical user), p99 is 1 slow request in 100.
2. **Nearest-rank method**: sort, rank = ceil(p x n / 100), take that value.
   The lab implements exactly this.
3. Why p99 matters even though it is "only 1%": TiffinBox's app opens with
   about 10 API calls. If each call has a 1% chance to be slow, the chance
   that at least one of the 10 is slow is `1 - 0.99^10 = 9.6%`. One page in
   ten feels slow. A service that fans out to 100 backends: `1 - 0.99^100 =
   63%` of requests wait for at least one p99. This is why big companies watch
   p99 and p99.9.
4. Always say which percentile and over what window: "p99 over 5 minutes".

### 4. Histograms, and why you cannot average percentiles

A server cannot keep every latency forever. It keeps a **histogram**: counts
of requests per latency bucket (Prometheus' default buckets go 5 ms, 10 ms,
25 ms, 50 ms, 100 ms, 250 ms, 500 ms, 1 s, 2.5 s, 5 s, 10 s), plus a total sum
and count.

1. To get p99 across 40 orders-svc pods, **add the bucket counts** of all pods
   and compute the percentile from the merged buckets
   (`histogram_quantile(0.99, sum by (le) (rate(...[5m])))` in PromQL).
2. You **cannot average percentiles**. Worked example: pod A served 9,900
   requests with p99 = 100 ms; pod B served 100 requests (a bad disk) with
   p99 = 1,000 ms. The average of the two p99s is 550 ms, which means nothing:
   it ignores that B had 1% of the traffic. The true p99 of all 10,000
   requests is somewhere around 100-1,000 ms depending on the shape of each
   pod's data, and only the merged buckets can tell you.
3. The price: the answer is only as precise as the buckets. The trace above
   estimated p90 = 250 ms when the truth was 120 ms. Put bucket boundaries
   near your SLO (if the target is 300 ms, have a 300 ms bucket).

### 5. SLIs: the numbers that stand for "users are happy"

An **SLI** (service level indicator) is a ratio of good events to all valid
events, measured where the user feels it:
1. Availability SLI: `non-5xx responses / all responses` on `POST /api/orders`.
2. Latency SLI: `requests faster than 300 ms / all requests`.
3. Freshness SLI for a pipeline: `rows less than 10 min old / all rows`.

An **SLO** is the target for an SLI ("99.9% of order requests succeed over 30
days"); the reliability lesson (14) turns that into error budgets and burn-rate
alerts.

### 6. Logs that help at 3 am

1. **Structured**: one JSON object per line, not free text.
   `{"ts":"2026-12-21T13:02:11.482Z","level":"error","service":"orders-svc","trace_id":"4bf92f35...","request_id":"req_8f2c","user_id":"u_1971","path":"/api/orders","status":503,"latency_ms":2412,"msg":"upi collect timeout"}`
   Now Loki or Elasticsearch can filter by any field.
2. **One id per request**, made at the edge (gateway), passed to every
   service, written on every log line and returned to the client in a header
   (`X-Request-Id`). Support can then find every line of one customer's
   failed order.
3. **Levels**: `error` (needs a look), `warn`, `info` (one line per request
   or business event), `debug` (off in production).
4. **Never log** passwords, OTPs, tokens, full card or UPI numbers, or full
   addresses. Logs are copied to many places and kept for weeks.
5. **Volume arithmetic** (estimate): 2,000 req/s x 1 KB per line x 86,400 s
   = `172,800,000 KB = 172.8 GB` a day, about 5.2 TB a month. Keep error
   lines in full, sample successful `info` lines (say 10%), and keep only
   7-30 days in hot storage.

### 7. Distributed tracing

1. A **trace** is one request's whole journey. It has a **trace id** (16
   bytes, written as 32 hex characters).
2. Each step is a **span**: service, operation name, start time, duration,
   status, and the id of its **parent** span. The root span has no parent.
3. **Context propagation**: when a service calls another, it adds the W3C
   `traceparent` header: `00-<trace id>-<parent span id>-<flags>`, for
   example `00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01` (flags
   `01` = sampled). Queues need it too: put it in the message headers.
4. **Self time** = a span's duration minus its direct children's durations.
   A parent always lasts at least as long as its child, so the longest span
   below the root is usually not the culprit; the largest self time is. The
   lab makes you find it.
5. **Sampling**: keeping every span at 2,000 req/s is expensive. **Head
   sampling** decides at the start (keep 5%): simple, but it throws away most
   slow and failed traces. **Tail sampling** (in the OpenTelemetry Collector)
   waits until the trace ends and keeps all errors and all slow traces plus a
   small share of the rest.

### 8. Cardinality: the label that kills Prometheus

Every unique combination of label values is a separate **time series**, and
each one costs memory (estimate: a few KB each in Prometheus).

```
http_requests_total{service, path, method, code}
  10 paths x 3 methods x 6 codes = 180 series per pod       fine
  ... x 40 pods                  = 7,200 series              fine
  add user_id (2,000,000 users)  = 14,400,000,000 possible   the server dies
```

Rule: labels must have a small, fixed set of values (path templates like
`/orders/{id}`, never `/orders/41`; status codes; region). Anything unique per
user or request (user id, order id, trace id, full URL, email) goes in logs
and traces, not metric labels.

### 9. Alerts and dashboards

1. **Alert on symptoms**, not causes. Page a human for "5xx on POST
   /api/orders above 2% for 5 minutes" or "p99 above 800 ms for 10 minutes",
   because users feel those. "CPU at 90%" is a cause: maybe fine (a batch job),
   maybe not; put it on a dashboard or a ticket, not a 3 am page.
2. Every page must be **actionable** and link to a runbook. An alert nobody
   acts on teaches people to ignore alerts.
3. Use a `for:` duration (5-10 minutes) so one bad scrape does not page.
4. **Dashboards**: one per service, RED at the top (rate, errors, p50/p95/p99),
   then USE for its resources (CPU, memory, DB pool, queue depth), then its
   dependencies. Deploy markers on the graphs answer "did the release do it?".

| Approach | Example | Good | Bad |
|---|---|---|---|
| Symptom alert | error rate, latency SLO burn | matches user pain, few pages | tells you what, not why |
| Cause alert | CPU, disk 85%, one pod restarted | early warning | noisy, many false pages |
| Log-pattern alert | "OutOfMemoryError" appears | catches rare known failures | breaks when messages change |

### 10. The usual open-source tools

| Job | Tool |
|---|---|
| Instrument code (metrics, logs, traces) | OpenTelemetry SDKs, Prometheus client libraries |
| Collect, sample, forward | OpenTelemetry Collector |
| Store and query metrics | Prometheus (PromQL), Thanos or Mimir for long-term and many clusters |
| Store and query logs | Loki (LogQL), Elasticsearch / OpenSearch |
| Store and query traces | Tempo, Jaeger |
| Graphs | Grafana |
| Route alerts to people | Alertmanager, PagerDuty / Opsgenie |

### 11. How to talk about observability in a design round

At the end of any design, add one minute on "how we run it":
1. RED metrics per service and endpoint, as histograms with buckets near the
   SLO; USE for databases, caches and queues (pool wait, queue depth, lag).
2. Structured JSON logs with a request id and trace id; no secrets; sampled
   info lines, kept 7-30 days.
3. OpenTelemetry tracing with `traceparent` across HTTP calls and queues,
   tail sampling that keeps all errors and slow requests.
4. Two or three symptom alerts tied to SLOs, with runbooks.
5. One trap you avoid: no per-user labels; percentiles from merged histograms,
   never averaged.

## Do it
Open the lab: you write a nearest-rank `percentile()`, compute p50/p95/p99 and
the 5xx rate for `/api/orders` from 20,000 JSON log lines (and see how far the
mean is from p99), find the slowest trace and the span with the most self
time, and pick the safe capacity of one instance from a load-test table.

## Check yourself
Take the quiz: which signal answers which question, RED vs USE, percentile
arithmetic, why percentiles cannot be averaged, the `traceparent` header,
cardinality, and symptom vs cause alerts.

## Interview angle
Say "p99, not average", "merge histograms, never average percentiles", "alert
on what users feel, with a runbook", and "no user ids in metric labels". Then
show you can use the signals together: metrics find the endpoint, traces find
the hop, logs with the same trace id give the error.
