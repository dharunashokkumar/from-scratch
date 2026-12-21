---
id: k8s-scheduling
title: "Steering the scheduler: affinity, taints, cordon"
track: kubernetes
level: 2
minutes: 55
prerequisites: [k8s-deployments-replicasets]
skills: [k8s-scheduler, k8s-node-selector, k8s-affinity, k8s-taints-tolerations, k8s-cordon-drain, k8s-topology-spread]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every new pod starts with no node. A program called the **scheduler** picks
one. Most of the time you let it choose, but real clusters need rules: keep
the 3 `shop` replicas on different machines so one dead server does not take
the shop down, run the database only on SSD nodes, keep ordinary pods off
expensive GPU nodes, and empty a node safely before patching it. When those
rules are wrong you get the classic "my pod is Pending" ticket, and the answer
is always in one line of the scheduler's event. Interviews ask: "how do you
spread replicas across zones?", "taints vs node affinity?", "what does
`kubectl drain` do?".

Honest note: the lab cluster has **one** node, named `lab`. You cannot see
pods land on different machines here. Instead you will see the most useful
thing in real life: the exact Pending message each rule produces when it
cannot be met, and how to fix it.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The scheduler is a **wedding planner seating
guests** (pods) at **tables** (nodes). For every new guest it does two
rounds. **Round 1, filter:** cross out every table the guest cannot sit at:
the table is full (not enough CPU/memory left), the guest needs a table
"near the window" and this one is not (nodeSelector, node affinity), the
table has a sign "family of the bride only" and the guest has no invitation
for it (taint without toleration), the guest must not sit with their ex who
is already there (anti-affinity), the table is closed for cleaning (cordon).
**Round 2, score:** among the tables left, give points (fewer people
already, "would like to sit near friends", spread families evenly) and seat
the guest at the best one. If round 1 crosses out every table, the guest
waits in the hall (Pending) and the planner writes why on a note
(FailedScheduling event).

- scheduler = the wedding planner (kube-scheduler, picks a node for each new pod)
- node = a table; node label = a description on the table ("window", `disk=ssd`)
- filter = round 1, remove tables that break a hard rule
- score = round 2, rank the remaining tables by soft preferences
- binding = writing the table number on the guest's card (`spec.nodeName`)
- nodeSelector = "only tables marked window" (hard, exact label match)
- node affinity = the same with more words (In, NotIn, Exists; required or preferred)
- pod affinity = "seat me with my friend" (near pods with some label)
- pod anti-affinity = "never seat me with X" (away from pods with some label)
- topologyKey = what "same place" means (same node, same zone)
- taint = a sign on the table that repels guests (on the node)
- toleration = the invitation that lets a guest ignore that sign (on the pod)
- cordon = "table closed, no new guests" (people already sitting stay)
- drain = cordon + politely ask everyone seated to move (evict pods)
- Pending = guest waiting in the hall; the note says why

The rules and how hard they are:

```
rule                                   lives on  hard or soft          if nothing matches
-------------------------------------  --------  --------------------  ---------------------------------
nodeSelector: {disk: ssd}              pod       hard (filter)         Pending: didn't match Pod's node
                                                                       affinity/selector
nodeAffinity required...               pod       hard (filter)         same message
nodeAffinity preferred... weight 1-100 pod       soft (score)          runs anyway, best effort
podAffinity required                   pod       hard                  Pending: didn't match pod affinity
podAntiAffinity required               pod       hard                  Pending: didn't match pod
                                                                       anti-affinity rules
podAntiAffinity preferred              pod       soft                  runs anyway, packed together
taint effect NoSchedule                node      hard for NEW pods     Pending: had untolerated taint
taint effect PreferNoSchedule          node      soft                  runs there if nothing else fits
taint effect NoExecute                 node      hard + EVICTS running pods without toleration
cordon (spec.unschedulable)            node      hard for NEW pods     Pending: node(s) were unschedulable
topologySpreadConstraints DoNotSchedule pod      hard                  Pending: didn't match pod topology
                                                                       spread constraints
topologySpreadConstraints ScheduleAnyway pod     soft                  runs, skew allowed
```

🎬 **What the scheduler does with Ravi's 2 `shop` replicas, step by step.**
Deployment `shop`, 2 replicas, **required** anti-affinity "no two app=shop on
the same `kubernetes.io/hostname`", one node `lab`.

```
event                                     state after it
----------------------------------------  ------------------------------------------------
kubectl apply -f shop.yaml                ReplicaSet shop-5949c6855 wants 2 pods
                                          pod A: Pending (no node), pod B: Pending (no node)
scheduler, pod A, round 1 filter          lab: resources ok, no taint, no other app=shop
                                          pod on lab -> lab passes. Candidates: [lab]
scheduler, pod A, round 2 score           only lab -> pick lab
bind pod A -> lab                         pod A: nodeName=lab, kubelet starts nginx, Running
scheduler, pod B, round 1 filter          lab already runs pod A (app=shop, same hostname)
                                          -> lab crossed out. Candidates: []
                                          (round 2 skipped: nothing to score)
preemption check                          would evicting lower-priority pods help? no
                                          -> event FailedScheduling: "0/1 nodes are
                                          available: 1 node(s) didn't match pod
                                          anti-affinity rules"
pod B                                     Pending, NODE <none>, retried when the cluster
                                          changes (new node, pod deleted, label added)
retry, retry, ...                         same answer every time; the loop only stops when
                                          a second node joins or the rule changes
change to preferred, recreate             round 1: anti-affinity is no longer a filter
                                          round 2: lab loses points (shop already there) but
                                          is still the only table -> pod B bound to lab
                                          both pods Running on lab
```

What if you switch the rule from required to preferred with a normal rolling
update instead of recreating? The old pod A still carries the **required**
rule, so it keeps every new `app=shop` pod off its node ("didn't satisfy
existing pods anti-affinity rules"), and the rollout hangs half done.

## Learn

### 1. How the scheduler decides

1. A new pod has no `spec.nodeName`. The scheduler watches for such pods.
2. **Filter**: for each node, run the hard checks: enough unrequested CPU and
   memory, nodeSelector and required node affinity, taints vs tolerations,
   required pod (anti-)affinity, hard topology spread, node not cordoned,
   free host ports.
3. **Score**: rank the survivors with the soft rules: preferred affinities
   (by weight), spreading, balanced resource use, image already present.
4. **Bind**: write the winner into `spec.nodeName`. The kubelet on that node
   sees it and starts the containers.
5. No survivor: the pod stays `Pending` and gets a `FailedScheduling` event.
   The message counts the reasons per node, for example
   `0/1 nodes are available: 1 node(s) had untolerated taint {dedicated: payments}`.
   Read it with `kubectl describe pod`, or as one line:

   ```
   kubectl get pod <name> -o jsonpath='{.status.conditions[?(@.type=="PodScheduled")].message}'
   ```

Scheduling happens **once**. Rules named `...IgnoredDuringExecution` are not
re-checked for running pods. Real proof: removing the `disk` label from the
node did not stop the running `notes` pod.

### 2. nodeSelector and node affinity

Labels describe nodes: `kubectl get nodes --show-labels`. Built-ins include
`kubernetes.io/hostname=lab`, `kubernetes.io/os=linux`, and on clouds
`topology.kubernetes.io/zone`. You add your own: `kubectl label node lab disk=ssd`.

1. **nodeSelector**: exact match, all labels must be present.

   ```yaml
   spec:
     nodeSelector:
       disk: ssd
   ```

   Before the label exists (real output):

   ```
   NAME                    READY   STATUS    RESTARTS   AGE
   notes-d6d98f547-7krms   0/1     Pending   0          5s
   0/1 nodes are available: 1 node(s) didn't match Pod's node affinity/selector. preemption: 0/1 nodes are available: 1 Preemption is not helpful for scheduling.
   $ kubectl label node lab disk=ssd
   node/lab labeled
   $ kubectl get nodes -L disk
   NAME   STATUS   ROLES                  AGE     VERSION        DISK
   lab    Ready    control-plane,master   5m26s   v1.32.9+k3s1   ssd
   ```

   and the pod goes Running a few seconds later.

2. **Node affinity**: the long form with operators (`In`, `NotIn`, `Exists`,
   `DoesNotExist`, `Gt`, `Lt`) and a soft variant:

   ```yaml
   spec:
     affinity:
       nodeAffinity:
         requiredDuringSchedulingIgnoredDuringExecution:
           nodeSelectorTerms:
           - matchExpressions:
             - key: disk
               operator: In
               values: ["ssd", "nvme"]
         preferredDuringSchedulingIgnoredDuringExecution:
         - weight: 50
           preference:
             matchExpressions:
             - key: topology.kubernetes.io/zone
               operator: In
               values: ["zone-a"]
   ```

   Required: "SSD or NVMe, or do not run". Preferred: "zone-a gets 50 extra
   points". With the node labelled `disk=nvme` and no zone label, this pod ran
   on `lab`: the hard part matched, the soft part just gave no bonus.

### 3. Pod affinity and anti-affinity

These look at **other pods**, not node labels. `topologyKey` says what "same
place" means: `kubernetes.io/hostname` = same node,
`topology.kubernetes.io/zone` = same zone.

1. **Anti-affinity** spreads replicas so one node failure cannot kill them all:

   ```yaml
   affinity:
     podAntiAffinity:
       requiredDuringSchedulingIgnoredDuringExecution:
       - labelSelector:
           matchLabels: {app: shop}
         topologyKey: kubernetes.io/hostname
   ```

   On our one node the second replica can never fit (real output):

   ```
   shop-5949c6855-hgzp4   0/1   Pending   0   10s   <none>       <none>
   shop-5949c6855-p4xpk   1/1   Running   0   10s   10.42.0.19   lab
   Warning  FailedScheduling  default-scheduler  0/1 nodes are available: 1 node(s) didn't match pod anti-affinity rules. preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.
   ```

   On a real 3-node cluster this is exactly what you want for 3 replicas. With
   5 replicas on 3 nodes, 2 would stay Pending, so most teams use the
   **preferred** form (`weight: 100` + `podAffinityTerm`) or topology spread.

2. Required rules are **symmetric** for anti-affinity: a running pod with a
   required anti-affinity also keeps new matching pods away. Switching the
   Deployment to preferred with a rolling update left the new pod Pending:
   `0/1 nodes are available: 1 node(s) didn't satisfy existing pods anti-affinity rules`.
   Deleting and recreating (or a `Recreate` strategy) fixed it.

3. **Pod affinity** pulls pods together, for example a cache next to Anu's
   `notes` API. With no `app=notes` pod anywhere it stays Pending with
   `didn't match pod affinity rules`; it ran as soon as a notes pod existed.

### 4. Taints and tolerations

A **taint** on a node repels pods; a **toleration** on a pod lets it ignore
one taint. A toleration **allows** a node; it does not **attract** the pod
there. To dedicate nodes you combine a taint (keep others out) with node
affinity (pull your pods in).

1. Taint the node:

   ```
   $ kubectl taint nodes lab dedicated=payments:NoSchedule
   node/lab tainted
   $ kubectl describe node lab | grep Taints
   Taints:             dedicated=payments:NoSchedule
   ```

2. A new `orders` pod without a toleration (real message):

   ```
   0/1 nodes are available: 1 node(s) had untolerated taint {dedicated: payments}. preemption: 0/1 nodes are available: 1 Preemption is not helpful for scheduling.
   ```

   The `shop` pods that were already running stayed Running: NoSchedule only
   affects new pods.

3. Add the toleration to the pod template:

   ```yaml
   spec:
     tolerations:
     - key: dedicated
       operator: Equal
       value: payments
       effect: NoSchedule
   ```

   `operator: Exists` (no value) tolerates any value of that key.

4. Remove the taint with a trailing minus:
   `kubectl taint nodes lab dedicated=payments:NoSchedule-`.

5. **NoExecute** also evicts running pods that do not tolerate it.
   `tolerationSeconds` lets a pod stay a while. Real run: pod `plain` (no
   toleration) went Terminating at once; pod `patient` with
   `tolerationSeconds: 20` kept Running and was removed about 20 s later
   (`TaintManagerEviction: Marking for deletion Pod default/patient`).
   Kubernetes itself uses NoExecute taints such as
   `node.kubernetes.io/not-ready` and `node.kubernetes.io/unreachable`; every
   pod gets an automatic 300 s toleration for them, which is why pods move
   about 5 minutes after a node dies.

### 5. Cordon and drain

1. `kubectl cordon lab` marks the node unschedulable (it adds the taint
   `node.kubernetes.io/unschedulable:NoSchedule`). Running pods stay; new ones
   wait:

   ```
   $ kubectl get nodes
   NAME   STATUS                     ROLES                  AGE     VERSION
   lab    Ready,SchedulingDisabled   control-plane,master   5m33s   v1.32.9+k3s1
   0/1 nodes are available: 1 node(s) were unschedulable. preemption: 0/1 nodes are available: 1 Preemption is not helpful for scheduling.
   ```

2. `kubectl drain lab --ignore-daemonsets --delete-emptydir-data` = cordon +
   evict every pod (respecting PodDisruptionBudgets). DaemonSet pods are
   skipped; emptyDir data is lost, hence the flag. Before patching a node:
   drain, patch, reboot, `kubectl uncordon`.
3. On one node, drain is an outage. Real output: it evicted CoreDNS, Traefik,
   metrics-server and every app pod, and all of them went Pending with
   nowhere to go until `kubectl uncordon lab`. That is why production
   clusters keep spare capacity and PodDisruptionBudgets.

### 6. Topology spread constraints

The modern way to spread evenly:

```yaml
topologySpreadConstraints:
- maxSkew: 1
  topologyKey: topology.kubernetes.io/zone
  whenUnsatisfiable: DoNotSchedule
  labelSelector:
    matchLabels: {app: shop}
```

"The count of app=shop pods per zone may differ by at most 1." Nodes without
the `topologyKey` label do not count as a place. Real output before the node
had a zone label:
`0/1 nodes are available: 1 node(s) didn't match pod topology spread constraints (missing required label)`.
After `kubectl label node lab topology.kubernetes.io/zone=zone-a`, all 3
replicas ran: one zone, so the skew is 0. Use `ScheduleAnyway` to make it soft.

### 7. Priority and preemption, briefly

A **PriorityClass** gives pods a number. When a high-priority pod does not
fit, the scheduler may **preempt** (evict) lower-priority pods to make room.

```yaml
apiVersion: scheduling.k8s.io/v1
kind: PriorityClass
metadata:
  name: shop-critical
value: 100000
description: "Customer-facing shop pods"
```

Real run on the 4-CPU node: `orders-report` (class `batch-low`, value 100,
requests 3 CPU) was running; `shop-checkout` (class `shop-critical`, requests
3 CPU) arrived. The report got `Preempted by pod ... on node lab`, the
checkout pod showed `NOMINATED NODE lab`, waited for the report's 30 s
termination grace period, then ran. k3s already has `system-cluster-critical`
and `system-node-critical` for its own components.

## Do it
Open the lab. On the single node `lab` you will watch required anti-affinity
leave a replica Pending and switch to preferred, taint the node and fix
`orders` with a toleration, pin `notes` with a nodeSelector and label the
node, and cordon/uncordon during a scale-up. Each time you save the
scheduler's exact reason.

## Check yourself
Take the quiz: filter vs score, nodeSelector vs node affinity, taints vs
tolerations, NoSchedule vs NoExecute, cordon vs drain, required vs preferred,
and reading a FailedScheduling message.

## Interview angle
Expect "a pod is Pending, how do you debug it?" (describe, read the
FailedScheduling counts per reason), "how do you keep replicas on different
nodes or zones?" (anti-affinity or topology spread), "taint vs node affinity
for dedicated nodes?" (both: taint keeps others out, affinity pulls yours
in), and "walk me through node maintenance" (cordon, drain with PDBs, patch,
uncordon).
