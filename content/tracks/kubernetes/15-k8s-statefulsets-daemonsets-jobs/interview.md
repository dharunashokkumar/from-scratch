### Q: When would you use a StatefulSet instead of a Deployment? What exactly does it guarantee?
**Mode:** no-ai

Use a StatefulSet when each copy has an **identity**: databases (Postgres with
a primary and replicas), message brokers (Kafka, RabbitMQ), consensus systems
(etcd, ZooKeeper). It guarantees three things a Deployment does not:

1. **Stable names**: `web-0`, `web-1`, ... A replacement pod gets the same name.
2. **Stable storage**: `volumeClaimTemplates` creates one PVC per ordinal
   (`data-web-0`). The PVC outlives the pod; the new `web-0` mounts the same one.
   PVCs are kept on scale-down and on StatefulSet deletion by default.
3. **Ordering**: with `OrderedReady`, pods start 0, 1, 2 (each waits for the
   previous to be Ready), stop in reverse, and roll out from the highest ordinal down.

Plus per-pod DNS through a **headless Service** (`clusterIP: None`) named in
`serviceName`: `web-0.web.default.svc.cluster.local`.

What it does **not** do: it does not set up replication. The app (or an
operator like CloudNativePG) still has to make web-1 follow web-0. And the IP
still changes on restart, so peers must use the DNS name.

**Follow-ups:**
- How do the replicas find the primary? (By DNS name, `pg-0.pg`, through the headless Service.)
- What happens to the data if you delete the StatefulSet? (PVCs stay by default; `persistentVolumeClaimRetentionPolicy` can change that.)
- When would you use `podManagementPolicy: Parallel`? (When the app does not need ordered startup and you want faster scaling.)
- Would you run Postgres in Kubernetes for a startup? (Often a managed database is the better call; a StatefulSet means you own backups, failover and upgrades.)

### Q: How do you run an agent on every node, and what can stop it from landing on some nodes?
**Mode:** no-ai

A **DaemonSet**. It has no replica count; the controller runs one pod on each
node that matches, and adds or removes pods as nodes join or leave. Agents
usually mount the node's folders with `hostPath` (for example `/var/log`) and
learn their node name through the downward API (`spec.nodeName`).

Things that keep it off a node:
1. **Taints** without a matching toleration (control-plane nodes are often
   tainted `NoSchedule`; add a toleration if the agent must run there).
2. A `nodeSelector` or node affinity in the DaemonSet template that the node
   does not match (sometimes that is the point: GPU agents only on GPU nodes).
3. Not enough CPU or memory on that node for the pod's requests.

Check with `kubectl get ds`: DESIRED vs CURRENT vs READY, and
`kubectl describe ds` for the events.

**Follow-ups:**
- How does a DaemonSet roll out a new version? (RollingUpdate, by default one node at a time: `maxUnavailable: 1`.)
- Why not a Deployment with replicas = node count? (Nothing forces one per node, and new nodes get nothing.)

### Q: Explain completions, parallelism, backoffLimit and restartPolicy in a Job.
**Mode:** no-ai

- `completions`: how many pods must exit 0 (default 1).
- `parallelism`: how many pods may run at once.
- `backoffLimit`: failed retries before the Job is marked Failed
  (`BackoffLimitExceeded`), default 6; retries wait 10 s, 20 s, 40 s ... up to 6 min.
- `restartPolicy`: `Never` makes a new pod per failure (you keep every failed
  pod and its logs); `OnFailure` restarts the container inside the same pod
  (RESTARTS climbs). `Always` is not allowed in a Job.

Example: completions 3, parallelism 2 runs 2 pods, then 1, then the Job is
Complete 3/3. Also mention `activeDeadlineSeconds` (hard time limit) and
`ttlSecondsAfterFinished` (auto-delete), because without it finished Jobs pile up.

**Follow-ups:**
- A Job's pods show Completed but the Job never finishes. Why? (Completions is higher than the number that succeeded, or a pod is still running, for example a sidecar that never exits.)
- How do you run a CronJob's job right now? (`kubectl create job x --from=cronjob/name`.)

### Q: A CronJob created two Jobs running at the same time, and the cluster has hundreds of old Job pods. Explain and fix.
**Mode:** no-ai

Two at once: the default `concurrencyPolicy: Allow` starts a new run even if
the last one is still running. Fix with `Forbid` (skip the new run) or
`Replace` (kill the old run), and make the job idempotent anyway.

Hundreds of old pods: history limits were raised or someone created Jobs by
hand without cleanup. Defaults are `successfulJobsHistoryLimit: 3` and
`failedJobsHistoryLimit: 1`; for standalone Jobs set `ttlSecondsAfterFinished`.

Also check `startingDeadlineSeconds` (a run missed by more than this is
skipped) and the time zone (`spec.timeZone`; otherwise the controller's zone,
usually UTC), because "it ran at the wrong hour" is the other classic.

**Follow-ups:**
- What does the number in a CronJob's Job name mean? (The scheduled time in minutes since the Unix epoch.)
- How do you pause a CronJob during an incident? (`kubectl patch cronjob x -p '{"spec":{"suspend":true}}'`.)

### Q: An AI assistant wrote this StatefulSet for a 3-node Postgres. Review it.
**Mode:** ai-pair

```yaml
apiVersion: v1
kind: Service
metadata:
  name: pg
spec:
  selector: {app: pg}
  ports: [{port: 5432}]
---
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: pg
spec:
  serviceName: postgres
  replicas: 3
  selector:
    matchLabels: {app: pg}
  template:
    metadata:
      labels: {app: pg}
    spec:
      containers:
      - name: pg
        image: postgres:latest
        volumeMounts:
        - {name: data, mountPath: /var/lib/postgresql/data}
      volumes:
      - name: data
        emptyDir: {}
```

Problems:
1. The Service is **not headless** (no `clusterIP: None`) and `serviceName:
   postgres` does not even match its name `pg`, so `pg-0.pg` never resolves.
2. Storage is an `emptyDir`: data dies with the pod. Use `volumeClaimTemplates`
   so each ordinal gets its own PVC.
3. `postgres:latest`: not pinned; a restart can silently upgrade the major
   version and refuse to start on the old data directory. Pin `postgres:17.2`.
4. No password or config (`POSTGRES_PASSWORD` from a Secret), no resource
   requests, no readiness probe (`pg_isready`).
5. Three replicas do not make a cluster: nothing configures replication. Use an
   operator (CloudNativePG) or a managed database.

Fixed core:

```yaml
spec:
  clusterIP: None          # in the Service named pg
---
spec:
  serviceName: pg
  template:
    spec:
      containers:
      - name: pg
        image: postgres:17.2
        envFrom: [{secretRef: {name: pg-secret}}]
        volumeMounts: [{name: data, mountPath: /var/lib/postgresql/data}]
  volumeClaimTemplates:
  - metadata: {name: data}
    spec:
      accessModes: [ReadWriteOnce]
      resources: {requests: {storage: 10Gi}}
```

How I verify: `kubectl get pvc` shows `data-pg-0..2` Bound; from a pod,
`getent hosts pg-0.pg` returns pg-0's IP; write a row, `kubectl delete pod
pg-0`, and the row is still there after it comes back.

**Follow-ups:**
- Why does the image tag matter more for a database than for nginx? (Data format is tied to the major version.)
- How would you back it up? (Volume snapshots plus logical dumps from a CronJob, tested by restoring.)
