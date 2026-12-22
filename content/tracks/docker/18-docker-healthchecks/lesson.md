---
id: docker-healthchecks
title: Health checks, depends_on and liveness vs readiness
track: docker
level: 2
minutes: 40
prerequisites: [docker-compose, docker-logs-debugging, docker-resource-limits]
skills: [healthcheck, docker-inspect-health, compose-depends-on, liveness-readiness, startup-ordering]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Up 3 hours" in `docker ps` only means the main process has not exited. It
says nothing about whether the app answers. A web server can be running but
stuck, out of database connections, or still loading its data, and Docker
would happily call it "Up". A **health check** is a small command Docker runs
inside the container again and again to ask "can you really serve?". Compose
uses the answer to start services in the right order (`depends_on` with
`condition: service_healthy`), load balancers and orchestrators use it to
route traffic and restart sick containers, and on-call engineers read it
first. Interviews ask "what is the difference between liveness and readiness?"
and "how do you make a service wait for its database?". Both answers start
here.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A container is a **shop with a night guard**.
"Up" only means the **lights are on**. The owner hires an **inspector** who
knocks on the shop door every few seconds and asks for one loaf of bread. If
the shop hands over bread, the inspector writes "OK" in a small notebook. If
the shop fails several knocks **in a row**, the inspector hangs a red
**"SICK" sign** on the door. A new shop gets a **grace period** to bake its
first batch before failed knocks count.

- health check = the inspector knocking on the door (a command run inside the container)
- `--interval 2s` = how often the inspector knocks
- `--timeout 2s` = how long the inspector waits at the door before calling it a failure
- `--retries 3` = how many failed knocks in a row before the SICK sign goes up
- `--start-period 10s` = grace period for a new shop: failures do not count yet (a success does)
- probe exit code 0 = bread handed over (pass); exit code 1 = no bread (fail)
- `.State.Health.Log` = the inspector's notebook (last 5 knocks, with output)
- FailingStreak = how many knocks in a row have failed so far
- `starting` / `healthy` / `unhealthy` = no sign yet / green sign / red sign
- plain Docker = the landlord who reads the sign but **does nothing** about it
- orchestrator (Kubernetes, Swarm, an autoheal tool) = a manager who replaces a sick shop
- `depends_on: condition: service_healthy` = the bakery's delivery van waits until the shop shows a green sign
- liveness = "is the shop alive at all, or should it be replaced?"
- readiness = "can it take customers right now?" (it may be alive but still baking)

The three states and how they change:

```
state       shown in docker ps          how you get there
----------  --------------------------  -------------------------------------------------
starting    Up 3 seconds (health: st..  container just started, no pass yet, inside grace
healthy     Up 5 seconds (healthy)      one probe passed (exit 0)
unhealthy   Up 19 seconds (unhealthy)   "retries" probes failed in a row after the grace
(none)      Up 10 seconds               image/run has no health check (or --no-healthcheck)

probe exit 0   -> pass, FailingStreak = 0, status healthy
probe exit 1   -> fail, FailingStreak + 1
probe too slow -> counts as a fail (timeout)
FailingStreak reaches retries -> unhealthy (the container keeps running!)
```

🎬 **What Docker does, step by step.** Ravi's `shop:2.0` has
`HEALTHCHECK --interval=2s --timeout=2s --start-period=10s --retries=3 CMD wget -q -O /dev/null http://localhost:8080/health || exit 1`.
`/health` answers 503 for the first 3 seconds (loading products), 503 when
`/tmp/broken` exists, else 200.
(Times are simplified. Newer Docker checks every `--start-interval`, 5 s by
default, during the start period, so your first "healthy" may come at 5 s.)

```
time   event                                 state after it
-----  ------------------------------------  -------------------------------------------
0 s    docker run -d --name shop ... shop:2.0  Status running, Health "starting"
2 s    knock 1: /health -> 503 (warming up)  fail, but inside start period: not counted
                                             Health "starting", FailingStreak 0
4 s    knock 2: /health -> 200 "ok"          pass -> Health "healthy", FailingStreak 0
6 s    knock 3: 200                          healthy
...    docker exec shop touch /tmp/broken    the app is now sick, process still running
8 s    knock 4: 503                          fail, FailingStreak 1, still "healthy"
10 s   knock 5: 503                          fail, FailingStreak 2, still "healthy"
12 s   knock 6: 503                          fail, FailingStreak 3 = retries -> "unhealthy"
                                             docker ps: Up 19 seconds (unhealthy)
                                             RestartCount 0: Docker restarts NOTHING
14 s   knock 7: 503                          FailingStreak 4, still unhealthy
...    docker exec shop rm /tmp/broken       app recovers
16 s   knock 8: 200                          pass -> healthy again, FailingStreak 0
```

What if you only trust "Up" in `docker ps`? During the sick minutes the shop
showed "Up" with the lights on while every customer got a 503: without a
health check nobody, human or machine, would have noticed.

## Learn

### 1. HEALTHCHECK in a Dockerfile

```dockerfile
FROM python:3.12-alpine
WORKDIR /app
COPY app.py .
EXPOSE 8080
HEALTHCHECK --interval=2s --timeout=2s --start-period=10s --retries=3 \
  CMD wget -q -O /dev/null http://localhost:8080/health || exit 1
CMD ["python", "app.py"]
```

1. `HEALTHCHECK [options] CMD <command>`: the command runs **inside** the
   container, so `localhost` means the container itself.
2. Exit code **0** = healthy, **1** = unhealthy. Exit 2 is reserved; that is
   why the line ends with `|| exit 1` (wget may return other codes).
3. Defaults if you leave options out: interval 30s, timeout 30s, start
   period 0s, retries 3. For a lesson we use 2s so you can watch it; in
   production 10-30s is common.
4. Only the **last** HEALTHCHECK in a Dockerfile counts. `HEALTHCHECK NONE`
   switches off one inherited from the base image.
5. The settings are stored in the image config:

   ```
   $ docker image inspect -f '{{json .Config.Healthcheck}}' shop:2.0
   {"Test":["CMD-SHELL","wget -q -O /dev/null http://localhost:8080/health || exit 1"],"Interval":2000000000,"Timeout":2000000000,"StartPeriod":10000000000,"Retries":3}
   ```

   `CMD-SHELL` means the command runs through `/bin/sh -c`. The JSON form
   `HEALTHCHECK CMD ["redis-cli", "ping"]` is stored as `CMD` and runs with no
   shell.

### 2. Which probe command? (no curl in alpine)

The probe must exist **inside the image**. In the lab images:

```
alpine:3.20:        wget nc
busybox:1.36:       wget nc
nginx:1.27-alpine:  wget curl nc
python:3.12-alpine: wget nc python3
redis:7-alpine:     wget nc redis-cli
```

1. Alpine-based images: busybox `wget -q -O /dev/null URL` (exit 1 on any
   HTTP error, it prints `wget: server returned error: HTTP/1.0 503 Service Unavailable`).
2. Python images: `python -c "import urllib.request; urllib.request.urlopen('http://localhost:8080/health', timeout=2)"`
   (raises, so exits 1, on a 4xx/5xx). Its failure output is a long traceback.
3. Databases ship their own client: `redis-cli ping`, `pg_isready -U postgres`,
   `mysqladmin ping`.
4. Distroless or scratch images have no shell and no wget: build a tiny
   `healthcheck` binary into the image (Go makes this easy) and use the JSON form.

Never `apk add curl` just for a health check: it adds size and attack surface.

### 3. Watching the states

Real run in the lab, one line per second after `docker run`:

```
t=0 shop Up Less than a second (health: starting)
t=2 shop Up 2 seconds (health: starting)
t=4 shop Up 4 seconds (health: starting)
t=5 shop Up 5 seconds (healthy)
```

Then `docker exec shop touch /tmp/broken`:

```
t=1 status=running health=healthy streak=1 restarts=0
t=3 status=running health=healthy streak=2 restarts=0
t=5 status=running health=unhealthy streak=3 restarts=0
t=7 status=running health=unhealthy streak=4 restarts=0
```

Look at `status=running` and `restarts=0`: unhealthy changes a label, not
the process.

### 4. Reading the health record

`docker inspect -f '{{json .State.Health}}' shop` returns the status, the
failing streak and the last 5 probe results:

```
{"Status":"healthy","FailingStreak":0,"Log":[{"Start":"2026-12-21T14:49:58.036246545Z","End":"2026-12-21T14:49:58.185259913Z","ExitCode":0,"Output":""}, ...]}
```

To print only the probe outputs, one per line:

```
$ docker inspect -f '{{range .State.Health.Log}}exit={{.ExitCode}} out={{printf "%q" .Output}}{{println}}{{end}}' shopw
exit=1 out="wget: server returned error: HTTP/1.0 503 Service Unavailable\n"
exit=1 out="wget: server returned error: HTTP/1.0 503 Service Unavailable\n"
```

The `Output` field is the probe's own stdout/stderr: the first place to look
when a container is unhealthy and the app logs look fine. `docker events
--filter event=health_status` shows each change (`health_status: healthy`,
`health_status: unhealthy`).

### 5. Health checks at run time: `--health-*` flags

The redis image has no HEALTHCHECK. You can add one without a Dockerfile:

```
$ docker run -d --name redis --health-cmd "redis-cli ping" --health-interval 2s --health-timeout 2s --health-retries 5 redis:7-alpine
$ docker ps --format '{{.Names}} {{.Status}}'
redis Up 4 seconds (healthy)
$ docker inspect -f '{{(index .State.Health.Log 0).Output}}' redis
PONG
```

Flags: `--health-cmd`, `--health-interval`, `--health-timeout`,
`--health-retries`, `--health-start-period`, and `--no-healthcheck` to turn
off one baked into the image. Run-time flags override only the fields you
pass: a container started with only `--health-cmd` and `--health-interval`
from `shop:2.0` still had `"Timeout":2000000000` from the image.

### 6. Compose: wait for a dependency to be **ready**

Anu's notes API checks redis once at startup. Redis needs about 4 seconds to
load its data. With the short form `depends_on: [redis]`, Compose only waits
until the redis **container has started**:

```
 Container stack-redis-1  Started
 Container stack-notes-1  Started
$ docker compose ps -a
stack-notes-1   notes:1.0   "python notes.py"   Exited (1) 1 second ago
$ docker compose logs notes
notes-1  | notes: cannot reach redis at redis:6379: [Errno 111] Connection refused
```

The fix is a health check on redis plus the long form of `depends_on`:

```yaml
services:
  redis:
    image: redis:7-alpine
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 1s
      timeout: 2s
      retries: 10
      start_period: 10s
  notes:
    image: notes:1.0
    depends_on:
      redis:
        condition: service_healthy
    healthcheck:
      test: ["CMD-SHELL", "wget -q -O /dev/null http://localhost:5000/ || exit 1"]
      interval: 2s
```

Now `docker compose up -d` waits:

```
 Container stack-redis-1  Started
 Container stack-redis-1  Waiting
 Container stack-redis-1  Healthy
 Container stack-notes-1  Starting
 Container stack-notes-1  Started
real    0m6.566s
$ curl -s localhost:5000
notes OK (redis PONG)
```

Other conditions: `service_started` (the default), and
`service_completed_successfully` (wait for a one-shot job such as a database
migration to exit 0). `docker compose up -d --wait` also blocks until every
service with a health check is healthy: handy in CI.

### 7. Why plain Docker does not restart unhealthy containers

A restart policy reacts to the **process exiting**. Unhealthy is only a
label; the process still runs, so `--restart always` does nothing. That is
deliberate: Docker cannot know whether restarting is safe (a database in
recovery, a slow warm-up). Something above Docker must act:

1. Kubernetes: a failing **liveness probe** makes the kubelet restart the
   container; a failing **readiness probe** removes the pod from the Service's
   endpoints (no traffic) without restarting it; a **startup probe** holds
   both off until a slow app has started.
2. Docker Swarm replaces tasks whose container turns unhealthy.
3. On a single Docker host, people use a small "autoheal" container that
   watches `health_status` events, or make the app exit itself when it is
   broken so the restart policy kicks in.

### 8. Liveness vs readiness: design good probes

| | Liveness | Readiness |
|---|---|---|
| Question | is the process stuck or broken beyond repair? | can it take traffic now? |
| On failure | restart it | stop sending traffic, keep it running |
| Should check | the process itself (event loop answers) | itself + critical dependencies it needs to serve |

Rules of thumb:

1. Keep probes cheap and fast (a few milliseconds). They run every interval
   forever.
2. Do not make **liveness** depend on the database: if the DB blips, every
   app container restarts at once and makes things worse.
3. Use a start period (or startup probe) longer than your slowest start.
4. Return a real error code (503) from `/health`, not 200 with "error" in the
   body: probes look at exit codes and HTTP status, not text.

## Do it
Open the lab: add a HEALTHCHECK to Ravi's shop image and watch it go from
starting to healthy, make it sick and save the health record, heal it
without a restart, give redis a health check with run-time flags, and fix
Anu's Compose stack so notes waits for a healthy redis.

## Check yourself
Take the quiz: the three states, what retries and start period mean, why
unhealthy containers are not restarted, and the Compose `depends_on`
conditions.

## Interview angle
Expect "liveness vs readiness?", "how do you make an app wait for its
database in Compose?", and "the container shows unhealthy, what do you do?".
Strong answers: probes run inside the container and pass on exit 0;
`depends_on` alone only waits for start, `condition: service_healthy` waits
for ready; plain Docker only labels, orchestrators act; liveness must not
depend on downstream services; read `.State.Health.Log` for the probe's own
output.
