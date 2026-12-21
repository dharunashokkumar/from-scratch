### Q: Why do we need Kubernetes? Why not just run Docker containers on our servers?
**Mode:** no-ai

On one server Docker is enough: `--restart always` restarts a crashed
container and Compose starts a multi-container app. The problems start when
you have many servers and many services:

1. **Placement**: someone must pick a server with free CPU and memory for each
   container.
2. **Machine failure**: a restart policy lives on the machine, so when the
   machine dies, nothing moves its containers elsewhere.
3. **Updates**: replacing versions across servers without downtime, and rolling
   back, by hand, is slow and error-prone.
4. **Discovery**: containers move and get new IPs; clients need a stable name.
5. **Scaling**: going from 3 to 20 copies and back should be one change.

An orchestrator solves these with desired state plus reconcile loops: I store
"3 replicas of shop:1.27" in the cluster, and controllers keep comparing it
with reality and fixing the difference. Kubernetes is the de facto standard
for that, with managed versions on every cloud.

I would also say when it is not worth it: one small app on one server is often
better with Compose and good backups.

**Follow-ups:**
- What happens in Kubernetes when a node dies? (The node controller marks it NotReady/Unknown; after a timeout its pods are evicted, and their controllers create replacements that the scheduler places on healthy nodes.)
- Name alternatives to Kubernetes. (Docker Swarm, Nomad, ECS, plain Compose for single hosts.)

### Q: What does "declarative" mean in Kubernetes, and why does it matter?
**Mode:** no-ai

Declarative means I describe the end state ("Deployment shop, 3 replicas,
image nginx:1.27-alpine") instead of the steps to get there. I apply that
description with `kubectl apply -f`, and the cluster works out and performs
the steps, now and forever after.

Why it matters:
- **Self-healing**: the goal stays stored, so drift (a deleted pod, a dead
  node) is fixed automatically.
- **Idempotent**: applying the same file twice is safe (`unchanged`).
- **Reviewable and repeatable**: the files live in git, go through code
  review, and recreate the same setup in another cluster (GitOps builds on
  this).

Imperative commands (`kubectl run`, `kubectl scale`, `kubectl edit`) are fine
for experiments, but they leave the truth in someone's shell history.

**Follow-ups:**
- What is the reconcile loop? (Observe actual state, compare with desired, act on the difference, repeat; like a thermostat.)
- Someone ran kubectl scale to 5 but the file in git says 3. What happens on the next apply? (It goes back to 3: the file is the desired state. That is why manual changes must go into git.)

### Q: Explain the reconcile loop with a concrete example.
**Mode:** no-ai

A Deployment `shop` with `replicas: 3` creates a ReplicaSet. The ReplicaSet
controller loops: it lists pods matching `app=shop` that it owns, counts 3,
compares with 3, does nothing. I delete one pod. On its next look it counts 2,
compares with 3, and creates one new pod with a new random name. The scheduler
loop sees a pod without a node and binds it; the kubelet loop on that node sees
a pod for itself and starts the container. When the count is 3 again, every
loop finds nothing to do.

Two important properties: the loops are **level-based** (they react to the
current state, not to one missed event), and each controller owns one job, so
the system is a set of small cooperating loops rather than one big script.

**Follow-ups:**
- What if I scale up while a node is down? (The new pods are scheduled onto nodes that are Ready; if none has room they stay Pending until capacity appears.)
- Why does the new pod have a different name? (It is a new object created by the ReplicaSet with a generated suffix; pods are replaced, not resurrected.)

### Q: An AI assistant suggests this cron job on each server to "keep the shop up". Review it.
**Mode:** ai-pair

```bash
# /etc/cron.d/shop  (installed on all 10 servers)
* * * * * root docker ps | grep -q shop || docker run -d --name shop -p 80:80 nginx
```

What is wrong:

1. **It runs everywhere**: 10 servers each start their own `shop`, so you get
   10 copies whether you want 3 or 20. There is no cluster-wide desired count.
2. **No placement**: nothing checks free CPU or memory before starting.
3. **Machine failure**: if a server dies, its copy is simply gone; the others
   do not know the total dropped.
4. **Unpinned image** (`nginx` = latest): each server may run a different
   version, and every start may pull.
5. **Up to 60 s of downtime** between checks, and it does not even recover:
   when `shop` crashes, `docker ps` no longer lists it, but the stopped
   container still holds the name, so `docker run --name shop` fails with
   "name already in use" every minute. And `grep -q shop` also matches any
   other running container with "shop" in its line, hiding a real outage.
6. **No rollout or rollback**, no health checks, no discovery for clients.

This is a hand-made, broken reconcile loop. The fix is a real orchestrator:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: shop
spec:
  replicas: 3
  selector:
    matchLabels:
      app: shop
  template:
    metadata:
      labels:
        app: shop
    spec:
      containers:
      - name: web
        image: nginx:1.27-alpine
        ports:
        - containerPort: 80
```

How I would verify: `kubectl apply -f`, `kubectl rollout status
deployment/shop`, `kubectl get pods -l app=shop -o wide` shows 3 pods, then
delete one pod (or drain a node) and watch the count return to 3 with a new pod
name.

**Follow-ups:**
- The AI says "use systemd instead of cron". Does that fix it? (It restarts faster on one host, but still no cluster-wide count, placement or failover.)
- How would you expose the 3 pods on port 80? (A Service, then an Ingress or LoadBalancer; lessons 07-08.)

### Q: Kubernetes, Docker Swarm, Nomad, or managed Kubernetes: how would you choose?
**Mode:** no-ai

- **Docker Compose**: one machine, local dev or a tiny app.
- **Docker Swarm**: easy if you know Compose, but a small ecosystem today.
- **Nomad**: simpler to operate, also runs non-container jobs; good if the team
  already uses HashiCorp tools.
- **Kubernetes**: the standard API, huge ecosystem (Helm, operators,
  autoscalers, service meshes), what most companies and job adverts expect.
- **Managed Kubernetes** (EKS, GKE, AKS): the cloud runs, scales and upgrades
  the control plane and etcd. For most teams this is the sane production
  choice; self-managing the control plane is a job in itself.
- **k3s, kind, minikube**: single-machine Kubernetes for learning, CI and edge.

**Follow-ups:**
- What does the cloud manage in EKS and what do you manage? (AWS: API server, etcd, controllers, their availability and upgrades. You: worker nodes or node groups, your workloads, add-ons, RBAC and networking choices.)
- Why does this course use k3s? (One small binary with the full Kubernetes API, quick to start, offline-friendly.)
