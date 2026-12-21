---
id: k8s-statefulsets-daemonsets-jobs
title: StatefulSets, DaemonSets, Jobs and CronJobs
track: kubernetes
level: 2
minutes: 55
prerequisites: [k8s-deployments-replicasets, k8s-volumes-pvcs]
skills: [statefulset, headless-service, volume-claim-templates, daemonset, job, cronjob]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A Deployment is perfect for Ravi's `shop`: every nginx pod is the same, any
pod can die, a new one with a random name takes its place, and nobody cares.
But not every program is like that:

- A **database** (Postgres, MySQL, Redis, Kafka, etcd) needs each copy to keep
  **its own disk** and **its own name**, because copy 0 is the leader and
  copy 1 copies from it. That is a **StatefulSet**.
- A **log collector** or a **node metrics exporter** must run **exactly once on
  every machine** in the cluster, because it reads that machine's files. That is
  a **DaemonSet**.
- The `orders` team needs a report that runs, finishes and **stops**, and a
  cleanup that runs **every night at 02:00**. A Deployment would restart them
  forever. That is a **Job** and a **CronJob**.

Interviewers love "Deployment vs StatefulSet?", "how would you run a log agent
on every node?" and "your CronJob ran twice at the same time, why?". This lesson
gives you the four workload types besides Deployment, what each guarantees,
and the exact YAML.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of an **apartment building** with a building
manager (the controller) who reads a notice board (etcd) and makes reality
match it.

- The **hotel wing** is a Deployment: guests get any free room, rooms have
  random numbers, and when a guest leaves nobody keeps their things.
- The **flats** are a StatefulSet: **flat 0** and **flat 1** have fixed door
  numbers. Each flat has its **own locker in the basement** with the same
  number. If the tenant of flat 0 moves out, the next tenant of flat 0 gets
  **locker 0 back, with everything still inside**. Tenants move in one by one,
  0 then 1, and move out in reverse, 1 then 0.
- The building has a **direct-dial phone list**: "flat 0 = this number, flat 1
  = that number". No reception desk in between. That is the headless Service.
- Every **floor** has **exactly one security guard**. Build a new floor, a
  guard appears there. Remove a floor, its guard leaves. That is a DaemonSet.
- A **repair crew** is hired to paint 3 walls and then go home. That is a Job.
- The **cleaning rota** on the notice board says "every morning at 06:00".
  Each morning it hires a new crew. That is a CronJob.

- StatefulSet = the flats (fixed names `web-0`, `web-1`, started in order)
- ordinal = the flat number (0, 1, 2 ... never random letters)
- volumeClaimTemplates = the rule "every flat gets its own locker" (one PVC per pod)
- PVC `data-web-0` = locker 0 (stays even when the tenant leaves)
- headless Service = the direct-dial phone list (`clusterIP: None`, one DNS name per pod)
- `web-0.web` = "flat 0 in building web" (a DNS name that always means that one pod)
- DaemonSet = one guard per floor (one pod per node)
- node = a floor of the building (a machine)
- Job = the repair crew (pods that run to the end and stop)
- completions = how many walls must be painted (successful pods needed)
- parallelism = how many painters work at the same time
- backoffLimit = how many failed attempts before the manager gives up
- ttlSecondsAfterFinished = how long the crew's receipt stays on the board
- CronJob = the cleaning rota (creates a new Job on a schedule)
- concurrencyPolicy = what to do if yesterday's crew is still working

The workload types side by side:

```
type          pod names          storage                    runs until       typical use
------------  -----------------  -------------------------  ---------------  ---------------------------
Deployment    shop-7c9f-x2k4p    shared or none             forever          stateless web, APIs
StatefulSet   web-0, web-1       one PVC per pod, kept      forever          databases, queues, etcd
DaemonSet     log-agent-hf87l    usually hostPath (node's)  forever          log/metrics agents, CNI
Job           orders-report-8cj  none needed                success (exit 0) reports, migrations, batch
CronJob       (creates Jobs)     none needed                each run ends    nightly cleanup, backups

CronJob concurrencyPolicy (what if the last run is still going?)
Allow     start the new run anyway        (two runs at once, the default)
Forbid    skip the new run                (old run keeps going)
Replace   kill the old run, start new     (only the newest survives)
```

🎬 **What the controllers do, step by step.** You apply a headless Service
`web`, a StatefulSet `web` (2 replicas, a 64Mi volume claim template `data`),
then a Job `orders-report` (completions 3, parallelism 2), then a Job
`orders-bad` that always exits 1 (backoffLimit 2).

```
event / control-loop round            state after it
------------------------------------  ----------------------------------------------------------
kubectl apply -f web.yaml             etcd: Service web (clusterIP None), StatefulSet web replicas=2
sts round 1: have 0, want 2           create PVC data-web-0 + pod web-0 (Pending: waits for disk)
                                      web-1 NOT created yet (OrderedReady: one at a time)
local-path provisions the disk        data-web-0 Bound; web-0 ContainerCreating -> Running
sts round 2: web-0 Ready              create PVC data-web-1 + pod web-1
sts round 3: web-1 Ready              have 2 Ready, want 2 -> nothing to do, loop rests
                                      DNS: web-0.web -> 10.42.0.8, web-1.web -> 10.42.0.10
kubectl delete pod web-0              web-0 gone; PVC data-web-0 still Bound (lockers stay)
sts round 4: have 1, want 2           create pod web-0 again, SAME name, mounts SAME data-web-0
                                      new IP 10.42.0.14; DNS web-0.web now -> 10.42.0.14
                                      the file written before is still there
sts round 5: have 2 Ready             nothing to do
kubectl scale sts web --replicas=3    round 6: create data-web-2 + web-2 (after web-1 is Ready)
kubectl scale sts web --replicas=2    round 7: delete web-2 (highest number first)
                                      PVC data-web-2 STAYS (scale back up -> same data returns)

kubectl apply -f job.yaml             Job orders-report: completions 3, parallelism 2
job round 1: succeeded 0, active 0    create 2 pods (parallelism 2)
both pods exit 0                      succeeded 2, active 0
job round 2: need 1 more              create 1 pod (only 1 left to do)
it exits 0                            succeeded 3
job round 3: succeeded 3 = 3          condition Complete; no new pods; loop stops

kubectl apply -f bad-job.yaml         Job orders-bad: backoffLimit 2, restartPolicy Never
attempt 1 exits 1                     failed 1 (allowed: 2) -> wait ~10 s
attempt 2 exits 1                     failed 2 (allowed: 2) -> wait ~20 s
attempt 3 exits 1                     failed 3 > 2 -> condition Failed, BackoffLimitExceeded
                                      no more pods; loop stops; failed pods kept for logs
```

What if you give a StatefulSet a normal Service (with a cluster IP) instead of
a headless one? `web-0.web` does not resolve, so the replica that must talk to
"the leader, web-0" cannot find it, and the database never forms a cluster.

## Learn

### 1. StatefulSet: pets with names and their own disks

A StatefulSet is like a Deployment with three extra promises:

1. **Stable names.** Pods are called `<statefulset>-<ordinal>`: `web-0`,
   `web-1`, `web-2`. A replaced pod gets the **same** name.
2. **Ordered start and stop.** With the default `podManagementPolicy:
   OrderedReady`, `web-1` is created only after `web-0` is Running and Ready.
   Scaling down removes the **highest** number first. Rolling updates also go
   from the highest number down.
3. **Stable storage.** `volumeClaimTemplates` makes **one PVC per pod**, named
   `<template>-<pod>`: `data-web-0`, `data-web-1`. When a pod is deleted, its
   PVC stays, and the new pod with the same name mounts the same PVC.

The full manifest for this lesson (Service first, StatefulSet second):

```yaml
apiVersion: v1
kind: Service
metadata:
  name: web
spec:
  clusterIP: None          # headless: no virtual IP, DNS returns pod IPs
  selector:
    app: web
  ports:
  - port: 80
    name: http
---
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: web
spec:
  serviceName: web         # MUST name the headless Service: gives web-0.web DNS
  replicas: 2
  selector:
    matchLabels:
      app: web
  template:
    metadata:
      labels:
        app: web
    spec:
      containers:
      - name: nginx
        image: nginx:1.27-alpine
        ports:
        - containerPort: 80
          name: http
        volumeMounts:
        - name: data                       # same name as the template below
          mountPath: /usr/share/nginx/html
  volumeClaimTemplates:
  - metadata:
      name: data
    spec:
      accessModes: ["ReadWriteOnce"]
      resources:
        requests:
          storage: 64Mi
```

Apply it and watch (real output from the lab):

```
$ kubectl apply -f web.yaml
service/web created
statefulset.apps/web created
$ kubectl rollout status statefulset/web --timeout=120s
Waiting for 2 pods to be ready...
Waiting for 1 pods to be ready...
partitioned roll out complete: 2 new pods have been updated...
$ kubectl get pods -l app=web -o wide
NAME    READY   STATUS    RESTARTS   AGE   IP           NODE
web-0   1/1     Running   0          13s   10.42.0.8    lab
web-1   1/1     Running   0          5s    10.42.0.10   lab
$ kubectl get pvc
NAME         STATUS   VOLUME                                     CAPACITY   ACCESS MODES   STORAGECLASS
data-web-0   Bound    pvc-7dc1c005-e3aa-4935-af53-f24d28c9c073   64Mi       RWO            local-path
data-web-1   Bound    pvc-00ea729f-bfba-4fc1-b5fa-62a5383222d9   64Mi       RWO            local-path
```

Look at the AGE column: `web-0` is 8 seconds older than `web-1`. That gap is
the "one at a time" rule.

### 2. The headless Service and per-pod DNS

A normal Service has one cluster IP and load-balances across pods. A
**headless** Service (`clusterIP: None`) has **no** IP. Instead CoreDNS
answers with the pod IPs directly, and, because the StatefulSet's
`serviceName` points at it, every pod gets its **own** DNS name:

```
<pod>.<service>.<namespace>.svc.cluster.local
web-0.web.default.svc.cluster.local      (short form inside the namespace: web-0.web)
```

Proof from the lab. Each pod gets a different page, then `web-1` asks for
`web-0` by name:

```
$ for i in 0 1; do kubectl exec web-$i -- sh -c "echo hello from web-$i > /usr/share/nginx/html/index.html"; done
$ kubectl exec web-1 -- wget -qO- web-0.web
hello from web-0
$ kubectl exec web-1 -- getent hosts web-0.web
10.42.0.14        web-0.web.default.svc.cluster.local  web-0.web.default.svc.cluster.local web-0.web
$ kubectl get svc web
NAME   TYPE        CLUSTER-IP   EXTERNAL-IP   PORT(S)   AGE
web    ClusterIP   None         <none>        80/TCP    13s
```

This is how a Postgres replica is told "your primary is `pg-0.pg`", and how
Kafka brokers or etcd members list each other.

### 3. Data survives pod deletion

```
$ kubectl delete pod web-0
pod "web-0" deleted
$ kubectl get pods -l app=web
NAME    READY   STATUS    RESTARTS   AGE
web-0   0/1     Pending   0          0s
web-1   1/1     Running   0          16s
$ kubectl wait --for=condition=Ready pod/web-0 --timeout=60s
pod/web-0 condition met
$ kubectl get pods -l app=web -o wide
NAME    READY   STATUS    RESTARTS   AGE   IP           NODE
web-0   1/1     Running   0          2s    10.42.0.14   lab
web-1   1/1     Running   0          18s   10.42.0.10   lab
$ kubectl exec web-0 -- cat /usr/share/nginx/html/index.html
hello from web-0
```

Three things to notice:

1. The name came back: `web-0`, not `web-7xk2q`.
2. The **IP changed** (10.42.0.8 became 10.42.0.14). That is why clients use
   the DNS name, never the IP.
3. The file is still there, because the new `web-0` mounted `data-web-0` again.

Scaling down does **not** delete PVCs either:

```
$ kubectl scale statefulset web --replicas=3      # web-2 and data-web-2 appear
$ kubectl scale statefulset web --replicas=2      # web-2 is deleted
$ kubectl get pvc
NAME         STATUS   ...   CAPACITY
data-web-0   Bound          64Mi
data-web-1   Bound          64Mi
data-web-2   Bound          64Mi
```

`data-web-2` waits, so scaling back to 3 brings back the same data. Deleting
the whole StatefulSet also keeps the PVCs by default (you delete them by hand,
or set `persistentVolumeClaimRetentionPolicy` to `Delete`). This is a safety
feature: Kubernetes refuses to throw away database disks for you.

### 4. DaemonSet: exactly one pod per node

A DaemonSet has **no `replicas` field**. Its controller looks at the list of
nodes and makes sure each matching node runs one copy. A new node joins, a pod
starts on it. A node is removed, its pod goes with it. Typical users: log
shippers (Fluent Bit, Promtail), node metrics (node-exporter), the network
plugin (CNI) and kube-proxy.

```yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: log-agent
spec:
  selector:
    matchLabels:
      app: log-agent
  template:
    metadata:
      labels:
        app: log-agent
    spec:
      containers:
      - name: agent
        image: busybox:1.36
        command: ["sh", "-c", "while true; do echo \"$(date) node=$NODE_NAME tailing logs\"; sleep 30; done"]
        env:
        - name: NODE_NAME
          valueFrom:
            fieldRef:
              fieldPath: spec.nodeName    # which node am I on?
        volumeMounts:
        - name: varlog
          mountPath: /var/log
          readOnly: true
      volumes:
      - name: varlog
        hostPath:
          path: /var/log                  # the NODE's log folder
```

Real output:

```
$ kubectl get daemonset log-agent
NAME        DESIRED   CURRENT   READY   UP-TO-DATE   AVAILABLE   NODE SELECTOR   AGE
log-agent   1         1         1       1            1           <none>          2s
$ kubectl logs -l app=log-agent
Mon Dec 21 15:18:26 UTC 2026 node=lab tailing logs
```

**Be honest about the lab:** it has one node (`lab`), so DESIRED is 1. On a
real 10-node cluster the same YAML shows DESIRED 10. k3s itself runs a
DaemonSet you can look at: `kubectl get ds -n kube-system` shows
`svclb-traefik-...`, the load-balancer helper, one per node. If control-plane
nodes carry a `NoSchedule` taint, a DaemonSet needs a matching toleration to
run there too (lesson 14).

### 5. Job: run to the end, then stop

A Deployment restarts a container that exits. A **Job** wants it to exit with
code 0 a certain number of times, then stops.

```yaml
apiVersion: batch/v1
kind: Job
metadata:
  name: orders-report
spec:
  completions: 3                 # 3 successful pods needed
  parallelism: 2                 # at most 2 running at once
  backoffLimit: 4                # give up after 4 failed retries
  ttlSecondsAfterFinished: 600   # delete Job + pods 10 min after it finishes
  template:
    spec:
      restartPolicy: Never       # Never or OnFailure; Always is not allowed
      containers:
      - name: report
        image: python:3.12-alpine
        command: ["python", "-c", "import socket; print(socket.gethostname(), \"orders total:\", sum(range(1, 101)))"]
```

Real run:

```
$ kubectl wait --for=condition=complete job/orders-report --timeout=90s
job.batch/orders-report condition met
$ kubectl get job orders-report
NAME            STATUS     COMPLETIONS   DURATION   AGE
orders-report   Complete   3/3           7s         12s
$ kubectl logs -l job-name=orders-report
orders-report-jm9wm orders total: 5050
orders-report-tmvpg orders total: 5050
orders-report-8cjgg orders total: 5050
```

The fields, one by one:

1. **completions** - how many pods must succeed. Leave it out for "one".
2. **parallelism** - how many run at the same time. 2 here, so two pods ran
   first, then the third.
3. **restartPolicy** - `Never`: a failed container makes a **new pod** (you
   keep each failed pod and its logs). `OnFailure`: the kubelet restarts the
   container **inside the same pod** (RESTARTS goes up, fewer pods).
4. **backoffLimit** - failed retries allowed (default 6). Retries wait 10 s,
   20 s, 40 s ... up to 6 minutes. A Job that always fails, with backoffLimit 2:

   ```
   $ kubectl get job orders-bad
   NAME         STATUS   COMPLETIONS   DURATION   AGE
   orders-bad   Failed   0/1           44s        44s
   $ kubectl describe job orders-bad | sed -n '/^Events:/,$p'
   Events:
     Type     Reason                Age   From            Message
     ----     ------                ----  ----            -------
     Normal   SuccessfulCreate      44s   job-controller  Created pod: orders-bad-5kx4v
     Normal   SuccessfulCreate      34s   job-controller  Created pod: orders-bad-ldw5v
     Normal   SuccessfulCreate      14s   job-controller  Created pod: orders-bad-xfb6f
     Warning  BackoffLimitExceeded  11s   job-controller  Job has reached the specified backoff limit
   ```

   Look at the gaps: 44 -> 34 (10 s), 34 -> 14 (20 s).
5. **activeDeadlineSeconds** - a hard time limit for the whole Job.
6. **ttlSecondsAfterFinished** - auto-cleanup. Without it, finished Jobs and
   their pods pile up forever.

### 6. CronJob: a Job factory on a timer

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: orders-cleanup
spec:
  schedule: "*/1 * * * *"          # minute hour day-of-month month day-of-week
  concurrencyPolicy: Forbid        # skip a run if the last one is still going
  successfulJobsHistoryLimit: 3    # keep the last 3 good Jobs (default 3)
  failedJobsHistoryLimit: 1        # keep the last failed Job (default 1)
  jobTemplate:
    spec:
      backoffLimit: 1
      template:
        spec:
          restartPolicy: OnFailure
          containers:
          - name: cleanup
            image: busybox:1.36
            command: ["sh", "-c", "echo cleaned old orders at $(date +%H:%M:%S)"]
```

Schedule examples: `0 2 * * *` = 02:00 every day, `*/15 * * * *` = every 15
minutes, `0 9 * * 1` = Monday 09:00. Times are in the controller's time zone
(UTC on most clusters) unless you set `spec.timeZone: "Asia/Kolkata"`.

You do not have to wait for the clock. Make a Job from the template right now:

```
$ kubectl create job orders-cleanup-manual --from=cronjob/orders-cleanup
job.batch/orders-cleanup-manual created
$ kubectl logs job/orders-cleanup-manual
cleaned old orders at 15:18:53
```

A minute and a half later the schedule had fired twice by itself:

```
$ kubectl get cronjob orders-cleanup
NAME             SCHEDULE      TIMEZONE   SUSPEND   ACTIVE   LAST SCHEDULE   AGE
orders-cleanup   */1 * * * *   <none>     False     0        24s             92s
$ kubectl get jobs
NAME                      STATUS     COMPLETIONS   DURATION   AGE
orders-cleanup-29964439   Complete   1/1           3s         84s
orders-cleanup-29964440   Complete   1/1           3s         24s
orders-cleanup-manual     Complete   1/1           3s         92s
```

The number in the Job name is the scheduled time in **minutes since 1970**:
29964440 x 60 seconds = 2026-12-21 15:20:00 UTC. Other useful fields:
`suspend: true` pauses the schedule, and `startingDeadlineSeconds` says how
late a missed run may still start (for example after the controller was down).

### 7. Picking the right one

1. Copies are identical and stateless -> **Deployment**.
2. Each copy needs its own name, its own disk, or a start order -> **StatefulSet**
   (plus a headless Service).
3. One copy per machine -> **DaemonSet**.
4. Work that finishes -> **Job**. On a schedule -> **CronJob**.

Managed databases (RDS, Cloud SQL) are often a better choice than running
your own StatefulSet. Say that in an interview: it shows judgment.

## Do it
Open the lab: you will build a 2-replica StatefulSet with a headless Service
and per-pod PVCs, prove that `web-0.web` resolves and that data survives a pod
deletion, run a log-agent DaemonSet, a Job that computes the orders total 3
times, and a CronJob that you trigger without waiting for the clock.

## Check yourself
Take the quiz: StatefulSet guarantees, headless DNS names, what happens to
PVCs on delete and scale-down, DaemonSet vs Deployment, Job fields, and
CronJob concurrency.

## Interview angle
Expect "Deployment vs StatefulSet, when and why?", "how do pods in a
StatefulSet find each other?", "what happens to the data when you scale a
StatefulSet down?", "how do you run an agent on every node?" and "a CronJob
started two copies at once / never ran / filled the cluster with old pods:
why?". Strong answers mention stable identity, the headless Service,
`volumeClaimTemplates` and retained PVCs, DaemonSet tolerations,
`backoffLimit` plus `restartPolicy`, `concurrencyPolicy: Forbid`, and history
limits or `ttlSecondsAfterFinished`.
