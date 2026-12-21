### Q: What is the difference between resource requests and limits in Kubernetes?
**Mode:** no-ai

- A **request** is what the container is guaranteed and what the **scheduler**
  uses to place the pod: a node fits if `allocatable - sum(requests of pods
  already there)` covers it. Live usage does not matter for this.
- A **limit** is the maximum the container may use. The **kubelet** writes it
  into the container's cgroup and the **kernel** enforces it at run time.
- At the limit, CPU and memory behave differently: CPU over the limit is
  **throttled** (CFS quota, slower but alive); memory over the limit is
  **OOMKilled** (SIGKILL, exit code 137, then restart).
- A request may not be above its limit. Setting only a limit copies it into
  the request. Requests also decide the QoS class together with limits.

Example: `requests: {cpu: 250m, memory: 64Mi}`, `limits: {cpu: 500m, memory: 128Mi}`
books a quarter core and 64Mi, allows bursts up to half a core and 128Mi.

**Follow-ups:**
- Can the sum of limits on a node be above its capacity? (Yes, overcommit is allowed and common; the sum of requests cannot.)
- Why do some teams set no CPU limit? (Throttling adds latency even when the node has idle CPU; the request still protects the pod's share.)
- What does 250m mean? (250 millicores, a quarter of one CPU core.)

### Q: A pod keeps restarting. Walk me through how you find out it is OOMKilled and what you do about it.
**Mode:** no-ai

1. `kubectl get pod` shows RESTARTS climbing and STATUS flipping between
   `OOMKilled` and `CrashLoopBackOff`.
2. `kubectl describe pod <name>`: under the container, `Last State:
   Terminated, Reason: OOMKilled, Exit Code: 137`, and the `Limits:` block
   shows the memory limit. For scripts:
   `kubectl get pod <name> -o jsonpath='{.status.containerStatuses[0].lastState.terminated.reason}'`.
   I read `lastState` because during back-off the current `state` is "waiting".
3. Confirm it is the container limit, not node pressure: node-pressure
   eviction shows the pod `Failed` with `Reason: Evicted` and a message about
   the node, not `OOMKilled` on the container.
4. Find out why it needs that much: `kubectl top pod` over time, the app's own
   metrics, recent changes (bigger batch, leak, JVM/Go heap settings not
   matching the limit).
5. Fix the cause or size it: raise `limits.memory` above real peak (and the
   request to typical use), or make the app use less (stream the batch, cap
   heap). Apply, `kubectl rollout status`, and confirm 0 restarts.

**Follow-ups:**
- Why exit code 137? (128 + signal 9, SIGKILL.)
- Would raising the request alone help? (No, it is rejected if above the limit, and the limit is what the kernel enforces.)
- How long are the waits in CrashLoopBackOff? (10 s doubling to a 5-minute cap, reset after 10 minutes of running fine.)

### Q: Explain the three QoS classes and why they matter.
**Mode:** no-ai

- **Guaranteed**: every container has cpu and memory limits and requests
  equal to them. Least likely to be evicted.
- **Burstable**: some requests or limits set, but not Guaranteed.
- **BestEffort**: no requests or limits at all. First to be evicted.

They matter when the **node** runs out of memory or disk. The kubelet evicts
pods to protect the node: pods using more than they requested go first
(BestEffort always counts as "more"), ranked by priority and by how far over
they are. Guaranteed pods are never over their request, so they go last.
The class also sets the kernel OOM score adjustment, so under a true node OOM
the kernel prefers to kill BestEffort processes. For a database or the
payment service I would make it Guaranteed.

**Follow-ups:**
- Where do you read a pod's class? (`kubectl get pod x -o jsonpath='{.status.qosClass}'`.)
- Can you set the class directly? (No, it is computed from resources.)

### Q: A Deployment shows READY 3/5 and new pods never appear. No pod is Pending. What could it be?
**Mode:** no-ai

If no pod is even Pending, the pods were never created, so the problem is at
**admission**, not scheduling. The classic cause is a **ResourceQuota**:
`kubectl get events` shows `FailedCreate` on the ReplicaSet with
`exceeded quota: shop-quota, requested: pods=1, used: pods=4, limited: pods=4`.
`kubectl describe quota -n <ns>` shows Used vs Hard. Fixes: raise the quota
(a team decision), lower per-pod requests, or remove unused pods. Another
cause is a quota on cpu/memory while the pod template has no resources:
"must specify limits.cpu" (add resources or a LimitRange with defaults).
Compare with a Pending pod: that one exists, and its event is
`FailedScheduling: Insufficient cpu`.

**Follow-ups:**
- What does a LimitRange add to that picture? (Defaults so pods without resources pass the quota, plus min/max per container.)
- Is quota checked against live usage? (No, against the declared requests/limits of existing pods.)

### Q: An AI assistant suggests this to fix an OOMKilled worker. Review it.
**Mode:** ai-pair

```yaml
resources:
  requests:
    memory: 2Gi
  limits:
    memory: 512m
```

"Raising the request to 2Gi gives the worker more memory, so it will stop
crashing."

Problems:
1. `512m` is **0.512 bytes**, not 512 mebibytes. Lowercase `m` means milli.
   It must be `512Mi`.
2. The request is bigger than the limit, which the API server rejects
   ("must be less than or equal to memory limit").
3. The reasoning is wrong: the **limit** is what the kernel enforces; the
   request only books room on a node. More request without more limit changes
   nothing about the OOM kill.
4. 2Gi request for a worker that needs about 300 MB wastes node capacity and
   can leave the pod Pending on small nodes.

Fix, sized from measured usage (about 300 MB peak):

```yaml
resources:
  requests:
    memory: 384Mi
  limits:
    memory: 512Mi
```

Verify: `kubectl apply`, `kubectl rollout status deploy/orders`,
`kubectl get pod -l app=orders` shows RESTARTS 0 after a few minutes,
`kubectl logs` shows the batch loaded, and `kubectl top pod` stays below the
limit with margin.

**Follow-ups:**
- How would you catch the `512m` typo before it ships? (`kubectl apply --dry-run=server`, a policy check in CI, review.)
- When would you set requests equal to limits? (Steady services where predictability matters: Guaranteed QoS.)
