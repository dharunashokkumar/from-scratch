---
id: k8s-probes
title: "Probes: liveness, readiness and startup"
track: kubernetes
level: 1
minutes: 50
prerequisites: [k8s-deployments-replicasets]
skills: [k8s-probes, liveness-probe, readiness-probe, startup-probe, health-checks, crashloopbackoff]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Running" only means the process exists. It does not mean the app can answer.
A Java service may need 40 seconds to warm up, a worker may be stuck in a
deadlock, an API may be up but its database pool is still empty. Kubernetes
asks your app three different questions with **probes**, and does three very
different things with the answers: hold traffic back, restart the container,
or wait longer. Wrong probes cause the classic outages: pods that never pass a
rollout, endless CrashLoopBackOff, and whole fleets restarting because one
database blinked. SRE and DevOps interviews almost always ask "liveness vs
readiness?" and "what is a bad liveness probe?".

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A **hospital ward** with nurses checking on patients
(containers). The **ward nurse** (kubelet) walks past every bed on a fixed
round, every few seconds, and asks questions.

1. For a patient just out of surgery, the nurse only asks "**are you awake
   yet?**" and is patient: 30 tries are fine. Until the answer is yes, the other
   questions are not asked (startup probe).
2. "**Can you see visitors right now?**" If no, the nurse closes the curtain:
   visitors go to other beds, but nobody touches the patient. When the answer is
   yes again, the curtain opens (readiness probe).
3. "**Are you alive and responding at all?**" If the patient fails this a few
   rounds in a row, the nurse calls the crash team and they **restart** the
   patient (liveness probe). Each restart is written on the chart (restart count).

The big mistake: asking "is the hospital kitchen open?" as the alive question.
When the kitchen closes, every patient fails it and the crash team restarts
the whole ward, which helps nobody.

- kubelet = the ward nurse (runs every probe on its own node, on a timer)
- startupProbe = "are you awake yet?" (only at the start; blocks the other two until it passes)
- readinessProbe = "can you take visitors now?" (fail = removed from Service endpoints, NO restart)
- livenessProbe = "are you alive at all?" (fail enough times = container killed and restarted)
- periodSeconds = how often the nurse walks past (default 10 s)
- initialDelaySeconds = wait this long after the container starts before the first check (default 0)
- timeoutSeconds = how long to wait for an answer (default 1 s)
- failureThreshold = how many failed rounds in a row before acting (default 3)
- successThreshold = how many good rounds in a row to count as OK again (default 1; must be 1 for liveness/startup)
- restartCount = the restart tally on the patient's chart
- Service endpoints = the visitor list at the reception desk (only Ready pods are on it)

The probe kinds and what failure does:

```
probe kind   question                 on failure (failureThreshold times)     restart?
-----------  -----------------------  --------------------------------------  --------
startup      finished starting?       kill + restart (like liveness)          yes
readiness    can I send traffic?      Ready=false, out of Service endpoints   NO
liveness     stuck / dead?            kill (SIGTERM, then SIGKILL) + restart  yes

how to ask   what counts as success
httpGet      HTTP status 200-399 on path/port
tcpSocket    TCP connection opens on the port
exec         command exits 0 inside the container
grpc         gRPC health check returns SERVING (k8s 1.27+ GA)
```

🎬 **What the kubelet does, step by step.** Ravi's `orders` worker from the
lab: liveness `cat /tmp/healthy`, initialDelaySeconds 5, periodSeconds 5,
failureThreshold 2, grace period 5 s. The worker creates `/tmp/healthy`, works
20 s, then gets "stuck" and deletes it. Times are seconds since the container
started (real run: started 15:24:47, finished 15:25:22).

```
time / event                         state after it
-----------------------------------  ----------------------------------------------------
t=0   container starts               /tmp/healthy exists, restartCount 0, Running
t=5   liveness round 1: cat ok       failures in a row: 0
t=10  liveness round 2: cat ok       failures: 0
t=15  liveness round 3: cat ok       failures: 0
t=20  liveness round 4: cat ok       failures: 0 (the file is still there for a moment)
t=20  worker: rm /tmp/healthy        "stuck" (process alive, not working)
t=25  liveness round 5: no file      failures: 1 (threshold 2, keep going)
                                     event: Liveness probe failed: cat: can't open '/tmp/healthy'
t=30  liveness round 6: no file      failures: 2 = threshold -> kubelet decides to restart
                                     event: Container worker failed liveness probe, will be restarted
                                     sends SIGTERM; sh is PID 1 and ignores it
t=35  grace period (5 s) is over     SIGKILL -> Terminated, Exit Code 137, Reason Error
t=36  container started again        restartCount 1, fresh /tmp/healthy, failures reset to 0
t=41..56 rounds pass                 failures 0
t=61, 66 rounds fail again           restart 2, then the kubelet waits longer each time
                                     (back-off 10 s, 20 s, 40 s ... -> CrashLoopBackOff)
kubectl delete deploy orders         no container left -> probe rounds stop
```

What if you point a liveness probe at a dependency (the database, another
service)? When that dependency goes down, every pod fails liveness at the same
moment and Kubernetes restarts all of them in a loop, turning one outage into
two: in the lab both shop pods went to CrashLoopBackOff within 50 seconds of
scaling notes to zero.

## Learn

### 1. Where probes go in the manifest

Probes are fields of a **container**, next to `image` and `ports`. Each probe
has a handler (`httpGet`, `tcpSocket`, `exec`, `grpc`) and timing fields:

```yaml
containers:
- name: nginx
  image: nginx:1.27-alpine
  readinessProbe:
    httpGet:
      path: /ready.html
      port: 80
    initialDelaySeconds: 0
    periodSeconds: 2
    timeoutSeconds: 1
    failureThreshold: 1
    successThreshold: 1
```

The **kubelet** runs them, not the control plane. An `httpGet` is made from
the node to the pod IP; an `exec` runs inside the container.

### 2. Readiness: in or out of the load balancer

Ravi's shop, 2 replicas, each pod writes `/ready.html` on start. Full manifest:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: shop
spec:
  replicas: 2
  selector:
    matchLabels:
      app: shop
  template:
    metadata:
      labels:
        app: shop
    spec:
      containers:
      - name: nginx
        image: nginx:1.27-alpine
        command: ["sh", "-c", "echo ok > /usr/share/nginx/html/ready.html && exec nginx -g 'daemon off;'"]
        ports:
        - containerPort: 80
        readinessProbe:
          httpGet:
            path: /ready.html
            port: 80
          periodSeconds: 2
          failureThreshold: 1
```

Walkthrough with real output:

1. After the rollout both pods are ready endpoints:

   ```
   $ kubectl get endpointslices -l kubernetes.io/service-name=shop -o jsonpath='{range .items[*].endpoints[*]}{.targetRef.name} {.addresses[0]} ready={.conditions.ready}{"\n"}{end}'
   shop-76559f7578-hrggm 10.42.0.24 ready=true
   shop-76559f7578-zxwcf 10.42.0.25 ready=true
   ```

2. Break one: `kubectl exec shop-76559f7578-hrggm -- rm /usr/share/nginx/html/ready.html`.
3. Five seconds later:

   ```
   $ kubectl get pods -l app=shop
   NAME                    READY   STATUS    RESTARTS   AGE
   shop-76559f7578-hrggm   0/1     Running   0          7s
   shop-76559f7578-zxwcf   1/1     Running   0          7s
   $ kubectl get endpoints shop
   NAME   ENDPOINTS       AGE
   shop   10.42.0.25:80   7s
   $ kubectl get deploy shop
   NAME   READY   UP-TO-DATE   AVAILABLE   AGE
   shop   1/2     2            1           8s
   $ kubectl describe pod shop-76559f7578-hrggm
       Readiness:      http-get http://:80/ready.html delay=0s timeout=1s period=2s #success=1 #failure=1
     Warning  Unhealthy  1s (x4 over 4s)  kubelet  Readiness probe failed: HTTP probe failed with statuscode: 404
   ```

4. Note what did **not** happen: `RESTARTS 0`, `STATUS Running`. Readiness
   never restarts anything. The pod simply gets no traffic until the probe
   passes again.

Readiness also gates **rollouts**: a Deployment counts a new pod as available
only once it is Ready, so a broken new version stops the rollout instead of
replacing all good pods (lesson 06).

### 3. Liveness: restart a stuck container

The `orders` worker from the trace:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: orders
spec:
  replicas: 1
  selector:
    matchLabels:
      app: orders
  template:
    metadata:
      labels:
        app: orders
    spec:
      terminationGracePeriodSeconds: 5
      containers:
      - name: worker
        image: busybox:1.36
        command: ["sh", "-c", "touch /tmp/healthy; echo worker started; sleep 20; rm /tmp/healthy; echo stuck; sleep 3600"]
        livenessProbe:
          exec:
            command: ["cat", "/tmp/healthy"]
          initialDelaySeconds: 5
          periodSeconds: 5
          failureThreshold: 2
```

Real output about 40 s after applying:

```
$ kubectl get pods -l app=orders
NAME                      READY   STATUS    RESTARTS     AGE
orders-5b946898b9-g48bp   1/1     Running   1 (2s ago)   38s
$ kubectl describe pod -l app=orders
    Last State:     Terminated
      Reason:       Error
      Exit Code:    137
$ kubectl get events --field-selector involvedObject.name=orders-5b946898b9-g48bp
Warning   Unhealthy   Liveness probe failed: cat: can't open '/tmp/healthy': No such file or directory
Normal    Killing     Container worker failed liveness probe, will be restarted
Normal    Started     Started container worker
$ kubectl logs deploy/orders --previous
worker started
stuck
```

1. Exit code 137 = 128 + 9: killed with SIGKILL after the grace period,
   because `sh` as PID 1 ignored SIGTERM (Docker track, signals lesson).
2. `kubectl logs --previous` shows the log of the killed container: your first
   stop when RESTARTS goes up.
3. Liveness is a last resort for **deadlocks** and hangs that the app cannot
   detect itself. A process that crashes exits by itself; the restart policy
   handles that without any probe.

### 4. Startup: give slow apps time

Anu's notes API needs 25 s to load its index. Its liveness probe
(`periodSeconds: 3`, `failureThreshold: 3`) kills it after about 9 s, every
time:

```
NAME                     READY   STATUS             RESTARTS     AGE
notes-5f6c89786b-sfm88   0/1     CrashLoopBackOff   3 (6s ago)   50s
Warning  Unhealthy  Liveness probe failed: Get "http://10.42.0.27:8080/": dial tcp 10.42.0.27:8080: connect: connection refused
Normal   Killing    Container api failed liveness probe, will be restarted
Warning  BackOff    Back-off restarting failed container api in pod notes-5f6c89786b-sfm88_default(...)
```

The bad fix is `initialDelaySeconds: 60` on liveness: then a pod that hangs
later is also detected slowly, and a fast start still waits 60 s. The right
fix is a **startupProbe**. While it has not passed, liveness and readiness are
paused; once it passes, it never runs again for that container.

```yaml
        startupProbe:
          httpGet:
            path: /
            port: 8080
          periodSeconds: 2
          failureThreshold: 30      # up to 2 x 30 = 60 s to start
        readinessProbe:
          httpGet:
            path: /
            port: 8080
          periodSeconds: 3
        livenessProbe:
          httpGet:
            path: /
            port: 8080
          periodSeconds: 3
          failureThreshold: 3       # still fast after startup
```

Real result: the rollout finished 27 s after apply, the new pod showed `1/1
Running` with `restartCount 0`, and its events showed only startup-probe
failures (`Startup probe failed: ... connection refused`) during the loading
time, without a kill.

### 5. Choosing what each probe checks

1. **Liveness:** something cheap that only fails if **this process** is
   broken: an `/healthz` handler that does not touch the database, or a
   heartbeat file the worker loop touches. Never a dependency.
2. **Readiness:** "can I serve now?": warm-up done, caches loaded, maybe
   "connection pool has a connection". Failing readiness on a dependency outage
   is acceptable (traffic stops), but if all pods go unready at once the
   Service has zero endpoints, so think about it.
3. **Startup:** same endpoint as liveness, with
   `failureThreshold x periodSeconds` longer than the slowest real start.
4. Keep `timeoutSeconds` realistic. The default is **1 s**: a slow `/healthz`
   under load fails liveness and restarts a busy pod exactly when it is busiest.

### 6. The cascading-restart mistake, measured

We gave the shop a liveness probe that called the notes Service, then scaled
notes to 0:

```yaml
        livenessProbe:
          exec:
            command: ["wget", "-q", "-T", "2", "-O", "/dev/null", "http://notes:8080/"]
          periodSeconds: 5
          failureThreshold: 2
```

```
15:54:26  kubectl scale deploy notes --replicas=0
15:55:16  kubectl get pods -l app=shop
NAME                    READY   STATUS             RESTARTS      AGE
shop-5f79c8c5c7-fdwmc   0/1     CrashLoopBackOff   3 (10s ago)   81s
shop-5f79c8c5c7-q6445   0/1     CrashLoopBackOff   3 (10s ago)   81s
Liveness probe failed: command timed out: "wget -q -T 2 -O /dev/null http://notes:8080/" timed out after 1s
```

The shop itself was perfectly healthy, yet both replicas were restarted three
times in 50 s, and when notes comes back the shop is in back-off and serves
nothing. Notice also "timed out after 1s": the probe's `timeoutSeconds` (1)
cut off before wget's own `-T 2`.

### 7. Debugging probe problems

1. `kubectl get pods`: READY 0/1 + RESTARTS 0 = readiness; RESTARTS climbing =
   liveness/startup or a crash.
2. `kubectl describe pod`: the probe settings line and `Unhealthy` events with
   the exact error (status code, connection refused, timeout, exit code).
3. `kubectl logs --previous` for the killed container.
4. Test the probe by hand from inside: `kubectl exec <pod> -- wget -qO- localhost:8080/healthz`.
5. Check the port: a probe on the wrong port fails with connection refused
   forever.

## Do it
Open the lab: you will give Ravi's shop a readiness probe and take one pod out
of the Service without restarting it, watch a liveness probe restart a stuck
orders worker, see Anu's slow notes API killed in a loop, and fix it with a
startup probe.

## Check yourself
Take the quiz: what each probe does on failure, the timing fields, startup vs
initialDelaySeconds, probe handler types, and why liveness must not check
dependencies.

## Interview angle
Expect "difference between liveness and readiness?", "a pod is Running but
not Ready, why?", "pods restart every minute, what do you check?" and "what is
a bad liveness probe?". Strong answers: readiness controls traffic and
rollouts, liveness restarts, startup protects slow starts; liveness checks only
the process itself; tune timeoutSeconds and failureThreshold; read
`describe` events and `logs --previous`.
