### Q: What is a Pod, and why does Kubernetes schedule Pods instead of containers?
**Mode:** no-ai

A Pod is the smallest unit Kubernetes schedules and manages: one or more
containers that always run together on the same node and share one network
namespace (one IP, one set of ports, one `localhost`), the volumes declared in
the Pod, and one lifecycle.

Kubernetes wraps containers in Pods because some processes must be glued
together: an app plus a log shipper reading its log folder, an app plus a
local proxy, an init step that renders config before the app starts. Those
helpers need to be on the same machine and talk over localhost. The Pod gives
them that, while the scheduler still moves "one thing" around.

Under the hood the kubelet starts a pause (sandbox) container that owns the
network namespace; app containers join it, so a container restart keeps the Pod
IP. Most Pods have one container. I put containers together only if they
belong to one instance of the app; separate apps (web and database) get separate
Pods, because a Pod is also the unit of scaling.

**Follow-ups:**
- Can two containers in one Pod both listen on port 8080? (No, they share the network namespace; the second bind fails with "address already in use".)
- Do containers in a Pod share a filesystem? (No. Each has its own root filesystem from its image; they share only the volumes both mount.)
- Does a Pod's IP survive a container restart? A Pod replacement? (Container restart: yes, the sandbox stays. New Pod: new IP, which is why Services exist.)

### Q: A Pod is in CrashLoopBackOff. Walk me through how you debug it.
**Mode:** no-ai

CrashLoopBackOff means the container starts, exits, and the kubelet is waiting
out a growing back-off (about 10 s, 20 s, 40 s ... capped at 5 minutes) before
starting it again. The problem is the process, not scheduling. My order:

1. `kubectl get pod NAME` - confirm RESTARTS is climbing and READY is 0/1.
2. `kubectl describe pod NAME` - look at `Last State: Terminated`, its
   `Reason` and `Exit Code`, and the events. Exit 1 = app error, 137 = killed
   (often `OOMKilled` as the reason), 127 = command not found, 126 = not
   executable.
3. `kubectl logs NAME --previous` (plus `-c` for multi-container Pods) - what
   the app printed in the run that crashed. Plain `logs` may be empty because
   the new run has not started.
4. Check the usual causes: wrong command or args, missing env var or config
   file, cannot reach a dependency at start-up, port already used by a sibling
   container, a liveness probe killing a slow app, a memory limit too low.
5. Fix the manifest (or the image), apply, and watch with
   `kubectl get pod -w` that RESTARTS stays put.

If I need a shell in an image that exits immediately, I run a copy with a
different command, e.g. `kubectl debug` with `--copy-to` or a test pod with
`command: ["sleep", "3600"]`, and try the start command by hand.

**Follow-ups:**
- What is the difference between Error and CrashLoopBackOff in STATUS? (Error is the moment right after a crash; CrashLoopBackOff is the waiting period before the next restart. Same problem.)
- The exit code is 137 and the reason is OOMKilled. Now what? (The container passed its memory limit; raise the limit or fix the memory use. Lesson 12.)
- RESTARTS is 0 but the Pod is Pending. Same playbook? (No: Pending means it never started. Look at events: FailedScheduling or ImagePullBackOff.)

### Q: What is the difference between an init container and a sidecar container?
**Mode:** no-ai

- An **init container** (`spec.initContainers`) runs **before** the app
  containers, one at a time, and must **finish with exit 0**. If it fails, the
  kubelet retries it and the app never starts. Use it for one-time
  preparation: wait for a database, run a migration, render a config file into
  a shared `emptyDir`. While it runs the Pod shows `Init:0/1`.
- A **sidecar** runs **alongside** the app for the whole life of the Pod: a log
  shipper, a proxy, a poller. Classically it is just a second entry in
  `containers`. Since Kubernetes 1.29 there is also a native form: an init
  container with `restartPolicy: Always`, which starts before the app and keeps
  running, so it is guaranteed to be up first and stopped last.

In the lab, `write-page` (init) wrote `index.html` into an `emptyDir` and
exited; nginx then served it. `poller` (sidecar) called the notes API over
localhost every 5 seconds.

**Follow-ups:**
- Two init containers: do they run in parallel? (No, strictly in order; the second starts only after the first exits 0.)
- How do an init container and the app share a file? (Both mount the same volume, usually an emptyDir.)
- Can an init container use a different image from the app? (Yes, that is a main reason to use one: tools like a migration CLI stay out of the app image.)

### Q: Explain Pod phases versus container states, with an example of each.
**Mode:** no-ai

The **phase** is a one-word summary of the whole Pod:
`Pending` (accepted but not all containers running: still scheduling, pulling
images or running init containers), `Running` (bound to a node, at least one
container running or restarting), `Succeeded` (all containers exited 0 and
will not restart), `Failed` (all exited and at least one failed), `Unknown`
(the node stopped reporting).

Each **container** has its own state: `Waiting` with a reason
(`ContainerCreating`, `PodInitializing`, `ImagePullBackOff`,
`CrashLoopBackOff`), `Running`, or `Terminated` with a reason and exit code
(`Completed` 0, `Error` 1, `OOMKilled` 137).

The `STATUS` column in `kubectl get pods` mixes both: it shows the most
interesting container reason if there is one, else the phase. That is why a
crash-looping Pod shows `CrashLoopBackOff` while its phase is still `Running`,
and a Pod with a bad image tag shows `ImagePullBackOff` while its phase is
`Pending`.

**Follow-ups:**
- Which phase does a finished `--restart=Never` Pod that exited 3 have? (Failed; STATUS shows Error.)
- How do you print only the phase? (`kubectl get pod NAME -o jsonpath='{.status.phase}'`.)

### Q: An AI assistant wrote this Pod for Ravi's shop and says "it is production ready". Review it.
**Mode:** ai-pair

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: shop
spec:
  restartPolicy: Never
  containers:
  - name: web
    image: nginx
    ports:
    - containerPort: 80
  - name: db
    image: postgres:17
    env:
    - name: POSTGRES_PASSWORD
      value: hunter2
```

Problems, most serious first:

1. **A bare Pod is not production ready.** If the node dies or someone deletes
   it, nothing recreates it. Use a Deployment (lesson 05) that owns the Pods.
2. **`restartPolicy: Never`** on a web server: the first crash ends it for
   good (phase Failed). Long-running servers use `Always` (the default, and the
   only value a Deployment allows).
3. **Web and database in one Pod.** They cannot be scaled or updated
   separately, three web replicas would mean three databases, and the data
   lives and dies with the Pod. The database gets its own workload
   (StatefulSet with a volume, lesson 15) behind a Service.
4. **`image: nginx` with no tag** means `latest`: not repeatable, and it
   forces a pull every start. Pin `nginx:1.27-alpine`.
5. **A plain-text password** in the manifest ends up in git and in
   `kubectl get pod -o yaml`. Use a Secret (lesson 09).
6. **No labels**, so no Service or Deployment can select it; no resource
   requests or limits; no probes (lessons 11-12).

A better first step for the web part:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: shop
  labels:
    app: shop
spec:
  containers:
  - name: web
    image: nginx:1.27-alpine
    ports:
    - containerPort: 80
```

and then wrap that template in a Deployment. How I would verify: `kubectl
apply`, `kubectl wait --for=condition=Ready pod/shop`, `kubectl get pod shop
--show-labels`, `kubectl exec shop -- wget -qO- localhost`, and, once it is a
Deployment, delete a Pod and watch a new one appear.

**Follow-ups:**
- The AI says "just add restartPolicy: Always and it is fine as a bare Pod". Is it? (No: restartPolicy restarts containers in place on the same node; it does not survive node loss or deletion. Only a controller does.)
- Where should POSTGRES_PASSWORD come from? (A Secret referenced with valueFrom.secretKeyRef or envFrom, created outside git.)
