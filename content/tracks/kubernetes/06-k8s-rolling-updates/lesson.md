---
id: k8s-rolling-updates
title: Rolling updates and rollbacks
track: kubernetes
level: 1
minutes: 50
prerequisites: [k8s-deployments-replicasets]
skills: [rolling-update, max-surge, max-unavailable, rollout-undo, rollout-history, recreate-strategy, progress-deadline]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Shipping a new version is the most dangerous thing you do to a running app.
With plain containers you stop the old one and start the new one, and users
see errors in between. A Deployment replaces pods **a few at a time**, keeps
serving with the old version until the new one is ready, records every version,
and goes back with one command when the new image is broken. "How do you do a
zero-downtime deploy on Kubernetes?" and "a rollout is stuck, what do you do?"
are standard DevOps and SRE interview questions. This lesson gives you real
numbers for both.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's shop has **4 cashier counters** and must swap
every old cashier (trained on version 1.27) for a new one (trained on 1.28)
**while customers keep paying**. The manager has two rules written on the
wall. Rule 1, **maxSurge**: "you may open at most this many EXTRA counters
during the swap" (there is a little spare room). Rule 2, **maxUnavailable**:
"at most this many counters may be closed at any moment". The manager opens a
new counter, waits until the new cashier is actually ready to take money, then
closes an old counter, and repeats until every counter has a new cashier.
If the new cashier never shows up (a broken image), the swap simply stops:
the old cashiers keep working, and the manager writes "rollout stuck" in the
logbook after a deadline. The logbook (revision history) lets the manager say
"go back to last week's team" at any time.

- rolling update = swap cashiers a few at a time while the shop stays open
- old ReplicaSet = the team of old cashiers (pods with the 1.27 template)
- new ReplicaSet = the team of new cashiers (pods with the 1.28 template)
- maxSurge = extra counters you may open above 4 (temporary extra pods)
- maxUnavailable = counters that may be closed below 4 (capacity you may lose)
- Ready = the new cashier is trained and taking money (readiness passed)
- minReadySeconds = "watch the new cashier for N seconds before trusting them"
- revision = one page in the logbook: one pod template version
- rollout undo = "go back to the previous page of the logbook"
- progressDeadlineSeconds = how long the manager waits before writing "stuck"
- Recreate = close the whole shop, swap everyone, reopen (downtime, but never two versions at once)

The strategy settings with 4 replicas (percent: surge rounds UP, unavailable rounds DOWN):

```
strategy                         max pods   min Ready   what you see
-------------------------------  ---------  ----------  -------------------------------------
RollingUpdate 25% / 25% (default)  5          3         fast, may drop 1 pod of capacity
RollingUpdate maxSurge 1, unav 0   5          4         never below 4 Ready; needs room for 1 extra
RollingUpdate maxSurge 0, unav 1   4          3         no extra pods; capacity dips by 1
RollingUpdate maxSurge 0, unav 0   -          -         rejected by the API (nothing could move)
Recreate                           4          0         all old pods killed first: DOWNTIME
```

🎬 **What the Deployment controller does, step by step.** Deployment `shop`,
`replicas: 4`, default strategy 25%/25%, so maxSurge = ceil(1) = 1 (at most 5
pods) and maxUnavailable = floor(1) = 1 (at least 3 Ready). Ravi runs
`kubectl set image deploy/shop web=nginx:1.28-alpine`. Old RS `shop-5798d55d58`
(1.27), new RS `shop-5c89bfcd55` (1.28). These are the real events from the lab.

```
event                                 old RS (1.27)   new RS (1.28)   total / Ready
------------------------------------  --------------  --------------  -------------
start (revision 1 is live)            4 Ready         does not exist  4 / 4
set image -> template changed         4               created, 0      4 / 4
round 1: room for 1 surge pod         4               0 -> 1          5 / 4
round 2: may lose 1 Ready             4 -> 3          1 (starting)    4 / 3
round 3: total 4 < 5, surge again     3               1 -> 2          5 / 3
  (new pod 1 becomes Ready)           3               2 (1 Ready)     5 / 4
round 4: Ready 4 > 3, close one old   3 -> 2          2               4 / 3..4
round 5: surge                        2               2 -> 3          5 / 4
round 6: close one old                2 -> 1          3               4 / 4
round 7: surge                        1               3 -> 4          5 / 4..5
round 8: close the last old           1 -> 0          4               4 / 4
round 9: new 4/4 Ready, old 0         0 (kept for     4 Ready         4 / 4
         -> "successfully rolled out"   rollback)                     loop stops
```

Same update with **maxSurge 1, maxUnavailable 0** (real watch output): the new
RS goes to 1, the controller waits until that pod is Ready, only then old 4 -> 3,
new 1 -> 2, wait for Ready, old 3 -> 2, and so on. Ready never drops below 4.

Same update with a **typo image** `nginx:9.9-missing` and 25%/25%: round 1 new
0 -> 1, round 2 old 4 -> 3, round 3 new 1 -> 2, then the new pods sit in
`ErrImagePull` / `ImagePullBackOff`, never Ready, so the controller may not
close any more old counters. It stops at old 3 Ready + new 2 broken: the shop
keeps serving on 3 pods. After `progressDeadlineSeconds` the Deployment gets
`Progressing=False, reason ProgressDeadlineExceeded`.

What if you set `maxUnavailable: 4` (100%) to "go faster"? All 4 old pods may be
killed in round 1 before any new pod is Ready, which is a Recreate with extra
steps, and with a broken image the shop is down completely.

## Learn

### 1. What triggers a rollout (and what does not)

A Deployment rolls out a new ReplicaSet only when the **pod template**
(`spec.template`) changes: image, env, command, labels on the template,
resources, and so on. Each template gets its own pod-template-hash and its
own ReplicaSet.

1. Triggers a rollout: `kubectl set image`, editing the image in YAML and
   `kubectl apply`, `kubectl rollout restart` (adds a timestamp annotation to
   the template).
2. Does **not** trigger one: `kubectl scale`, changing `spec.strategy`,
   `minReadySeconds`, or annotations on the Deployment's own metadata.

### 2. The manifest with an explicit strategy

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: shop
  annotations:
    kubernetes.io/change-cause: "shop 1.27 first release"   # shown in rollout history
spec:
  replicas: 4
  progressDeadlineSeconds: 600   # default; mark the rollout failed after 10 min without progress
  minReadySeconds: 0             # default; seconds a pod must stay Ready to count as Available
  revisionHistoryLimit: 10       # default; old ReplicaSets kept for rollback
  selector:
    matchLabels:
      app: shop
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 25%
      maxUnavailable: 25%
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

`maxSurge` and `maxUnavailable` take a number (`1`) or a percent (`25%`).
With percents, surge rounds **up** and unavailable rounds **down**, so with 4
replicas both are 1, and with 3 replicas you get surge 1, unavailable 0.

### 3. Walkthrough: 1.27 -> 1.28

1. Apply the file and wait: `kubectl apply -f shop.yaml && kubectl rollout status deploy/shop`.
2. Update the image and record why:

   ```
   $ kubectl set image deploy/shop web=nginx:1.28-alpine
   deployment.apps/shop image updated
   $ kubectl annotate deploy/shop kubernetes.io/change-cause="shop 1.28 upgrade" --overwrite
   deployment.apps/shop annotated
   $ kubectl rollout status deploy/shop --timeout=90s
   Waiting for deployment "shop" rollout to finish: 2 out of 4 new replicas have been updated...
   Waiting for deployment "shop" rollout to finish: 3 out of 4 new replicas have been updated...
   Waiting for deployment "shop" rollout to finish: 1 old replicas are pending termination...
   deployment "shop" successfully rolled out
   ```

   (`set image` and `annotate` back to back land in the same rollout.)
3. Look at both ReplicaSets. The old one is kept at 0 for rollback:

   ```
   $ kubectl get rs
   NAME              DESIRED   CURRENT   READY   AGE
   shop-5798d55d58   0         0         0       11s
   shop-5c89bfcd55   4         4         4       4s
   ```

4. Read what the Deployment controller did, one line per round:

   ```
   $ kubectl describe deploy shop | sed -n '/Events/,$p'
     Normal  ScalingReplicaSet  11s   deployment-controller  Scaled up replica set shop-5798d55d58 from 0 to 4
     Normal  ScalingReplicaSet  4s    deployment-controller  Scaled up replica set shop-5c89bfcd55 from 0 to 1
     Normal  ScalingReplicaSet  4s    deployment-controller  Scaled down replica set shop-5798d55d58 from 4 to 3
     Normal  ScalingReplicaSet  4s    deployment-controller  Scaled up replica set shop-5c89bfcd55 from 1 to 2
     Normal  ScalingReplicaSet  2s    deployment-controller  Scaled down replica set shop-5798d55d58 from 3 to 2
     Normal  ScalingReplicaSet  2s    deployment-controller  Scaled up replica set shop-5c89bfcd55 from 2 to 3
     Normal  ScalingReplicaSet  2s    deployment-controller  Scaled down replica set shop-5798d55d58 from 2 to 1
     Normal  ScalingReplicaSet  2s    deployment-controller  Scaled up replica set shop-5c89bfcd55 from 3 to 4
     Normal  ScalingReplicaSet  1s    deployment-controller  Scaled down replica set shop-5798d55d58 from 1 to 0
   ```

5. Read the logbook:

   ```
   $ kubectl rollout history deploy/shop
   REVISION  CHANGE-CAUSE
   1         shop 1.27 first release
   2         shop 1.28 upgrade
   ```

The CHANGE-CAUSE column is copied from the Deployment's
`kubernetes.io/change-cause` annotation onto the new ReplicaSet when it is
created. If you forget to update the annotation, the new revision silently
inherits the old text. In the lab run, a later rollout without a new annotation
showed `shop 1.28 upgrade` twice. Always annotate each rollout.

### 4. maxSurge 1, maxUnavailable 0: never lose capacity

```
$ kubectl patch deploy shop -p '{"spec":{"strategy":{"rollingUpdate":{"maxSurge":1,"maxUnavailable":0}}}}'
$ kubectl get deploy shop -o jsonpath='{.spec.strategy}'
{"rollingUpdate":{"maxSurge":1,"maxUnavailable":0},"type":"RollingUpdate"}
```

A real `kubectl get rs -w` during the next update (name, DESIRED, CURRENT,
READY; selected lines, in order):

```
shop-5c89bfcd55   1     1     1      <- new pod is Ready first
shop-5798d55d58   3     4     4      <- only now is one old pod removed
shop-5c89bfcd55   2     2     2
shop-5798d55d58   2     3     3
shop-5c89bfcd55   3     3     3
shop-5798d55d58   1     2     2
shop-5c89bfcd55   4     4     4
shop-5798d55d58   0     0     <none>
```

This is the setting for "zero-downtime" deploys, as long as the cluster has
room for one extra pod and the app has a readiness probe that tells the truth
(lesson 11). Without a readiness probe, "Ready" only means "the container
started", and a slow-booting app receives traffic too early.

### 5. Recreate

`strategy: {type: Recreate}` scales the old ReplicaSet to 0 and waits until its
pods are gone before creating any new pod. Real watch output (selected lines):

```
shop-5c89bfcd55   0     4     4        <- old told to go to 0
shop-5c89bfcd55   0     0     <none>   <- all old pods gone: nothing serves now
shop-5798d55d58   4     0     <none>
shop-5798d55d58   4     4     1
shop-5798d55d58   4     4     4
```

Use it when two versions must never run together, for example an app that
migrates a database schema on start, or a single-writer app with a
ReadWriteOnce volume.

### 6. A broken rollout: the typo image

1. Push a bad tag: `kubectl set image deploy/shop web=nginx:9.9-missing`.
   (In the lab, `progressDeadlineSeconds` was lowered to 30 to see the result
   quickly.)
2. Watch it stall:

   ```
   $ kubectl rollout status deploy/shop --timeout=60s
   Waiting for deployment "shop" rollout to finish: 2 out of 4 new replicas have been updated...
   error: deployment "shop" exceeded its progress deadline
   $ kubectl get rs
   NAME              DESIRED   CURRENT   READY   AGE
   shop-5798d55d58   0         0         0       70s
   shop-5c89bfcd55   3         3         3       63s
   shop-6b7588f7c9   2         2         0       31s
   $ kubectl get pods
   shop-5c89bfcd55-9f66h   1/1     Running            0          40s
   shop-5c89bfcd55-chhsq   1/1     Running            0          43s
   shop-5c89bfcd55-dvnmb   1/1     Running            0          41s
   shop-6b7588f7c9-6p6jx   0/1     ImagePullBackOff   0          31s
   shop-6b7588f7c9-whn84   0/1     ErrImagePull       0          31s
   $ kubectl get deploy shop -o jsonpath='{range .status.conditions[*]}{.type}={.status} {.reason}{"\n"}{end}'
   Available=True MinimumReplicasAvailable
   Progressing=False ProgressDeadlineExceeded
   ```

3. Prove the old version still serves. From the lab shell (the node itself)
   you can reach pod IPs directly:

   ```
   $ curl -sI 10.42.0.32 | head -2
   HTTP/1.1 200 OK
   Server: nginx/1.28.3
   ```

4. Read why the new pods fail: `kubectl describe pod shop-6b7588f7c9-6p6jx`
   ends with `Failed to pull image "nginx:9.9-missing"` and
   `Back-off pulling image`. (Our lab has no internet, so the message says the
   registry lookup failed; on a real cluster it says the tag was not found.)

Important: Kubernetes does **not** roll back by itself. ProgressDeadlineExceeded
is only a status. Your CI/CD (or you) must watch it: `kubectl rollout status`
exits non-zero, and the pipeline runs the undo.

### 7. Rollback

```
$ kubectl rollout undo deploy/shop
deployment.apps/shop rolled back
$ kubectl rollout status deploy/shop --timeout=60s
deployment "shop" successfully rolled out
$ kubectl get rs
NAME              DESIRED   CURRENT   READY   AGE
shop-5798d55d58   0         0         0       82s
shop-5c89bfcd55   4         4         4       75s
shop-6b7588f7c9   0         0         0       43s
```

1. `undo` with no flag goes to the previous revision. `--to-revision=N` picks
   one: `kubectl rollout history deploy/shop --revision=4` shows that
   revision's template first.
2. A rollback is just another rollout: the old ReplicaSet is scaled up again
   with the same strategy, and its revision number moves to the top. Real
   history before and after the undo:

   ```
   before: 3 shop 1.28 upgrade | 4 shop 1.28 again, surge 1 unavailable 0 | 5 shop 9.9 typo
   after:  3 shop 1.28 upgrade | 5 shop 9.9 typo | 6 shop 1.28 again, surge 1 unavailable 0
   ```

   Revision 4 became 6: there is one line per ReplicaSet, not one per event.
3. The true source of truth should be git. After an emergency `undo`, fix the
   image in the YAML too, or the next `kubectl apply` brings the bug back.

### 8. minReadySeconds and the AVAILABLE column

`minReadySeconds: 10` means a new pod counts as **Available** only after it has
been Ready for 10 seconds without crashing. The rollout then waits that long
between rounds, which catches apps that start and crash a few seconds later.
Real snapshot mid-rollout with `minReadySeconds: 10` and surge 1 / unavailable 0:

```
NAME   READY   UP-TO-DATE   AVAILABLE   AGE
shop   5/4     2            4           2m
```

READY 5/4 (one surge pod), 2 pods already on the new template, 4 Available.
That rollout of 4 pods took about 30 seconds instead of 3.

### 9. Useful commands

1. `kubectl rollout pause deploy/shop` / `resume`: batch several template
   edits into one rollout.
2. `kubectl rollout restart deploy/shop`: new pods, same image (picks up a
   changed ConfigMap or Secret).
3. `kubectl rollout status deploy/shop --timeout=120s`: the line every CI
   pipeline should run after a deploy.

## Do it
Open the lab: deploy shop 1.27 with 4 replicas, upgrade to 1.28 with a
change-cause, save the history, push the broken tag `nginx:9.9-missing` and
prove the old pods still serve, roll back, and finally set the strategy to
maxSurge 1 / maxUnavailable 0.

## Check yourself
Take the quiz: surge and unavailable arithmetic, what triggers a rollout, what
a stalled rollout looks like, and how undo really works.

## Interview angle
Expect "how do you deploy with zero downtime?", "a deploy is stuck, walk me
through it" and "how do you roll back?". Interviewers listen for: maxSurge /
maxUnavailable with real numbers, readiness probes as the condition for
progress, the fact that Kubernetes does not auto-rollback,
`rollout status` in CI, and keeping git in sync after an emergency undo.
