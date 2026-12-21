### Q: Ravi's shop runs on EC2 behind a load balancer with an RDS Postgres database. What would you monitor and alarm on?
**Mode:** no-ai

I start from the user and the four golden signals, then add "is it alive"
and cost-of-failure checks.

Pages (wake a human, all actionable):
1. **Errors**: ALB `HTTPCode_Target_5XX_Count` / `RequestCount` above 2% for 5
   minutes (metric math alarm).
2. **Latency**: ALB `TargetResponseTime` p99 above 1 s for 5 of 5 minutes.
3. **Alive**: `HealthyHostCount` below 1 for 2 minutes; RDS not available.
4. **Business**: `Shop/Orders OrdersPlaced` Sum = 0 for 15 minutes during the
   day (with treat-missing-data breaching), which catches failures the
   technical metrics miss.

Tickets / dashboard (not pages):
- EC2 CPU above 80%, memory (needs the CloudWatch agent), disk above 80%.
- RDS `FreeStorageSpace`, `DatabaseConnections`, `CPUUtilization`, replica lag.
- `AppErrors` from a metric filter on `/shop/app`.

Plumbing: all alarms go to the SNS topic `shop-alerts` with OK actions too,
logs have 14-30 day retention, CloudTrail is on, and the alarms live in
Terraform next to the resources they watch.

**Follow-ups:**
- Why not page on CPU 80%? (High CPU with fast responses is fine; it is a cause, not a symptom.)
- How do you avoid alert fatigue? (Few pages, all actionable, M-of-N datapoints, review every page in the weekly ops meeting.)

### Q: What is the difference between metrics, logs and traces? When do you use each?
**Mode:** no-ai

- **Metrics**: numbers over time with a few labels (dimensions). Cheap,
  aggregated, fast to query. Use for alarms, dashboards and trends.
- **Logs**: one record per event, text or JSON, high detail. Use to find out
  why one request or job failed.
- **Traces**: one request followed across services as spans with timings.
  Use to find which hop is slow in a microservice chain.

On AWS: CloudWatch Metrics, CloudWatch Logs, X-Ray (or OpenTelemetry). The
workflow during an incident: an alarm on a metric fires, the dashboard shows
when it started, a trace shows which service is slow, and that service's logs
show the error.

**Follow-ups:**
- What is cardinality and why does it matter for metrics? (Number of unique label combinations; each is a separate time series and costs money.)
- Structured vs unstructured logs? (JSON fields can be filtered like `{ $.status = 500 }` and parsed reliably.)

### Q: Explain CloudWatch alarm states and "datapoints to alarm".
**Mode:** no-ai

States: **OK** (rule not met), **ALARM** (rule met), **INSUFFICIENT_DATA** (not
enough data: a new alarm, or the metric stopped). Actions run on a state
**change**, so a long ALARM sends one message, not one per minute.

The rule: every period (say 60 s) the metric is squashed with a statistic
(Average) into one datapoint. The alarm looks at the last **N evaluation
periods** and goes to ALARM if at least **M datapoints** breach the threshold.
`3 of 3` is strict (no single spike pages you); `2 of 3` reacts faster but
still ignores one quiet minute. Missing data is handled by
`treat-missing-data`: `missing` (default), `breaching`, `notBreaching`,
`ignore`.

**Follow-ups:**
- How do you test an alarm's notification path? (`set-alarm-state` to ALARM, check the email/Slack arrives.)
- Why can a dead server show INSUFFICIENT_DATA instead of ALARM? (Its metrics stop; use breaching or a status check alarm.)

### Q: An AI assistant suggested this alarm for checkout latency. Review it.
**Mode:** ai-pair

```
aws cloudwatch put-metric-alarm --alarm-name checkout-slow \
  --namespace AWS/ApplicationELB --metric-name TargetResponseTime \
  --dimensions Name=LoadBalancer,Value=app/shop-alb/50dc6c495c0c9188 \
  --statistic Average --period 3600 --evaluation-periods 1 \
  --threshold 5 --comparison-operator GreaterThanThreshold
```

Problems:
1. **Average** hides the slow tail. Use `--extended-statistic p99`.
2. **Period 3600** means one datapoint per hour, so the team hears about a
   problem up to an hour late. Use 60 s.
3. **Threshold 5 seconds** on an average almost never fires. Pick a target from
   the SLO, for example p99 > 1 s.
4. **1 of 1** on a 60 s period would page on every single spike. Use
   `--evaluation-periods 5 --datapoints-to-alarm 4`.
5. **No `--alarm-actions`**: even if it fires, nobody is told. Add the
   `shop-alerts` topic for ALARM and OK.
6. Missing data is not handled: at night with no traffic it goes grey. Add
   `--treat-missing-data notBreaching` (no requests = nobody is waiting).

Better:

```
aws cloudwatch put-metric-alarm --alarm-name checkout-p99-slow \
  --namespace AWS/ApplicationELB --metric-name TargetResponseTime \
  --dimensions Name=LoadBalancer,Value=app/shop-alb/50dc6c495c0c9188 \
  --extended-statistic p99 --period 60 --evaluation-periods 5 --datapoints-to-alarm 4 \
  --threshold 1 --comparison-operator GreaterThanThreshold \
  --treat-missing-data notBreaching \
  --alarm-actions $TOPIC --ok-actions $TOPIC
```

How I verify: `describe-alarms` shows the settings, `set-alarm-state` proves
the email arrives, and a load test that adds 2 s latency to 5% of requests
moves it to ALARM within about 5 minutes.

**Follow-ups:**
- Why notBreaching here but breaching for an orders-per-minute alarm? (No traffic means no slow users; no orders in the day means something is broken.)
- How would you keep this alarm in code? (`aws_cloudwatch_metric_alarm` in Terraform next to the ALB.)

### Q: A security group protecting the database was deleted last night. How do you find out who did it?
**Mode:** no-ai

1. **CloudTrail Event history** (90 days of management events, free):
   filter Event name = `DeleteSecurityGroup` or Resource name = the group id.
   CLI: `aws cloudtrail lookup-events --lookup-attributes
   AttributeKey=EventName,AttributeValue=DeleteSecurityGroup`.
2. The event shows `userIdentity` (IAM user or assumed role and the session
   name), `eventTime`, `sourceIPAddress`, `userAgent` (console, CLI,
   Terraform) and the request parameters.
3. If it was an assumed role (for example a CI role), follow the session name
   or the `AssumeRole` event to the person or pipeline behind it.
4. For longer history or org-wide search, a trail delivers events to S3 and
   I query them with Athena, or send them to CloudWatch Logs and alarm on
   sensitive calls like `DeleteSecurityGroup`, `StopLogging` or root sign-in.

Then fix the process, not the person: changes through Terraform and CI, IAM
that denies console deletes in prod, and drift detection.

**Follow-ups:**
- Does CloudTrail log S3 object reads by default? (No, those are data events; you enable them on a trail and pay per event.)
- How do you stop someone from turning CloudTrail off? (An SCP that denies `cloudtrail:StopLogging` and `DeleteTrail`, plus an alarm on those calls.)

### Q: Your CloudWatch bill jumped from $20 to $900 a month. Where do you look?
**Mode:** no-ai

1. **Logs ingestion** (charged per GB ingested): a service started logging at
   DEBUG, or logs every request body. Find the biggest log groups by
   `storedBytes` and the ingestion graph per group.
2. **Logs storage**: log groups with no retention growing forever.
3. **Custom metrics**: a high-cardinality dimension (user id, request id)
   created thousands of metrics.
4. **Detailed monitoring** and **high-resolution metrics** enabled everywhere.
5. **Logs Insights** queries that scan many GB, often from a dashboard that
   refreshes every minute.

Fixes: lower log level, sample noisy logs, set retention, move metrics to
fewer dimensions, and put a budget alarm on the account (next lesson).

**Follow-ups:**
- How do you keep old logs cheaply for compliance? (Export or subscribe them to S3 with a lifecycle rule to Glacier.)
