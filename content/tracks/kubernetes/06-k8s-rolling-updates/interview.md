### Q: How does a Deployment do a rolling update? Explain maxSurge and maxUnavailable with numbers.
**Mode:** no-ai

When the pod template changes (new image), the Deployment controller creates
a new ReplicaSet for the new template hash and moves the replica count from
the old ReplicaSet to the new one in small steps.

- `maxSurge`: how many pods may exist **above** `replicas` during the update.
- `maxUnavailable`: how many pods may be **missing** (not Ready) below `replicas`.

With 4 replicas and the default 25% / 25%: surge rounds up to 1, unavailable
rounds down to 1, so at most 5 pods and at least 3 Ready. The real event
sequence is: new 0 -> 1, old 4 -> 3, new 1 -> 2, old 3 -> 2, new 2 -> 3,
old 2 -> 1, new 3 -> 4, old 1 -> 0. Each "old down" step waits until enough
new pods are Ready. The old ReplicaSet stays at 0 for rollback.

For zero downtime I use `maxSurge: 1, maxUnavailable: 0` and a readiness
probe that only passes when the app can really serve.

**Follow-ups:**
- What if both are 0? (The API rejects it: nothing could ever move.)
- What does "Ready" mean without a readiness probe? (Container started. Traffic can arrive before the app listens; add a probe.)
- What does minReadySeconds add? (A pod must stay Ready that long before it counts as Available, which slows the rollout and catches apps that crash a few seconds after start.)

### Q: A deploy is stuck. Walk me through how you diagnose and fix it.
**Mode:** no-ai

1. `kubectl rollout status deploy/shop` says it is waiting or "exceeded its
   progress deadline".
2. `kubectl get rs -l app=shop`: old RS still has Ready pods (users are being
   served), new RS has pods that are not Ready.
3. `kubectl get pods` and `kubectl describe pod <new pod>`: the Events show the
   reason: `ErrImagePull` / `ImagePullBackOff` (bad tag, private registry
   without pull secret), `CrashLoopBackOff` (app crashes), `Pending`
   (no resources), or Running but not Ready (failing readiness probe).
4. `kubectl get deploy shop -o jsonpath='{.status.conditions}'` shows
   `Progressing=False, ProgressDeadlineExceeded` after `progressDeadlineSeconds`.
5. Mitigate first: `kubectl rollout undo deploy/shop`, watch
   `rollout status` until it succeeds. Then fix the root cause in git (correct
   tag, pull secret, config) and roll forward. Make sure git no longer holds
   the bad image, or the next apply breaks it again.

**Follow-ups:**
- Does Kubernetes roll back automatically? (No. The condition is only a signal; CI/CD or a tool like Argo Rollouts acts on it.)
- Why did users not notice? (maxUnavailable kept enough old Ready pods, and the broken pods were never Ready, so the Service never sent them traffic.)

### Q: How does kubectl rollout undo work under the hood?
**Mode:** no-ai

Every pod template version is a ReplicaSet kept at 0 replicas (up to
`revisionHistoryLimit`, default 10). Its revision number is the
`deployment.kubernetes.io/revision` annotation. `rollout undo` copies the
template of the previous (or `--to-revision=N`) ReplicaSet back into the
Deployment. That template already has a ReplicaSet, so the controller scales
that one up with the normal rolling strategy and gives it the next revision
number; the old number disappears from history. No image is rebuilt and
nothing is pulled if the node still has the image.

**Follow-ups:**
- What happens if revisionHistoryLimit is 0? (Old ReplicaSets are deleted, and undo has nothing to go back to.)
- What is the risk of an emergency undo? (Git still says the bad version; the next apply or GitOps sync re-deploys it.)

### Q: An AI assistant suggests this for a "fast, safe" deploy of shop (4 replicas). Review it.
**Mode:** ai-pair

```yaml
spec:
  replicas: 4
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 0
      maxUnavailable: 100%
  template:
    spec:
      containers:
      - name: web
        image: nginx:latest
```

and the pipeline step `kubectl apply -f shop.yaml && echo deployed`.

Problems:
1. `maxUnavailable: 100%` with `maxSurge: 0` lets the controller kill all 4
   old pods at once before any new pod is Ready. That is a Recreate in
   disguise: downtime on every deploy, and total outage if the image is bad.
2. `nginx:latest` is not a version. The template does not change when
   "latest" moves, so no rollout happens, and pods started at different times
   may run different code. Rollback is meaningless. Pin `nginx:1.28-alpine`.
3. `kubectl apply && echo deployed` only proves the API accepted the object,
   not that pods came up. The pipeline must run
   `kubectl rollout status deploy/shop --timeout=120s` and undo on failure.
4. No change-cause and no readiness probe.

Fix:

```yaml
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  template:
    spec:
      containers:
      - name: web
        image: nginx:1.28-alpine
```

```
kubectl apply -f shop.yaml
kubectl rollout status deploy/shop --timeout=120s || { kubectl rollout undo deploy/shop; exit 1; }
```

How I verify: in a test cluster, apply a bad tag (`nginx:9.9-missing`) and
watch `kubectl get rs -w`: the old ReplicaSet must keep 4 Ready pods, the
rollout status must fail, and the undo must bring the Deployment back to the
1.28 ReplicaSet.

**Follow-ups:**
- The AI says "use Recreate, it is simpler". When is that acceptable? (When mixed versions are worse than a short outage, for example a non-backward-compatible schema migration.)
- How do you make the undo tell you why? (Annotate change-cause on each rollout, or keep the history in git and the CI log.)

### Q: What is the difference between a rolling update and blue-green or canary deployment?
**Mode:** no-ai

- **Rolling update** (built in): replaces pods gradually inside one
  Deployment. Old and new versions serve at the same time for a while,
  roughly in proportion to their pod counts. Cheap, but you cannot send
  only 5% of traffic to the new version or switch back instantly.
- **Blue-green**: run a full second copy (green) next to the old one (blue),
  test it, then switch the Service selector or the ingress from blue to green
  in one step. Instant switch and instant switch-back, but double capacity.
- **Canary**: send a small share of traffic (1%, 5%, 25%) to the new version,
  watch error rates, then increase. Needs traffic splitting (an ingress
  controller, a service mesh, or Argo Rollouts / Flagger).

**Follow-ups:**
- How would you do blue-green with plain Kubernetes objects? (Two Deployments shop-blue and shop-green with a version label; the Service selector picks one; change the selector to switch.)
- Why must the app be backward compatible during a rolling update? (Old and new pods serve at the same time and share the same database.)
