---
id: k8s-debugging
title: Debugging pods - Pending, CrashLoopBackOff, ImagePullBackOff and friends
track: kubernetes
level: 2
minutes: 60
prerequisites: [k8s-probes, k8s-resources-oomkilled]
skills: [kubectl-describe, kubectl-logs, kubectl-events, kubectl-debug, pod-states, troubleshooting]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every DevOps and SRE interview has a round that sounds like "the pod is in
CrashLoopBackOff, what do you do?" or "the deployment rolled out but nothing
works". On the job it is the first thing you do every on-call shift. Knowing
YAML is not enough: you need a **fixed order of commands** and you need to
read the **STATUS word** like a doctor reads a symptom. Each status word points
to a different part of the system:

- `Pending` -> the **scheduler** could not place the pod.
- `ContainerCreating` (stuck) -> the **kubelet** cannot prepare a volume or network.
- `ImagePullBackOff` -> the **image** cannot be downloaded.
- `CreateContainerConfigError` -> a **ConfigMap or Secret** it needs is missing.
- `CrashLoopBackOff` -> the **app itself** starts and dies.
- `OOMKilled` -> the app used more **memory** than its limit.
- `Running` but `0/1` Ready -> the **readiness probe** fails, so the Service sends it nothing.

This lesson teaches the order, every state, the exact messages you will see,
and the fix for each. In the lab you get four broken apps at once and fix them
under your own eyes.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A pod's life is like **opening a new restaurant
branch**. Head office (the API server) writes "open a branch" in the book
(etcd). The **property agent** (the scheduler) must find a building. The
**site manager** (the kubelet) must fit it out: deliver the furniture
(volumes), pick up the menu and the recipes (ConfigMaps and Secrets), get the
kitchen equipment shipped (the image). Then the **chef** (your app) starts
cooking, and the **health inspector** (the readiness probe) decides if
customers may come in (Service endpoints). A problem at each stage has its own
name on the sign outside the door: that sign is the STATUS column.

- STATUS column = the sign on the door (which stage is stuck)
- `kubectl get` = walking down the street and reading every sign
- `kubectl describe` = the branch's file: the plan, the conditions, the last letters received
- Events = the letters each department sent ("no building fits", "delivery failed")
- `kubectl logs` = what the chef said out loud while cooking
- `kubectl logs --previous` = what the LAST chef said before walking out (the crashed container)
- `kubectl exec` = walking into the kitchen and looking around (needs a running container with tools)
- `kubectl debug` = sending in your own inspector with a toolbox into a kitchen that has no tools
- back-off = head office waiting longer and longer before trying again (10 s, 20 s, 40 s ... 5 min)

The states and where to look:

```
STATUS                         stage that failed    first command            typical cause
-----------------------------  -------------------  -----------------------  ------------------------------------
Pending                        scheduler            describe pod (Events)    Insufficient cpu/memory, nodeSelector,
                                                                             taint, unbound PVC
ContainerCreating (minutes)    kubelet: volumes     describe pod (Events)    FailedMount: ConfigMap/Secret/PVC
                                                                             volume missing
ErrImagePull/ImagePullBackOff  kubelet: image       describe pod (Events)    typo in tag, private registry, no auth
CreateContainerConfigError     kubelet: env         describe pod (Events)    env from missing ConfigMap/Secret/key
CrashLoopBackOff               your app             logs --previous          app exits: bad command, missing
                                                                             config, cannot reach database
OOMKilled (exit 137)           your app + limit     describe (Last State)    memory limit too low or a leak
Running, READY 0/1             readiness probe      describe (Events)        wrong path/port, app not ready
Service works for nobody       Service              get endpoints            selector does not match pod labels
```

🎬 **What happens to a crashing pod, step by step.** The `orders` worker
starts, prints "QUEUE_URL is not set" and exits with code 1. Its Deployment has
the default `restartPolicy: Always`.

```
event / kubelet round                 pod STATUS            RESTARTS  container state
------------------------------------  --------------------  --------  ------------------------------------
kubectl apply -f orders.yaml          Pending               0         (not scheduled yet)
scheduler: node lab fits              ContainerCreating     0         image busybox:1.36 present
attempt 1: start, exit 1              Error                 0         Terminated, exit code 1
kubelet: restart now                  Error -> Running      1         starts, exits 1 again
kubelet: wait 10 s                    CrashLoopBackOff      1         Waiting "back-off 10s restarting ..."
attempt 3 after 10 s, exit 1          Error                 2
kubelet: wait 20 s                    CrashLoopBackOff      2         Waiting "back-off 20s ..."
attempt 4 after 20 s, exit 1          Error                 3
kubelet: wait 40 s                    CrashLoopBackOff      3         Waiting "back-off 40s ..."
... 80 s, 160 s, then 300 s ...       CrashLoopBackOff      4,5,6...  the wait never grows past 5 minutes
                                                                      the loop NEVER stops by itself
you: kubectl logs --previous          (reads attempt N-1)             "QUEUE_URL is not set"
you: kubectl set env ... QUEUE_URL=   new ReplicaSet, new pod         old pod deleted
new pod starts                        Running               0         stays up: "processing orders"
kubelet round                         Running               0         nothing to do, loop rests
```

What if you only run `kubectl logs` (without `--previous`) while the pod is in
back-off? You often get the logs of a container that has not started yet, or
nothing at all, and you conclude "it prints nothing", when the real error was
printed by the container that just died.

## Learn

### 1. The debugging order (memorise it)

Do these in order. Stop as soon as you know the cause.

1. `kubectl get pods -o wide` - which pods, which STATUS, how many RESTARTS,
   which node. The status word tells you which stage failed.
2. `kubectl describe pod <name>` - read three parts: **State / Last State**
   of each container (reason, exit code), **Conditions** (PodScheduled,
   Ready), and **Events** at the bottom.
3. `kubectl get events --sort-by=.lastTimestamp` - everything that happened
   in the namespace, in time order. Events live about one hour.
4. `kubectl logs <pod>` and `kubectl logs <pod> --previous` - what the app
   printed. `--previous` is the crashed container. Add `-c <container>` when
   there are several.
5. `kubectl exec -it <pod> -- sh` - look inside a running container: files,
   env, DNS (`getent hosts notes`), connectivity (`wget -qO- notes`).
6. `kubectl debug` - attach a temporary container with tools when the image
   has no shell, or the container keeps dying.

Then fix the **source** (the Deployment YAML, the ConfigMap, the node label),
not the pod: a Deployment replaces any pod you patch by hand.

### 2. Pending: the scheduler could not place the pod

`describe` shows one `FailedScheduling` event that lists, node by node, why
none fits. Real messages from the lab:

```
# nodeSelector asks for a label no node has
Warning  FailedScheduling  default-scheduler  0/1 nodes are available: 1 node(s) didn't match Pod's node affinity/selector.
# requests more CPU than any node has (cpu: "64")
Warning  FailedScheduling  default-scheduler  0/1 nodes are available: 1 Insufficient cpu.
# node has a taint the pod does not tolerate
Warning  FailedScheduling  default-scheduler  0/1 nodes are available: 1 node(s) had untolerated taint {maintenance: true}.
# PVC asks for a StorageClass that does not exist
Warning  FailedScheduling  default-scheduler  0/1 nodes are available: pod has unbound immediate PersistentVolumeClaims.
```

Fixes, in the same order: label the node or remove the selector; lower the
request or add a node; add a toleration or remove the taint; fix the PVC's
`storageClassName` (`kubectl get sc` lists the real ones). A pod's
`nodeSelector` cannot be edited on a running pod object: change the Deployment,
or delete and recreate a bare pod.

### 3. ContainerCreating for minutes: a volume cannot be mounted

The pod is scheduled, but the kubelet cannot prepare it:

```
$ kubectl get pod cfgvol
NAME     READY   STATUS              RESTARTS   AGE
cfgvol   0/1     ContainerCreating   0          25s
$ kubectl describe pod cfgvol
  Warning  FailedMount  10s (x6 over 26s)  kubelet  MountVolume.SetUp failed for volume "cfg" : configmap "app-settings" not found
```

Create the missing ConfigMap (or fix its name) and the kubelet mounts it on its
next try. Other causes: a missing Secret, a PVC still Pending, a CNI
(network plugin) problem on the node ("failed to set up sandbox").

### 4. ErrImagePull and ImagePullBackOff: the image cannot be fetched

`ErrImagePull` is one failed attempt; `ImagePullBackOff` is the kubelet
waiting before the next one (back-off again). Real output for a one-letter typo
(`nginx:1.27-alpne`):

```
$ kubectl describe pod -l app=shop
    State:          Waiting
      Reason:       ImagePullBackOff
Events:
  Normal   BackOff    25s (x2 over 51s)  kubelet  Back-off pulling image "nginx:1.27-alpne"
  Warning  Failed     25s (x2 over 51s)  kubelet  Error: ImagePullBackOff
  Normal   Pulling    10s (x3 over 54s)  kubelet  Pulling image "nginx:1.27-alpne"
  Warning  Failed     8s (x3 over 52s)   kubelet  Failed to pull image "nginx:1.27-alpne": failed to pull and unpack image "docker.io/library/nginx:1.27-alpne": failed to resolve reference "docker.io/library/nginx:1.27-alpne": failed to do request: Head "https://registry-1.docker.io/v2/library/nginx/manifests/1.27-alpne": dial tcp: lookup registry-1.docker.io: Try again
```

Read the end of the `Failed to pull` message: `not found` = wrong tag or name;
`unauthorized` / `pull access denied` = private registry without an
`imagePullSecret`; `lookup ... Try again` or `i/o timeout` = the node has no
route or DNS to the registry. The lab has no internet, so **any** image that is
not preloaded fails with the lookup message. Fix:
`kubectl set image deploy/shop nginx=nginx:1.27-alpine`.

### 5. CreateContainerConfigError: env from something that is missing

```
$ kubectl get pods
NAME                    READY   STATUS                       RESTARTS   AGE
notes-cdff78bc9-zd7bk   0/1     CreateContainerConfigError   0          54s
$ kubectl describe pod -l app=notes
  Warning  Failed     2s (x6 over 54s)  kubelet  Error: configmap "notes-config" not found
```

The Deployment says `valueFrom: configMapKeyRef: {name: notes-config, key:
log_level}`. The message names the missing object (or `couldn't find key
log_level in ConfigMap`). Create it:
`kubectl create configmap notes-config --from-literal=log_level=info`. The
kubelet retries on its own; in the lab the pod became Running about 10-20 s
later, with no restart needed.

### 6. CrashLoopBackOff: the app starts and dies

Kubernetes did its job: it started your container. Your container exited.
The answer is almost always in the **previous** container's logs and exit code:

```
$ kubectl get pods
NAME                     READY   STATUS             RESTARTS      AGE
orders-c7f7c85f4-p9dss   0/1     CrashLoopBackOff   3 (16s ago)   62s
$ kubectl describe pod -l app=orders
    State:          Terminated
      Reason:       Error
      Exit Code:    1
    Last State:     Terminated
      Reason:       Error
      Exit Code:    1
    Restart Count:  3
  Warning  BackOff    8s (x4 over 52s)  kubelet  Back-off restarting failed container worker in pod orders-c7f7c85f4-p9dss_dbg(...)
$ kubectl logs deploy/orders --previous
orders worker starting
QUEUE_URL is not set
$ kubectl get pod orders-c7f7c85f4-p9dss -o jsonpath='{.status.containerStatuses[0].state}'
{"waiting":{"message":"back-off 40s restarting failed container=worker ...","reason":"CrashLoopBackOff"}}
```

Exit codes worth knowing: `1` = the app reported an error; `127` = command not
found (typo in `command:`); `126` = not executable; `137` = killed with
SIGKILL (OOMKilled, or a failed liveness probe after the grace period);
`143` = stopped with SIGTERM; `0` with restarts = the app finished, but a
Deployment expects it to run forever (it should be a Job, lesson 15).

The fix is in the app's inputs. Here: `kubectl set env deploy/orders
QUEUE_URL=redis://queue:6379`.

### 7. OOMKilled, not Ready, and no endpoints

OOMKilled (lesson 12), real output from a pod that allocates 300 MB with a
64Mi limit:

```
$ kubectl get pod hungry
NAME     READY   STATUS      RESTARTS      AGE
hungry   0/1     OOMKilled   2 (18s ago)   20s
$ kubectl get pod hungry -o jsonpath='{.status.containerStatuses[0].lastState.terminated.reason}'
OOMKilled
```

Running but not Ready: the container runs, the readiness probe fails, so the
pod is left out of the Service:

```
$ kubectl get pod notready
NAME       READY   STATUS    RESTARTS   AGE
notready   0/1     Running   0          20s
$ kubectl describe pod notready
  Warning  Unhealthy  4s (x5 over 20s)  kubelet  Readiness probe failed: HTTP probe failed with statuscode: 404
$ kubectl get endpoints notready
NAME       ENDPOINTS   AGE
notready               21s
```

A Service whose selector matches **no** pod looks the same: `ENDPOINTS
<none>`. Compare `kubectl get svc x -o jsonpath='{.spec.selector}'` with
`kubectl get pods --show-labels`. In the lab, a Service with selector
`{"app":"shop-svc"}` had `<none>` because the pods were labelled `app=shop`.

### 8. kubectl debug: bring your own tools

Many production images are "distroless": no shell, no `ps`, no `wget`. Then
`kubectl exec` has nothing to run. An **ephemeral container** is a temporary
extra container added to a running pod. With `--target` it shares the target
container's process namespace, so you see its processes:

```
$ kubectl debug notes-cdff78bc9-zd7bk --image=busybox:1.36 -c dbg --target=api -- sh -c "ps; ls /proc/1/root/ | head -3"
Targeting container "api". If you don't see processes from this container it may be because the container runtime doesn't support this feature.
$ kubectl logs notes-cdff78bc9-zd7bk -c dbg
PID   USER     TIME  COMMAND
    1 root      0:00 python -m http.server 8080
    8 root      0:00 sh -c ps; ls /proc/1/root/ | head -3
   14 root      0:00 ps
bin
dev
etc
```

Interactive form: `kubectl debug -it <pod> --image=busybox:1.36 --target=api
-- sh`. `/proc/1/root/` is the target container's filesystem. Ephemeral
containers cannot be removed from the pod; they stay listed (Completed) until
the pod is replaced. Two other forms: `kubectl debug <pod> --copy-to=x
--container=api -- sh` makes a **copy** of a crashing pod with a different
command, and `kubectl debug node/<node> -it --image=busybox:1.36` gives you a
shell on the node (its filesystem at `/host`).

### 9. A worked triage of four broken apps

This is exactly the lab. After one `kubectl apply`:

```
$ kubectl get pods
NAME                     READY   STATUS                       RESTARTS      AGE
notes-cdff78bc9-zd7bk    0/1     CreateContainerConfigError   0             30s
orders-c7f7c85f4-p9dss   0/1     Error                        2 (29s ago)   30s
report                   0/1     Pending                      0             30s
shop-77b8bc98f4-5jxzw    0/1     ErrImagePull                 0             30s
```

1. `report` Pending -> describe -> "didn't match Pod's node affinity/selector"
   -> `kubectl label node lab disktype=ssd`.
2. `shop` ErrImagePull -> describe -> tag `1.27-alpne` -> `kubectl set image`.
3. `orders` Error / CrashLoopBackOff -> `logs --previous` -> "QUEUE_URL is
   not set" -> `kubectl set env`.
4. `notes` CreateContainerConfigError -> describe -> configmap "notes-config"
   not found -> `kubectl create configmap`.

Each fix takes effect within seconds to a minute (the kubelet retries on its
own back-off timer), and `kubectl get pods` then shows the four apps Running.
Start with the cheapest command, read the exact message, change one thing, and
verify with `kubectl get` again.

## Do it
Open the lab: setup breaks four apps at once (a bad image tag, a crashing
worker, a missing ConfigMap, and a pod Pending on a nodeSelector). For each
one you find the root cause, write the status word into an answer file, and
fix the source. Then you attach an ephemeral debug container to a running pod.

## Check yourself
Take the quiz: which stage each status word points to, the debugging order,
`--previous`, exit codes 137 and 127, back-off timing, and why a Service has no
endpoints.

## Interview angle
The most common live question: "a pod is in CrashLoopBackOff / Pending /
ImagePullBackOff, walk me through it." Say the order out loud (get, describe,
events, logs --previous, exec, debug), name what each status word means, read
the exact message, and fix the source (Deployment, ConfigMap, node), not the
pod. Mention exit codes, `kubectl get endpoints` for "the Service returns
nothing", and `kubectl debug` for distroless images. Interviewers reward a
calm, ordered method much more than a lucky guess.
