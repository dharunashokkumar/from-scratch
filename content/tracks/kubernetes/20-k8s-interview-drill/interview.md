### Q: Explain the Kubernetes architecture. What runs on the control plane and what runs on a node?
**Mode:** no-ai

**Control plane:**
- **kube-apiserver**: the only entry point. Every client (kubectl, controllers,
  kubelets) talks to it over HTTPS. It authenticates, authorizes (RBAC), runs
  admission (defaults, policies), validates and stores objects.
- **etcd**: a consistent key-value store holding all cluster state. Only the API
  server talks to it. Back it up: losing etcd means losing the cluster's state.
- **kube-scheduler**: watches pods with no node, filters nodes that fit
  (resources, taints, affinity, volumes), scores the rest, binds the pod.
- **kube-controller-manager**: many control loops (Deployment, ReplicaSet,
  Node, Job, EndpointSlice, ServiceAccount...). Each compares desired with
  actual state and acts on the difference.
- (cloud-controller-manager: load balancers, routes, node lifecycle in a cloud.)

**Every node:** **kubelet** (starts the pods bound to its node through the
container runtime, runs probes, reports status), a **container runtime**
(containerd, via CRI), **kube-proxy** (programs iptables/IPVS for Services;
some CNIs replace it), and the **CNI plugin** that gives pods IPs.

The key idea: nothing pushes commands to nodes. Everyone watches the API
server and reconciles.

**Follow-ups:**
- What happens to running pods if the control plane goes down? (They keep running; nothing new is scheduled, and nothing heals.)
- How many etcd members and why odd? (3 or 5; quorum is a majority, so 3 survives 1 failure, 5 survives 2.)
- In the lab it is k3s: what is different? (One binary, SQLite or embedded etcd, Traefik and local-path bundled; same API.)

### Q: What exactly happens when you run `kubectl apply -f deployment.yaml`?
**Mode:** no-ai

1. kubectl reads the file, works out a patch against the last-applied state,
   and sends it to the API server.
2. The API server authenticates you, checks RBAC (`create deployments` in that
   namespace), runs mutating and validating admission (defaults, policy
   engines, quotas), validates the schema, and writes the Deployment to etcd.
3. The **Deployment controller** sees a Deployment with no matching
   ReplicaSet and creates one for this pod template.
4. The **ReplicaSet controller** sees want N, have 0, and creates N pod
   objects with an empty `nodeName` (Pending).
5. The **scheduler** sees unscheduled pods, filters and scores nodes, and binds
   each pod to a node.
6. The **kubelet** on that node sees a pod bound to it, asks containerd to
   pull the image and start the containers, runs the probes and reports
   status: Running, then Ready.
7. The **EndpointSlice controller** adds ready pods that match a Service's
   selector; **kube-proxy** on every node updates its rules; CoreDNS already
   resolves the Service name.
8. The Deployment controller marks the Deployment Available;
   `kubectl rollout status` returns.

**Follow-ups:**
- What does `kubectl apply` do differently from `kubectl create`? (Apply is declarative and idempotent, it merges with last-applied/server-side apply; create fails if the object exists.)
- Where could it stop, and how would you see it? (RBAC forbidden at step 2; Pending at step 5 with FailedScheduling events; ImagePullBackOff at step 6; no endpoints at step 7.)

### Q: Pod vs Deployment vs StatefulSet vs DaemonSet vs Job. When do you use each?
**Mode:** no-ai

- **Pod**: one or more containers sharing an IP and volumes, on one node.
  Never run bare pods in production: nothing recreates them.
- **Deployment**: stateless replicas (web servers, APIs). Manages ReplicaSets,
  gives rolling updates and rollback. Pods are interchangeable, random names.
- **StatefulSet**: stateful apps (databases, Kafka, ZooKeeper). Stable names
  (`db-0`, `db-1`), stable DNS through a headless Service, one PVC per pod
  from `volumeClaimTemplates` that follows the pod, ordered start and stop.
- **DaemonSet**: one pod per node (log shippers, monitoring agents, CNI).
  New nodes get one automatically.
- **Job / CronJob**: run to completion (migrations, reports), with retries
  (`backoffLimit`); CronJob creates Jobs on a schedule.

**Follow-ups:**
- Why not run a database as a Deployment with a PVC? (All replicas would share one RWO volume or need separate identities; no stable names, no ordered start.)
- What does scaling a StatefulSet from 3 to 2 do to the data of db-2? (The pod goes; its PVC stays by default.)

### Q: How do Services work, and what are the Service types?
**Mode:** no-ai

A Service gives a stable virtual IP and DNS name to a changing set of pods.
Its **selector** picks pods by label; only **ready** pods become endpoints
(EndpointSlices). kube-proxy on every node turns the ClusterIP into rules that
forward to one of the endpoints. Types:
- **ClusterIP** (default): reachable only inside the cluster.
- **NodePort**: also opens a port (30000-32767) on every node.
- **LoadBalancer**: also asks the cloud for an external load balancer.
- **ExternalName**: a DNS CNAME to an outside name, no proxying.
- **Headless** (`clusterIP: None`): no virtual IP; DNS returns the pod IPs,
  used by StatefulSets.

`port` is the Service's port, `targetPort` the container's port (number or
name). Most "Service does not work" problems are a selector that matches
nothing, pods that are not ready, or a wrong targetPort.

**Follow-ups:**
- How does a pod reach the Service `notes` in namespace `apps`? (`notes.apps.svc.cluster.local`, or `notes` from inside the same namespace, through CoreDNS.)
- Ingress vs LoadBalancer Service? (One L4 LB per Service vs one L7 entry point routing many hosts and paths to many Services.)

### Q: Liveness, readiness and startup probes: what does each do and what goes wrong?
**Mode:** no-ai

- **Readiness**: "may this pod get traffic?" Failure removes it from
  endpoints; the container keeps running. Use it for warm-up and temporary
  overload.
- **Liveness**: "is it stuck?" Failure makes the kubelet **restart the
  container**. Use it for deadlocks that never recover on their own.
- **Startup**: "has it finished starting?" Until it passes, liveness and
  readiness are not run; protects slow starters from being killed.

Classic mistakes: liveness pointing at a dependency (the database is slow, so
every pod restarts at once: a self-inflicted outage); the same strict check for
liveness and readiness; a liveness probe with no startup probe on a slow app
(CrashLoopBackOff); probes on the wrong port (the incident drill: pods
Running 0/1, 503).

**Follow-ups:**
- What does a missing readiness probe cause during a rolling update? (New pods get traffic before the app listens: errors during every deploy.)

### Q: Requests vs limits, QoS classes, and what OOMKilled means.
**Mode:** no-ai

- **Requests** are what the scheduler reserves: a pod is placed only on a
  node whose allocatable minus other requests fits it. HPA percentages are
  relative to requests.
- **Limits** are enforced at runtime by cgroups: CPU over the limit is
  **throttled** (slower, not killed); memory over the limit gets the container
  **OOMKilled** (exit code 137, `Reason: OOMKilled` in Last State).
- **QoS**: Guaranteed (requests == limits for every container), Burstable
  (some requests), BestEffort (none). Under node memory pressure the kubelet
  evicts BestEffort first, then Burstable pods over their requests.

Practice: always set memory requests and limits; set CPU requests; many teams
skip CPU limits to avoid throttling latency-sensitive services.

**Follow-ups:**
- Pod restarts with 137 but no OOMKilled reason? (Killed by SIGKILL from elsewhere: liveness failure after the grace period, or node-level OOM.)
- How do you find what memory a pod really uses? (`kubectl top pod --sort-by=memory`, metrics-server; dashboards over time.)

### Q: A pod is in CrashLoopBackOff. Walk me through debugging it.
**Mode:** no-ai

1. `kubectl get pod x` shows restarts climbing; CrashLoopBackOff means the
   container keeps exiting and the kubelet waits longer each time (10 s, 20 s,
   ... up to 5 minutes).
2. `kubectl logs x --previous` (`-c name` for multi-container): the last words
   of the crashed container are usually the answer.
3. `kubectl describe pod x`: Last State (exit code, reason), events (liveness
   failures, OOMKilled, mount problems).
4. Exit codes: 1 = app error (config, missing env, cannot reach a
   dependency), 127 = command not found, 137 = SIGKILL (OOM or liveness),
   143 = SIGTERM.
5. Check what changed: image, command/args, ConfigMap/Secret values, probes,
   resources (`kubectl rollout history`, Git).
6. To look inside a container that dies at once: `kubectl debug` with an
   ephemeral container, or run the same image with `command: ["sleep", "3600"]`
   and start the app by hand.

**Follow-ups:**
- The logs are empty. Now what? (The process died before logging: wrong command, missing binary, permission; describe shows the exit code; try the image with a shell.)

### Q: A pod is stuck in Pending. What are the possible reasons?
**Mode:** no-ai

Pending means the scheduler has not placed it (or it is waiting for volumes).
`kubectl describe pod` Events, or the PodScheduled condition, say why:
1. **Insufficient cpu / memory**: requests larger than any node's free
   allocatable (the lab: 64 CPUs requested on a 4-CPU node). Lower the request
   or add nodes (cluster autoscaler).
2. **Taints** without matching tolerations (`node(s) had untolerated taint`).
3. **nodeSelector / node affinity** that no node matches.
4. **Pod anti-affinity** that cannot be satisfied (2 replicas, 1 node).
5. **PVC not bound**: no StorageClass, no matching PV, wrong zone.
6. **ResourceQuota / LimitRange** rejections show up on the ReplicaSet events
   instead (the pod is never created).

Then fix the owner (Deployment, StatefulSet), not the pod: most pod spec
fields are immutable.

**Follow-ups:**
- Pending vs ContainerCreating? (Pending without a node = scheduling; ContainerCreating = scheduled, the kubelet is pulling images or mounting volumes.)

### Q: How does a rolling update work, and how do you roll back?
**Mode:** no-ai

Changing the pod template (image, env, probes) makes the Deployment create a
**new ReplicaSet** and shift replicas over: up to `maxSurge` extra pods, at
most `maxUnavailable` missing (defaults 25% each, rounded up and down). New
pods count only when **Ready**, so a broken version stalls the rollout and the
old pods keep serving (the lab: 3 old pods served while 2 new pods sat in
ImagePullBackOff). `progressDeadlineSeconds` marks it failed. Commands:
`kubectl rollout status deploy/x`, `kubectl rollout history deploy/x`,
`kubectl rollout undo deploy/x [--to-revision=N]`, `kubectl rollout pause`.
Rollback re-uses the old ReplicaSet and becomes a new revision. Scaling does
not create a revision; only template changes do. With Helm, use
`helm rollback` instead so the whole release goes back together.

**Follow-ups:**
- How do you get zero downtime? (Readiness probes, maxUnavailable 0, enough replicas, a preStop sleep and graceful SIGTERM handling, PodDisruptionBudgets for node drains.)
- What is Recreate? (Kill all old pods first; used when two versions must not run together.)

### Q: How does RBAC work? Give an example.
**Mode:** no-ai

A **Role** (namespaced) or **ClusterRole** (cluster-wide) lists rules: API
groups, resources and verbs (`get`, `list`, `watch`, `create`, `update`,
`patch`, `delete`). A **RoleBinding** or **ClusterRoleBinding** grants it to
subjects: users, groups or **ServiceAccounts** (identities for pods). Example:
a CI ServiceAccount `deployer` in namespace `shop` gets a Role allowing
`get, list, patch, update` on `deployments` and `get, list` on `pods`, bound
with a RoleBinding in `shop` only. RBAC is allow-only; there are no deny
rules. Test with `kubectl auth can-i patch deployments -n shop
--as=system:serviceaccount:shop:deployer`.

**Follow-ups:**
- Why is `get secrets` in a whole namespace dangerous? (It reads every Secret, including Helm release history and tokens.)
- Why can a user who can create pods often escalate? (They can mount any Secret or ServiceAccount in that namespace into a pod.)

### Q: How do you handle Secrets securely in Kubernetes?
**Mode:** no-ai

- A Secret is only **base64**, not encryption. Turn on **encryption at rest**
  for etcd (or use a KMS provider).
- Restrict `get/list/watch secrets` with RBAC; give pods their own
  ServiceAccounts with least privilege; disable token automount when not
  needed.
- Do not put secrets in images, Git, Helm `--set` values (they land in release
  Secrets) or logs. Use an external store (Vault, cloud secret managers) with
  the External Secrets Operator or CSI driver, or Sealed Secrets for GitOps.
- Prefer mounted files over env vars (env leaks into crash dumps and
  `describe`-like tooling; files can rotate without a restart).
- Rotate, and audit who reads them.

**Follow-ups:**
- Can a ConfigMap hold a password if the namespace is private? (No: ConfigMaps are readable more widely and never encrypted at rest.)

### Q: How does the HPA decide how many replicas to run?
**Mode:** no-ai

The Horizontal Pod Autoscaler reads metrics (CPU and memory from
metrics-server, or custom/external metrics), compares them to a target and
computes `desired = ceil(currentReplicas x currentValue / targetValue)`,
clamped to `minReplicas`..`maxReplicas`. Example: 2 pods at 180% of their CPU
request with a 60% target -> ceil(2 x 180 / 60) = 6. CPU utilisation is
relative to **requests**, so pods without CPU requests cannot be scaled on
CPU. It checks every 15 s; scale-down waits a stabilisation window (5 minutes
by default) to avoid flapping.

**Follow-ups:**
- HPA vs VPA vs Cluster Autoscaler? (More pods vs bigger requests per pod vs more nodes.)
- Why might HPA show `<unknown>`? (No metrics-server, or no requests set.)

### Q: A node shows NotReady. What do you check, and what happens to its pods?
**Mode:** no-ai

NotReady means the kubelet stopped renewing its heartbeat (Lease) or reports a
bad condition. Check `kubectl describe node` (Conditions: MemoryPressure,
DiskPressure, PIDPressure, Ready, and the reason), then on the node:
`systemctl status kubelet`, `journalctl -u kubelet`, the container runtime,
disk space (`df -h`; image GC), certificates, network to the API server. The
node gets taints `node.kubernetes.io/not-ready` / `unreachable`; pods tolerate
them for 300 s by default, then they are evicted, and controllers recreate
them on healthy nodes. Bare pods are not recreated. StatefulSet pods are not
replaced until the old pod is confirmed gone (to avoid two `db-0`s).

**Follow-ups:**
- How do you take a node out for maintenance? (`kubectl cordon`, `kubectl drain --ignore-daemonsets`, respecting PodDisruptionBudgets, then `uncordon`.)

### Q: An AI assistant generated this Deployment for Anu's notes API. Review it.
**Mode:** ai-pair

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: notes
spec:
  replicas: 3
  selector:
    matchLabels: {app: notes}
  template:
    metadata:
      labels: {app: note}
    spec:
      containers:
        - name: notes
          image: notes:latest
          env:
            - name: DB_PASSWORD
              value: "S3cret!"
          livenessProbe:
            httpGet: {path: /db-check, port: 8080}
          resources:
            limits: {memory: 64Mi}
          securityContext:
            privileged: true
```

Model answer, worst first:
1. **Selector `app: notes` vs template label `app: note`**: the API server
   rejects it ("selector does not match template labels"). Use one label.
2. **Password in plain env in the manifest**: it sits in Git and in the object
   for anyone who can read Deployments. Use a Secret and `secretKeyRef` (or an
   external secret store).
3. **`privileged: true`**: full access to the host. Remove; add
   `runAsNonRoot: true`, `allowPrivilegeEscalation: false`, drop capabilities.
4. **`:latest`**: not reproducible, rollbacks do not work, pulls every time.
   Pin a version or digest.
5. **Liveness probe on a DB check**: a slow database restarts every pod at
   once. Liveness should check only the process; add a **readiness** probe
   (it has none, so pods get traffic before they listen).
6. **Only a 64Mi memory limit, no requests**: likely OOMKilled and scheduled
   without reservation. Set requests and limits from measured usage.

How I verify: `kubectl apply --dry-run=server -f notes.yaml` (catches the
selector), a policy check (kube-score, Kyverno/Pod Security admission
`restricted`), deploy to a test namespace, `kubectl rollout status`,
`kubectl top pod` under load, and kill the DB to prove pods stay alive.

**Follow-ups:**
- Which of these would Pod Security Admission `restricted` block? (privileged, missing runAsNonRoot, privilege escalation, capabilities.)

### Q: In a live round you can use an AI. It suggests these commands for "the orders pods keep getting OOMKilled". What do you do?
**Mode:** ai-pair

The AI suggests:
1. `kubectl delete pods --all` "to reset them".
2. `kubectl set resources deploy/orders --limits=memory=8Gi`.
3. `kubectl top pod -l app=orders --sort-by=memory` and
   `kubectl describe pod <name>` to confirm OOMKilled and see usage.
4. `kubectl edit deploy orders` to remove all resource limits.

Model answer:
- **Run 3 first**: it is read-only and gives evidence (Last State OOMKilled,
  exit 137, real usage vs the limit). Never change anything before confirming.
- **Reject 1**: deleting pods changes nothing (the same limit applies to new
  pods) and drops in-flight work, without `-n` or a selector it hits every pod
  in the namespace.
- **Reject 2 as written**: 8Gi is a guess; it may make pods unschedulable or
  hide a leak. Set the limit from measured usage plus headroom (for example
  p99 x 1.3), set the request too, in the manifest or chart, through a reviewed
  change.
- **Reject 4**: no limit means one leaking pod can push the whole node into
  memory pressure and get other pods evicted.
- Then check for a leak: does memory grow steadily over time
  (dashboard) or jump on certain jobs? If it grows, fix the code; limits only
  contain the damage.

How I verify: after the change, `kubectl rollout status`, restarts stop
climbing, `kubectl top` stays under the new limit during a load test.

**Follow-ups:**
- What would you put in the AI's instructions to make it safer here? (Read-only commands only unless approved; always scope with -n and labels; explain each write.)

### Q: How do you deploy to Kubernetes from CI/CD safely?
**Mode:** ai-pair

Model answer: build and scan the image, tag it with the Git SHA (never
`latest`), push it; then render and validate manifests (`helm template` or
`kustomize build` piped into a schema/policy check, `kubectl diff` or
`--dry-run=server` against the cluster); deploy with
`helm upgrade --install --atomic --timeout` (or let Argo CD/Flux sync from
Git); wait for `rollout status`; run a smoke test through the real entry point
(curl through the ingress); roll back automatically on failure. The pipeline
uses its own ServiceAccount with RBAC limited to its namespaces. Progressive
delivery (canary with Argo Rollouts or Flagger) limits the blast radius for
risky services. If an AI writes the pipeline, check that it pins image tags,
does not print secrets in logs, scopes credentials, and actually fails the job
when the rollout fails.

**Follow-ups:**
- Push vs pull (GitOps)? (CI pushes with cluster credentials vs an in-cluster agent pulls from Git; GitOps keeps credentials inside the cluster and makes Git the audit log.)
