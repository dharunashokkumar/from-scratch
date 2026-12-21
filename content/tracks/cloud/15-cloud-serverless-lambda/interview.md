### Q: What is a cold start, when does it happen, and how do you reduce it?
**Mode:** no-ai

A cold start happens when Lambda has no free warm execution environment for a
request: the first call after deploy, after the function has been idle for a
while, or when traffic grows and Lambda adds environments. Lambda then creates
a micro-VM, downloads the code, starts the runtime and runs the init code
(everything outside the handler) before the handler. That adds roughly 100 ms
to over a second, more for large Java/.NET packages.

Reduce it by: keeping the package and its imports small; doing heavy setup
once outside the handler (so warm calls reuse it) but lazily for rarely used
paths; giving more memory (more CPU speeds up init); choosing a fast-starting
runtime; SnapStart for Java; and, for latency-critical APIs, **provisioned
concurrency** (pre-warmed environments, paid by the hour). For background
jobs (S3, SQS) cold starts usually do not matter.

**Follow-ups:**
- Why should you not keep request data in a global variable? (A warm environment is reused by the next request; another environment won't have it. State goes to DynamoDB/S3/Redis.)
- Does a VPC still add a big cold start? (Much less than years ago thanks to shared network interfaces, but heavy init still does.)

### Q: How is Lambda priced? Estimate 3 million requests a month at 200 ms and 512 MB.
**Mode:** no-ai

Two parts: requests (about $0.20 per million) and compute in GB-seconds
(memory in GB x duration in seconds, 1 ms granularity; about $0.0000166667
per GB-second on x86 at the time of writing; check the pricing page).

- GB-seconds: 3,000,000 x 0.2 s x 0.5 GB = 300,000 GB-s.
- Compute: 300,000 x 0.0000166667 = about $5.00.
- Requests: 3 x $0.20 = $0.60.
- About $5.60 a month before the free tier (1M requests and 400,000 GB-s per
  month), about $0.40 after it.

Then I would compare it with the always-on alternative and note what is not
included: API Gateway, data transfer, CloudWatch Logs ingestion, and any
NAT gateway if the function is in a VPC.

**Follow-ups:**
- Could doubling the memory make it cheaper? (Yes, if duration more than halves because the function was CPU-bound.)
- At what point is Lambda more expensive than containers? (High, steady traffic around the clock; do the math with real duration numbers.)

### Q: When would you NOT use Lambda?
**Mode:** no-ai

1. Work longer than 15 minutes per unit, or that cannot be split.
2. Steady, high, predictable traffic where always-on containers are cheaper
   and have no cold starts.
3. Long-lived connections or in-memory state (your own WebSocket or game
   server, in-process caches you rely on).
4. Special needs: GPUs, large local disks, kernel/OS access, very large
   packages.
5. Heavy relational DB access from very high concurrency without a pooler
   such as RDS Proxy.
6. When the team needs to run and debug the exact same thing locally and in
   production and has no serverless tooling; a container on ECS may be simpler.

**Follow-ups:**
- What do you use instead for a 40-minute nightly ETL? (An ECS Fargate scheduled task or AWS Batch, triggered by EventBridge.)
- Lambda vs Step Functions? (Step Functions orchestrates several Lambdas/services with retries and waits; each step stays short.)

### Q: S3 triggers your Lambda. Some orders are processed twice. Why, and how do you fix it?
**Mode:** no-ai

S3 to Lambda is **asynchronous** and delivery is **at least once**. If the
function errors or times out, Lambda retries (twice by default for async
events), and rarely the same event can be delivered twice even without an
error. So the handler must be **idempotent**: processing the same order twice
must have the same effect as once. Use the object key or order id as an
idempotency key: a DynamoDB conditional put (`attribute_not_exists(order_id)`)
before doing the work, or an upsert in Postgres with a unique constraint.
Also make sure the function is not writing back into the triggering prefix,
and send repeated failures to an on-failure destination or DLQ to inspect.

**Follow-ups:**
- What about SQS triggers? (Also at least once; failed batches return to the queue after the visibility timeout; use partial batch responses and a DLQ.)
- How do you see failures? (CloudWatch metrics Errors/Throttles, logs in /aws/lambda/<name>, alarms on the DLQ depth.)

### Q: An AI assistant wrote this IAM setup for a Lambda that reads order files. Review it.
**Mode:** ai-pair

```json
{
  "Version": "2012-10-17",
  "Statement": [
    { "Effect": "Allow", "Action": "*", "Resource": "*" }
  ]
}
```

It also suggested: `aws lambda add-permission --function-name shop-orders
--statement-id any --action lambda:InvokeFunction --principal '*'`.

Problems:
1. The execution role allows every action on every resource. A bug or an
   injected payload could delete buckets or create IAM users. Least privilege:
   `s3:GetObject` on `arn:aws:s3:::shop-orders-123456789012/incoming/*`, and
   `logs:CreateLogGroup`, `logs:CreateLogStream`, `logs:PutLogEvents` (or the
   managed `AWSLambdaBasicExecutionRole`).
2. `--principal '*'` on the resource-based policy lets anyone who can call
   the Lambda API invoke the function. Use `--principal s3.amazonaws.com`
   with `--source-arn arn:aws:s3:::shop-orders-123456789012` and
   `--source-account 123456789012`.

How I verify: in the lab, `policy-eval --role shop-orders-role --action
s3:DeleteBucket --resource arn:aws:s3:::shop-orders-123456789012` should print
`IMPLICIT_DENY` and `s3:GetObject` on an `incoming/` key should print `ALLOW`;
`aws lambda get-policy` shows only the S3 principal with both conditions; and
IAM Access Analyzer (on real AWS) reports no external access.

**Follow-ups:**
- The AI says "* is fine because the function is internal". Why is that wrong? (Blast radius: any code bug or dependency compromise gets every permission.)
- How would you find the minimum actions the function really uses? (CloudTrail / IAM Access Analyzer policy generation from the function's activity, then trim.)

### Q: How do you deploy a new Lambda version safely and roll back?
**Mode:** no-ai

Triggers and callers point at an alias (`live`), never at `$LATEST`.
1. Run tests in CI, update the code of `$LATEST`.
2. `publish-version` to freeze it as version N+1.
3. Shift traffic: move `live` with weights (for example 90% version N, 10%
   version N+1), watch errors, duration and business metrics; CodeDeploy can
   do this automatically with alarms (canary or linear).
4. Move `live` fully to N+1.
5. Rollback = point `live` back to N: seconds, no rebuild.

Infrastructure as code (Terraform/SAM/CDK) keeps the alias, versions,
triggers and permissions reviewable.

**Follow-ups:**
- Why can't you edit version 3 after publishing? (Versions are immutable, which is what makes rollback safe.)
- Where do configuration changes live? (Environment variables are part of the version snapshot; secrets come from Secrets Manager/SSM at init.)
