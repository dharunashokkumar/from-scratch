### Q: What is the difference between a liveness check and a readiness check?
**Mode:** no-ai

- **Liveness**: "is this process broken beyond repair (deadlocked, stuck
  event loop)?" On failure the orchestrator **restarts** the container.
  It should check only the process itself, cheaply.
- **Readiness**: "can it serve traffic right now?" On failure it is
  **removed from load balancing** but keeps running, for example while it
  warms a cache, runs migrations, or while a critical dependency is down.
- Kubernetes adds a **startup** probe that holds the other two off until a
  slow app has finished starting.

Plain Docker has one `HEALTHCHECK` and only reports the result
(starting/healthy/unhealthy); Compose can use it for start ordering, and
orchestrators act on it.

**Follow-ups:**
- Why not check the database in liveness? (A short DB outage would restart every replica at once, adding a restart storm on top of the outage.)
- What should a /health endpoint return when not ready? (A non-2xx status such as 503; probes look at the status code, not the body.)

### Q: How do you make a service wait for its database in Docker Compose?
**Mode:** no-ai

1. Give the database a healthcheck that proves it accepts work, e.g.
   `test: ["CMD", "pg_isready", "-U", "postgres"]` or
   `["CMD", "redis-cli", "ping"]`, with a sensible interval, retries and
   `start_period`.
2. Use the long form in the app:
   ```yaml
   depends_on:
     db:
       condition: service_healthy
   ```
   The short form `depends_on: [db]` only waits for the container to
   **start**.
3. For a one-shot migration job use `condition: service_completed_successfully`.
4. Still make the app retry its connection with backoff: in production
   (Kubernetes, restarts, failovers) nothing guarantees ordering, and the DB
   can go away later.

**Follow-ups:**
- How do you make CI wait until the stack is up? (`docker compose up -d --wait`, which blocks until services are running/healthy.)
- Does Kubernetes have depends_on? (No; use readiness probes, init containers, and retry logic in the app.)

### Q: A container shows (unhealthy) but the app logs look fine. How do you debug it?
**Mode:** no-ai

1. `docker inspect -f '{{json .State.Health}}' <name>` (or a range template
   over `.State.Health.Log`): the last 5 probe runs with exit code and
   **output**. The probe's own error ("wget: server returned error: HTTP/1.0
   503", "curl: not found", "timeout") is usually the answer.
2. Run the exact probe by hand: `docker exec <name> sh -c '<probe cmd>'; echo $?`.
3. Common causes: the probe tool is missing from the image (curl on alpine),
   the probe uses the wrong port or path, the app listens only on another
   interface, the timeout is shorter than a slow endpoint, or the start
   period is too short for warm-up.
4. Check `docker events --filter event=health_status` for when it flipped,
   and compare with deploys or load.

**Follow-ups:**
- The health check itself makes the app slow. What happened? (Probe too heavy or too frequent, e.g. a full DB query every second; make it cheap and raise the interval.)

### Q: An AI assistant wrote this healthcheck for an alpine-based Python API. Review it.
**Mode:** ai-pair

```dockerfile
FROM python:3.12-alpine
...
HEALTHCHECK --interval=1s --timeout=30s --retries=1 \
  CMD curl http://localhost:8080/ && psql -h db -c 'select 1'
```

The AI said: "This makes sure the app and the database are both up and
restarts the container quickly if anything fails."

Problems:
1. `curl` is not in python:3.12-alpine (and neither is `psql`), so the probe
   always fails with "not found" and the container is unhealthy forever. Use
   busybox `wget -q -O /dev/null ... || exit 1` or a Python one-liner.
2. `curl` without `-f` exits 0 even on HTTP 500, so it would never detect an
   app error. Probe a real `/health` endpoint that returns 503 when sick.
3. Checking the database in the container's own health check couples the app's
   health to the DB: one DB hiccup marks every replica unhealthy.
4. `--retries=1` with a 1 s interval flaps on a single slow request; the 30 s
   timeout is longer than the interval. Use something like interval 10s,
   timeout 3s, retries 3, and a start period for warm-up.
5. "Restarts the container": plain Docker does not restart unhealthy
   containers at all.

Fixed:
```dockerfile
HEALTHCHECK --interval=10s --timeout=3s --start-period=20s --retries=3 \
  CMD wget -q -O /dev/null http://localhost:8080/health || exit 1
```

How I verify: build, run, watch `docker ps` go from (health: starting) to
(healthy); make `/health` fail and confirm it turns unhealthy after 3 probes;
read `.State.Health.Log` for the probe output.

**Follow-ups:**
- Where would the DB check belong instead? (A readiness probe, or a deep `/ready` endpoint used by the load balancer, not by restarts.)

### Q: Why does plain Docker not restart an unhealthy container, and what do you do on a single host?
**Mode:** no-ai

Restart policies trigger only when the main process **exits**. Unhealthy
is a status, and Docker cannot know if a restart is safe (a database doing
crash recovery may look unhealthy for minutes; restarting it would make it
worse). So Docker reports, and a higher layer decides.

On a single host:
1. Make the app exit on fatal internal errors so `--restart` handles it.
2. Run a small watcher ("autoheal" pattern) that listens to
   `docker events --filter event=health_status` and restarts containers
   with a chosen label.
3. Or move to an orchestrator: Swarm replaces unhealthy tasks, Kubernetes
   restarts on liveness failure.

**Follow-ups:**
- Does `docker compose up` restart unhealthy services? (No; Compose uses health only for depends_on ordering and `--wait`.)
