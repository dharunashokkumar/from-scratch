---
id: k8s-deployments-replicasets
title: Deployments and ReplicaSets
track: kubernetes
level: 1
minutes: 45
prerequisites: [k8s-pods]
skills: [deployments, replicasets, label-selectors, owner-references, kubectl-scale, control-loops]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A bare pod is fragile. If its node dies, or someone deletes it by mistake, it
is gone for good and nobody brings it back. Real apps never run as bare pods.
Ravi's `shop` runs as a **Deployment**: you write "I want 3 copies of this pod"
once, and Kubernetes keeps 3 copies alive forever, replaces any that die, and
lets you change 3 to 5 with one command. Under the Deployment sits a
**ReplicaSet**, the small controller that does the actual counting. Almost every
Kubernetes interview asks "what is the difference between a Deployment, a
ReplicaSet and a pod?" and "what happens when I delete a pod of a Deployment?".
After this lesson you can answer both by showing the real objects.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **school canteen with a head office**.
The head office (Deployment) writes one order: "Canteen `shop` needs 3 cooks,
each cook follows this recipe card." The head office does not cook and does not
count cooks every minute. It hires a **shift supervisor** (ReplicaSet) and hands
over the order. The supervisor stands at the door with a clipboard and does one
thing all day: **count the people wearing the `shop` apron** (the label), compare
the count with the number on the order, and fix the difference. Too few cooks?
Hire more from the recipe card. Too many? Send some home. A cook who faints is
simply replaced; the supervisor does not try to wake them up. Every cook's
badge says "my supervisor is shop-5798d55d58" and the supervisor's badge says
"my boss is the head office `shop`" (owner references).

- Deployment = the head office (holds the order: how many, which recipe, how to change recipes)
- ReplicaSet = the shift supervisor (counts and fixes, nothing else)
- Pod = one cook (does the real work: runs the nginx container)
- `replicas: 3` = the number written on the order (desired count)
- pod template = the recipe card every new cook is made from
- label `app=shop` = the apron colour the supervisor counts
- selector = "count everyone wearing THIS apron" (which pods belong to me)
- ownerReferences = the badge "my supervisor is ..." (who created me, who deletes me)
- pod-template-hash = a short code printed on the apron for one recipe version, so two supervisors with different recipes never count each other's cooks
- control loop = the supervisor looking up, counting, fixing, and looking up again, forever
- `kubectl scale` = head office changes the number on the order

The objects and what each one is allowed to do:

```
object       knows about           does                                 you normally touch it?
-----------  --------------------  -----------------------------------  ----------------------
Deployment   ReplicaSets it owns   keeps one RS per recipe version,     YES (apply, scale)
                                   sets each RS's replica count
ReplicaSet   pods matching its     creates or deletes pods until        no (Deployment does)
             selector              count == spec.replicas
Pod          its own containers    runs containers, restarts them on    no (RS does)
                                   the same node; never moves or
                                   comes back after deletion
```

🎬 **What the ReplicaSet control loop does, step by step.** Ravi applies a
Deployment `shop` with `replicas: 3`, label `app=shop`, image `nginx:1.27-alpine`.

```
event                                  state after it
-------------------------------------  ---------------------------------------------------
kubectl apply -f shop-deploy.yaml      etcd: Deployment shop (replicas 3). No RS, no pods.
deployment controller wakes            sees no RS for this template -> creates
                                       RS shop-5798d55d58 (replicas 3, selector
                                       app=shop,pod-template-hash=5798d55d58)
RS loop round 1                        want 3, have 0 -> create 3 pods
                                       pods: 2ntn4 Pending, 8l79m Pending, vpxnb Pending
scheduler + kubelet                    all 3 -> node lab, ContainerCreating -> Running
RS loop round 2                        want 3, have 3 -> nothing to do (loop sleeps
                                       until a pod or the RS changes)
kubectl scale deploy/shop              Deployment replicas 3 -> 5; deployment
  --replicas=5                         controller sets RS replicas 3 -> 5
RS loop round 3                        want 5, have 3 -> create 2 (84qqs, dbvfx)
RS loop round 4                        want 5, have 5 -> nothing
kubectl scale ... --replicas=2         Deployment 2 -> RS replicas 2
RS loop round 5                        want 2, have 5 -> delete 3 (newest first:
                                       84qqs, dbvfx, 2ntn4); left: 8l79m, vpxnb
RS loop round 6                        want 2, have 2 -> nothing
kubectl delete pod ...-8l79m           pod gone for good (pods never come back)
RS loop round 7                        want 2, have 1 -> create 1 (b9lhv), NEW name, NEW IP
RS loop round 8                        want 2, have 2 -> nothing
you hand-create pod stray with         RS sees a pod with no owner that matches its
app=shop + pod-template-hash label     selector -> ADOPTS it (writes ownerReference)
RS loop round 9                        want 2, have 3 -> delete 1 (stray, not Ready yet)
RS loop round 10                       want 2, have 2 -> nothing
you relabel a pod app=debug            pod no longer matches -> RS RELEASES it (removes
                                       ownerReference); pod keeps running as an orphan
RS loop round 11                       want 2, have 1 -> create 1
RS loop round 12                       want 2, have 2 -> nothing (loop stops working)
```

What if you write a pod template label `app: web` but a selector `app: shop`?
The API server rejects the Deployment with "`selector` does not match template
`labels`", because otherwise the ReplicaSet would create pods it can never
count, and it would keep creating them forever.

## Learn

### 1. Why a bare pod is not enough

In the pods lesson you created pods directly. Three facts make that a bad
idea for real apps:

1. A pod is bound to one node for its whole life. If the node dies, the pod
   dies with it. Nothing recreates it elsewhere.
2. `kubectl delete pod` is final. The kubelet restarts **containers** inside a
   living pod, but nobody recreates a deleted **pod**.
3. You cannot "scale" a pod. One pod is one copy.

So we need something that watches pods and makes new ones. That something is
a **controller**: a loop inside `kube-controller-manager` that reads the
desired state from the API server, looks at the real state, and acts on the
difference. The two controllers in this lesson are the **ReplicaSet
controller** and the **Deployment controller**.

### 2. The Deployment manifest, line by line

Save this as `/lab/shop-deploy.yaml`:

```yaml
apiVersion: apps/v1          # Deployments live in the "apps" API group
kind: Deployment
metadata:
  name: shop
  labels:
    app: shop                # label on the Deployment itself (for you, not for the RS)
spec:
  replicas: 3                # desired number of pods
  selector:
    matchLabels:
      app: shop              # "my pods are the ones labelled app=shop"
  template:                  # the recipe card: a full pod spec without a name
    metadata:
      labels:
        app: shop            # MUST match the selector above
    spec:
      containers:
      - name: web
        image: nginx:1.27-alpine
        ports:
        - containerPort: 80
```

1. `selector.matchLabels` and `template.metadata.labels` must match. The API
   server checks this for you.
2. The template has no `name`: every pod gets a generated name.
3. The selector of a Deployment is **immutable** after creation. Changing it
   later fails with `spec.selector: Invalid value ... field is immutable`. To
   change it you delete and recreate the Deployment.

### 3. Apply it and meet the three layers

Real output from the lab cluster:

```
$ kubectl apply -f shop-deploy.yaml
deployment.apps/shop created
$ kubectl rollout status deploy/shop --timeout=90s
Waiting for deployment "shop" rollout to finish: 0 of 3 updated replicas are available...
Waiting for deployment "shop" rollout to finish: 1 of 3 updated replicas are available...
Waiting for deployment "shop" rollout to finish: 2 of 3 updated replicas are available...
deployment "shop" successfully rolled out
$ kubectl get deploy shop
NAME   READY   UP-TO-DATE   AVAILABLE   AGE
shop   3/3     3            3           7s
$ kubectl get rs
NAME              DESIRED   CURRENT   READY   AGE
shop-5798d55d58   3         3         3       7s
$ kubectl get pods --show-labels
NAME                    READY   STATUS    RESTARTS   AGE   LABELS
shop-5798d55d58-2ntn4   1/1     Running   0          7s    app=shop,pod-template-hash=5798d55d58
shop-5798d55d58-8l79m   1/1     Running   0          7s    app=shop,pod-template-hash=5798d55d58
shop-5798d55d58-vpxnb   1/1     Running   0          7s    app=shop,pod-template-hash=5798d55d58
```

Read the names like an address:

1. Deployment: `shop`.
2. ReplicaSet: `shop-5798d55d58` = Deployment name + **pod-template-hash**. The
   hash is computed from the pod template. Same template, same hash; change
   the image and you get a new hash and a new ReplicaSet (next lesson).
3. Pod: `shop-5798d55d58-2ntn4` = ReplicaSet name + 5 random characters.

The columns of `kubectl get deploy`: **READY** = ready pods / desired,
**UP-TO-DATE** = pods built from the newest template, **AVAILABLE** = pods
ready for at least `minReadySeconds` (0 by default).

### 4. The owner chain (ownerReferences)

Every pod carries a badge that names its creator:

```
$ kubectl get pod shop-5798d55d58-2ntn4 -o yaml | sed -n '/ownerReferences/,/uid/p'
  ownerReferences:
  - apiVersion: apps/v1
    blockOwnerDeletion: true
    controller: true
    kind: ReplicaSet
    name: shop-5798d55d58
    uid: 0a29d412-c72d-4222-95c3-8858e4bcdd4e
```

Pull just the parts you need with jsonpath:

```
$ kubectl get pod shop-5798d55d58-2ntn4 \
    -o jsonpath='{.metadata.ownerReferences[0].kind}/{.metadata.ownerReferences[0].name}'
ReplicaSet/shop-5798d55d58
$ kubectl get rs shop-5798d55d58 \
    -o jsonpath='{.metadata.ownerReferences[0].kind}/{.metadata.ownerReferences[0].name}'
Deployment/shop
```

So the chain is **Deployment shop -> ReplicaSet shop-5798d55d58 -> 3 pods**.
`controller: true` means "this owner is the one in charge". The **garbage
collector** uses these badges: delete the Deployment and it deletes the
ReplicaSet, which deletes the pods (cascading delete). With
`kubectl delete deploy shop --cascade=orphan` the badges are removed instead and
the children keep running:

```
$ kubectl delete deploy shop --cascade=orphan
deployment.apps "shop" deleted
$ kubectl get rs,pods
NAME                              DESIRED   CURRENT   READY   AGE
replicaset.apps/shop-5798d55d58   3         3         3       69s
NAME                        READY   STATUS    RESTARTS   AGE
pod/shop-5798d55d58-b9lhv   1/1     Running   0          47s
...
```

### 5. Scaling up and down

1. Imperative shortcut: `kubectl scale deploy/shop --replicas=5`.
2. Declarative (preferred): change `replicas: 5` in the file and
   `kubectl apply -f shop-deploy.yaml`. Your file stays the source of truth.

Scale to 5, then to 2, and read the events the two controllers left:

```
$ kubectl describe deploy shop | sed -n '/Events/,$p'
  Normal  ScalingReplicaSet  27s   deployment-controller  Scaled up replica set shop-5798d55d58 from 0 to 3
  Normal  ScalingReplicaSet  14s   deployment-controller  Scaled up replica set shop-5798d55d58 from 3 to 5
  Normal  ScalingReplicaSet  13s   deployment-controller  Scaled down replica set shop-5798d55d58 from 5 to 2
$ kubectl describe rs shop | sed -n '/Events/,$p'
  Normal  SuccessfulCreate  14s   replicaset-controller  Created pod: shop-5798d55d58-84qqs
  Normal  SuccessfulCreate  14s   replicaset-controller  Created pod: shop-5798d55d58-dbvfx
  Normal  SuccessfulDelete  13s   replicaset-controller  Deleted pod: shop-5798d55d58-dbvfx
  Normal  SuccessfulDelete  12s   replicaset-controller  Deleted pod: shop-5798d55d58-2ntn4
  Normal  SuccessfulDelete  12s   replicaset-controller  Deleted pod: shop-5798d55d58-84qqs
```

Notice the split of work: the **Deployment** controller only changes the
ReplicaSet's number; the **ReplicaSet** controller creates and deletes pods.
When it scales down it prefers to delete pods that are not running or not
ready, then the newest ones, so the long-lived healthy pods survive.

### 6. Self-healing: delete a pod

```
$ kubectl delete pod shop-5798d55d58-8l79m
pod "shop-5798d55d58-8l79m" deleted
$ kubectl get pods
NAME                    READY   STATUS              RESTARTS   AGE
shop-5798d55d58-b9lhv   0/1     ContainerCreating   0          1s
shop-5798d55d58-vpxnb   1/1     Running             0          23s
```

The deleted pod does not come back. A **new** pod with a new name (`b9lhv`)
and a new IP takes its place. This is why you never hard-code pod names or pod
IPs anywhere; Services (lesson 07) solve that.

### 7. Adoption: the ReplicaSet counts labels, not "its own" pods

The ReplicaSet's selector is `app=shop,pod-template-hash=5798d55d58` (the
Deployment adds the hash). Any pod without an owner that matches it is
**adopted**. Two experiments, real output:

1. A bare pod with only `app=shop` is **not** adopted, because it lacks the
   hash label:

   ```
   $ kubectl run stray-a --image=nginx:1.27-alpine --labels=app=shop
   $ kubectl get pod stray-a -o jsonpath='owner=[{.metadata.ownerReferences}]'
   owner=[]
   ```

2. A bare pod with both labels is adopted, the count becomes 3 against a
   desired 2, and the ReplicaSet deletes one, here the newcomer, because it was
   not Ready yet:

   ```
   $ kubectl run stray-b --image=nginx:1.27-alpine --labels=app=shop,pod-template-hash=5798d55d58
   $ kubectl describe rs shop | sed -n '/Events/,$p' | tail -1
     Normal  SuccessfulDelete  4s    replicaset-controller  Deleted pod: stray-b
   ```

Careful: `stray-a` still matches the **Deployment's** selector `app=shop`, so
tools that select by `app=shop` (like a Service) would send traffic to it.
Delete such strays.

### 8. Orphaning on purpose: quarantine a sick pod

The opposite trick is a real debugging technique. Change a label so the pod
no longer matches; the ReplicaSet releases it and makes a fresh replacement,
while the sick pod keeps running for you to inspect:

```
$ kubectl label pod shop-5798d55d58-br9th app=debug --overwrite
pod/shop-5798d55d58-br9th labeled
$ kubectl get pods -L app
NAME                    READY   STATUS    RESTARTS   AGE   APP
shop-5798d55d58-bknsq   1/1     Running   0          4s    shop
shop-5798d55d58-br9th   1/1     Running   0          5s    debug
shop-5798d55d58-kqr2t   1/1     Running   0          5s    shop
shop-5798d55d58-zxj7t   1/1     Running   0          5s    shop
$ kubectl get pod shop-5798d55d58-br9th -o jsonpath='owner=[{.metadata.ownerReferences}]'
owner=[]
```

The ReplicaSet saw only 2 `app=shop` pods for 3 wanted and created `bknsq`.
Set the label back to `app=shop` and the ReplicaSet adopts `br9th` again
(it still carries the hash label), counts 4 for 3 wanted, and deletes the
newest:

```
$ kubectl label pod shop-5798d55d58-br9th app=shop --overwrite
$ kubectl describe rs shop | sed -n '/Events/,$p' | tail -2
  Normal  SuccessfulCreate  8s    replicaset-controller  Created pod: shop-5798d55d58-bknsq
  Normal  SuccessfulDelete  3s    replicaset-controller  Deleted pod: shop-5798d55d58-bknsq
```

### 9. Rules to remember

1. You manage the **Deployment**. Never edit or scale its ReplicaSet by hand;
   the Deployment controller overwrites your change.
2. Labels are the glue. Selector and template labels must match, and the
   selector cannot change later.
3. Pods are cattle: names and IPs change on every replacement.

## Do it
Open the lab: you will create Ravi's `shop` Deployment from YAML, scale it to
5 and down to 2, delete a pod and watch its replacement, write the owner chain
into files with jsonpath, and run the adoption and orphan experiments yourself.

## Check yourself
Take the quiz: who creates pods (Deployment or ReplicaSet), what the
pod-template-hash is for, what happens to a deleted pod, and how adoption by
label works.

## Interview angle
Expect "Deployment vs ReplicaSet vs pod", "what happens if I delete a pod of a
Deployment?", and "how does Kubernetes know which pods belong to a
Deployment?". Interviewers listen for: labels and selectors (not names), the
control loop that compares desired and actual state, ownerReferences and
cascading delete, and why you never scale the ReplicaSet directly.
