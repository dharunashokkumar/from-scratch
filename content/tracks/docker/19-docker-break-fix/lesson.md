---
id: docker-break-fix
title: "Break-fix drill: debug a broken Compose stack"
track: docker
level: 3
minutes: 50
prerequisites: [docker-compose, docker-port-publishing, docker-networking, docker-logs-debugging, docker-healthchecks]
skills: [systematic-debugging, compose-debugging, port-mapping, bind-address, container-dns, healthcheck-debugging, incident-response]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Real incidents rarely have one cause. A "small cleanup" commit changes four
lines, and each line breaks a different layer: the port mapping, the address
the app listens on, the name of a service, the health check. Each fault
**hides the next one**: you fix the first, and the error message changes
instead of going away. People who poke at random get lost. People who follow
a fixed outside-in method find all four in minutes. SRE and DevOps interviews
now often include exactly this: a live, timed break-fix round where you share
your terminal and talk through what you check and why. This lesson gives you
the method and the symptom-to-cause table; the lab is a 25-minute drill.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A customer turns on the **kitchen tap** and no water
comes out. Water travels a long way: street main -> house valve -> pipe to
the kitchen -> tap. A plumber does **not** start by replacing the water tank.
They start at the tap and walk back along the pipe, checking one joint at a
time, and after each repair they **turn the tap on again**, because there may
be a second blockage further back.

- `curl localhost:8080` = turning on the tap (the user's view)
- published port `8080:8000` = the street pipe joined to the house valve (host port -> container port)
- wrong mapping `8080:80` = the street pipe joined to a valve that leads nowhere
- app listening on `127.0.0.1` = the tap fitted inside a locked bathroom: water flows in there, never to the kitchen
- app listening on `0.0.0.0` = the tap fitted to the main pipe, reachable from every pipe into the house
- service name `cache` = the label on the water tank (Compose DNS name)
- `REDIS_HOST=redis` = a work order that says "connect to the tank labelled redis": no such tank exists
- health check = the inspector who tests the water every 2 seconds
- health check using `curl` in an alpine image = an inspector who arrives without a test kit: always reports "bad"
- `docker compose ps` / `logs` / `exec` = the plumber's torch, pressure gauge and inspection camera
- the outside-in method = start at the tap, walk back one joint at a time, re-test after every fix

The layers you walk through, outside first:

```
layer  question                          command                               classic fault
-----  --------------------------------  ------------------------------------  ---------------------------
1      is it running? healthy? ports?    docker compose ps                     exited, unhealthy, wrong port
2      what does the user see?           curl -v localhost:8080                refused / reset / 500
3      what does the app say?            docker compose logs --tail 50 web     stack trace, "cannot reach"
4      where does it really listen?      docker compose exec web netstat -tln  127.0.0.1 instead of 0.0.0.0
5      can it reach its dependency?      docker compose exec web getent hosts  wrong service name
6      what config is really applied?    docker compose config / inspect       env, mapping, healthcheck
7      why is the probe failing?         inspect .State.Health.Log             tool missing, wrong path
```

🎬 **What the stack does, step by step (the drill).** Ravi's stack: `web`
(Python, should listen on 8000) and `cache` (redis). The bad commit set
`ports: "8080:80"`, `BIND_HOST: 127.0.0.1`, `REDIS_HOST: redis`, and a curl
health check. One fix per round, then the tap is turned on again:

```
round  action                                   what the tap / gauges show
-----  ---------------------------------------  ----------------------------------------------
0      docker compose ps                        web Up (unhealthy), PORTS 0.0.0.0:8080->80/tcp
       curl localhost:8080                      curl: (56) Recv failure: Connection reset by peer
       logs web                                 "listening on 127.0.0.1:8000, redis at redis:6379"
1      fix ports "8080:8000", up -d             curl: (56) ... Connection reset by peer (same!)
       exec web netstat -tln                    127.0.0.1:8000 LISTEN -> only the bathroom tap
2      fix BIND_HOST 0.0.0.0, up -d             HTTP 500 "shop error: cart service unavailable"
       logs web                                 "redis error talking to redis:6379: Name does not resolve"
       exec web getent hosts cache              172.19.0.2  cache   (the tank is called cache)
3      fix REDIS_HOST cache, up -d              "shop OK - visits: 1", then "visits: 2"
       docker compose ps                        web still (unhealthy)
       health log                               "/bin/sh: line 0: curl: not found"
4      fix probe to busybox wget, up -d         web Up 8 seconds (healthy), cache (healthy)
       curl localhost:8080                      "shop OK - visits: 3"
5      re-test once more, write findings        nothing left: the loop stops here
```

What if you had stopped after round 1? The error message was identical
before and after the port fix, so you might have undone a correct fix and
gone in circles: an unchanged symptom does not mean an unchanged cause.

## Learn

### 1. The method: outside-in, one change at a time

1. **Read the ticket and the last change.** Most incidents follow a deploy.
   INCIDENT.txt names the commit: "rename redis service, tidy ports, bind to
   localhost for security, new healthcheck". That is four suspects already.
2. **Reproduce as the user.** `curl -v localhost:8080`. Write down the exact
   error text; it tells you which layer failed (section 2).
3. **Look at the state.** `docker compose ps` shows state, health and the
   real port mapping in one table.
4. **Read the logs.** `docker compose logs --tail 50 web`. Apps usually
   print their listen address and their errors.
5. **Go inside.** `docker compose exec web sh` (or one-off commands) to see
   what the container sees: its sockets, DNS, files.
6. **Compare with the config.** `docker compose config` prints the final,
   merged configuration Compose is really using.
7. **Change one thing, apply it** (`docker compose up -d` recreates only the
   changed services), **re-test from step 2.** Keep notes as you go: they become
   your findings and your postmortem timeline.

### 2. Read the error text: symptom -> layer

| What curl says | What it means | Usual cause |
|---|---|---|
| `Failed to connect ... Couldn't connect to server` (exit 7) | nothing listens on that host port | port not published, container down, wrong host port |
| `Recv failure: Connection reset by peer` (exit 56) | Docker accepted on the host port, but nothing accepted inside | wrong container port in `-p`, or the app listens on 127.0.0.1 |
| hangs, then timeout (exit 28) | packets dropped | firewall, wrong IP, app stuck |
| HTTP 500 / 502 / 503 | the app answered, something behind it failed | dependency down or unreachable: read the logs |
| HTTP 200 with the wrong content | wrong container or old image | stale tag, wrong service on that port |

Starting a second container on a host port that is taken fails at once:
`Bind for 0.0.0.0:8080 failed: port is already allocated`.

### 3. Layer 1: ports, the published mapping

```
$ docker compose ps --format 'table {{.Service}}\t{{.Status}}\t{{.Ports}}'
SERVICE   STATUS                      PORTS
cache     Up 23 seconds (healthy)     6379/tcp
web       Up 20 seconds (unhealthy)   8000/tcp, 0.0.0.0:8080->80/tcp
```

Read the web line carefully: `8000/tcp` is the EXPOSEd port (documentation
from the Dockerfile) and `0.0.0.0:8080->80/tcp` is the real mapping: host
8080 goes to container port **80**. The app said `listening on ...:8000`.
The mapping is `HOST:CONTAINER`, and the container side must be the port the
app listens on. Fix: `"8080:8000"`. Verify with `docker compose port web 8000`
(prints `0.0.0.0:8080`).

### 4. Layer 2: where the app listens (127.0.0.1 vs 0.0.0.0)

After the port fix the error text did not change. Look inside:

```
$ docker compose exec web netstat -tln
Proto Recv-Q Send-Q Local Address           Foreign Address         State
tcp        0      0 127.0.0.1:8000          0.0.0.0:*               LISTEN
tcp        0      0 127.0.0.11:39371        0.0.0.0:*               LISTEN
$ docker compose exec web wget -q -O - http://localhost:8000/health
ok
```

1. The app works **from inside** (wget to localhost says ok). That is also why
   an in-container health check can be green while users get nothing.
2. Each container has its own network namespace with its own loopback.
   Published traffic arrives on the container's **eth0** address, not on
   its 127.0.0.1, so a server bound to 127.0.0.1 never sees it.
3. The second line, 127.0.0.11, is Docker's embedded DNS server for that
   network. Ignore it.
4. Fix: bind to `0.0.0.0` (all interfaces). "Bind to localhost for security"
   is right on a host, wrong inside a container. To restrict access, publish
   on the host's loopback instead: `"127.0.0.1:8080:8000"`.

### 5. Layer 3: can it reach its dependency? (service names are DNS)

```
$ curl -sS -w ' [HTTP %{http_code}]\n' localhost:8080
shop error: cart service unavailable
 [HTTP 500]
$ docker compose logs web | tail -2
web-1  | web: redis error talking to redis:6379: [Errno -2] Name does not resolve
web-1  | web: GET /
$ docker compose exec web getent hosts redis; echo rc=$?
rc=2
$ docker compose exec web getent hosts cache
172.19.0.2        cache  cache
```

On a Compose network every **service name** is a DNS name. The commit
renamed the service to `cache` but left `REDIS_HOST: redis`. Fix the
variable (or add `aliases`, but one name is clearer). Test reachability, not
only DNS, with a throwaway container on the same network:

```
$ docker run --rm --network incident_default busybox:1.36 sh -c 'nc -zv -w 2 cache 6379'
cache (172.19.0.2:6379) open
```

### 6. Layer 4: the health check itself

Now `curl localhost:8080` prints `shop OK - visits: 1`, but `web` is still
`(unhealthy)`. The probe's own output is in the health log:

```
$ docker inspect -f '{{range .State.Health.Log}}{{printf "%q" .Output}}{{println}}{{end}}' $(docker compose ps -q web) | tail -1
"/bin/sh: line 0: curl: not found"
```

`python:3.12-alpine` has busybox `wget`, not `curl`. Fix the test to
`wget -q -O /dev/null http://localhost:8000/health || exit 1`. Never fix it by
deleting the health check: the next real outage would go unnoticed, and
anything using `depends_on: condition: service_healthy` on web would hang.

### 7. Apply and verify

```
$ docker compose up -d --wait
$ docker compose ps --format 'table {{.Service}}\t{{.Status}}\t{{.Ports}}'
SERVICE   STATUS                        PORTS
cache     Up About a minute (healthy)   6379/tcp
web       Up 8 seconds (healthy)        0.0.0.0:8080->8000/tcp
$ curl -s localhost:8080
shop OK - visits: 3
```

`up -d` recreates only services whose config changed (cache kept running,
which is why its counter survived). `--wait` blocks until everything is
running and healthy, so it doubles as a smoke test.

### 8. Write the findings while it is fresh

One bullet per fault: what was wrong, the evidence (an exact log line or
command output), the fix. Add one follow-up that changes the system, not
people: for example a CI job that runs `docker compose up -d --wait` and a
`curl` smoke test on every change to compose.yaml, which would have caught all
four faults before customers did.

### 9. Habits that make you fast under a timer

1. Say what you check and why before you type (interviewers grade the
   reasoning, not only the fix).
2. Change one thing at a time, and re-run the same test after each change.
3. Copy error text exactly; "connection reset" and "connection refused" point
   to different layers.
4. Prefer evidence from inside the container (`exec`, health log) over
   guesses from outside.
5. Keep a scratch timeline with times: it becomes the postmortem.

## Do it
Open the lab: the drill has a 25-minute timer. Read /lab/incident/INCIDENT.txt,
restore Ravi's shop so `curl localhost:8080` answers and both containers are
healthy, fixing everything inside compose.yaml, and write findings.md with
one evidence-backed line per fault. Hints open one at a time.

## Check yourself
Take the quiz: what each curl error means, how to read the PORTS column, why
127.0.0.1 inside a container is unreachable, how Compose service names
resolve, and where a failing probe's output is.

## Interview angle
Break-fix rounds are graded on method: confirm the symptom as the user, go
outside-in (state, user view, logs, inside, config), change one thing at a
time, re-test, and explain each finding with evidence. Name the classic
container faults without hesitation: wrong `HOST:CONTAINER` port, app bound
to 127.0.0.1, wrong service name for DNS, probe tool missing from the image.
Finish with a prevention idea (CI smoke test), and keep talking while you work.
