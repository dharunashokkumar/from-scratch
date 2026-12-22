### Q: What is the difference between the ECS task role and the task execution role?
**Mode:** no-ai

- The **execution role** is used by ECS/Fargate itself, before and around
  your container: authenticate to ECR and pull the image, create log streams
  and send stdout to CloudWatch Logs, and read Secrets Manager / SSM values to
  inject them as environment variables. If it is wrong the task never starts
  (`CannotPullContainerError`, `ResourceInitializationError`).
- The **task role** is used by **your application code**. The AWS SDK in the
  container gets its temporary credentials from the ECS credentials endpoint.
  If it is wrong the task starts and the app gets `AccessDenied` on S3,
  DynamoDB, SQS and so on.

Both trust `ecs-tasks.amazonaws.com`. Keep them separate and least-privilege:
the app should not be able to pull other images or read every secret, and
ECS should not be able to touch your data buckets.

**Follow-ups:**
- Where do DB passwords go? (Secrets Manager referenced in the container definition's `secrets`; the execution role may read that one secret; the app sees an env var, the image has nothing.)
- What is the EKS equivalent of the task role? (IRSA or EKS Pod Identity: a Kubernetes service account mapped to an IAM role.)

### Q: A new deployment's tasks keep stopping with CannotPullContainerError. How do you debug it?
**Mode:** no-ai

Read the stopped task's `stoppedReason` (`aws ecs describe-tasks`). Then check
in order:
1. **Image name and tag** exist in ECR (`aws ecr describe-images
   --repository-name shop --image-ids imageTag=1.1`). A typo or a tag never
   pushed is the most common cause.
2. **Execution role** has `ecr:GetAuthorizationToken`, `ecr:BatchGetImage`,
   `ecr:GetDownloadUrlForLayer` (and KMS decrypt if the repo uses a CMK).
3. **Network path** from private subnets to ECR: a NAT gateway route, or VPC
   endpoints for `ecr.api`, `ecr.dkr` and an S3 gateway endpoint (layers come
   from S3); security groups/NACLs allow 443 outbound; DNS resolution on.
4. Cross-account or cross-region repository: the repository policy must allow
   the pulling account.
Meanwhile the deployment circuit breaker (if enabled) rolls back to the last
good revision; otherwise roll back manually with `update-service
--task-definition shop-web:<previous>`.

**Follow-ups:**
- How would a public IP help or hurt? (In a public subnet without NAT, Fargate needs assignPublicIp ENABLED to reach ECR; better to keep private subnets with endpoints.)
- Pull works but the task exits right away? (Look at the container logs in /ecs/shop-web and the exit code; often a missing env var or the app binding 127.0.0.1.)

### Q: How does ECS do a zero-downtime deployment behind an ALB?
**Mode:** no-ai

1. Register a new task definition revision with the new image tag.
2. `update-service --task-definition shop-web:2`.
3. With `minimumHealthyPercent=100` and `maximumPercent=200`, ECS starts new
   tasks alongside the old ones (up to double).
4. Each new task registers in the target group; once the ALB health check on
   `/health` passes, ECS deregisters an old task, the ALB **drains** its
   connections (deregistration delay), and ECS stops it.
5. Repeat until all tasks run revision 2.
6. The deployment circuit breaker with rollback stops and reverts if new
   tasks fail to become healthy; CloudWatch alarms can trigger rollback too.
Blue/green with CodeDeploy is the alternative: a full new task set, shift
traffic (all at once, canary or linear), keep the old set for fast rollback.

**Follow-ups:**
- What if the app needs 90 s to warm up? (Set healthCheckGracePeriodSeconds so the service does not kill it early.)
- What does SIGTERM have to do with this? (ECS sends SIGTERM, waits stopTimeout, then SIGKILL; the app should finish in-flight requests, as in the Docker signals lesson.)

### Q: ECS, EKS or Lambda for a new product? How do you decide?
**Mode:** no-ai

I decide on workload shape and team, not fashion:
- **Lambda** for event-driven, short (< 15 min), spiky work: webhooks, S3/SQS
  processing, cron jobs. No containers to run; watch cold starts and cost at
  steady high traffic.
- **ECS on Fargate** for long-running web services and workers when the team
  is small and AWS-only: least operations, native ALB/IAM/CloudWatch.
- **EKS** when we need Kubernetes itself: many teams and services, Helm and
  operators, portability across clouds or on-prem, existing K8s skills. It
  brings more to run (upgrades every few months, add-ons, node management) and
  a control plane fee.
- **ECS Express Mode** for one simple HTTP service with no platform team. (Earlier the answer was App Runner, but AWS closed that to new customers in April 2026.)
It is fine to mix: the shop API on ECS, image thumbnails on Lambda.

**Follow-ups:**
- What is the cost of choosing EKS too early? (Version upgrades, add-ons, networking (VPC CNI IP exhaustion), RBAC, and on-call knowledge for a tiny team.)
- Where does Fargate fit inside EKS? (Fargate profiles run selected pods without nodes, with limits: no daemonsets, no privileged pods.)

### Q: An AI assistant generated this ECS task definition for the shop. Review it.
**Mode:** ai-pair

```json
{
  "family": "shop-web",
  "requiresCompatibilities": ["FARGATE"],
  "networkMode": "bridge",
  "cpu": "256",
  "memory": "4096",
  "executionRoleArn": "arn:aws:iam::123456789012:role/shop-web-task-role",
  "containerDefinitions": [{
    "name": "web",
    "image": "123456789012.dkr.ecr.ap-south-1.amazonaws.com/shop:latest",
    "portMappings": [{"containerPort": 8080, "hostPort": 80}],
    "environment": [
      {"name": "AWS_ACCESS_KEY_ID", "value": "AKIA..."},
      {"name": "AWS_SECRET_ACCESS_KEY", "value": "..."},
      {"name": "DB_PASSWORD", "value": "Shop@12345"}
    ]
  }]
}
```

Problems, most serious first:
1. **Access keys and a DB password in plain environment variables.** Anyone
   who can describe the task definition reads them, and they never rotate.
   Remove the keys and use a `taskRoleArn`; move the password to Secrets
   Manager via `secrets: [{"name": "DB_PASSWORD", "valueFrom": "<secret arn>"}]`.
2. `networkMode: bridge` is not allowed on Fargate; registration fails. Use
   `awsvpc`, and drop `hostPort` (with awsvpc it must equal containerPort or be
   omitted).
3. `cpu 256` with `memory 4096` is not a valid Fargate pair (256 allows 512,
   1024, 2048). Pick 512/1024 or 1024/4096 based on measurement.
4. The **execution role** points at the task role and there is **no task
   role**: roles mixed up. Set `executionRoleArn` to the pull-and-log role and
   `taskRoleArn` to the app's least-privilege role.
5. `:latest` tag: deploys are not repeatable and rollback is meaningless. Use
   an immutable version tag or the image digest.
6. No `logConfiguration`: when the task dies there are no logs. Add `awslogs`.

How I verify: `aws ecs register-task-definition` succeeds; `aws ecs
describe-task-definition --query
'taskDefinition.[networkMode,cpu,memory,executionRoleArn,taskRoleArn]'` shows
the fixed values; `grep -i -E 'AKIA|password'` on the JSON finds nothing;
`policy-eval --role shop-web-task-role --action s3:GetObject --resource
arn:aws:s3:::shop-assets-123456789012/x` returns ALLOW and the execution role
returns IMPLICIT_DENY; a tfsec/checkov scan in CI flags plaintext secrets.

**Follow-ups:**
- The AI says "encrypt the env vars with KMS and it is fine". Is it? (Better is not storing them in the task definition at all; use secrets references so the value never appears in the API.)
- How would you rotate the DB password without downtime? (Secrets Manager rotation with two users or a grace period, then force a new deployment so tasks read the new value.)

### Q: Why should ECS tasks run in private subnets, and what do they need to still work?
**Mode:** no-ai

Tasks only need to receive traffic from the ALB and make outbound calls; a
public IP on every task widens the attack surface. Put the ALB in public
subnets and tasks in private subnets with `assignPublicIp=DISABLED`, and a
security group that allows 8080 only from the ALB's security group. For
outbound access (pull from ECR, send logs, call AWS APIs) give the private
subnets either a NAT gateway route or VPC endpoints: `ecr.api`, `ecr.dkr`,
`logs`, `secretsmanager` (interface endpoints) and an S3 gateway endpoint.
Endpoints keep traffic on AWS's network and can be cheaper than NAT data
processing for heavy image pulls.

**Follow-ups:**
- Which part of the image pull goes to S3? (ECR stores layers in S3, so the S3 gateway endpoint is required with ECR endpoints.)
- How does the ALB find the tasks? (The service registers each task's private IP in an ip-type target group.)
