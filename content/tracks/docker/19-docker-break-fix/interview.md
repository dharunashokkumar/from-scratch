### Q: Live round: "Our Compose stack is down after a deploy. Here is the terminal." What do you do, out loud?
**Mode:** no-ai

I say each step before I run it:

1. "First I confirm the symptom as a user": `curl -v localhost:8080` and note
   the exact error (refused, reset, timeout, or an HTTP code).
2. "What changed?": read the ticket and `git log -1 -p compose.yaml`. Most
   incidents follow a change.
3. "State of every service": `docker compose ps` for running/exited, health,
   and the real `HOST->CONTAINER` port mapping.
4. "What does the app say?": `docker compose logs --tail 50 <svc>`, looking for
   its listen address and errors.
5. "What does the container see?": `docker compose exec <svc> netstat -tln`,
   `getent hosts <dependency>`, the health log in `docker inspect`.
6. "What is really applied?": `docker compose config`.
7. One change at a time, `docker compose up -d`, re-test with the same curl.
8. When it works: `docker compose up -d --wait` plus curl, then findings with
   evidence and one preventive follow-up (CI smoke test).

**Follow-ups:**
- The interviewer asks "why not just restart everything?" (A restart destroys evidence and fixes nothing if the config is wrong; it is a last-resort mitigation, not diagnosis.)
- How do you keep the business running while you debug? (Roll back to the last good commit/image first if the fix is not obvious within minutes; debug the bad version afterwards.)

### Q: Explain "connection refused" vs "connection reset by peer" vs a timeout when calling a container.
**Mode:** no-ai

- **Refused** (curl exit 7): nothing listens on that host port at all. The
  port is not published, the container is down, or you used the wrong host port.
- **Reset by peer** (curl exit 56) on a published port: Docker's port
  forwarding accepted the connection on the host but nothing accepted it in
  the container: wrong container port in the mapping, or the app listens on
  127.0.0.1 inside the container.
- **Timeout** (curl exit 28): packets go nowhere: a firewall rule, a wrong IP,
  or an app that accepts but never answers (stuck, overloaded).
- An **HTTP error** (500/502/503) means the network path works; the problem
  is in the app or behind it, so read the logs.

**Follow-ups:**
- How do you see where a process listens inside a minimal container? (`netstat -tln` or `ss -tln` if present; otherwise `cat /proc/net/tcp`, or a debug container sharing its network namespace: `docker run --rm --network container:<name> busybox:1.36 netstat -tln`.)

### Q: A teammate bound the app to 127.0.0.1 "for security". Why did that break it, and what is the secure way?
**Mode:** no-ai

Inside a container, 127.0.0.1 is the container's own private loopback.
Published traffic enters through the container's `eth0` (its bridge IP), so a
server bound to 127.0.0.1 never receives it, and other containers cannot reach
it either. The app should bind to `0.0.0.0` inside the container. Security is
done on the outside:
1. Publish only to the host loopback: `-p 127.0.0.1:8080:8000`, so only the
   host itself (or a reverse proxy on it) can connect.
2. Do not publish internal services (redis, databases) at all; other
   containers reach them over the Compose network by service name.
3. Use separate networks to isolate tiers, and a firewall on the host.

**Follow-ups:**
- Why could the health check be green while users saw nothing? (The probe runs inside the container and calls localhost, which works with a 127.0.0.1 bind.)

### Q: An AI assistant proposed these fixes for the broken stack. Review them.
**Mode:** ai-pair

The AI said:
1. "Use `network_mode: host` for web, then ports and names don't matter."
2. "The healthcheck fails, so remove it."
3. "Redis can't be found: publish `6379:6379` on cache and set
   `REDIS_HOST: host.docker.internal`."

Review:
1. Host networking hides the symptoms instead of fixing the cause: the app
   would still listen on 127.0.0.1 (now the host's), it gives up network
   isolation, conflicts with other host ports, and service-name DNS no longer
   works the same way. The real fixes are `"8080:8000"` and `BIND_HOST: 0.0.0.0`.
2. Removing the health check makes the next outage invisible and breaks
   `depends_on: condition: service_healthy` users. The probe failed because
   `curl` is not in the alpine image; switch to busybox `wget`.
3. Publishing redis exposes it to the network (redis has no auth by default)
   and routes container-to-container traffic through the host.
   `host.docker.internal` is not even defined on Linux unless you add it. The
   real fix is the service name: `REDIS_HOST: cache`.

How I verify my fixes: `docker compose config` shows the values,
`docker compose up -d --wait` succeeds, `docker compose ps` shows both
healthy, `curl localhost:8080` returns "shop OK - visits: N", and
`docker compose port cache 6379` prints nothing (not published).

**Follow-ups:**
- When is `network_mode: host` reasonable? (Rarely: high packet-rate network tools or software that must see host interfaces; never as a debugging shortcut.)

### Q: How would you prevent this incident from happening again?
**Mode:** no-ai

The four faults all came from one unreviewed compose edit. Changes that
stop it at the system level:
1. CI smoke test on every change to compose files or images:
   `docker compose up -d --wait`, then `curl -f` the main endpoints, then
   `docker compose down`.
2. `docker compose config --quiet` as a lint step, plus a review checklist for
   ports, bind address and service names.
3. Health checks that test what users need (a real `/health` route), using a
   tool that exists in the image, and alerts on unhealthy status.
4. Deploys that check health after rollout and roll back automatically.
5. A blameless postmortem with a timeline, so the team learns the pattern.

**Follow-ups:**
- Why "blameless"? (People hide mistakes when they are blamed; the goal is to fix the process that let one commit break four layers.)
