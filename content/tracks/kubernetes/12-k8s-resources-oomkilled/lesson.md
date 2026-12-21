---
id: k8s-resources-oomkilled
title: "Requests, limits and OOMKilled"
track: kubernetes
level: 2
minutes: 50
prerequisites: [k8s-pods]
skills: [k8s-requests-limits, k8s-oomkilled, k8s-qos-classes, k8s-resourcequota, k8s-limitrange, k8s-pending-insufficient]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A node is a real computer with a fixed amount of CPU and memory. Ten teams
share it. If one pod eats all the memory, every other pod on that node
suffers, and the Linux kernel starts killing processes. Kubernetes gives you
two numbers per container to stop that chaos: a **request** (what I need, so
please find me room) and a **limit** (the most I am ever allowed to use).
Get them wrong and you see the two most famous failures in Kubernetes
interviews: `OOMKilled` (exit code 137, the container used more memory than
its limit) and a pod stuck in `Pending` with `Insufficient cpu` (it asked for
more than any node has free). SRE and DevOps interviews ask you to explain
both, read them from `kubectl describe`, and fix them.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A node is a **shared kitchen** in a hostel. Each
cook (container) books part of the kitchen before they arrive. The
**booking** (request) says "I need 1 burner and 1 shelf of the fridge". The
hostel manager (the scheduler) only sends a cook to a kitchen that still has
that much **unbooked** space. Once inside, a **house rule** (limit) says
"never use more than 2 burners and 2 shelves". If a cook uses too many
burners, the warden makes them **wait their turn** (CPU throttling, slow but
alive). If a cook stuffs more food into the fridge than their shelves allow,
the warden **throws the cook out** on the spot (OOMKilled), and the hostel
lets them back in a bit later (restart), and throws them out again, and the
waits get longer (CrashLoopBackOff).

- node = the kitchen (fixed number of burners and fridge shelves)
- container = one cook
- `resources.requests` = the booking (what the cook is sure to get; used to pick a kitchen)
- `resources.limits` = the house rule (the most the cook may ever use)
- scheduler = the hostel manager (sends a cook only where the booking fits)
- cgroup = the warden inside the kitchen (the Linux kernel feature that enforces limits)
- CPU (`250m`) = burners; `1000m` = 1 full CPU core, `250m` = a quarter of a core
- memory (`128Mi`) = fridge shelves; `Mi` = mebibytes (1Mi = 1,048,576 bytes)
- CPU over the limit = cook must wait (throttled), never thrown out
- memory over the limit = cook thrown out (OOMKilled, exit code 137)
- QoS class = how polite the cook was when booking (decides who is thrown out first when the whole kitchen runs out of fridge)
- ResourceQuota = the total booking budget of one floor (namespace)
- LimitRange = the floor's default booking for cooks who forgot to book

The settings and what they do:

```
setting                 plain meaning                        what happens if you go past it
----------------------  -----------------------------------  -------------------------------------
requests.cpu: 250m      "keep 1/4 core free for me"          nothing: you may use MORE if it is idle
requests.memory: 64Mi   "keep 64Mi free for me"              nothing: you may use more (risky)
limits.cpu: 500m        "never more than 1/2 core"           THROTTLED: slowed down, keeps running
limits.memory: 128Mi    "never more than 128Mi"              OOMKilled: killed, exit 137, restarted
no requests, no limits  "I need nothing"                     BestEffort: first to die under pressure
request > free on node  booking does not fit anywhere        pod stays Pending (Insufficient cpu)

QoS class     rule                                            evicted when the node runs out
Guaranteed    every container: requests == limits (cpu+mem)   last
Burstable     some request or limit set, not Guaranteed        middle
BestEffort    no requests and no limits at all                 first
```

🎬 **What happens to the `orders` worker, step by step.** The worker loads a
300 MB batch into memory (`bytearray(300*1024*1024)`) but its limit is
`64Mi`. It runs in a Deployment, so restartPolicy is Always.

```
event                                     state after it
----------------------------------------  ------------------------------------------------
kubectl apply -f orders.yaml              Deployment orders, ReplicaSet orders-76c6..., 1 pod
                                          pod: Pending, requests cpu 100m, memory 64Mi
scheduler: does 100m / 64Mi fit on lab?   node lab: 4 CPU, ~16Gi; booked 200m / 140Mi -> fits
                                          pod: bound to node lab (event Scheduled)
kubelet starts container worker           cgroup memory limit = 67108864 bytes (64Mi)
round 1: python allocates 300 MB          usage hits 64Mi -> kernel OOM killer kills python
                                          state Terminated, reason OOMKilled, exit code 137
                                          RESTARTS 1, status shows OOMKilled
round 2: kubelet restarts it at once      same 300 MB, same 64Mi -> OOMKilled again
                                          RESTARTS 2
back-off: kubelet waits 10 s, then 20 s   status CrashLoopBackOff while it waits
round 3: restart after the wait           OOMKilled again, RESTARTS 3, lastState.reason OOMKilled
round 4, 5, ...                           waits 40 s, 80 s, 160 s, capped at 5 min; never ends
                                          (the loop does not stop by itself)

edit limit to 512Mi, kubectl apply        new ReplicaSet orders-5ffd..., new pod
                                          300 MB < 512Mi -> "batch loaded", Running, RESTARTS 0
old pod deleted by the rollout            loop finally stops: nothing left to restart
```

What if you leave the memory limit out completely? The worker is never
OOMKilled, but a leaking version keeps growing until the whole node runs out
of memory, and then the kubelet evicts innocent neighbours such as Ravi's
`shop` to save the node.

## Learn

### 1. Two numbers per resource: request and limit

Every container in a pod spec may have a `resources` block:

```yaml
resources:
  requests:
    cpu: 250m        # quarter of a core is reserved for me
    memory: 64Mi     # 64 mebibytes are reserved for me
  limits:
    cpu: 500m        # never more than half a core
    memory: 128Mi    # never more than 128 mebibytes
```

1. **Requests** are used **before** the pod runs, by the scheduler. The
   scheduler adds up the requests of all pods already on a node and only
   places a new pod where `free = allocatable - sum(requests)` is big enough.
   It does **not** look at how much the pods really use right now.
2. **Limits** are used **while** the pod runs, by the kubelet and the Linux
   kernel. The kubelet writes them into the container's **cgroup** (the
   kernel feature you met in the Docker track that caps a group of processes).
3. Units. CPU: `1` = one core, `500m` = 500 millicores = half a core,
   `250m` = a quarter. Memory: `Mi` and `Gi` are powers of two
   (`128Mi` = 134,217,728 bytes). `M` and `G` are powers of ten. Writing
   `128m` for memory means 0.128 **bytes**, a classic typo.
4. If you set only a limit, Kubernetes copies it into the request too. A
   pod with only `limits: {memory: 64Mi, cpu: 200m}` comes back as
   `{"limits":{"cpu":"200m","memory":"64Mi"},"requests":{"cpu":"200m","memory":"64Mi"}}`.
5. A request may never be bigger than its limit. The API server refuses it:
   `spec.containers[0].resources.requests: Invalid value: "512Mi": must be less than or equal to memory limit of 64Mi`.

### 2. What the kernel does at the limit

1. **CPU is compressible.** Over the CPU limit the kernel's CFS scheduler
   gives the container only `limit` worth of CPU time per 100 ms period
   (`500m` = 50 ms per 100 ms). The app is **throttled**: slower responses,
   higher latency, but no crash and no restart. On a normal node you see it
   in the container's cgroup file `cpu.stat` (`nr_throttled`,
   `throttled_time`) or in the metric `container_cpu_cfs_throttled_periods_total`.
   Honest note: in this lab sandbox k3s runs inside a container, and the
   nested cgroup records the limit but does not apply the CPU quota, so you
   will not see throttling here. Memory limits are enforced for real.
2. **Memory is not compressible.** The kernel cannot "slow down" memory. When
   the container's memory reaches the limit, the kernel's **OOM killer**
   (out of memory) kills a process in that cgroup with `SIGKILL`. A process
   killed by signal 9 exits with code `128 + 9 = 137`. The kubelet records
   `reason: OOMKilled`.

### 3. Worked example: Ravi's `shop` with requests and limits

1. Write `/lab/shop.yaml`:

   ```yaml
   apiVersion: apps/v1
   kind: Deployment
   metadata:
     name: shop
   spec:
     replicas: 1
     selector:
       matchLabels: {app: shop}
     template:
       metadata:
         labels: {app: shop}
       spec:
         containers:
         - name: web
           image: nginx:1.27-alpine
           resources:
             requests: {cpu: 250m, memory: 64Mi}
             limits: {cpu: 500m, memory: 128Mi}
   ```

2. Apply it and read the QoS class Kubernetes gave the pod:

   ```
   $ kubectl apply -f shop.yaml
   deployment.apps/shop created
   $ kubectl get pod -l app=shop -o custom-columns=NAME:.metadata.name,QOS:.status.qosClass
   NAME                    QOS
   shop-57ff46b8c4-cvsk8   Burstable
   ```

   Burstable, because requests and limits differ.

3. See what the node has booked. `kubectl describe node lab` ends with:

   ```
   Allocated resources:
     (Total limits may be over 100 percent, i.e., overcommitted.)
     Resource           Requests    Limits
     --------           --------    ------
     cpu                200m (5%)   0 (0%)
     memory             140Mi (0%)  170Mi (1%)
   ```

   (That snapshot is the fresh node before `shop`: the system pods already
   book 200m CPU.) "Overcommitted" is normal: limits may add up to more than
   the node has, because not every pod hits its limit at the same time.
   Requests can never add up to more than the node has.

### 4. Worked example: the `orders` worker gets OOMKilled

1. The worker needs 300 MB but has `limits.memory: 64Mi`:

   ```yaml
   containers:
   - name: worker
     image: python:3.12-alpine
     command: ["python", "-c", "import time; x=bytearray(300*1024*1024); print(\"batch loaded\", flush=True); time.sleep(3600)"]
     resources:
       requests: {cpu: 100m, memory: 64Mi}
       limits: {cpu: 200m, memory: 64Mi}
   ```

2. Watch it, one line every 8 seconds (real output):

   ```
   orders-76c6859554-vrf2s   0/1   OOMKilled          1 (7s ago)    8s
   orders-76c6859554-vrf2s   0/1   OOMKilled          2 (14s ago)   16s
   orders-76c6859554-vrf2s   0/1   CrashLoopBackOff   2 (18s ago)   32s
   orders-76c6859554-vrf2s   0/1   OOMKilled          3 (35s ago)   49s
   ```

3. Read the reason the proper way. `kubectl describe pod` shows the current
   and the previous run:

   ```
       State:          Terminated
         Reason:       OOMKilled
         Exit Code:    137
       Last State:     Terminated
         Reason:       OOMKilled
         Exit Code:    137
       Ready:          False
       Restart Count:  3
       Limits:
         cpu:     200m
         memory:  64Mi
   ```

   And the events only say it keeps failing:

   ```
   Warning  BackOff    5s (x4 over 46s)  kubelet  Back-off restarting failed container worker in pod ...
   ```

4. The one-line version for scripts and checks. While the container waits in
   CrashLoopBackOff, `state` is "waiting", so read `lastState`:

   ```
   $ kubectl get pod -l app=orders -o jsonpath='{.items[0].status.containerStatuses[0].lastState.terminated.reason} {.items[0].status.containerStatuses[0].lastState.terminated.exitCode}'
   OOMKilled 137
   ```

5. Fix: give it a limit above what it really uses, then apply:

   ```
   $ kubectl apply -f orders.yaml     # limits.memory: 512Mi
   $ kubectl get pod -l app=orders
   NAME                      READY   STATUS      RESTARTS   AGE
   orders-5ffdb98957-272nb   1/1     Running     0          2s
   orders-76c6859554-vrf2s   0/1     OOMKilled   3          57s
   $ kubectl logs deploy/orders
   batch loaded
   ```

   In real life, first ask **why** it needs so much: a memory leak or an
   unbounded batch should be fixed in code. Raising the limit forever just
   moves the crash.

### 5. QoS classes and eviction order

Kubernetes sorts every pod into a **Quality of Service** class from its
resources. You never set the class directly.

1. **Guaranteed**: every container has CPU and memory limits, and requests
   equal limits. Example: Anu's `notes` API with `cpu 250m / memory 128Mi`
   for both.
2. **Burstable**: at least one request or limit is set, but not Guaranteed
   (our `shop`, our `orders`).
3. **BestEffort**: no requests and no limits anywhere. In a fresh k3s cluster
   `traefik` and `local-path-provisioner` are BestEffort.

When the whole **node** runs low on memory (not one container hitting its own
limit), the kubelet **evicts** pods to save the node. Pods using more memory than
they requested go first (BestEffort pods requested nothing, so any use is
"above"), ranked by priority and by how far above their request they are.
Guaranteed pods never use more than they requested, so they go last. An evicted pod shows `Status: Failed, Reason: Evicted`, and its
controller creates a replacement elsewhere.

### 6. A request too big: Pending forever

1. A report pod asks for 8 CPUs on a 4-CPU node:

   ```yaml
   resources:
     requests: {cpu: "8", memory: 64Mi}
   ```

2. It never starts:

   ```
   $ kubectl get pod big
   NAME   READY   STATUS    RESTARTS   AGE
   big    0/1     Pending   0          5s
   $ kubectl describe pod big | sed -n '/Events:/,$p'
   Warning  FailedScheduling  5s  default-scheduler  0/1 nodes are available: 1 Insufficient cpu. preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.
   ```

3. Read it like this: "0 of 1 nodes fit; on 1 node the CPU was the problem;
   kicking out lower-priority pods would not help either". Fix by lowering the
   request, adding a bigger node, or freeing booked room. `Insufficient memory`
   works the same way.

### 7. Rules for a whole namespace: ResourceQuota and LimitRange

1. A **ResourceQuota** caps the sum for one namespace:

   ```yaml
   apiVersion: v1
   kind: ResourceQuota
   metadata:
     name: shop-quota
     namespace: team-shop
   spec:
     hard:
       pods: "4"
       requests.cpu: "1"
       requests.memory: 512Mi
       limits.cpu: "2"
       limits.memory: 1Gi
   ```

2. The quota is checked when the pod is **created**, by the API server. A pod
   that would go over is rejected right away; it never exists, so it is never
   Pending:

   ```
   $ kubectl apply -f fat.yaml          # requests.cpu: 1500m
   Error from server (Forbidden): error when creating "fat.yaml": pods "fat" is forbidden: exceeded quota: shop-quota, requested: requests.cpu=1500m, used: requests.cpu=0, limited: requests.cpu=1
   ```

3. With a CPU/memory quota, a pod with **no** resources is rejected too:

   ```
   $ kubectl -n team-shop run naked --image=nginx:1.27-alpine
   Error from server (Forbidden): pods "naked" is forbidden: failed quota: shop-quota: must specify limits.cpu for: naked; limits.memory for: naked; requests.cpu for: naked; requests.memory for: naked
   ```

4. A **LimitRange** fills in defaults (and can set a min/max) per container:

   ```yaml
   apiVersion: v1
   kind: LimitRange
   metadata:
     name: shop-defaults
     namespace: team-shop
   spec:
     limits:
     - type: Container
       defaultRequest: {cpu: 100m, memory: 64Mi}
       default: {cpu: 250m, memory: 128Mi}
       max: {cpu: "1", memory: 256Mi}
   ```

   Now the same `kubectl run naked` is admitted, with the defaults written
   into its spec:

   ```
   $ kubectl -n team-shop get pod naked -o jsonpath='{.spec.containers[0].resources}'
   {"limits":{"cpu":"250m","memory":"128Mi"},"requests":{"cpu":"100m","memory":"64Mi"}}
   ```

5. A Deployment that hits a quota does not fail loudly. Its ReplicaSet just
   cannot create the extra pods. With `pods: "4"` and one pod already there,
   `--replicas=5` gives:

   ```
   NAME                   READY   UP-TO-DATE   AVAILABLE
   deployment.apps/shop   3/5     3            3
   Warning  FailedCreate  replicaset/shop-74dc89d55f  Error creating: pods "shop-74dc89d55f-sphpg" is forbidden: exceeded quota: shop-quota, requested: pods=1, used: pods=4, limited: pods=4
   ```

   So when a Deployment is stuck below its count, look at `kubectl get events`
   for `FailedCreate`.

### 8. How to pick the numbers

1. Measure first: `kubectl top pod` (needs metrics-server) over a normal day.
2. Memory request = typical usage; memory limit = peak plus a safety margin
   (often equal to the request for steady apps, which makes them safer).
3. CPU request = typical usage. Many teams leave out the CPU limit for
   latency-sensitive services, because throttling hurts more than sharing.
4. Always set a memory limit. One leaking pod without it can push the whole
   node into eviction.

## Do it
Open the lab. You will give Ravi's `shop` requests and limits, deploy the
`orders` worker and diagnose its OOMKilled crash loop from `lastState`, fix
it, build a Guaranteed and a BestEffort pod, watch an oversized pod stay
Pending with a `FailedScheduling` event, and make a ResourceQuota reject a pod
in the `team-shop` namespace while a LimitRange fills in defaults.

## Check yourself
Take the quiz: requests vs limits, what 137 means, CPU vs memory at the limit,
the three QoS classes, why a pod is Pending vs rejected, and what a LimitRange
adds.

## Interview angle
"A pod keeps restarting, what do you do?" is a top SRE question. Interviewers
want: `kubectl describe pod` / `lastState.terminated.reason`, recognising
`OOMKilled` + exit 137, knowing the limit (not the request) is what kills,
checking real usage before raising it, and the difference from node-pressure
eviction. Also expect "requests vs limits", "what are QoS classes", "why is my
pod Pending" (`Insufficient cpu`) and "how do you stop one team from using the
whole cluster" (ResourceQuota + LimitRange).
