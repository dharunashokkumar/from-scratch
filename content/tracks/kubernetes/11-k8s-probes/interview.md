### Q: What is the difference between liveness, readiness and startup probes?
**Mode:** no-ai

All three are run by the kubelet on the pod's node, with the same handlers
(`httpGet`, `tcpSocket`, `exec`, `grpc`) and timing fields
(`initialDelaySeconds`, `periodSeconds`, `timeoutSeconds`, `failureThreshold`,
`successThreshold`). They differ in what happens on failure:

- **Readiness:** "can this pod take traffic now?" Failure marks the pod not
  Ready: it is removed from Service endpoints and does not count as available
  during a rollout. No restart. It is checked for the whole life of the pod.
- **Liveness:** "is this process stuck?" After `failureThreshold` failures the
  kubelet kills the container (SIGTERM, then SIGKILL after the grace period)
  and restarts it; restartCount goes up.
- **Startup:** "has it finished starting?" Until it succeeds, liveness and
  readiness are not run. If it fails `failureThreshold` times, the container
  is restarted. Once it passes, it is not run again for that container.

In the lab: deleting the readiness file made a shop pod `0/1 Running`,
`RESTARTS 0`, `ready=false` in the EndpointSlice; a failing liveness probe on
the orders worker gave `RESTARTS 1` with `Exit Code: 137`.

**Follow-ups:**
- What happens if you define no probes at all? (The pod is Ready as soon as containers start, traffic may arrive before the app listens, and hangs are never detected.)
- Why must successThreshold be 1 for liveness and startup? (The API requires it; a single success means alive or started.)

### Q: Pods of a service restart every few minutes. How do you investigate?
**Mode:** no-ai

1. `kubectl get pods`: RESTARTS climbing, maybe CrashLoopBackOff.
2. `kubectl describe pod`: Last State (Reason, Exit Code) and events. Exit
   137 with `failed liveness probe, will be restarted` means the probe killed
   it; `OOMKilled` means memory (lesson 12); exit 1 with no probe event means
   the app crashed.
3. `kubectl logs <pod> --previous` for the dead container's last words.
4. If it is the probe: read the Unhealthy event text (timeout? connection
   refused? 500?). Run the same check by hand with `kubectl exec`. Look at
   timing: is the app slow under load and `timeoutSeconds` still 1? Is it a
   slow starter without a startupProbe? Does the probe call a dependency?
5. Correlate with metrics: restarts at peak load suggest the probe endpoint is
   starved; restarts at the same time on all pods suggest a shared dependency.

**Follow-ups:**
- Why might all pods restart at the same moment? (A liveness probe that checks a shared dependency, or a node-level event.)
- What does CrashLoopBackOff mean exactly? (The kubelet waits longer between restarts: 10 s, 20 s, 40 s... up to 5 min.)

### Q: What should a good liveness endpoint check, and what should it not check?
**Mode:** no-ai

It should check only that **this process** can still make progress: an
in-process `/healthz` handler that returns 200 without calling anything
external, or a heartbeat (a file or timestamp the main loop updates; the probe
fails if it is older than N seconds). It must be cheap and fast.

It should **not** check databases, caches, other services, or disk-heavy work.
When a dependency fails, every replica fails at once and gets restarted in a
loop: in our lab, a liveness probe that called the notes Service put both shop
pods into CrashLoopBackOff within 50 seconds of notes going away, though the
shop itself was fine. Dependency checks belong in readiness at most, and even
there think about what happens when all pods go unready together.

**Follow-ups:**
- How do you protect a slow starter without weakening liveness? (startupProbe with enough failureThreshold x periodSeconds.)
- What timeoutSeconds would you set? (Above the endpoint's p99 latency under load; the default 1 s is often too low.)

### Q: An AI assistant proposes these probes for Anu's notes API (Python, takes ~25 s to load, serves on 8080). Review them.
**Mode:** ai-pair

```yaml
livenessProbe:
  httpGet:
    path: /api/notes?limit=1000
    port: 80
  initialDelaySeconds: 0
  periodSeconds: 3
  failureThreshold: 1
readinessProbe:
  httpGet:
    path: /api/notes?limit=1000
    port: 80
```

Problems:
1. **Wrong port:** the app listens on 8080. Every probe gets connection
   refused, so the pod is never Ready and liveness kills it constantly.
2. **No startup protection:** with a 25 s load and liveness from second 0,
   `periodSeconds: 3`, `failureThreshold: 1`, it is killed after ~3 s, forever
   (we saw the same loop in the lab with a 9 s budget: CrashLoopBackOff).
3. **Heavy, dependency-touching endpoint:** listing 1000 notes hits the
   database on every probe; under load it gets slow, times out at the default
   `timeoutSeconds: 1`, and liveness restarts a busy pod; a database outage
   restarts all of them.
4. **failureThreshold 1** on liveness: one slow request = restart.

Better:

```yaml
startupProbe:
  httpGet: {path: /healthz, port: 8080}
  periodSeconds: 2
  failureThreshold: 30
readinessProbe:
  httpGet: {path: /ready, port: 8080}
  periodSeconds: 5
livenessProbe:
  httpGet: {path: /healthz, port: 8080}
  periodSeconds: 10
  timeoutSeconds: 2
  failureThreshold: 3
```

with `/healthz` answering from memory and `/ready` checking warm-up.

How I verify: `kubectl rollout status` finishes; the new pod is `1/1` with
`RESTARTS 0`; `kubectl describe pod` shows only startup-probe failures during
loading; I stop the database in staging and confirm pods go unready (or stay
ready, by design) but do **not** restart.

**Follow-ups:**
- The AI says "just set initialDelaySeconds: 120 on liveness". Why is that worse? (Every start waits 120 s before hang detection begins, and a slower start still dies.)
- Would you use a tcpSocket probe instead? (It only proves the port is open; fine as a minimal liveness, weak as readiness.)

### Q: How do readiness probes interact with rolling updates and Services?
**Mode:** no-ai

The endpoints controller puts only Ready pods into the Service's
EndpointSlices (others are listed with `ready: false`), and kube-proxy and
Ingress controllers send traffic only to ready endpoints. A Deployment counts
a new pod as available only after it is Ready (plus `minReadySeconds`), so with
`maxUnavailable: 0` a version whose pods never get Ready stalls the rollout and
the old pods keep serving: readiness is your safety net for bad deploys. On
shutdown, a terminating pod is taken out of endpoints too; a short `preStop`
sleep gives load balancers time to stop sending requests.

**Follow-ups:**
- What happens if every pod of a Service is not ready? (Zero endpoints; clients get connection refused or 503 from the Ingress.)
- What is minReadySeconds for? (A pod must stay Ready that long before it counts as available, catching apps that crash right after starting.)
