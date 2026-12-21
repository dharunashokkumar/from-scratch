---
id: cloud-serverless-lambda
title: Serverless functions with AWS Lambda
track: cloud
level: 2
minutes: 50
prerequisites: [cloud-iam-roles, cloud-storage-ebs-s3]
skills: [aws-lambda, lambda-handler, lambda-triggers, lambda-execution-role, lambda-cold-starts, lambda-versions-aliases, serverless-cost]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Some of Ravi's work is not "a server that runs all day". It is "when an order
file lands in S3, compute its total", "every night at 02:00 send a report",
"when a message arrives in a queue, process it". Running an EC2 instance 24
hours a day for work that takes 200 ms a few thousand times a day wastes money
and needs patching. **AWS Lambda** runs your function only when an event
arrives, scales by itself, and bills you per request and per millisecond. It
is everywhere in real AWS accounts (glue code, webhooks, cron jobs, event
pipelines), and interviews ask: "what is a cold start?", "when would you NOT
use Lambda?", "how is it priced?", "what does the execution role do?".

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **wedding hall kitchen with cooks on
call**. Ravi does not hire a full-time cook. He leaves a **recipe card**
(your code) with the hall. Whenever a **bell rings** (an event: the front
doorbell, a parcel arriving in the godown, a token in the queue, the wall
clock striking 2 a.m.), the hall sends a **cook** to a **stove**. The first
time, the cook has to arrive, unpack utensils and light the stove (a **cold
start**); if the bell rings again soon, the same cook is still at the warm
stove and starts at once (**warm start**). If ten bells ring together, the
hall sends ten cooks (**concurrency**). Each cook wears an **ID badge** (the
execution role) that decides which store rooms he may open. A cook may work
**at most 15 minutes** per order, then he is stopped. Cooks keep no diary:
whatever they leave on the counter may be gone next time (**stateless**).
Ravi pays per order rung, plus stove-time measured in milliseconds times the
**stove size** he picked (memory; a bigger stove also cooks faster: more CPU).

- Lambda function = the recipe card left with the hall (code + settings)
- handler = the first line the cook reads: `handler.lambda_handler(event, context)`
- event = the bell and the note attached to it (JSON: the S3 object, the HTTP request, the queue message)
- context = the cook's little info card (request id, time left, memory)
- trigger / event source = which bell (API Gateway, S3, SQS, EventBridge schedule)
- execution environment = one cook at one stove (a micro-VM with your runtime)
- cold start = cook arriving and lighting the stove (download code, start runtime, run init code)
- warm start = same cook, stove already hot (init code is skipped)
- concurrency = how many cooks are cooking at the same moment
- timeout = how long one order may take (default 3 s, max 900 s = 15 min)
- memory = stove size, 128 MB to 10,240 MB; CPU grows with it
- execution role = the cook's ID badge (IAM role Lambda assumes to call S3, logs, DynamoDB)
- resource-based policy = the hall's guest list (who may ring this bell, e.g. s3.amazonaws.com)
- version = a laminated, frozen copy of the recipe card (1, 2, 3; never changes)
- alias = a label like "live" pinned on one version (move the label = deploy or roll back)
- GB-second = stove size (GB) x stove time (seconds): the unit you pay for

The settings and triggers you will meet:

```
setting / trigger        plain meaning                          consequence
-----------------------  -------------------------------------  -----------------------------------------
runtime python3.12       which language the cook speaks         must match your code
handler file.function    first thing to run                     wrong name -> "Unable to import module"
memory 128-10240 MB      stove size (CPU grows with it)         more memory can be FASTER and cheaper
timeout 1-900 s          max time per call                      long jobs (> 15 min) don't fit Lambda
environment variables    settings outside the code              --environment REPLACES the whole set
reserved concurrency     max cooks for this function            protects the database from 1000 cooks
provisioned concurrency  cooks kept warm, paid by the hour      removes cold starts, costs money idle

API Gateway / URL        HTTP request rings the bell            synchronous: caller waits for the answer
S3 event                 object created/deleted                 asynchronous: S3 does not wait, retries
SQS event source         Lambda polls the queue in batches      failed batch returns to queue, then DLQ
EventBridge schedule     cron / rate expression                 nightly jobs without a server
```

🎬 **What Lambda does with Ravi's order files, step by step.** Function
`shop-orders`, 512 MB, timeout 10 s, S3 trigger on `incoming/*.json`, no other
traffic before 10:00:00.

```
time / event                                  state after it
--------------------------------------------  ------------------------------------------------------
10:00:00 o-1001.json lands in incoming/       S3 sends event to Lambda (async); no cook exists
         cold start                           new environment: download zip, start Python 3.12,
                                              run top-of-file code (imports)        ~300 ms
         handler runs                         reads event -> total 920.4 -> writes log line ~120 ms
         billed                               ~420 ms (init+run) x 0.5 GB = 0.21 GB-s, 1 request
                                              concurrency now: 1 cook, idle and warm
10:00:02 o-1002.json lands                    same warm cook takes it, no init       ~110 ms
                                              billed 0.055 GB-s; concurrency 1
10:00:05 three files land in the same 50 ms   cook #1 takes o-1003; cooks #2 and #3 COLD start
                                              concurrency 3 (account limit: 1000 by default)
10:00:06 all three done                       3 warm cooks idle; nothing billed while idle
10:00:30 bad file o-1006.json (10 MB loop)    handler still running at 10.000 s -> killed
                                              "Task timed out after 10.00 seconds"
                                              async event: Lambda retries twice, then sends it to
                                              the on-failure destination / DLQ if configured
10:00:31 handler wrote /tmp/last.txt          only that one cook can see it; a new cook won't
10:15:00 no more files                        idle cooks are removed after a while (minutes);
                                              concurrency 0; cost 0 until the next bell
10:20:00 o-1007.json lands                    cold start again (~300 ms extra for this one call)
```

What if Ravi gave the function the default timeout of 3 seconds and wrote the
running cart total into a global variable? The slow calls would be killed at
3 s, and totals would mix between orders whenever a warm cook was reused, or
vanish whenever a new cook started.

## Learn

### 1. What "serverless" really means here

There are still servers; you just never see them. You hand AWS a zip (or a
container image) and settings. AWS decides where it runs, starts as many
copies as there are simultaneous events, and stops them when idle. You do not
patch an OS, you do not pick an instance type, you do not pay for idle time.
You do accept limits: at most 15 minutes per call, a fixed memory size, no
SSH, a fresh environment you do not control, cold starts.

### 2. The handler: the contract with Lambda

For Python, the setting `handler.lambda_handler` means "file `handler.py`,
function `lambda_handler`". Lambda calls it with two arguments:

```python
import json
import os


def lambda_handler(event, context):
    """API Gateway (proxy) event in, order total out. Stateless: no globals change."""
    tax_rate = float(os.environ.get("TAX_RATE", "0.18"))
    try:
        order = json.loads(event.get("body") or "{}")
    except json.JSONDecodeError:
        return {"statusCode": 400, "body": json.dumps({"error": "body is not JSON"})}
    items = order.get("items") or []
    if not items:
        return {"statusCode": 400, "body": json.dumps({"error": "no items"})}
    subtotal = round(sum(i["price"] * i["qty"] for i in items), 2)
    tax = round(subtotal * tax_rate, 2)
    result = {
        "order_id": order.get("order_id"),
        "subtotal": subtotal,
        "tax": tax,
        "total": round(subtotal + tax, 2),
    }
    return {"statusCode": 200, "body": json.dumps(result)}
```

1. `event` is a dict whose shape depends on the trigger. From API Gateway
   (proxy integration) it has `httpMethod`, `path`, `headers` and `body` (a
   **string**, hence `json.loads`). From S3 it has `Records[0].s3.bucket.name`
   and `...object.key`. From SQS, `Records[]` with each message `body`.
2. `context` gives `aws_request_id`, `function_name`, `memory_limit_in_mb`
   and `get_remaining_time_in_millis()`.
3. For API Gateway you return `statusCode` and `body`; for S3/SQS the return
   value is ignored and an exception means "failed, retry".
4. Code **outside** the function (imports, creating a database client) runs
   once per cold start and is reused by warm calls. Put expensive setup there,
   but never per-request data.

### 3. Test locally first (and why the lab does it this way)

Honest note: the fake AWS in the lab stores functions, versions, aliases and
triggers but **cannot run** them (`aws lambda invoke` does not execute your
code there). That is fine: in real teams you unit-test the handler locally
and in CI anyway, then deploy. The lab gives you `test_handler.py`. With the
starter code (real output):

```
$ python3 -B test_handler.py
FAIL ravi's order -> 200: got 501, want 200
FAIL ravi's order -> totals: got {'error': 'not implemented'}, want {'order_id': 'o-1001', 'subtotal': 780, 'tax': 140.4, 'total': 920.4}
FAIL empty items -> 400: got (501, 'not implemented'), want (400, 'no items')
FAIL no body -> 400: got 501, want 400
FAIL TAX_RATE=0.05 from env: got {'error': 'not implemented'}, want {'order_id': 'o-1003', 'subtotal': 42.0, 'tax': 2.1, 'total': 44.1}
SOME TESTS FAIL
```

After writing the handler above:

```
$ python3 -B test_handler.py
PASS ravi's order -> 200
PASS ravi's order -> totals
PASS empty items -> 400
PASS no body -> 400
PASS TAX_RATE=0.05 from env
ALL TESTS PASS
$ python3 -B -c 'import json, handler; print(handler.lambda_handler(json.load(open("sample-event.json")), None))'
{'statusCode': 200, 'body': '{"order_id": "o-1001", "subtotal": 780, "tax": 140.4, "total": 920.4}'}
```

Ravi's order: tea 180 x 2 = 360, rice 420 x 1 = 420, subtotal 780, tax 18%
= 140.4, total 920.4.

### 4. Deploying: zip, role, function

1. **Zip** with `handler.py` at the root (not inside a folder, or Lambda
   cannot import it). The lab has no `zip` command, so use Python:

   ```
   $ python3 -m zipfile -c function.zip handler.py
   $ python3 -m zipfile -l function.zip
   File Name                                             Modified             Size
   handler.py                                     2026-12-21 15:33:20          842
   ```

   Libraries (for example `requests`) go into the zip too, or into a
   **layer** (a shared zip mounted at `/opt`).
2. **Execution role**: an IAM role whose trust policy lets the Lambda
   service assume it (`"Principal": {"Service": "lambda.amazonaws.com"}`).
   Its permissions are what your code may do. At minimum: write logs
   (`logs:CreateLogGroup`, `logs:CreateLogStream`, `logs:PutLogEvents`). If
   the code reads the order file from S3, add `s3:GetObject` on
   `arn:aws:s3:::shop-orders-123456789012/incoming/*` and nothing wider. On
   real AWS you would attach the managed policy `AWSLambdaBasicExecutionRole`;
   the fake AWS does not ship AWS managed policies, so the lab uses an inline
   policy with the same three actions.
3. **Create the function** (real output):

   ```
   $ aws lambda create-function --function-name shop-orders \
       --runtime python3.12 --handler handler.lambda_handler \
       --role arn:aws:iam::123456789012:role/shop-orders-role \
       --zip-file fileb://function.zip \
       --memory-size 256 --timeout 10 \
       --environment 'Variables={TAX_RATE=0.18}' \
       --query '{name:FunctionName,runtime:Runtime,handler:Handler,mem:MemorySize,timeout:Timeout,env:Environment.Variables,state:State,version:Version}'
   {
       "name": "shop-orders",
       "runtime": "python3.12",
       "handler": "handler.lambda_handler",
       "mem": 256,
       "timeout": 10,
       "env": {
           "TAX_RATE": "0.18"
       },
       "state": "Active",
       "version": "$LATEST"
   }
   ```

   `fileb://` means "read this file as binary". `$LATEST` is the editable
   working copy.
4. **Update configuration.** Watch the classic trap: `--environment`
   replaces the whole set of variables. Real output when only CURRENCY is
   passed:

   ```
   $ aws lambda update-function-configuration --function-name shop-orders --memory-size 512 \
       --environment 'Variables={CURRENCY=INR}' --query '[MemorySize,Environment.Variables]' --output json
   [
       512,
       {
           "CURRENCY": "INR"
       }
   ]
   ```

   TAX_RATE is gone, and the handler would silently fall back to its default.
   Pass the full set:

   ```
   $ aws lambda update-function-configuration --function-name shop-orders \
       --memory-size 512 --environment 'Variables={TAX_RATE=0.18,CURRENCY=INR}' \
       --query '[MemorySize,Timeout,Environment.Variables]' --output json
   [
       512,
       10,
       {
           "TAX_RATE": "0.18",
           "CURRENCY": "INR"
       }
   ]
   ```

### 5. Triggers: who may ring the bell

A trigger needs two things: the source must be configured to send events,
and the function's **resource-based policy** must allow that source to invoke
it. For S3:

1. `aws lambda add-permission --function-name shop-orders --statement-id
   s3-invoke --action lambda:InvokeFunction --principal s3.amazonaws.com
   --source-arn arn:aws:s3:::shop-orders-123456789012 --source-account
   123456789012`. Real result (`get-policy`, pretty-printed by `python3 -m
   json.tool`):

   ```
   {
       "Version": "2012-10-17",
       "Id": "default",
       "Statement": [
           {
               "Action": "lambda:InvokeFunction",
               "Principal": {
                   "Service": "s3.amazonaws.com"
               },
               "Effect": "Allow",
               "Resource": "arn:aws:lambda:ap-south-1:123456789012:function:shop-orders",
               "Sid": "s3-invoke",
               "Condition": {
                   "ArnLike": {
                       "AWS:SourceArn": "arn:aws:s3:::shop-orders-123456789012"
                   },
                   "StringEquals": {
                       "AWS:SourceAccount": "123456789012"
                   }
               }
           }
       ]
   }
   ```

   The conditions matter: without `SourceArn`, any bucket of any account
   could trigger your function.
2. `aws s3api put-bucket-notification-configuration` with a
   `LambdaFunctionConfigurations` entry: events `s3:ObjectCreated:*`, filter
   prefix `incoming/` and suffix `.json`. The filter stops a loop: if the
   function wrote its result back into `incoming/`, it would trigger itself
   forever (and bill you forever). Write results to another prefix or bucket.

Other bells: **API Gateway** or a **function URL** for HTTP (synchronous);
an **SQS event source mapping** (`aws lambda create-event-source-mapping
--event-source-arn <queue arn> --batch-size 10`), where Lambda polls the queue;
an **EventBridge rule** with `--schedule-expression 'cron(30 20 * * ? *)'`
(20:30 UTC = 02:00 IST) for the nightly report.

### 6. Versions and aliases

`$LATEST` changes with every update. Releasing means freezing it:

```
$ aws lambda publish-version --function-name shop-orders --description "first release" \
    --query '[Version,Description,MemorySize]' --output text
1	first release	512
$ aws lambda create-alias --function-name shop-orders --name live --function-version 1 \
    --query '[Name,FunctionVersion,AliasArn]' --output text
live	1	arn:aws:lambda:ap-south-1:123456789012:function:shop-orders:live
```

Triggers point at the alias ARN (`...:shop-orders:live`). To deploy v2:
publish version 2, move `live` to 2. To roll back: move `live` back to 1. An
alias can also split traffic (for example 90% to 1, 10% to 2) for a canary.

### 7. Cold starts, concurrency, limits

1. **Cold start**: a new environment must download code, start the runtime
   and run your init code. Typically about 100 ms to 1 s for Python or Node,
   more for big Java apps or functions in a VPC with heavy init. Fixes: keep
   the package small, lazy-load rarely used libraries, more memory (more CPU
   for init), provisioned concurrency for latency-critical APIs.
2. **Concurrency** = requests per second x average duration. 500 req/s x
   0.2 s = 100 environments at once. The default account limit per region is
   1000 (can be raised). **Reserved concurrency** caps one function, which
   protects a database from 1000 simultaneous connections.
3. **Limits** to remember: 15 min max duration, 10,240 MB max memory, 6 MB
   synchronous request/response payload, 250 MB unzipped package (10 GB as a
   container image), `/tmp` 512 MB by default (up to 10 GB).

### 8. Pricing, worked example

You pay for **requests** and **compute in GB-seconds** (memory in GB x
duration in seconds, measured in 1 ms steps). At the time of writing, x86
Lambda in ap-south-1 is about $0.20 per million requests and about
$0.0000166667 per GB-second, with a monthly free tier of 1 million requests
and 400,000 GB-seconds (Dec 2026; always check the Lambda pricing page).

Ravi's function: 3,000,000 requests a month, 200 ms average, 512 MB.

1. Memory in GB: 512 / 1024 = 0.5 GB.
2. Duration: 0.2 s.
3. GB-seconds: 3,000,000 x 0.2 x 0.5 = **300,000 GB-s**.
4. Compute cost before free tier: 300,000 x 0.0000166667 = about $5.00.
5. Request cost before free tier: 3 x $0.20 = $0.60.
6. Total about $5.60 a month; with the free tier, compute is covered
   (300,000 < 400,000) and you pay for 2 million requests: about $0.40.

Compare: a small EC2 instance running all month costs money even at 3 a.m.
with zero orders. But at very high, steady traffic (say 2,000 requests per
second all day) the per-request model becomes more expensive than a few
always-on containers.

### 9. When NOT to use Lambda

1. Jobs longer than 15 minutes (video encoding, big batch ETL): use ECS/Fargate
   tasks, AWS Batch or Step Functions to split the work.
2. Steady high traffic where cold starts and per-request cost hurt: containers.
3. Long-lived connections (WebSocket servers you run yourself, game servers).
4. Code that needs local state between requests, a GPU, or special OS access.
5. Talking to Postgres from thousands of concurrent functions without a
   connection pooler (RDS Proxy): you will exhaust `max_connections`.

| AWS | Azure | GCP |
|---|---|---|
| Lambda | Azure Functions | Cloud Run functions (formerly Cloud Functions) |
| Lambda container image / long jobs on Fargate | Azure Container Apps | Cloud Run |
| API Gateway | API Management | API Gateway |
| EventBridge Scheduler | Functions timer trigger / Logic Apps | Cloud Scheduler |

## Do it
Open the lab: you will make Ravi's order-total handler pass its local tests,
zip it, create its execution role, create `shop-orders` (python3.12, 256 MB,
10 s, TAX_RATE), update its memory and environment without losing a
variable, wire an S3 trigger on `incoming/*.json`, publish version 1 with a
`live` alias, and compute the monthly GB-seconds.

## Check yourself
Take the quiz: handler signature, cold vs warm starts, the 15-minute limit,
execution role vs resource policy, versions and aliases, GB-second math, when
not to use Lambda.

## Interview angle
Expect "what is a cold start and how do you reduce it?", "how is Lambda
priced? estimate this workload", "S3 triggers your function and it runs
forever: why?", "when would you pick ECS over Lambda?". Interviewers listen
for: statelessness, the 15-minute limit, the execution role (least privilege)
vs the resource-based policy (who may invoke), idempotent handlers because
async events are retried, and honest cost math in GB-seconds.
