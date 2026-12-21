### Q: What is the difference between a pod, a ReplicaSet and a Deployment?
**Mode:** no-ai

- **Pod**: the smallest unit that runs. One or more containers sharing a
  network namespace, bound to one node for life. If it is deleted or its node
  dies, it is gone; nothing brings that pod back.
- **ReplicaSet**: a controller object that keeps N pods matching a label
  selector alive. Its loop is "want N, have M": create pods from its template
  when M < N, delete pods when M > N. It knows nothing about versions.
- **Deployment**: owns ReplicaSets, one per version of the pod template
  (the pod-template-hash). It gives you declarative updates: change the image
  and it creates a new ReplicaSet and shifts the replica count from old to
  new (rolling update), keeps history and can roll back.

In practice you only write Deployments. The chain is visible in
`ownerReferences`: pod -> `ReplicaSet/shop-5798d55d58` -> `Deployment/shop`.

**Follow-ups:**
- Would you ever create a ReplicaSet directly? (Almost never: you lose rolling updates and rollback. Some operators do it internally.)
- If you scale the ReplicaSet with kubectl scale rs, what happens? (The Deployment controller resets it to the Deployment's replica count on its next sync.)
- What deletes the pods when you delete a Deployment? (The garbage collector, following ownerReferences: Deployment -> ReplicaSet -> pods. `--cascade=orphan` keeps the children.)

### Q: I delete a pod that belongs to a Deployment with 3 replicas. Walk me through what happens.
**Mode:** no-ai

1. The API server marks the pod for deletion; the kubelet stops its
   containers (SIGTERM, grace period, then SIGKILL) and the object is removed.
2. The ReplicaSet controller is watching pods. Its loop runs: want 3, have 2.
3. It creates a new pod from its template: new name (`shop-5798d55d58-b9lhv`),
   same labels, and an ownerReference back to the ReplicaSet.
4. The scheduler picks a node, the kubelet starts the container, and it gets
   a new pod IP.
5. Next loop: want 3, have 3, nothing to do.

Events prove it: `kubectl describe rs` shows `Created pod: shop-5798d55d58-b9lhv`.
Because the name and IP change, clients must use a Service, never a pod IP.

**Follow-ups:**
- What if the whole node dies instead? (The node controller marks it NotReady; after the eviction timeout, about 5 minutes by default, its pods are deleted and the ReplicaSet recreates them on other nodes.)
- During those seconds, is capacity reduced? (Yes, 2 of 3 serve. That is why you run more than one replica and set PodDisruptionBudgets for planned drains.)

### Q: How does a ReplicaSet know which pods belong to it? Can it take over a pod it did not create?
**Mode:** no-ai

By **label selector**. For a Deployment-made ReplicaSet the selector is
`app=shop,pod-template-hash=5798d55d58`. It counts pods that match the
selector and are either owned by it or have no controller owner.

Yes, it can **adopt** an orphan: a bare pod with exactly those labels gets an
ownerReference written by the controller. Then the count is too high and the
ReplicaSet deletes a pod, preferring pods that are not Ready, then the newest.
The reverse is **release**: relabel a pod so it no longer matches and the
ReplicaSet drops it and creates a replacement. Releasing is a useful debug
trick: the sick pod keeps running out of rotation.

**Follow-ups:**
- Why does the Deployment add pod-template-hash to the selector? (So the old and new ReplicaSets during a rollout never count each other's pods.)
- Why is the Deployment selector immutable? (Changing it could orphan every existing pod or make two Deployments fight; you recreate the Deployment instead.)

### Q: An AI assistant wrote this Deployment for Ravi's shop. Review it before you apply it.
**Mode:** ai-pair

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
        app: web
    spec:
      containers:
      - name: web
        image: nginx:latest
```

Problems:
1. The selector says `app: shop` but the template label is `app: web`. The
   API server rejects it: "`selector` does not match template `labels`". If it
   were allowed, the ReplicaSet would create pods it can never count, forever.
2. `nginx:latest` is unpinned: every new pod may get a different nginx, and
   rollbacks are meaningless. In our offline lab it also forces a pull that
   fails. Pin `nginx:1.27-alpine`.
3. No `containerPort` documented; not fatal, but Services and readers rely on it.
4. Nice to have for production: resource requests and limits, a readiness
   probe (later lessons).

Fixed:

```yaml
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

How I verify: `kubectl apply --dry-run=server -f shop-deploy.yaml` (server
validation without changing anything), then apply,
`kubectl rollout status deploy/shop --timeout=90s`,
`kubectl get rs` shows one ReplicaSet with 3/3 ready, and
`kubectl get pods --show-labels` shows app=shop plus the pod-template-hash.

**Follow-ups:**
- The AI suggests fixing it by changing the selector of the live Deployment. Does that work? (No, spec.selector is immutable; delete and recreate, or keep the selector and fix the template labels.)
- How would you catch this in CI? (kubectl apply --dry-run=server against a test cluster, or kubeconform plus a policy check.)

### Q: You need 5 replicas for a sale and 2 after it. How do you change the count, and what do you watch?
**Mode:** no-ai

Declaratively: edit `replicas: 5` in the manifest kept in git, `kubectl apply`,
then `kubectl rollout status deploy/shop`. The imperative shortcut
`kubectl scale deploy/shop --replicas=5` works, but the next `apply` of the old
file puts it back to the file's number, so update the file too. If an
autoscaler (HPA) manages the Deployment, leave `replicas` out of the file and
change the HPA bounds instead.

To watch: `kubectl get deploy shop` (READY 5/5), `kubectl get rs` (DESIRED =
CURRENT = READY), and the events `Scaled up replica set ... from 3 to 5`. On
scale-down the ReplicaSet deletes not-ready and newest pods first.

**Follow-ups:**
- Does scaling create a new ReplicaSet or a new revision? (No. Only a pod template change does. Scaling just changes the existing ReplicaSet's count.)
- What happens to in-flight requests on pods removed by scale-down? (They get SIGTERM and their grace period; the Service stops routing to them once they are terminating. Lesson 11 covers graceful shutdown with probes.)
