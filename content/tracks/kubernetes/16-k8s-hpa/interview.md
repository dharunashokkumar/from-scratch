### Q: How does the HorizontalPodAutoscaler decide how many pods to run? Walk me through an example.
**Mode:** no-ai

Every 15 seconds the HPA controller:
1. Reads the current CPU (or memory, or a custom metric) of every pod of the
   target from the Metrics API, which metrics-server fills from the kubelets.
2. For a `Utilization` target, divides usage by the pods' **requests** and
   averages: 3 pods using 180m, 150m, 210m with request 100m = 180% average.
3. Computes `desired = ceil(current x currentMetric / target)`:
   `ceil(3 x 180/50) = ceil(10.8) = 11`.
4. Skips the change if the ratio is within the 10% tolerance.
5. Clamps to `minReplicas..maxReplicas` (max 6 -> 6, ScalingLimited),
   applies scale-up policies (at most +100% or +4 pods per 15 s by default) and
   the scale-down stabilization window (300 s), then writes the replica count.

With several metrics it computes a desired count for each and takes the largest.

**Follow-ups:**
- Why is utilization relative to requests and not limits? (Requests are what the scheduler reserved; they define "normal" for the pod.)
- What happens to pods that are not Ready yet? (They are treated conservatively: pods still starting or with missing metrics count as 0% when the HPA wants to scale up and as 100% when it wants to scale down, so a slow start does not cause extra scaling.)
- What if requests are set much too low? (Utilization looks huge, the HPA scales to max even with little load.)

### Q: An HPA shows TARGETS <unknown>. How do you debug it?
**Mode:** no-ai

1. `kubectl describe hpa x`: read the ScalingActive condition and events.
2. `missing request for cpu in container ...`: add a CPU request to **every**
   container in the pod template (sidecars too).
3. `unable to get metrics ... no metrics returned`: check `kubectl top pods`;
   if it fails, metrics-server is down (`kubectl -n kube-system get deploy
   metrics-server`, `kubectl get apiservice v1beta1.metrics.k8s.io`).
4. `did not receive metrics for targeted pods`: pods are new or not Ready;
   wait 30-60 s, or fix readiness.
5. `scaleTargetRef` points at a name or kind that does not exist.

**Follow-ups:**
- Can the HPA scale on memory? (Yes, `name: memory`, but memory rarely drops after load, so it scales up and never down for many apps.)
- What if two HPAs target the same Deployment? (They fight; only one HPA per target.)

### Q: HPA, VPA and cluster autoscaler: what does each one change?
**Mode:** no-ai

- **HPA**: the number of pods (replicas). Good for stateless services.
- **VPA**: the requests (and limits) of each pod, by evicting and recreating
  pods with new values. Good for right-sizing; do not combine it with an HPA
  that uses the same CPU/memory metric.
- **Cluster autoscaler / Karpenter**: the number of nodes. Adds a node when
  pods are Pending for lack of room; removes underused nodes.

They work together: the HPA asks for 10 pods, 3 are Pending, the cluster
autoscaler adds a node, the pods start. KEDA adds event-based scaling (queue
length, Kafka lag) and scale-to-zero.

**Follow-ups:**
- Why might scaling pods not fix slowness? (The bottleneck is the database or another dependency; more pods can make it worse.)
- How fast can you really scale? (HPA sync 15 s + metrics delay + pod start + maybe a new node, often minutes.)

### Q: An AI assistant suggested this HPA for the orders API. Review it.
**Mode:** ai-pair

```yaml
apiVersion: autoscaling/v1
kind: HorizontalPodAutoscaler
metadata:
  name: orders
spec:
  scaleTargetRef:
    kind: Deployment
    name: order
  minReplicas: 1
  maxReplicas: 100
  targetCPUUtilizationPercentage: 50
```

and the Deployment's container has no `resources:` block.

Problems:
1. `scaleTargetRef` has no `apiVersion: apps/v1` and the name is `order`,
   not `orders`: the HPA cannot find its target (`FailedGetScale`).
2. The container has **no CPU request**, so even with the right name the HPA
   shows `<unknown>` and never scales.
3. `autoscaling/v1` only supports CPU; prefer `autoscaling/v2` (metrics list,
   `behavior`).
4. `minReplicas: 1` for a production API means no redundancy at night; 2 or 3
   is safer. `maxReplicas: 100` with no thought about node capacity or the
   database connection limit can melt the database.
5. If orders is a queue worker, CPU may be the wrong signal; scale on queue
   depth (external metric, or KEDA).

Fixed:

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: orders
spec:
  scaleTargetRef: {apiVersion: apps/v1, kind: Deployment, name: orders}
  minReplicas: 2
  maxReplicas: 10
  metrics:
  - type: Resource
    resource: {name: cpu, target: {type: Utilization, averageUtilization: 60}}
```

plus `resources.requests.cpu` on every container. How I verify: `kubectl
describe hpa orders` shows ScalingActive True / ValidMetricFound, `kubectl get
hpa` shows a real percentage, and a short load test shows REPLICAS rising and,
5 minutes after the load stops, falling.

**Follow-ups:**
- How do you pick the target percentage? (Leave headroom for spikes while new pods start: 50-70% is common; load-test to confirm.)
- What would you put in `behavior` for spiky traffic? (Longer scale-down window, scale down at most 1 pod per minute.)
