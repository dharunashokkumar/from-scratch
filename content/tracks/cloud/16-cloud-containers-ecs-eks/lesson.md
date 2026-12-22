---
id: cloud-containers-ecs-eks
title: Running containers on AWS (ECR, ECS, Fargate, EKS)
track: cloud
level: 2
minutes: 55
prerequisites: [docker-registries, cloud-iam-roles, cloud-load-balancers-autoscaling, cloud-serverless-lambda]
skills: [aws-ecr, aws-ecs, ecs-task-definitions, ecs-services, aws-fargate, ecs-task-vs-execution-role, aws-eks-basics]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In the Docker track Ravi built `shop:1.0` and ran it with `docker run -p
8080:8080`. That works on one laptop. In production he needs: a private place
to store the image, two or more copies running in different AZs, a load
balancer in front, a dead copy replaced automatically, logs collected, new
versions rolled out without downtime, and AWS permissions for the app without
keys baked into the image. On AWS that is **ECR** (the registry) plus **ECS**
(AWS's own container orchestrator) or **EKS** (managed Kubernetes), with
**Fargate** if you do not want to manage servers at all. Almost every backend
or DevOps job uses one of these, and interviews ask: "ECS or EKS or Lambda?",
"task role vs execution role?", "Fargate vs EC2 launch type?", "how does a
rolling deployment work?".

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **mall food court**. Ravi's packed
lunch boxes (images) are stored in the mall's **warehouse** with labels like
`shop:1.0` (ECR). For each kind of stall he fills in a **setup sheet** (task
definition): which box to use, how many stoves (CPU), how much counter space
(memory), which counter window faces customers (port 8080), and where to drop
the day's notebook (logs). A **running stall** made from that sheet is a
**task**. The **floor manager** (the service) has one promise: "always keep 2
stalls of this kind open". If a stall closes, he opens a new one; if Ravi
says 3, he opens one more; when Ravi brings a new sheet, he opens new stalls
before closing old ones. Each stall gets **its own counter number** and **its
own guard** (awsvpc: its own private IP and security group). The **food
court** itself is the cluster. Ravi can rent floor space and set up tables
himself (EC2 launch type), or let the mall give each stall a ready-made spot
he never has to clean (Fargate). Two badges matter: the **mall delivery
staff's badge** lets them fetch Ravi's box from the warehouse and carry the
notebook to the office (execution role); the **cook's badge** lets the cook
inside the stall take ingredients from the store room (task role: S3,
DynamoDB). Anu's team prefers a **franchise that follows the worldwide
rulebook** (Kubernetes): AWS runs its head office (EKS control plane), and the
team brings the floor (node groups) or asks for ready spots (Fargate profiles).

- ECR repository = the warehouse shelf for one kind of box (images + tags)
- image tag = the label on the box (shop:1.0); IMMUTABLE = a label can never be reused
- ECS cluster = the food court (a logical group of tasks and services)
- task definition = the stall setup sheet (image, CPU, memory, ports, env, logs, roles); revisions 1, 2, 3
- task = one running stall (one or more containers started from one task definition)
- service = the floor manager (keeps N tasks running, replaces failed ones, registers with the ALB, rolls out new revisions)
- launch type EC2 = you own and patch the EC2 instances the tasks run on
- launch type Fargate = AWS gives each task its own hidden micro-VM; no instances to manage
- awsvpc network mode = each task gets its own network card (ENI), private IP and security group
- execution role = the delivery staff badge (ECS pulls from ECR, writes CloudWatch Logs, reads secrets to inject)
- task role = the cook's badge (YOUR app's AWS API calls from inside the container)
- EKS = managed Kubernetes: AWS runs the control plane (API server, etcd), you run pods
- node group = EC2 instances that join the EKS cluster as Kubernetes nodes
- Fargate profile = "pods in namespace X run on Fargate" for EKS
- App Runner = a ready-made kiosk: give it an image or repo, it gives you an HTTPS URL (closed to new customers since 30 April 2026; new projects use ECS Express Mode)

The choices you will meet:

```
option                 plain meaning                                consequence
---------------------  -------------------------------------------  --------------------------------------
ECS + Fargate          AWS scheduler, AWS-managed compute           least ops; pay per task vCPU/GB-hour;
                                                                    no SSH to hosts, no daemonsets
ECS + EC2              AWS scheduler, your EC2 instances            cheaper at steady scale, GPUs, you patch
                                                                    and scale the instances
EKS + node groups      Kubernetes API, your EC2 nodes               portable K8s skills/tools (Helm, operators);
                                                                    control plane fee + more to run
EKS + Fargate profile  Kubernetes API, pods on Fargate              no nodes for those pods; some K8s features
                                                                    (daemonsets, privileged pods) not allowed
App Runner             give an image, get a URL                     only for existing customers now
Lambda                 functions per event                          no containers to run; 15-min limit

network mode awsvpc    task = own ENI + private IP + security group required for Fargate
network mode bridge    Docker bridge on the EC2 host, port mapping  EC2 only; tasks share the host's IP
```

🎬 **What ECS does when Ravi deploys the shop, step by step.**
Cluster `shop-cluster`, private subnets `10.0.11.0/24` (1a) and
`10.0.12.0/24` (1b), ALB target group `shop-tg` on port 8080.

```
event                                        state after it
-------------------------------------------  ------------------------------------------------------
docker push .../shop:1.0                     ECR repo shop: tag 1.0 (scan on push: 0 critical)
register-task-definition shop-web            shop-web:1 = image shop:1.0, 0.25 vCPU, 512 MB,
                                             port 8080, awsvpc, logs -> /ecs/shop-web
create-service shop-web-svc desired 2        service: desired 2, running 0, pending 2
  Fargate starts task A in 1a                ENI 10.0.11.23 + sg shop-web-sg attached to task A
  execution role pulls shop:1.0 from ECR     image downloaded; container "web" starts
  task A healthy in ALB target group         ALB targets: 10.0.11.23:8080 (healthy)
  task B in 1b same way                      ALB targets: 10.0.11.23, 10.0.12.41 -> running 2
app calls s3:GetObject on shop-assets        uses the TASK role's temporary credentials -> OK
task B crashes (exit 1)                      running 1; service sees desired 2 > running 1
  service starts task C in 1b                ALB: 10.0.11.23, 10.0.12.77 -> running 2 again
update-service --desired-count 3             task D starts -> running 3 (A, C, D)
register shop-web:2 (image shop:1.1)         revision 2 exists; nothing changes yet
update-service --task-definition shop-web:2  rolling deploy (min 100%, max 200%):
  round 1: start 3 new tasks (v1.1)          running: 3 old + 3 new = 6 (max 200%)
  round 2: new tasks pass ALB health check   ALB drains and stops the 3 old tasks
  round 3: done                              running 3 x shop-web:2; deployment COMPLETED
new task can't pull image                    "CannotPullContainerError": EXECUTION role lacks
                                             ecr:BatchGetImage -> task STOPPED, service keeps retrying
```

What if Ravi put `s3:GetObject` on the execution role instead of the task
role? ECS could still pull images and write logs, but his app's S3 calls
would fail with `AccessDenied`, because code inside the container only ever
gets the task role's credentials.

## Learn

### 1. ECR: a private registry next to your tasks

ECR is Docker Hub inside your AWS account: private by default, controlled by
IAM, close to your tasks (fast, no internet needed with VPC endpoints).

1. Create the repository (real output from the fake AWS):

   ```
   $ aws ecr create-repository --repository-name shop \
       --image-scanning-configuration scanOnPush=true --image-tag-mutability IMMUTABLE \
       --query 'repository.[repositoryUri,imageScanningConfiguration.scanOnPush,imageTagMutability]' --output text
   123456789012.dkr.ecr.ap-south-1.amazonaws.com/shop	True	IMMUTABLE
   ```

2. The `repositoryUri` is the image name: account, `dkr.ecr`, region,
   repository. A tagged image is `...amazonaws.com/shop:1.0`.
3. Push from your laptop or CI (on real AWS; the lab has no Docker daemon):

   ```
   aws ecr get-login-password | docker login --username AWS --password-stdin 123456789012.dkr.ecr.ap-south-1.amazonaws.com
   docker tag shop:1.0 123456789012.dkr.ecr.ap-south-1.amazonaws.com/shop:1.0
   docker push 123456789012.dkr.ecr.ap-south-1.amazonaws.com/shop:1.0
   ```

4. `scanOnPush=true` checks every pushed image for known CVEs (Docker track,
   image security lesson). `IMMUTABLE` means `shop:1.0` can never be
   overwritten, so "1.0" always means the same bytes, and a rollback really
   rolls back. Add a **lifecycle policy** to delete old untagged images.

### 2. ECS words in one table

| Word | What it is | Docker comparison |
|---|---|---|
| cluster | a named group for tasks and services | your Docker host(s) |
| task definition | JSON blueprint, versioned as `family:revision` | a `docker run` command / compose service, written down |
| task | a running instance of a task definition | `docker run` result (one or more containers) |
| service | keeps N tasks running, rolls out updates, joins an ALB | `restart: always` + `--scale` + a deploy script |
| container definition | one container inside the task definition | one service in compose |

### 3. Writing the task definition

Ravi's `shop-web-task.json` from the lab:

```json
{
  "family": "shop-web",
  "requiresCompatibilities": ["FARGATE"],
  "networkMode": "awsvpc",
  "cpu": "256",
  "memory": "512",
  "executionRoleArn": "arn:aws:iam::123456789012:role/shop-ecs-exec-role",
  "taskRoleArn": "arn:aws:iam::123456789012:role/shop-web-task-role",
  "containerDefinitions": [
    {
      "name": "web",
      "image": "123456789012.dkr.ecr.ap-south-1.amazonaws.com/shop:1.0",
      "essential": true,
      "portMappings": [{"containerPort": 8080, "protocol": "tcp"}],
      "environment": [{"name": "APP_VERSION", "value": "1.0"}],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/shop-web",
          "awslogs-region": "ap-south-1",
          "awslogs-stream-prefix": "web"
        }
      }
    }
  ]
}
```

Line by line:

1. `family`: the name; each registration adds a **revision** (`shop-web:1`,
   `shop-web:2`). Revisions are immutable, like Lambda versions.
2. `requiresCompatibilities: FARGATE` + `networkMode: awsvpc`: Fargate
   always uses awsvpc.
3. `cpu: "256"` = 0.25 vCPU, `memory: "512"` = 512 MB, for the whole task.
   Fargate accepts fixed pairs (256 CPU allows 512, 1024 or 2048 MB).
4. `executionRoleArn` and `taskRoleArn`: section 5.
5. `essential: true`: if this container stops, the whole task stops.
6. `portMappings`: with awsvpc there is no host port; the task's own IP
   listens on 8080, and the ALB target group uses type `ip`.
7. `environment`: plain settings. Secrets go in a `secrets` list that
   references Secrets Manager or SSM; ECS injects them at start using the
   execution role.
8. `logConfiguration` with `awslogs`: stdout/stderr go to CloudWatch Logs
   group `/ecs/shop-web`, stream `web/web/<task-id>`. No log agent needed.

Register it (real output):

```
$ aws ecs register-task-definition --cli-input-json file:///lab/ecs/shop-web-task.json \
    --query 'taskDefinition.[family,revision,networkMode,cpu,memory,requiresCompatibilities[0],status]' --output text
shop-web	1	awsvpc	256	512	FARGATE	ACTIVE
```

### 4. Services: desired state

1. Create the cluster: `aws ecs create-cluster --cluster-name shop-cluster`
   (real output `shop-cluster	ACTIVE	0	0` for name, status, registered
   instances, running tasks).
2. Create the service in the private subnets, no public IP:

   ```
   $ aws ecs create-service --cluster shop-cluster --service-name shop-web-svc \
       --task-definition shop-web --desired-count 2 --launch-type FARGATE \
       --network-configuration "awsvpcConfiguration={subnets=[$A,$B],securityGroups=[$SG],assignPublicIp=DISABLED}" \
       --query 'service.{name:serviceName,status:status,desired:desiredCount,running:runningCount,launch:launchType,td:taskDefinition,publicIp:networkConfiguration.awsvpcConfiguration.assignPublicIp}'
   {
       "name": "shop-web-svc",
       "status": "ACTIVE",
       "desired": 2,
       "running": 0,
       "launch": "FARGATE",
       "td": "arn:aws:ecs:ap-south-1:123456789012:task-definition/shop-web:1",
       "publicIp": "DISABLED"
   }
   ```

   On real AWS you would also pass `--load-balancers
   targetGroupArn=...,containerName=web,containerPort=8080` so each task
   registers with the ALB. Private subnets need a NAT gateway or VPC
   endpoints (ECR, S3, Logs) so tasks can pull images.
3. Scale by changing the desired count:

   ```
   $ aws ecs update-service --cluster shop-cluster --service shop-web-svc --desired-count 3 \
       --query 'service.[serviceName,desiredCount]' --output text
   shop-web-svc	3
   $ aws ecs describe-services --cluster shop-cluster --services shop-web-svc \
       --query 'services[0].[desiredCount,runningCount,pendingCount]' --output text
   3	3	0
   $ aws ecs list-tasks --cluster shop-cluster
   {
       "taskArns": []
   }
   ```

   Honest note: the fake AWS reports `runningCount 3`, but `list-tasks` is
   empty: no container really runs, no image is pulled, no ENI is created.
   On real AWS the count rises as Fargate starts tasks (about 30-60 s each)
   and `list-tasks` shows three task ARNs. Automatic scaling uses Application
   Auto Scaling with a target (for example 60% average CPU).
4. Deploy a new version: register revision 2 (new image tag), then
   `aws ecs update-service --cluster shop-cluster --service shop-web-svc
   --task-definition shop-web:2`. With the default rolling settings
   (`minimumHealthyPercent 100`, `maximumPercent 200`) ECS starts new tasks
   first and stops old ones only after the new ones pass health checks. The
   **deployment circuit breaker** can roll back automatically if new tasks
   keep failing.

### 5. Task role vs execution role (asked in almost every interview)

| | Execution role | Task role |
|---|---|---|
| Who uses it | the ECS agent / Fargate, **before and around** your container | **your code** inside the container |
| Typical permissions | `ecr:GetAuthorizationToken`, `ecr:BatchGetImage`, `ecr:GetDownloadUrlForLayer`, `logs:CreateLogStream`, `logs:PutLogEvents`, read the secrets to inject | `s3:GetObject` on shop-assets, `dynamodb:GetItem` on carts, `sqs:SendMessage` ... |
| Error when missing | task never starts: `CannotPullContainerError`, `ResourceInitializationError` (logs/secrets) | app starts, then its AWS SDK calls get `AccessDenied` |
| Trusted principal | `ecs-tasks.amazonaws.com` | `ecs-tasks.amazonaws.com` |

The task role's temporary credentials reach the SDK through a local endpoint
(`AWS_CONTAINER_CREDENTIALS_RELATIVE_URI`), so no access keys in the image or
environment. In the lab, `policy-eval --role shop-web-task-role --action
s3:GetObject --resource arn:aws:s3:::shop-assets-123456789012/logo.png` shows
the task role's ALLOW, and the same call with `--role shop-ecs-exec-role`
shows IMPLICIT_DENY.

### 6. EC2 launch type vs Fargate

1. **Fargate**: no instances. You pay per task for vCPU-hours and GB-hours
   while it runs (check the Fargate pricing page for ap-south-1). Each task is
   isolated in its own micro-VM. Best default for most web services.
2. **EC2**: you run an Auto Scaling group of ECS-optimized instances
   (capacity provider). Better for steady high load (Savings Plans, bin
   packing many small tasks), GPUs, or when you need host access (daemon
   tasks). You patch the AMI and watch disk space.

### 7. EKS overview: Kubernetes, managed

EKS runs the Kubernetes **control plane** (API server, etcd, scheduler)
across three AZs for an hourly fee. You add compute:

1. **Managed node groups**: EC2 instances AWS creates and updates for you;
   they join the cluster as nodes.
2. **Fargate profiles**: pods matching a namespace/labels run on Fargate.
3. **Karpenter** (open source, common on EKS): adds right-sized nodes when
   pods are pending.

Real output from the fake AWS (it stores clusters and node groups but runs
no Kubernetes; there is no `kubectl` in the lab):

```
$ aws eks create-cluster --name shop-eks --kubernetes-version 1.31 \
    --role-arn arn:aws:iam::123456789012:role/shop-eks-cluster-role \
    --resources-vpc-config subnetIds=$A,$B --query 'cluster.[name,status,version]' --output text
shop-eks	ACTIVE	1.31
$ aws eks create-nodegroup --cluster-name shop-eks --nodegroup-name shop-nodes \
    --node-role arn:aws:iam::123456789012:role/shop-eks-node-role --subnets $A $B \
    --instance-types t3.medium --scaling-config minSize=2,maxSize=4,desiredSize=2 \
    --query 'nodegroup.[nodegroupName,status,instanceTypes[0],scalingConfig.desiredSize]' --output text
shop-nodes	ACTIVE	t3.medium	2
```

On real AWS the cluster takes about 10-15 minutes to become ACTIVE, then you
run `aws eks update-kubeconfig --name shop-eks` and use `kubectl`. The
cluster role (trusted by `eks.amazonaws.com`) lets EKS manage AWS resources;
the node role (trusted by `ec2.amazonaws.com`) lets nodes join and pull
images; pods get their own AWS permissions through **IRSA** or **EKS Pod
Identity** (the Kubernetes version of the task role).

### 8. Choosing: ECS vs EKS vs Lambda vs App Runner

1. Event-driven, short, spiky work: **Lambda**.
2. A few web services and workers, team wants least ops on AWS only:
   **ECS on Fargate**.
3. Many services, team already knows Kubernetes, needs Helm charts,
   operators, service mesh, or must run on several clouds: **EKS**.
4. One simple HTTP service, no platform team: **App Runner** was the easy
   answer, but AWS closed it to new customers on 30 April 2026. AWS now
   points people to **ECS Express Mode**.

| AWS | Azure | GCP |
|---|---|---|
| ECR | Azure Container Registry | Artifact Registry |
| ECS on Fargate | Azure Container Apps / Azure Container Instances (ACI) | Cloud Run |
| EKS | AKS | GKE |
| App Runner | Azure Container Apps | Cloud Run |
| task role / IRSA | managed identity / workload identity | service account / Workload Identity |

## Do it
Open the lab: you will create the ECR repository `shop` with scan on push and
immutable tags, create `shop-cluster`, write and register the Fargate task
definition `shop-web` with both roles and CloudWatch logging, run the service
`shop-web-svc` with 2 tasks in private subnets, scale it to 3, create the
EKS cluster record `shop-eks`, and decide which role each permission belongs to.

## Check yourself
Take the quiz: cluster vs task definition vs task vs service, Fargate vs EC2,
awsvpc, task role vs execution role, rolling deployments, ECS vs EKS vs Lambda.

## Interview angle
Expect "explain the difference between the task role and the execution
role", "your new task fails with CannotPullContainerError: debug it", "ECS or
EKS for a 5-person team?" and "how do you deploy a new version with zero
downtime?". Interviewers listen for: immutable image tags, task definitions as
versioned blueprints, services keeping desired state, private subnets with
NAT or VPC endpoints, roles instead of keys, and an honest trade-off between
operations effort and flexibility.
