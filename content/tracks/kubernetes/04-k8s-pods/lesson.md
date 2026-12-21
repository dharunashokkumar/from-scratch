---
id: k8s-pods
title: "Pods: the smallest thing Kubernetes runs"
track: kubernetes
level: 1
minutes: 45
prerequisites: [k8s-kubectl-yaml, k8s-cluster-architecture]
skills: [k8s-pod, pod-lifecycle, restart-policy, multi-container-pod, init-container, kubectl-exec, kubectl-logs]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In Docker you ran **containers**. Kubernetes never runs a bare container: the
smallest thing it schedules, starts, watches and kills is a **Pod**. Every
Deployment, Job, StatefulSet and DaemonSet you will meet later is just a
machine that makes Pods. When something breaks in production, what you look at
first is a Pod: its phase (`Pending`, `Running`, `Failed`), its containers'
states (`CrashLoopBackOff`, `ImagePullBackOff`, `OOMKilled`), its logs and its
events. "What is a pod, and why not just a container?" is the opening question
of almost every Kubernetes interview, and "the pod is in CrashLoopBackOff, what
do you do?" is the most common follow-up. This lesson gives you both answers
from first principles, and you prove each idea in a real cluster.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A Pod is **one hotel room** booked for a small
group of guests. The guests are **containers**. Everyone in the room shares
**one room number and one phone line** (one IP address, one network), so a
guest can talk to another guest just by turning around: "localhost". They
also share the **cupboard** in the room (volumes). The **hotel** is the
cluster. The **front desk** (API server) writes the booking in the **register
book** (etcd). The **room planner** (scheduler) picks which floor the room is
on (a node). The **floor manager** on that floor (kubelet) opens the room,
lets the guests in, and checks on them all day. Before any guest arrives, the
floor manager puts a **doorstop** in the door (the pause container) so the room
stays "open" with its number and phone line even while guests come and go.

- Pod = the hotel room (one or more containers that live and die together)
- container = one guest in the room (one process tree from one image)
- pause container = the doorstop: keeps the room number and phone line alive
- Pod IP = the room number (every container in the pod shares it)
- localhost = turning around to talk to a roommate (same network namespace)
- volume = the shared cupboard (a folder all guests can open)
- init container = the cleaner who prepares the room and leaves BEFORE the guests come in
- sidecar = a helper guest who stays the whole time (log shipper, poller, proxy)
- node = the floor of the hotel the room is on
- kubelet = the floor manager (starts containers, restarts them, reports status)
- restartPolicy = the house rule for a guest who walks out
- bare pod = a room booked with no booking agent (no Deployment): if the room is torn down, nobody books a new one

The house rules (`restartPolicy`) and what they lead to:

```
restartPolicy  plain meaning                        when a container exits 0     exits non-zero
-------------  -----------------------------------  ---------------------------  ---------------------------
Always         "this guest must always be here"     restart it                   restart it (growing back-off
(default)                                                                         ~10s, 20s, 40s ... max 5 min)
OnFailure      "come back only if you left upset"   leave it, pod -> Succeeded   restart it (back-off)
Never          "once you leave, you are gone"       pod -> Succeeded             pod -> Failed

Pod phases (the room as a whole)          Container states (each guest)
Pending   booked, not all guests in yet   Waiting     not running yet (reason: ContainerCreating,
Running   on a floor, >=1 guest inside                PodInitializing, ImagePullBackOff, CrashLoopBackOff)
Succeeded all guests left happily (exit 0) Running    process is alive
Failed    all left, at least one upset     Terminated process ended (reason: Completed, Error, OOMKilled,
Unknown   floor manager stopped answering              exit code 0/1/137 ...)
```

🎬 **What Kubernetes does, step by step.** Ravi applies the two-container
`notes` pod (api = python on port 5000, poller = busybox that calls
`localhost:5000` every 5 s), then plays with it. Numbers are from a real run.

```
event                                     state after it
----------------------------------------  -----------------------------------------------------
kubectl apply -f notes-pod.yaml           etcd: Pod notes, spec only, nodeName ""; phase Pending
scheduler loop, round 1                   sees notes has no node -> picks lab -> binding written
                                          etcd: notes.spec.nodeName = lab; phase Pending
scheduler loop, round 2                   no unscheduled pods left -> nothing to do (sleeps)
kubelet on lab sees a pod for its node    creates sandbox = pause container
                                          pod IP 10.42.0.10, hostname "notes", net ns created
kubelet starts container api              api: Running (python starting, not listening yet)
kubelet starts container poller           poller: Running; first wget -> "Connection refused"
                                          (it was faster than python; nobody restarts it,
                                          the loop just tries again)
kubelet reports status                    phase Running, READY 2/2, RESTARTS 0
poller round 1 (t=5s)                     GET localhost:5000 -> "notes API up"
poller round 2 (t=10s)                    GET localhost:5000 -> "notes API up"
poller round N ...                        same, forever (while true), until the pod is deleted

python crashes (exit 1)                   api: Terminated, reason Error, exit 1; READY 1/2
kubelet restart loop, round 1             restartPolicy Always -> start api again at once
                                          RESTARTS 1, READY 2/2 for a moment
api crashes again, round 2                back-off: wait ~10s, then start again, RESTARTS 2
api crashes again, round 3                wait ~20s; while waiting: state Waiting,
                                          reason CrashLoopBackOff, RESTARTS 3
round 4, 5, 6 ...                         wait ~40s, ~80s, ~160s: doubles, capped at 5 minutes
fix shipped, api stays up 10 minutes      back-off timer resets; loop has nothing to do

kubectl delete pod notes                  etcd: deletionTimestamp set; STATUS Terminating
kubelet                                   sends SIGTERM to api and poller, waits up to 30 s
                                          (terminationGracePeriodSeconds), then SIGKILL
kubelet                                   containers gone, pause gone, IP 10.42.0.10 freed
API server                                Pod object removed from etcd
anyone recreates it?                      NO. A bare pod has no owner. `kubectl get pod notes`
                                          -> Error from server (NotFound)
```

What if you run your web app as a bare Pod and the node dies or someone types
`kubectl delete pod shop`? The pod is gone for good and the site is down until a
human notices, because nothing was watching to make a new one. That is why real
apps run under a Deployment (next lesson), never as bare pods.

## Learn

### 1. What a Pod is, and why not just a container

A **Pod** is a group of one or more containers that Kubernetes always places
**together on the same node** and that share:

1. **One network namespace.** One IP address, one set of ports, one
   `localhost`. Two containers in a pod cannot both listen on port 80.
2. **Volumes** declared in the pod spec. Each container decides where to mount
   them.
3. **One lifecycle.** They are scheduled together, and deleted together.

Kubernetes added this wrapper because real apps often need a small helper glued
to the main process: a log shipper reading the app's log folder, a proxy in
front of it, a script that prepares files before it starts. Those helpers must
be on the same machine and talk over `localhost`. The pod is that "glue".

Under the hood the kubelet first starts a tiny **pause container** (the image
`rancher/mirrored-pause:3.6` in our lab) whose only job is to hold the network
namespace open. Your containers then join that namespace. You can see the pause
sandboxes next to your containers with containerd's own tool:

```
$ ctr -n k8s.io containers ls | grep -E "pause|nginx" | head -3
005666c4e155...  docker.io/library/nginx:1.27-alpine      io.containerd.runc.v2
1cac0602fbbb...  docker.io/rancher/mirrored-pause:3.6     io.containerd.runc.v2
2722faae7bac...  docker.io/rancher/mirrored-pause:3.6     io.containerd.runc.v2
```

Most pods have **one** container. Use several only when the helpers truly
belong to one instance of the app. Never put two independent apps (the web
shop and its database) in one pod: you could not scale or update them
separately.

### 2. Your first pod from YAML

1. Write the manifest. Four top-level keys, like every Kubernetes object:

   ```yaml
   apiVersion: v1          # Pods live in the core API group, version v1
   kind: Pod
   metadata:
     name: shop            # unique in the namespace
     labels:
       app: shop           # a tag; Services and Deployments find pods by labels
   spec:
     containers:           # a LIST: each item starts with "-"
     - name: web           # container name inside the pod
       image: nginx:1.27-alpine   # always pin the tag
       ports:
       - containerPort: 80        # documentation, like EXPOSE in Docker
   ```

2. Apply it and watch it start:

   ```
   $ kubectl apply -f shop-pod.yaml
   pod/shop created
   $ kubectl get pod shop
   NAME   READY   STATUS    RESTARTS   AGE
   shop   0/1     Pending   0          0s
   $ kubectl wait --for=condition=Ready pod/shop --timeout=60s
   pod/shop condition met
   $ kubectl get pod shop -o wide
   NAME   READY   STATUS    RESTARTS   AGE   IP          NODE   NOMINATED NODE   READINESS GATES
   shop   1/1     Running   0          2s    10.42.0.9   lab    <none>           <none>
   ```

   `READY 1/1` = one of one containers is ready. `IP` is the pod's own address
   inside the cluster. `NODE` is where the scheduler put it.

3. Read the story of the pod in its **events** (the bottom of `describe`):

   ```
   $ kubectl describe pod shop
   ...
   Events:
     Type    Reason     Age   From               Message
     Normal  Scheduled  3s    default-scheduler  Successfully assigned default/shop to lab
     Normal  Pulled     3s    kubelet            Container image "nginx:1.27-alpine" already present on machine
     Normal  Created    1s    kubelet            Created container: web
     Normal  Started    1s    kubelet            Started container web
   ```

   Scheduled (scheduler) then Pulled, Created, Started (kubelet). When a pod is
   stuck, this list tells you which step it is stuck at.

### 3. Getting inside: exec, logs, port-forward

1. Run one command in the container: `kubectl exec POD -- COMMAND`. The `--`
   separates kubectl's flags from your command.

   ```
   $ kubectl exec shop -- nginx -v
   nginx version: nginx/1.27.5
   $ kubectl exec shop -- cat /etc/hostname
   shop
   ```

   The pod's hostname is the pod's name.
2. Redirection happens on **your** shell unless you start a shell inside:

   ```
   $ kubectl exec shop -- sh -c "echo hello from ravi > /usr/share/nginx/html/index.html"
   $ kubectl exec shop -- wget -qO- localhost
   hello from ravi
   ```

   `kubectl exec -it shop -- sh` gives you an interactive shell (`-i` keeps
   stdin open, `-t` gives a terminal). Changes you make like this live only in
   this container: a new pod starts from the clean image again.
3. Logs are whatever the main process writes to stdout and stderr:

   ```
   $ kubectl logs shop | tail -1
   127.0.0.1 - - [21/Dec/2026:15:17:50 +0000] "GET / HTTP/1.1" 200 16 "-" "Wget" "-"
   ```

   Add `-f` to follow, `--previous` to read the logs of the **last crashed**
   run of a container (the most useful flag in CrashLoopBackOff debugging).
4. Reach the pod from your machine without any Service:

   ```
   $ kubectl port-forward pod/shop 8080:80 &
   Forwarding from 127.0.0.1:8080 -> 80
   $ curl -s localhost:8080
   hello from ravi
   ```

   Port-forward is a debugging tunnel through the API server, not a way to
   serve users.

### 4. Two containers, one localhost (sidecar)

Anu's `notes` API gets a `poller` helper that calls it every 5 seconds:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: notes
  labels:
    app: notes
spec:
  containers:
  - name: api
    image: python:3.12-alpine
    command: ["sh", "-c", "mkdir -p /srv && echo notes API up > /srv/index.html && cd /srv && exec python -m http.server 5000"]
    ports:
    - containerPort: 5000
  - name: poller
    image: busybox:1.36
    command: ["sh", "-c", "while true; do wget -qO- http://localhost:5000/; sleep 5; done"]
```

Real output:

```
$ kubectl get pod notes
NAME    READY   STATUS    RESTARTS   AGE
notes   2/2     Running   0          1s
$ kubectl logs notes -c poller
wget: can't connect to remote host (127.0.0.1): Connection refused
notes API up
$ kubectl logs notes -c api | head -1
127.0.0.1 - - [21/Dec/2026 15:18:01] "GET / HTTP/1.1" 200 -
$ kubectl logs notes | head -1
Defaulted container "api" out of: api, poller
```

Four lessons in that output:

1. `2/2` = both containers ready.
2. The poller's **first** call was refused: containers in a pod start in list
   order but do **not** wait for each other. Your code must retry (or use an
   init container, or a startup probe in lesson 11).
3. `localhost:5000` from the poller reached python in the other container, and
   python saw the caller as `127.0.0.1`: one network namespace.
4. With several containers, always pass `-c NAME` to `logs` and `exec`, or
   kubectl picks the first one and warns you.

### 5. Init containers: work that must finish first

`initContainers` run **one by one, to completion, before** any normal
container starts. Each must exit 0; if one fails, the kubelet retries it and
the app never starts. Typical uses: wait for a database, run a migration,
download or render config into a shared volume.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: shop-v2
  labels:
    app: shop
spec:
  initContainers:
  - name: write-page
    image: busybox:1.36
    command: ["sh", "-c", "echo shop v2 page built by init > /work/index.html && echo page written"]
    volumeMounts:
    - name: html
      mountPath: /work
  containers:
  - name: web
    image: nginx:1.27-alpine
    volumeMounts:
    - name: html
      mountPath: /usr/share/nginx/html
  volumes:
  - name: html
    emptyDir: {}        # an empty folder that lives as long as the pod
```

```
$ kubectl get pod shop-v2
NAME      READY   STATUS     RESTARTS   AGE
shop-v2   0/1     Init:0/1   0          0s
$ kubectl get pod shop-v2
NAME      READY   STATUS    RESTARTS   AGE
shop-v2   1/1     Running   0          2s
$ kubectl logs shop-v2 -c write-page
page written
$ kubectl exec shop-v2 -- wget -qO- localhost
shop v2 page built by init
$ kubectl get pod shop-v2 -o jsonpath='{.status.initContainerStatuses[0].state.terminated.reason} {.status.initContainerStatuses[0].state.terminated.exitCode}'
Completed 0
```

`Init:0/1` means "zero of one init containers finished". The same volume
`html` is mounted at `/work` in one container and at
`/usr/share/nginx/html` in the other: the file written by the first is served
by the second.

### 6. Lifecycle in a real cluster: every status you will meet

Five pods started at the same time, read 45 seconds later, and `crashy` and
`badtag` read again 26 seconds after that:

```
$ kubectl get pods
NAME        READY   STATUS         RESTARTS      AGE
badtag      0/1     ErrImagePull   0             45s
crashy      0/1     Error          3 (31s ago)   45s
fail-once   0/1     Error          0             45s
once        0/1     Completed      0             46s
too-big     0/1     Pending        0             45s
$ kubectl get pod crashy badtag
NAME     READY   STATUS             RESTARTS      AGE
crashy   0/1     CrashLoopBackOff   3 (33s ago)   71s
badtag   0/1     ErrImagePull       0             71s
```

`crashy` shows `Error` in the instant after a crash and `CrashLoopBackOff`
while it waits for the next try: the same problem seen at two moments.

1. `once`: `kubectl run once --image=busybox:1.36 --restart=Never -- sh -c "echo orders batch done"`.
   Exit 0 with `Never` -> phase `Succeeded`, status `Completed`.
2. `fail-once`: the same with `exit 3` -> phase `Failed`, status `Error`,
   exit code 3. Nothing restarts it.
3. `crashy`: default `restartPolicy: Always` with `exit 1`. The kubelet keeps
   restarting it with a growing wait; between tries the status is
   `CrashLoopBackOff`. The phase stays `Running` (the pod is still on its node):

   ```
   $ kubectl get pod crashy -o jsonpath='{.status.phase} {.status.containerStatuses[0].state.waiting.reason} last={.status.containerStatuses[0].lastState.terminated.reason}/{.status.containerStatuses[0].lastState.terminated.exitCode} restarts={.status.containerStatuses[0].restartCount}'
   Running CrashLoopBackOff last=Error/1 restarts=3
   $ kubectl logs crashy --previous
   starting orders worker
   ```

4. `badtag`: image `nginx:9.9-missing`. The kubelet cannot pull it; the status
   flips between `ErrImagePull` and `ImagePullBackOff`. Phase `Pending`: the
   container never started. `describe` shows why:
   `Failed to pull image "nginx:9.9-missing": ... lookup registry-1.docker.io: Try again`.
5. `too-big`: asks for 64 CPUs. No node fits, so it is never scheduled:
   `Warning FailedScheduling ... 0/1 nodes are available: 1 Insufficient cpu.`

A sixth, `--restart=OnFailure` with `exit 1`, showed `Error` with
`RESTARTS 2` after 25 s: restarted because it failed. The rule of thumb:
**Pending = not started yet (look at events), Running + restarts climbing = the
app crashes (look at `logs --previous`), ImagePullBackOff = image name, tag or
registry access.**

### 7. Deleting a pod, and why bare pods are "cattle with no farmer"

`kubectl delete pod` sends SIGTERM to every container, waits up to
`terminationGracePeriodSeconds` (30 s by default), then SIGKILLs. A busybox
`sleep 3600` as PID 1 ignores SIGTERM, so the delete really waited the full
30 s:

```
$ time kubectl delete pod tmp
pod "tmp" deleted
real    0m32.086s
$ kubectl get pod tmp
Error from server (NotFound): pods "tmp" not found
```

And nothing came back, because `tmp` had no **owner**
(`.metadata.ownerReferences` was empty). Pods are meant to be **cattle, not
pets**: replaceable copies with no names you care about. But replacing them is
the job of a controller. A bare pod has no controller, so it is cattle with no
farmer. In lesson 05 a Deployment becomes the farmer: delete one of its pods
and a new one, with a new random name, appears within a second.

### 8. Commands you now own

```
kubectl apply -f pod.yaml                 create or update from a file
kubectl run NAME --image=IMG [--restart=Never] [-- CMD ARGS]   quick test pod
kubectl get pods [-o wide] [--show-labels] [-w]
kubectl describe pod NAME                 spec + status + EVENTS
kubectl logs NAME [-c CTR] [--previous] [-f]
kubectl exec [-it] NAME [-c CTR] -- CMD
kubectl port-forward pod/NAME LOCAL:POD
kubectl delete pod NAME [--grace-period=N]
kubectl get pod NAME -o jsonpath='{.status.phase}'
```

## Do it
Open the lab. In a real single-node k3s cluster you will write a pod manifest
for Ravi's `shop`, exec into it to change its page, build Anu's two-container
`notes` pod that talks over localhost, add an init container that prepares the
page nginx serves, read logs from one chosen container, and prove that a
deleted bare pod never comes back.

## Check yourself
Take the quiz: what containers in a pod share, phases vs container states,
what each restartPolicy does, the order things happen when a pod with an init
container starts, and which command shows why a pod crashed.

## Interview angle
Expect "what is a pod and why does Kubernetes not schedule containers
directly?", "what do two containers in one pod share?", "difference between an
init container and a sidecar?", and the classic "a pod is in CrashLoopBackOff,
walk me through it". Strong answers name the shared network namespace (pause
container, localhost), say that pods are ephemeral and need a controller, and
debug in order: `get` (status, restarts) -> `describe` (events, last state,
exit code) -> `logs --previous` -> fix -> watch it stay up.
