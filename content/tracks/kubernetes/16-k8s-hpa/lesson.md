---
id: k8s-hpa
title: Autoscaling with the HorizontalPodAutoscaler
track: kubernetes
level: 2
minutes: 45
prerequisites: [k8s-resources-oomkilled]
skills: [hpa, metrics-server, kubectl-top, autoscaling-formula, cpu-requests]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Anu's `notes` API is quiet at night and busy at 9 am when every student opens
their notes. With a fixed `replicas: 1` it is slow every morning. With a fixed
`replicas: 10` you pay for 9 idle pods all night. The
**HorizontalPodAutoscaler (HPA)** watches how hard the pods work and changes
`replicas` for you: more pods under load, fewer when it is quiet.

It is one of the most asked Kubernetes topics, because it mixes three ideas
people often get wrong: where the numbers come from (**metrics-server**), what
"50% CPU" is a percentage **of** (the **request**, not the node), and the
**formula** the controller uses. A wrong answer here ("the HPA scales when the
node is 50% busy") is an instant red flag. A right answer with the formula and
a worked example is an instant green one.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A **supermarket** with checkout counters. Each
cashier is a pod. The **floor manager** (the HPA) walks past every 15 seconds,
looks at a **clipboard** filled in by a **helper who counts how busy each
cashier is** (metrics-server), and decides how many counters to open.

The manager's rule is written on the clipboard: "each cashier should be busy
**50% of their normal shift workload**". The "normal workload" is what each
cashier **booked** when they were hired: their **request**. A cashier who
booked 100 customers an hour and is serving 150 is at 150%.

- HPA = the floor manager (a control loop that edits `replicas`)
- metrics-server = the helper with the clipboard (collects CPU and memory per pod every 15 s)
- `kubectl top` = reading the clipboard yourself
- pod = one cashier at one counter
- CPU request (`100m`) = the cashier's booked workload (the 100% mark)
- target `averageUtilization: 50` = "keep everyone at about half their booked workload"
- current utilization = actual work / booked work, averaged over all cashiers
- `minReplicas` / `maxReplicas` = the store never has fewer than 1 or more than 4 counters open
- scaleTargetRef = which group of cashiers the manager controls (the Deployment `notes`)
- stabilization window = "wait 5 minutes of calm before closing a counter" (no flapping)
- no request = a cashier with no booked workload: "busy 150 of ... nothing?" The manager cannot compute a percentage and writes `<unknown>`

The formula and its knobs:

```
desiredReplicas = ceil( currentReplicas x currentUtilization / targetUtilization )

knob                                    meaning                               default
--------------------------------------  ------------------------------------  ---------------
minReplicas / maxReplicas               hard floor and ceiling                min 1, max required
target.averageUtilization               % of the pods' CPU REQUEST            (you choose, e.g. 50)
target.averageValue                     absolute, e.g. 200m per pod           (alternative)
sync period                             how often the HPA re-computes         15 s
tolerance                               ignore changes within +-10%           0.1
behavior.scaleUp.stabilizationWindow    how long to look back before up       0 s (react fast)
behavior.scaleDown.stabilizationWindow  how long to look back before down     300 s (wait 5 min)
scaleUp policies                        max growth per 15 s                   +100% or +4 pods
```

🎬 **What the HPA does, step by step.** Deployment `notes`, CPU request
`100m` per pod, HPA min 1, max 4, target 50%. Every round below is one 15 s
sync. "CPU" is the average per pod as metrics-server reports it.

```
round / event                         numbers                                    result
------------------------------------  -----------------------------------------  -----------------------
HPA created, pod brand new            no metrics yet                             TARGETS <unknown>/50%,
                                                                                 replicas stay 1
round 1 (metrics arrive)              1 pod, 1m of 100m = 1%                     ceil(1 x 1/50) = 1
                                                                                 -> stay at 1
load starts (busybox wget loop)
round 2                               1 pod, 180m of 100m = 180%                 ceil(1 x 180/50) = ceil(3.6) = 4
                                                                                 -> scale to 4 (allowed: +4 pods)
4 pods start, load is shared          new pods have no metrics for ~30 s         HPA waits, keeps 4
round 3                               4 pods, 45m each = 45%                     45/50 = 0.90, within 10%
                                                                                 tolerance -> stay at 4
load grows                            4 pods, 70m each = 70%                     ceil(4 x 70/50) = ceil(5.6) = 6
round 4                                                                          capped by maxReplicas -> 4
                                                                                 condition ScalingLimited
                                                                                 TooManyReplicas
load stops
round 5                               4 pods, 1m each = 1%                       ceil(4 x 1/50) = 1, BUT the
                                                                                 highest recommendation in the
                                                                                 last 300 s is 4 -> stay at 4
rounds 6 ... ~24 (5 minutes)          still 1% each                              still 4 (stabilization window)
round ~25                             5 min of recommendations all say 1         scale to 1
round 26                              1 pod, 1%                                  ceil(1 x 1/50) = 1 -> stay,
                                                                                 loop rests until load returns
```

Without a CPU request on the container, the HPA cannot compute
"1m of what?", shows `cpu: <unknown>/50%` with `FailedGetResourceMetric:
missing request for cpu`, and never scales, no matter how busy the pods are.

## Learn

### 1. Where the numbers come from: metrics-server and kubectl top

The kubelet on every node measures each container's CPU and memory (through
cAdvisor). **metrics-server** collects those numbers from every kubelet, by
default every 15 seconds in k3s (`--metric-resolution=15s`), and serves them
through the **Metrics API** (`metrics.k8s.io`). It keeps only the latest value;
it is not Prometheus and has no history.

`kubectl top` reads that API:

```
$ kubectl top node
NAME   CPU(cores)   CPU(%)   MEMORY(bytes)   MEMORY(%)
lab    139m         3%       823Mi           5%
$ kubectl top pods -l app=notes
NAME                     CPU(cores)   MEMORY(bytes)
notes-5854487668-598pp   212m         12Mi
notes-5854487668-gt6d6   213m         13Mi
notes-5854487668-hx4pq   187m         12Mi
notes-5854487668-sv47z   191m         11Mi
```

`m` means millicores: `1000m` = one full CPU core, `100m` = one tenth.
The raw API answer for one pod looks like this (CPU in nanocores):

```
$ kubectl get --raw /apis/metrics.k8s.io/v1beta1/namespaces/default/pods/notes-5854487668-598pp
  "window": "25.686s",
  "containers": [ { "name": "api", "usage": { "cpu": "152662n", "memory": "19388Ki" } } ]
```

If `kubectl top` says `error: Metrics API not available`, metrics-server is
not installed or not ready, and every resource-based HPA shows `<unknown>`.
A brand-new pod has no numbers for its first 15-60 seconds.

### 2. Percent of WHAT? The request

`averageUtilization: 50` means: **average CPU usage across the pods, divided
by the pods' CPU request, is kept near 50%**.

1. Pod request `cpu: 100m`, usage `30m` -> utilization 30%.
2. Pod request `cpu: 100m`, usage `250m` -> utilization 250%. Yes, above 100%
   is normal: the request is a booking, not a cap (the **limit** is the cap).
3. Pod with **no** request -> division by nothing -> `<unknown>`.

It is never "50% of the node". That is why lesson 12 (requests and limits)
is the prerequisite.

### 3. The app and its requests

Anu's `notes` API does a little CPU work on every request, so load makes CPU
climb. The important part is `resources.requests`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: notes
spec:
  replicas: 1
  selector:
    matchLabels:
      app: notes
  template:
    metadata:
      labels:
        app: notes
    spec:
      containers:
      - name: api
        image: python:3.12-alpine
        command: ["python", "/app/server.py"]   # sums i*i for 200000 numbers per request
        ports:
        - containerPort: 8080
        resources:
          requests:
            cpu: 100m        # the 100% mark for the HPA
            memory: 64Mi
          limits:
            memory: 128Mi
        volumeMounts:
        - name: code
          mountPath: /app
      volumes:
      - name: code
        configMap:
          name: notes-code   # server.py lives in a ConfigMap (lesson 09)
---
apiVersion: v1
kind: Service
metadata:
  name: notes
spec:
  selector:
    app: notes
  ports:
  - port: 80
    targetPort: 8080
```

### 4. The HPA object (autoscaling/v2)

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: notes
spec:
  scaleTargetRef:              # WHAT to scale
    apiVersion: apps/v1
    kind: Deployment
    name: notes
  minReplicas: 1
  maxReplicas: 4
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 50
```

The one-line shortcut makes the same object:
`kubectl autoscale deployment notes --cpu-percent=50 --min=1 --max=4`.

Walkthrough of a real run in the lab:

1. Apply the HPA. For about 45 seconds it shows `<unknown>`, because the pod
   has no metrics yet. Then:

   ```
   $ kubectl get hpa notes
   NAME    REFERENCE          TARGETS       MINPODS   MAXPODS   REPLICAS   AGE
   notes   Deployment/notes   cpu: 1%/50%   1         4         1          47s
   ```

2. Start load: a busybox Deployment named `load` that runs
   `while true; do wget -qO- http://notes >/dev/null; done`.
3. About 30 seconds later metrics-server reports the busy pod and the HPA acts:

   ```
   $ kubectl describe hpa notes
   Conditions:
     AbleToScale     True    ReadyForNewScale  recommended size matches current size
     ScalingActive   True    ValidMetricFound  the HPA was able to successfully calculate a replica count from cpu resource utilization (percentage of request)
     ScalingLimited  True    TooManyReplicas   the desired replica count is more than the maximum replica count
   Events:
     Normal   SuccessfulRescale   15s   horizontal-pod-autoscaler  New size: 4; reason: cpu resource utilization (percentage of request) above target
   ```

   The single pod was at 746%: `ceil(1 x 746/50) = 15`, capped at 4. Scale-up
   may jump at most +100% or +4 pods per 15 s, so 1 -> 4 was allowed in one step.
4. With 4 pods sharing the load:

   ```
   $ kubectl get hpa notes
   NAME    REFERENCE          TARGETS         MINPODS   MAXPODS   REPLICAS   AGE
   notes   Deployment/notes   cpu: 200%/50%   1         4         4          2m20s
   ```

   200% is still far above 50%, so the HPA would like `ceil(4 x 200/50) = 16`
   pods. `maxReplicas` holds it at 4. In real life you would raise the max,
   make the code faster, or check whether the node even has room.
5. Delete the load. CPU fell to 1% within a minute, but the replicas stayed at
   4 for about five more minutes (the scale-down stabilization window), then:

   ```
   $ kubectl get events --field-selector involvedObject.name=notes,reason=SuccessfulRescale
   LAST SEEN   TYPE     REASON              OBJECT                          MESSAGE
   8m10s       Normal   SuccessfulRescale   horizontalpodautoscaler/notes   New size: 4; reason: cpu resource utilization (percentage of request) above target
   70s         Normal   SuccessfulRescale   horizontalpodautoscaler/notes   New size: 1; reason: All metrics below target
   ```

### 5. The formula, worked by hand

`desired = ceil(current x currentMetric / target)`, then clamp to
`[minReplicas, maxReplicas]`.

1. 3 pods at 90%, target 50%: `ceil(3 x 90/50) = ceil(5.4) = 6`.
2. 6 pods at 40%, target 50%: `ceil(6 x 40/50) = ceil(4.8) = 5`
   (only after the 5-minute scale-down window).
3. 4 pods at 52%, target 50%: ratio 1.04 is within the 10% tolerance -> no change.
4. 2 pods at 400%, target 50%, max 10: `ceil(2 x 400/50) = 16` -> 10.

With several metrics (for example CPU and memory), the HPA computes a
`desired` for each and takes the **largest**.

### 6. Tuning with behavior

The defaults react fast upward and slowly downward. You can change both:

```yaml
spec:
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 60      # wait 1 min, not 5, before shrinking
      policies:
      - type: Pods
        value: 1                          # remove at most 1 pod ...
        periodSeconds: 60                 # ... per minute
    scaleUp:
      stabilizationWindowSeconds: 0
      policies:
      - type: Percent
        value: 100                        # at most double every 15 s
        periodSeconds: 15
```

A short scale-down window saves money but risks **flapping** (4 -> 1 -> 4 -> 1)
when traffic is spiky.

### 7. The classic failure: no requests

The `shop` Deployment was created with `kubectl create deployment` and has no
resources. An HPA on it:

```
$ kubectl autoscale deployment shop --cpu-percent=50 --min=1 --max=3
horizontalpodautoscaler.autoscaling/shop autoscaled
$ kubectl get hpa shop
NAME   REFERENCE         TARGETS              MINPODS   MAXPODS   REPLICAS   AGE
shop   Deployment/shop   cpu: <unknown>/50%   1         3         1          46s
$ kubectl describe hpa shop
  ScalingActive  False   FailedGetResourceMetric  the HPA was unable to compute the replica count: failed to get cpu utilization: missing request for cpu in container nginx of Pod shop-74dc89d55f-c88dg
```

The fix is one command, then about 45 seconds for the new pod's metrics:

```
$ kubectl set resources deploy/shop -c nginx --requests=cpu=50m,memory=32Mi
$ kubectl get hpa shop
NAME   REFERENCE         TARGETS       MINPODS   MAXPODS   REPLICAS   AGE
shop   Deployment/shop   cpu: 0%/50%   1         3         1          7m48s
```

Other reasons for `<unknown>`: metrics-server down, pods not Ready yet, a
typo in `scaleTargetRef`, or a multi-container pod where **one** container has
no request (every container needs one).

### 8. The other autoscalers (described, not in the lab)

1. **VerticalPodAutoscaler (VPA)** changes the pods' **requests** (bigger
   pods instead of more pods). Separate install. Do not let VPA and HPA both
   act on CPU for the same Deployment: they fight.
2. **Cluster Autoscaler** / **Karpenter** add **nodes** when pods are Pending
   because no node has room, and remove empty nodes. The HPA makes pods; the
   cluster autoscaler makes room for them.
3. **KEDA** scales on events (queue length, Kafka lag) and can scale to zero.
   Good for the `orders` worker: scale on how many orders are waiting, not CPU.

One honest note about this lab: it is a single node with a few CPUs, so 4 busy
pods share the same cores. On a real cluster the extra pods land on other
nodes and the per-pod CPU really drops.

## Do it
Open the lab: you will give the `notes` Deployment CPU requests, create an HPA
(min 1, max 4, 50%), read the metrics with `kubectl top`, generate load and
watch it scale up, break an HPA by pointing it at a Deployment without
requests, fix it, and tune the scale-down window.

## Check yourself
Take the quiz: what the percentage is relative to, the formula with numbers,
min/max clamping, the stabilization window, `<unknown>`, and HPA vs VPA vs
cluster autoscaler.

## Interview angle
Expect "how does the HPA decide how many pods?" (say the formula and do one
example out loud), "the HPA shows unknown, what do you check?" (metrics-server,
requests on every container, pod readiness), "why did it not scale down right
away?" (5-minute stabilization window), and "HPA vs VPA vs cluster autoscaler".
Bonus points: CPU is a poor signal for I/O-bound or queue workers (use custom
or external metrics, or KEDA), and scaling pods does nothing if the database
behind them is the bottleneck.
