---
id: k8s-why-orchestration
title: "Why orchestration: from docker run to Kubernetes"
track: kubernetes
level: 0
minutes: 35
prerequisites: [docker-compose, docker-healthchecks]
skills: [container-orchestration, desired-state, reconcile-loop, declarative-vs-imperative, self-healing]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
On one laptop, `docker run` and Compose are all you need. A real company runs
the same apps on **10, 50 or 5,000 servers**, with **hundreds of containers**,
deploys several times a day, and loses a server every week. Somebody has to
decide where each container goes, restart the ones that die, move them off a
dead server, roll out a new version without downtime, and tell the apps where
their friends live. If that somebody is you with `ssh` and `docker run`, you
lose. The program that does it for you is an **orchestrator**, and Kubernetes
is the one nearly every backend, DevOps and SRE job expects you to know.
Interviews open with "why do we need Kubernetes at all?": this lesson gives you
a concrete answer, and in the lab you watch Kubernetes repair something you
broke on purpose.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **big restaurant chain** with 10
kitchens. With `docker run` you are the **owner who cooks every dish
yourself**, running from kitchen to kitchen: if a cook (container) faints, you
must notice, run over and replace them; if a whole kitchen (server) loses
power, you must move its orders by hand. Kubernetes is hiring a **head chef
with a clipboard**. You only write on the clipboard **what the menu must look
like** ("3 cooks making Ravi's `shop` pizza, always, recipe version 1.27").
The head chef walks the kitchens **all day, in a loop**: count the cooks,
compare with the clipboard, fix the difference, walk again. You stop cooking
and start writing orders.

- server / node = one kitchen (a machine that runs containers)
- container = one cook doing one job
- cluster = the whole chain of kitchens, run as one
- orchestrator (Kubernetes) = the head chef who manages all kitchens
- desired state = what is written on the clipboard ("3 shop cooks, version 1.27")
- actual state = what the head chef sees when walking the kitchens
- reconcile loop = the head chef's endless walk: look, compare, fix, repeat
- scheduling = deciding which kitchen has room for a new cook
- self-healing = replacing a cook who fainted, without being told
- rolling update = swapping cooks to a new recipe one at a time, so food never stops
- service discovery = a phone book so the waiters always find the pizza station
- declarative = writing the goal on the clipboard (`kubectl apply -f`)
- imperative = shouting one order at one cook (`docker run`, `kubectl run`)

The tools you will hear about, and what they mean for you:

```
tool              plain meaning                               use it when
----------------  ------------------------------------------  -----------------------------------
docker run        you start one container by hand             trying things on one machine
Docker Compose    a file for several containers, ONE machine  local dev, small single-server apps
Docker Swarm      Docker's own simple cluster mode            small teams, few features, fading out
Nomad             HashiCorp's scheduler, also runs non-       mixed workloads, simpler than k8s
                  container jobs
Kubernetes        the industry-standard orchestrator          most companies, most job adverts
managed k8s       EKS (AWS), GKE (Google), AKS (Azure):       production: the cloud runs the
                  cloud runs the control plane for you        control plane, you run your apps
k3s / kind /      small Kubernetes for one machine            learning and CI (this track uses k3s)
minikube
```

🎬 **What Kubernetes does, step by step.** Ravi writes on the clipboard
"Deployment `shop`, 1 replica, image `nginx:1.27-alpine`" and then breaks
things. Pod names are from a real run in the lab.

```
event                                     state after it
----------------------------------------  -------------------------------------------------
kubectl apply -f shop-deploy.yaml         etcd: Deployment shop, desired replicas = 1
loop round 1  (Deployment controller)     sees: no ReplicaSet -> creates shop-5798d55d58 (want 1)
loop round 2  (ReplicaSet controller)     sees: want 1, have 0 -> creates pod shop-5798d55d58-4klst
loop round 3  (scheduler)                 sees: pod with no node -> binds it to node "lab"
loop round 4  (kubelet on lab)            starts the nginx container -> pod Running, READY 1/1
loop round 5  (ReplicaSet controller)     want 1, have 1 -> nothing to do (the loop that stops)

kubectl delete pod shop-5798d55d58-4klst  pod gone. actual = 0, desired still = 1
loop round 6  (ReplicaSet controller)     want 1, have 0 -> creates shop-5798d55d58-wl8q4
loop round 7  (scheduler + kubelet)       new pod bound to lab, Running in ~2 s
loop round 8                              want 1, have 1 -> nothing to do

edit file: replicas: 3, apply again       etcd: desired replicas = 3
loop round 9  (ReplicaSet controller)     want 3, have 1 -> creates 2 pods (2wmtc, q4wg7)
loop round 10                             want 3, have 3 -> nothing to do
apply the same file again                 "deployment.apps/shop unchanged" -> no work at all

kubectl run hello (a bare pod)            pod hello Running; NO controller owns it
kubectl delete pod hello                  pod gone; nobody's clipboard says "want hello"
loop round 11                             nothing to compare -> hello never comes back
```

What if you keep managing 50 containers with `docker run` over `ssh`? The day
server 2 dies at 3 a.m., its containers stay dead until a human wakes up,
remembers what ran there, and types every command again correctly.

## Learn

### 1. The problem: one box is easy, ten boxes are a job

With one server you already have good tools: `docker run --restart always`
restarts a crashed container, and Compose starts a whole app from one file.
Now grow to 10 servers and 50 containers: Ravi's `shop` (3 copies), Anu's
`notes` API (2 copies), the `orders` worker (4 copies), plus databases and
helpers. New questions appear that `docker run` cannot answer:

1. **Placement.** Which server has 2 free CPUs and 4 GB for the next copy?
2. **Server failure.** Server 2 dies. `--restart always` lives *on* server 2,
   so it dies with it. Who starts its containers somewhere else?
3. **Updates.** Move `shop` from 1.27 to 1.28 on 3 servers without taking the
   site down, and roll back fast if it breaks.
4. **Finding each other.** `notes` moved to a new server with a new IP. How
   does `shop` find it?
5. **Scaling.** Black Friday: go from 3 to 20 copies of `shop`, then back.
6. **Config and secrets.** Give the right settings to every copy, on every
   server, without baking them into images.

An **orchestrator** answers all six with one idea: you describe the state you
want, and a program keeps the real world matching it.

### 2. What an orchestrator does (the six jobs)

| Job | Meaning | Kubernetes object you will meet |
|---|---|---|
| Desired state | You store "what should run" in the cluster | every object (`kubectl apply`) |
| Scheduling | Pick a node with enough room for each pod | kube-scheduler (lesson 14) |
| Self-healing | Replace crashed pods, move pods off dead nodes | ReplicaSet, Deployment (lesson 05) |
| Rolling updates | Replace old pods with new ones a few at a time, roll back | Deployment (lesson 06) |
| Service discovery | Stable name and IP in front of changing pods | Service, DNS (lesson 07) |
| Scaling | Change the number of copies, by hand or automatically | `replicas`, HPA (lesson 16) |

### 3. Imperative vs declarative

**Imperative** means giving orders: "start this container", "stop that one".
**Declarative** means stating a goal: "there should be 3 of these".

```
imperative                              declarative
docker run -d nginx:1.27-alpine         a file that says replicas: 3, image nginx:1.27-alpine
kubectl run hello --image=...           kubectl apply -f shop-deploy.yaml
"do this now, once"                     "make it so, and keep it so"
if it dies: your problem                if it dies: the cluster fixes it
the history lives in your shell         the truth lives in a file in git
```

Kubernetes supports both, but real teams work declaratively: YAML files in
git, applied with `kubectl apply -f` (or by a CI/CD tool). Applying the same
file twice is safe; the second time Kubernetes answers `unchanged`.

### 4. The reconcile loop: a thermostat

A **controller** is a small program that runs forever:

1. **Observe**: read the actual state (how many `shop` pods are running?).
2. **Compare**: with the desired state (the object says 3).
3. **Act**: create or delete the difference (start 1 more).
4. **Repeat.**

A room thermostat does the same with temperature: you set 22 °C (desired),
it measures 19 °C (actual), it turns the heater on (act), and it keeps
checking. You never say "heat for 10 minutes". Kubernetes has dozens of
controllers (Deployments, ReplicaSets, Jobs, nodes, endpoints ...), each
looping over its own kind of object. That is why it can heal things nobody
told it about: it does not react to "pod deleted" events with a script, it
simply notices that 2 is not 3.

### 5. Worked example: declare one copy of the shop

All output below is copied from the lab cluster.

1. Look at the cluster. The lab has a single node called `lab`:

   ```
   $ kubectl get nodes
   NAME   STATUS   ROLES                  AGE   VERSION
   lab    Ready    control-plane,master   20m   v1.32.9+k3s1
   $ kubectl get node lab -o jsonpath='{.status.nodeInfo.kubeletVersion} {.status.nodeInfo.containerRuntimeVersion} {.status.capacity.cpu}'
   v1.32.9+k3s1 containerd://2.1.4-k3s1.32 4
   ```

   The node runs Kubernetes 1.32 and uses **containerd** (the engine inside
   Docker) to run containers. It has 4 CPUs to share out.

2. Write the desired state in `/lab/shop-deploy.yaml`:

   ```yaml
   apiVersion: apps/v1
   kind: Deployment
   metadata:
     name: shop
   spec:
     replicas: 1                 # desired number of copies
     selector:
       matchLabels:
         app: shop               # "the pods I own are the ones labelled app=shop"
     template:                   # the pod to stamp out, like a cookie cutter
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

3. Apply it and wait:

   ```
   $ kubectl apply -f shop-deploy.yaml
   deployment.apps/shop created
   $ kubectl rollout status deployment/shop --timeout=60s
   Waiting for deployment "shop" rollout to finish: 0 of 1 updated replicas are available...
   deployment "shop" successfully rolled out
   $ kubectl get rs,pods -l app=shop
   NAME                              DESIRED   CURRENT   READY   AGE
   replicaset.apps/shop-5798d55d58   1         1         1       2s
   NAME                        READY   STATUS    RESTARTS   AGE
   pod/shop-5798d55d58-4klst   1/1     Running   0          2s
   ```

   The Deployment made a **ReplicaSet** (`shop-5798d55d58`), and the
   ReplicaSet made the **pod** (`shop-5798d55d58-4klst`). The pod knows its
   owner:

   ```
   $ kubectl get pod shop-5798d55d58-4klst -o jsonpath='{.metadata.ownerReferences[0].kind}/{.metadata.ownerReferences[0].name}'
   ReplicaSet/shop-5798d55d58
   ```

### 6. Self-healing, proven by a pod name

The Deployment from section 5 is running. Now break something on purpose.

1. Kill the pod and look straight away:

   ```
   $ kubectl delete pod shop-5798d55d58-4klst
   pod "shop-5798d55d58-4klst" deleted
   $ kubectl get pods -l app=shop
   NAME                    READY   STATUS    RESTARTS   AGE
   shop-5798d55d58-wl8q4   1/1     Running   0          2s
   ```

   A **new name** (`...-wl8q4`) and an age of 2 seconds: not a restart of the
   old pod, a brand-new pod. The ReplicaSet's events tell the story:

   ```
   $ kubectl get events --field-selector involvedObject.kind=ReplicaSet -o custom-columns=REASON:.reason,MESSAGE:.message
   REASON             MESSAGE
   SuccessfulCreate   Created pod: shop-5798d55d58-4klst
   SuccessfulCreate   Created pod: shop-5798d55d58-wl8q4
   ```

2. Change the goal, not the pods: set `replicas: 3` in the file and apply it
   again.

   ```
   $ kubectl apply -f shop-deploy.yaml
   deployment.apps/shop configured
   $ kubectl get deploy shop
   NAME   READY   UP-TO-DATE   AVAILABLE   AGE
   shop   3/3     3            3           10s
   $ kubectl apply -f shop-deploy.yaml
   deployment.apps/shop unchanged
   ```

3. Compare with a bare pod made imperatively:

   ```
   $ kubectl run hello --image=nginx:1.27-alpine
   pod/hello created
   $ kubectl delete pod hello
   pod "hello" deleted
   $ kubectl get pod hello
   Error from server (NotFound): pods "hello" not found
   ```

   Nobody's desired state mentions `hello`, so no loop brings it back.

### 7. Kubernetes and the alternatives

1. **Docker Compose** is declarative too, but for **one machine**. No
   scheduling across servers, no moving containers off a dead host.
2. **Docker Swarm** turns several Docker hosts into a cluster with a
   Compose-like file. Simple, but a small ecosystem today.
3. **Nomad** (HashiCorp) is a simpler scheduler that also runs plain
   binaries and VMs. Some companies pick it to avoid Kubernetes complexity.
4. **Kubernetes** won the market: every cloud sells it, and the tooling
   (Helm, operators, service meshes, autoscalers) is built for it.
5. **Managed Kubernetes** (Amazon EKS, Google GKE, Azure AKS) means the cloud
   runs and upgrades the control plane; you pay for it and manage your apps and
   worker nodes. That is what most companies use in production.
6. **For learning**: **k3s** (one small binary, used in these labs), **kind**
   (Kubernetes in Docker containers, popular in CI) and **minikube** (a local
   VM or container). Same API, same `kubectl`, same YAML.

### 8. When NOT to use Kubernetes

Kubernetes costs time to learn and to run. One small app on one server is
often better served by Compose plus a backup plan. Interviewers like hearing
that you know the trade-off: reach for an orchestrator when you have several
services, several machines, frequent deploys or a need for automatic recovery.

## Do it
Open the lab. You will read your cluster's node facts into files, declare
Ravi's `shop` as a Deployment, delete its pod and catch the replacement by its
new name, scale it by editing one number in the YAML, and watch a bare pod
disappear for good.

## Check yourself
Take the quiz: the six jobs of an orchestrator, declarative vs imperative,
the reconcile loop, and Compose vs Kubernetes vs managed Kubernetes.

## Interview angle
Expect "why Kubernetes and not just Docker?" and "what does declarative mean?".
A strong answer is concrete: a server dies, `--restart always` dies with it,
and only a cluster-wide loop that compares desired and actual state can
reschedule the work. Name the six jobs (desired state, scheduling,
self-healing, rolling updates, service discovery, scaling), and show you know
when Kubernetes is overkill.
