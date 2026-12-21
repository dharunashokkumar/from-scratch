---
id: cloud-monitoring-logging
title: Monitoring and logging with CloudWatch
track: cloud
level: 2
minutes: 55
prerequisites: [cloud-ec2, cloud-terraform-iac]
skills: [cloudwatch-metrics, cloudwatch-alarms, cloudwatch-logs, sns, cloudtrail, golden-signals]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Ravi's `shop` is live. At 2 a.m. the checkout starts failing. Either a
machine wakes Ravi up within 3 minutes with "checkout errors > 5%", or
customers tell him on Twitter at 9 a.m. The difference is **monitoring**:
numbers measured all the time (metrics), text records of what happened
(logs), alarms that watch the numbers and notify a person, and an audit trail
of who changed what (CloudTrail). Every SRE, DevOps and backend interview asks
"how would you know this service is broken?", "what would you alarm on?" and
"how do you find out who deleted the security group?". This lesson builds the
whole chain on AWS: metric -> alarm -> SNS -> email, and log -> metric filter
-> search.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **hospital ward**. Each patient is a
server. A **bedside monitor** writes down heart rate and temperature every
minute: these numbers are **metrics**. The **nurse's notebook** has sentences
like "02:10 patient complained of pain": these are **logs**. A **trace** is
the patient's file following them from reception to X-ray to the doctor, with
the time spent at each desk. The monitor has an **alarm rule**: "if heart rate
is above 120 for 3 readings in a row, ring the bell". The bell is wired to the
**duty doctor's pager** (SNS -> email/SMS/Slack). And the **visitor register
at the gate** records who came in and what they touched: that is
**CloudTrail**.

- metric = one bedside number over time (`CPUUtilization` of `i-b489...`)
- namespace = which machine's numbers (`AWS/EC2`, or your own `Shop/Orders`)
- dimension = which patient (`InstanceId=i-b489...`, `Service=checkout`)
- datapoint = one reading at one time (12 orders at 15:19)
- period = how long one reading covers (60 seconds)
- statistic = how readings inside one period are squashed into one number (Average, Sum, Maximum, p99)
- alarm = the bell rule ("above 80, 3 out of 3 periods")
- alarm state = the bell's light: OK (green), ALARM (red), INSUFFICIENT_DATA (grey, no readings)
- SNS topic = the pager group; subscription = one pager (an email, an SMS, a Lambda, an HTTPS URL)
- log group = one notebook per app (`/shop/app`); log stream = one page per writer (`web-1`)
- retention = how many days the hospital keeps old notebooks (14), then shreds them
- metric filter = a clerk who reads every new line and adds 1 to a counter when it says ERROR
- Logs Insights = searching all notebooks with a query language
- CloudTrail = the gate's visitor register (every API call: who, when, from which IP, what)

The alarm settings that decide when the bell rings:

```
setting                 example            plain meaning
----------------------  -----------------  ------------------------------------------------
period                  60                 one datapoint = 60 seconds of readings
statistic               Average            squash the readings of a period into their mean
threshold + comparison  > 80               the line a datapoint must cross
evaluation periods      3                  look at the last 3 periods (the window)
datapoints to alarm     3                  how many of those 3 must breach ("3 of 3")
                        2                  "2 of 3": rings sooner, ignores one quiet minute
treat missing data      missing            no data = do not change state (default)
                        breaching          no data = count as bad (use for "server is dead")
                        notBreaching       no data = count as good
                        ignore             keep the current state

state OK                 green  the window does NOT meet the rule
state ALARM              red    the window meets the rule  -> AlarmActions run (SNS)
state INSUFFICIENT_DATA  grey   not enough data to decide (new alarm, metric stopped)
```

🎬 **What the `cpu-high` alarm does, step by step.** Rule: `AWS/EC2
CPUUtilization`, `Average`, period 60 s, 3 of 3 periods `> 80`, actions to
SNS `shop-alerts` (both on ALARM and back on OK). One datapoint per minute:

```
minute  CPU avg  window (last 3)   breaching?        state after         what happens
------  -------  ----------------  ----------------  ------------------  ---------------------------
(new)   -        -                 -                 INSUFFICIENT_DATA   nothing (real AWS starts here)
15:01   42       [42]              -                 INSUFFICIENT_DATA   only 1 of 3 periods known
15:02   55       [42,55]           -                 INSUFFICIENT_DATA   only 2 of 3 known
15:03   61       [42,55,61]        0 of 3            OK                  OkActions: email "OK"
15:04   85       [55,61,85]        1 of 3            OK                  nothing (needs 3 of 3)
15:05   91       [61,85,91]        2 of 3            OK                  nothing
15:06   78       [85,91,78]        2 of 3            OK                  78 is under 80: still OK
15:07   82       [91,78,82]        2 of 3            OK                  nothing
15:08   90       [78,82,90]        2 of 3            OK                  nothing
15:09   95       [82,90,95]        3 of 3            ALARM               AlarmActions: SNS -> Ravi
                                                                         gets "ALARM: cpu-high"
15:10   97       [90,95,97]        3 of 3            ALARM               no new email: state did
                                                                         not change
15:11   40       [95,97,40]        2 of 3            OK                  OkActions: email "OK"
15:12   (none)   [97,40,-]         missing           OK                  treat-missing=missing:
                                                                         keep state
15:13   (none)   [40,-,-]          missing           OK                  still keep
15:14   (none)   [-,-,-]           no data at all    INSUFFICIENT_DATA   server stopped sending:
                                                                         grey, NOT red
```

What if Ravi's server dies completely? CPU stops being reported, the alarm
goes grey (INSUFFICIENT_DATA), not red, and nobody is paged; without
`treat-missing-data breaching` or a separate "status check failed" alarm, a
dead server looks quieter than a healthy one.

## Learn

### 1. Metrics, logs and traces

| Signal | What it is | Example | Good for |
|---|---|---|---|
| Metric | a number over time, cheap to store | `CPUUtilization = 91` at 15:05 | alarms, dashboards, trends |
| Log | a line of text (or JSON) per event | `ERROR POST /checkout 500 db timeout` | finding WHY something failed |
| Trace | one request followed across services, with timings | checkout 3.2 s = 40 ms API + 3.1 s DB | finding WHERE time is spent |

Rule of thumb: **alarm on metrics, debug with logs, find slow hops with
traces.** On AWS: CloudWatch Metrics, CloudWatch Logs and AWS X-Ray (or
OpenTelemetry into a tracing tool).

| AWS | Azure | GCP |
|---|---|---|
| CloudWatch Metrics + Alarms | Azure Monitor Metrics + Alerts | Cloud Monitoring + alerting policies |
| CloudWatch Logs + Logs Insights | Log Analytics workspace + KQL | Cloud Logging + Log Analytics |
| SNS (notifications) | Action groups | Notification channels |
| CloudTrail | Activity Log | Cloud Audit Logs |
| X-Ray | Application Insights | Cloud Trace |

### 2. CloudWatch metrics: namespace, name, dimensions

A metric is identified by **namespace + metric name + dimensions**. AWS
services publish their own metrics for free in namespaces like `AWS/EC2`,
`AWS/ApplicationELB` and `AWS/RDS` (EC2 every 5 minutes by default, every 1
minute with "detailed monitoring", which costs extra). Your app can publish
**custom metrics** into your own namespace:

```
$ aws cloudwatch put-metric-data --namespace Shop/Orders --metric-name OrdersPlaced \
    --dimensions Service=checkout --value 12 --unit Count
$ aws cloudwatch list-metrics --namespace Shop/Orders
{
    "Metrics": [
        {
            "Namespace": "Shop/Orders",
            "MetricName": "OrdersPlaced",
            "Dimensions": [
                {
                    "Name": "Service",
                    "Value": "checkout"
                }
            ]
        }
    ]
}
```

Each unique combination of dimensions is a **separate metric** (and a
separate monthly charge). `Service=checkout` and `Service=cart` are two
metrics. Never put a user id or order id in a dimension: a million users
would mean a million metrics and a huge bill.

### 3. Periods and statistics

You never read raw datapoints. You ask for a **period** and a **statistic**.
After putting 12 and then 7 within one minute:

```
$ aws cloudwatch get-metric-statistics --namespace Shop/Orders --metric-name OrdersPlaced \
    --dimensions Name=Service,Value=checkout --start-time $START --end-time $END \
    --period 60 --statistics Sum Average Maximum SampleCount
{
    "Label": "OrdersPlaced",
    "Datapoints": [
        {
            "Timestamp": "2026-12-21T15:19:47.383000+00:00",
            "SampleCount": 2.0,
            "Average": 9.5,
            "Sum": 19.0,
            "Maximum": 12.0,
            "Unit": "Count"
        }
    ]
}
```

1. `SampleCount` 2: two values arrived in that minute.
2. `Sum` 19: use for counters (orders, errors, requests).
3. `Average` 9.5: use for levels (CPU, memory).
4. `Maximum` 12: use for "worst moment" (queue depth, latency spikes).
5. **Percentiles** (`p50`, `p90`, `p99`): for latency. `p99 = 1.2 s` means 99%
   of requests were faster than 1.2 s and 1% were slower. The average hides
   pain: 98 requests at 50 ms and 2 at 10 s average out to about 250 ms, which
   looks fine, while the p99 shows 10 s. Alarm on p99 latency, not average.
   Ask with `--extended-statistics p99`. (The fake AWS accepts that call but
   returns no p99 value; real CloudWatch computes it.)

### 4. Alarms and SNS, built step by step

1. Create the pager group and a pager:

   ```
   $ aws sns create-topic --name shop-alerts
   arn:aws:sns:ap-south-1:123456789012:shop-alerts
   $ aws sns subscribe --topic-arn arn:aws:sns:ap-south-1:123456789012:shop-alerts \
       --protocol email --notification-endpoint ravi@example.com
   ```

   In real AWS the email subscription stays `PendingConfirmation` until Ravi
   clicks the link AWS mails him. Nothing is delivered before that. The fake
   AWS sends no mail and skips this.
2. Create the alarm:

   ```
   $ aws cloudwatch put-metric-alarm --alarm-name cpu-high --namespace AWS/EC2 \
       --metric-name CPUUtilization --dimensions Name=InstanceId,Value=i-0abc1234567890def \
       --statistic Average --period 60 --evaluation-periods 3 --datapoints-to-alarm 3 \
       --threshold 80 --comparison-operator GreaterThanThreshold \
       --alarm-actions $TOPIC --ok-actions $TOPIC
   ```
3. Read it back (from the lab, shortened):

   ```
   "AlarmName": "cpu-high",
   "OKActions": ["arn:aws:sns:ap-south-1:123456789012:shop-alerts"],
   "AlarmActions": ["arn:aws:sns:ap-south-1:123456789012:shop-alerts"],
   "StateValue": "OK",
   "StateReason": "Unchecked: Initial alarm creation",
   "Period": 60, "EvaluationPeriods": 3, "DatapointsToAlarm": 3,
   "Threshold": 80.0, "ComparisonOperator": "GreaterThanThreshold",
   "TreatMissingData": "missing",
   ```

   Honest note: the fake AWS starts a new alarm in `OK` and never evaluates
   datapoints. Real CloudWatch starts in `INSUFFICIENT_DATA` and re-evaluates
   every period, exactly like the trace above.
4. Test the wiring without breaking anything:

   ```
   $ aws cloudwatch set-alarm-state --alarm-name cpu-high --state-value ALARM \
       --state-reason "Drill: CPU 93% for 3 minutes"
   $ aws cloudwatch describe-alarms --alarm-names cpu-high \
       --query "MetricAlarms[0].[StateValue,StateReason]" --output text
   ALARM	Drill: CPU 93% for 3 minutes
   ```

   In real AWS this sends the SNS email, and at the next evaluation the alarm
   goes back to what the data says. `aws cloudwatch describe-alarm-history
   --alarm-name cpu-high` then lists every state change; the fake AWS does not
   implement that call (it returns HTTP 500), so in the lab you read the
   current state and reason instead.

### 5. CloudWatch Logs: groups, streams, retention

1. A **log group** is one app or component: `/shop/app`. A **log stream** is
   one source inside it, usually one server or container: `web-1`.
2. **Retention**: by default a new log group keeps logs **forever**, and you
   pay for storage forever. Always set it:

   ```
   $ aws logs create-log-group --log-group-name /shop/app
   $ aws logs put-retention-policy --log-group-name /shop/app --retention-in-days 14
   $ aws logs describe-log-groups --log-group-name-prefix /shop
   {
       "logGroups": [
           {
               "logGroupName": "/shop/app",
               "creationTime": 1797866413175,
               "retentionInDays": 14,
               "metricFilterCount": 0,
               ...
   ```
3. Logs arrive from the CloudWatch agent on EC2, from the `awslogs` driver in
   ECS, automatically from Lambda, or by API. By hand:

   ```
   $ aws logs create-log-stream --log-group-name /shop/app --log-stream-name web-1
   $ aws logs put-log-events --log-group-name /shop/app --log-stream-name web-1 \
       --log-events file:///tmp/events.json
   ```

   `events.json` is a list of `{"timestamp": <ms since 1970>, "message": "..."}`.
4. Search with a **filter pattern**. `ERROR` matches lines containing that word:

   ```
   $ aws logs filter-log-events --log-group-name /shop/app --filter-pattern ERROR \
       --query "events[].message" --output text
   ERROR POST /checkout 500 db timeout	ERROR POST /checkout 500 payment gateway 502
   ```

   Patterns can be richer: `"ERROR" -"healthcheck"` (ERROR but not
   healthcheck), or `{ $.status = 500 }` for JSON logs. Structured JSON logs
   are much easier to search than free text.

### 6. Metric filters: turn log lines into a number you can alarm on

```
$ aws logs put-metric-filter --log-group-name /shop/app --filter-name shop-errors \
    --filter-pattern ERROR \
    --metric-transformations metricName=AppErrors,metricNamespace=Shop/App,metricValue=1,defaultValue=0
$ aws logs describe-metric-filters --log-group-name /shop/app
{
    "metricFilters": [
        {
            "filterName": "shop-errors",
            "filterPattern": "ERROR",
            "metricTransformations": [
                {
                    "metricName": "AppErrors",
                    "metricNamespace": "Shop/App",
                    "metricValue": "1",
                    "defaultValue": 0.0
                }
            ],
            "logGroupName": "/shop/app"
        }
    ]
}
```

From now on every NEW line with ERROR adds 1 to `Shop/App AppErrors` (old
lines are not counted). An alarm "`AppErrors` Sum > 5 in 1 of 1 periods of
300 s" now pages on a burst of errors. `defaultValue=0` makes quiet minutes
report 0 instead of nothing, so the alarm does not go grey. (In the fake AWS
the filter is stored but produces no metric data.)

### 7. Logs Insights: SQL-like search over many streams

```
fields @timestamp, @message
| filter @message like /ERROR/
| sort @timestamp desc
| limit 20
```

Run with `aws logs start-query ... --query-string '<query>'`, then
`aws logs get-query-results --query-id <id>`. Real AWS returns only the
matching lines and charges per GB scanned. The fake AWS accepts the query but
ignored the `filter` line in our test and returned all four lines, so use
`filter-log-events` in the lab.

### 8. CloudTrail: who did what

CloudTrail records **API calls** to your account: `DeleteSecurityGroup` by
user `kumar` from IP `49.37.x.x` at 14:02. The last 90 days of management
events are free in the console (Event history). For longer, or for S3 object
reads, create a **trail** that writes to an S3 bucket (and optionally to
CloudWatch Logs so you can alarm on "root user signed in"). Query recent events:
`aws cloudtrail lookup-events --lookup-attributes AttributeKey=EventName,AttributeValue=DeleteSecurityGroup`.
The fake AWS does not implement `lookup-events` (HTTP 500), so this lesson
shows it without lab output.

### 9. What to alarm on: the golden signals

Google's SRE book names four **golden signals** for any service:

1. **Latency**: how long requests take (p99 of `TargetResponseTime` on the
   load balancer). Count failed requests separately: a fast 500 is not success.
2. **Traffic**: how much demand (`RequestCount`, orders per minute).
3. **Errors**: rate of failing requests (`HTTPCode_Target_5XX_Count` divided
   by `RequestCount`, or `AppErrors`).
4. **Saturation**: how full the service is (CPU, memory, DB connections,
   queue depth, disk).

Good alarms are about **user pain** ("5xx above 2% for 5 minutes", "p99 above
1 s") and page a human. Cause metrics ("CPU 85%") usually go to a dashboard or
a ticket, not a 2 a.m. page. Every page must be actionable, or people learn
to ignore them. Always add "is it alive" alarms: `StatusCheckFailed` on EC2,
`HealthyHostCount < 1` on the target group.

### 10. Honest notes about the lab

The fake AWS stores metrics, alarms, topics, subscriptions, log groups,
events and metric filters, and answers queries about them. It does not:
evaluate alarms automatically, send SNS email, compute percentiles, turn
metric filters into metric data, keep alarm history, or record CloudTrail
events. The lab therefore uses `set-alarm-state` for the drill and asks you to
work out the alarm logic yourself, the way you would explain it in an
interview.

## Do it
Open the lab: you will publish a custom metric with a dimension, create the
`shop-alerts` SNS topic with an email subscription, build the `cpu-high` alarm
on Ravi's instance, decide by hand when the alarm fires, send log lines into
`/shop/app` with 14-day retention, add an ERROR metric filter, extract the
error lines into a file, and run an alarm drill.

## Check yourself
Take the quiz: metrics vs logs vs traces, alarm states, "M of N" datapoints,
why p99 beats average, retention, metric filters and CloudTrail.

## Interview angle
Expect "how would you monitor this service?", "what is the difference between
metrics, logs and traces?", "what are the golden signals?", "why alarm on p99
and not average?" and "a security group was deleted, how do you find out who
did it?". Interviewers listen for: alarms on user-facing symptoms, every page
actionable, missing data handled on purpose, log retention set, no high
cardinality dimensions, and CloudTrail for the audit question. In AI-pair
rounds you may review an alarm an AI wrote: look for a threshold that never
fires, `1 of 1` on a noisy metric, no OK action, and missing-data treatment.
