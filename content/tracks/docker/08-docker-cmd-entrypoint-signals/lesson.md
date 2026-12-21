---
id: docker-cmd-entrypoint-signals
title: CMD, ENTRYPOINT, PID 1 and stopping cleanly
track: docker
level: 2
minutes: 40
prerequisites: [docker-dockerfile-basics, linux-processes-signals]
skills: [cmd-vs-entrypoint, exec-form, pid1-signals, graceful-shutdown, docker-init, entrypoint-scripts]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every deploy, scale-down and node drain stops containers. If your app does not
hear the "please stop" signal, Docker waits 10 seconds and then kills it hard:
open orders are lost, database connections are cut mid-write, and every rolling
deploy is 10 seconds slower per container (Kubernetes waits 30). The cause is
almost always one line: how `CMD` or `ENTRYPOINT` is written. "Why does my
container take 10 seconds to stop?" and "what is the difference between CMD and
ENTRYPOINT?" are standard interview questions for backend and SRE roles, and
exit codes 137 and 143 show up in every incident review.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A container is a **small shop** with one
**manager** at the front desk: the first process, PID 1. At closing time the
mall guard (`docker stop`) knocks **once** on the front desk and says "closing
time" (SIGTERM). Then the guard looks at a watch: **10 seconds**. If the shop
is not closed by then, the guard pulls the main power switch (SIGKILL): lights
out, the till is not counted, nothing is saved.

Who sits at the front desk matters:

- If the **cashier herself** (your app) sits at the desk, she hears the knock,
  counts the till, locks up, and leaves in under a second.
- If a **receptionist** (`/bin/sh`) sits at the desk and the cashier works in
  the back room, the receptionist hears the knock and **does not pass it on**.
  The cashier keeps working until the power is cut 10 seconds later.
- The **front desk itself is special**: a manager at PID 1 who never wrote down
  "what to do when someone knocks" (no signal handler) simply ignores the
  knock. Ordinary workers in the back would have left at once.
- A **doorman** (`--init`, tini) is a tiny helper who sits at the desk, passes
  every knock to the cashier, and cleans up after anyone who leaves.

Term to picture:

- PID 1 = the front-desk manager (first process in the container)
- SIGTERM (15) = "closing time" knock (polite, can be handled)
- SIGKILL (9) = power switch (cannot be handled or ignored)
- grace period = the guard's 10-second watch (`docker stop -t N`, `--stop-timeout`)
- signal handler = the cashier's closing checklist (code that runs on SIGTERM)
- exec form `["python","app.py"]` = the cashier sits at the desk herself
- shell form `python app.py` = `/bin/sh -c "python app.py"`, maybe a receptionist at the desk
- `exec "$@"` = the receptionist hands her chair to the cashier and leaves
- `--init` / tini = the doorman who forwards knocks
- ENTRYPOINT = the job written on the shop sign (always the same program)
- CMD = today's default order (arguments, easy to replace at `docker run`)

The forms and what they become:

```
Dockerfile line                         what runs as PID 1           docker run img X Y
--------------------------------------  ---------------------------  ------------------------------
CMD ["python","app.py"]                 python app.py                runs X Y instead (CMD replaced)
CMD python app.py || echo crashed       /bin/sh -c "python ... "     runs X Y instead
ENTRYPOINT ["python","greet.py"]        python greet.py              python greet.py X Y
  + CMD ["--name","world"]                --name world               (only CMD is replaced)
ENTRYPOINT python greet.py              /bin/sh -c "python greet.py" X Y IGNORED, CMD ignored too
ENTRYPOINT ["/app/entrypoint.sh"]       the script, until it runs    script gets X Y as "$@"
  + script ends with exec "$@"          exec -> python becomes PID 1
docker run --init ...                   /sbin/docker-init -- app     forwards signals to app

exit codes after docker stop:
0     app caught SIGTERM and exited cleanly         (good)
143   = 128 + 15, killed by SIGTERM (default action) (ok, but no clean-up code ran)
137   = 128 + 9,  killed by SIGKILL after 10 s      (bad: signal never reached the app)
130   = 128 + 2,  killed by SIGINT (Ctrl+C)
```

🎬 **What `docker stop` does, step by step.** Ravi's `shop` app catches
SIGTERM and prints "closing orders file". Three containers from the lab:

```
event                                   state after it
--------------------------------------  ---------------------------------------------------
shop-shell: CMD python app.py || echo   PID 1 = /bin/sh -c "...", PID 7 = python app.py
docker stop shop-shell   t=0 s          SIGTERM -> PID 1 (sh). sh has no handler, is PID 1
                                        -> knock ignored. python (PID 7) hears nothing
                         t=1..9 s       still running, guard waits
                         t=10 s         SIGKILL -> whole container. python dies mid-work
docker inspect ... ExitCode             137, logs: no "closing" line, took 10 s

shop-exec: CMD ["python","app.py"]      PID 1 = python app.py (no shell)
docker stop shop-exec    t=0 s          SIGTERM -> PID 1 (python). handler runs:
                                        "shop: got signal 15, closing orders file"
                         t=0.15 s       python exits with sys.exit(0) -> container stops
docker inspect ... ExitCode             0, took 0.15 s

worker (no handler), exec form          PID 1 = python worker.py
docker stop              t=0 s          SIGTERM -> PID 1 with default action
                                        -> kernel ignores it for PID 1 of a namespace
                         t=10 s         SIGKILL -> ExitCode 137, took 10.1 s
worker with --init                      PID 1 = docker-init, PID 7 = python worker.py
docker stop              t=0 s          SIGTERM -> docker-init -> forwards to PID 7
                                        PID 7 is not PID 1 -> default action: die
                         t=0.1 s        docker-init exits with the child's status
docker inspect ... ExitCode             143, took 0.13 s
```

What if your entrypoint script ends with `python app.py` instead of
`exec "$@"`? The script's shell stays PID 1, eats the SIGTERM, and every
`docker stop` takes the full 10 seconds and ends in a SIGKILL (exit 137).

## Learn

### 1. CMD and ENTRYPOINT: who decides what runs

When a container starts, Docker builds one command line from two image
settings:

```
final command = ENTRYPOINT + CMD
```

1. `CMD` is the **default**. Anything you type after the image name in
   `docker run` **replaces** it.
2. `ENTRYPOINT` is the **fixed program**. Arguments from `docker run` are
   **appended** to it (they replace only `CMD`). You change it only with
   `docker run --entrypoint`.

Worked example with Ravi's little `greet.py` tool (`--name`, `--shout`):

```dockerfile
FROM python:3.12-alpine
WORKDIR /app
COPY greet.py .
ENTRYPOINT ["python", "greet.py"]
CMD ["--name", "world"]
```

Real output from the lab:

```
$ docker run --rm greet:1.0
hello world
$ docker run --rm greet:1.0 --name Ravi
hello Ravi
$ docker run --rm greet:1.0 --name Anu --shout
HELLO ANU
$ docker run --rm --entrypoint python greet:1.0 --version
Python 3.12.16
```

Rule of thumb: an image that **is** one tool (a CLI, a server with flags) uses
`ENTRYPOINT` for the program and `CMD` for default flags. A general image
where people often run other commands (`sh`, a migration) uses only `CMD`.

### 2. Exec form vs shell form

Both instructions come in two spellings:

1. **Exec form** (JSON list): `CMD ["python", "app.py"]`. Docker runs the
   program directly. It becomes PID 1. No shell, so no `$VAR` expansion and no
   `&&`.
2. **Shell form** (plain text): `CMD python app.py`. Docker stores it as
   `["/bin/sh","-c","python app.py"]`:

   ```
   $ docker image inspect -f '{{json .Config.Cmd}}' shop:shell
   ["/bin/sh","-c","python app.py"]
   ```

   Now the **shell** is PID 1 and your app is its child.

Honest detail: many shells (busybox `sh` in Alpine, bash) quietly `exec` the
last simple command of `-c`, so `CMD python app.py` often ends up as PID 1
anyway. In the lab, `ps` showed `1 python app.py` even with shell form. You
cannot rely on it: add `|| echo crashed`, a `;`, a pipe or a wrapper script
and the shell must stay to run the rest. Then `ps` shows:

```
PID   USER     TIME  COMMAND
    1 root      0:00 /bin/sh -c python app.py || echo "shop crashed"
    7 root      0:00 python app.py
```

A shell-form `ENTRYPOINT` is worse: it ignores both `CMD` and your
`docker run` arguments. `ENTRYPOINT python greet.py` printed `hello nobody`
when run with `--name Ravi`.

### 3. What docker stop really does

1. Sends the image's stop signal (default `SIGTERM`, change with
   `STOPSIGNAL` or `--stop-signal`) to **PID 1 only**.
2. Waits the grace period: 10 seconds by default (`docker stop -t 3` waits 3;
   Kubernetes uses `terminationGracePeriodSeconds`, default 30).
3. If the container is still running, sends `SIGKILL`, which cannot be caught.

`docker kill` skips the waiting and sends `SIGKILL` at once (or any signal with
`-s`).

### 4. Why PID 1 is special

Inside its PID namespace (lesson 04) the first process plays the role that
`init`/systemd plays on a real machine. The kernel protects it: a signal whose
action is "default" (no handler installed) is **ignored** for PID 1. So:

| PID 1 is | Has a SIGTERM handler? | `docker stop` result |
|---|---|---|
| your app | yes | clean exit, code 0, fast |
| your app | no | ignored, SIGKILL after 10 s, code 137 |
| `/bin/sh` with app as child | sh does not forward | SIGKILL after 10 s, code 137 |
| `docker-init` with app as child | forwards, app dies by default action | code 143, fast |

Measured in the lab with a `worker.py` that has no handler:

```
$ time docker stop w1                 # exec form, no handler
real    0m10.137s     ExitCode 137
$ time docker stop w2                 # same image, docker run --init
real    0m0.125s      ExitCode 143
```

PID 1 has a second job: **reaping zombies**. When a child process exits, its
parent must collect its exit status. If PID 1 is your app and it starts helper
processes (a shell-out, a headless browser), orphaned children get re-parented
to it, and if it never calls `wait()` they pile up as zombies.

### 5. --init and tini

`docker run --init` puts a tiny init (tini, shipped as `/sbin/docker-init`)
in front of your command:

```
PID   USER     TIME  COMMAND
    1 root      0:00 /sbin/docker-init -- python worker.py
    7 root      0:00 python worker.py
```

It forwards signals to the child and reaps zombies. You can bake it into the
image instead (`ENTRYPOINT ["tini", "--"]`) when the platform does not pass
`--init`. In Compose it is `init: true`. It fixes the "PID 1 ignores signals"
problem, but your app still needs a handler if it must clean up (exit 143
means it died without running any closing code).

### 6. Entrypoint wrapper scripts and exec "$@"

Real images often need a few shell steps before the app: create folders, wait
for a database, render a config file. The pattern:

```sh
#!/bin/sh
echo "entrypoint: preparing /app/data"
mkdir -p /app/data
exec "$@"
```

```dockerfile
COPY entrypoint.sh /app/
ENTRYPOINT ["/app/entrypoint.sh"]
CMD ["python", "app.py"]
```

1. Docker runs `/app/entrypoint.sh python app.py`. Inside the script, `"$@"`
   is the list `python app.py` (the CMD, or whatever you passed to `docker run`).
2. `exec` **replaces** the shell process with Python. Same PID, so Python
   becomes PID 1 and receives SIGTERM directly.
3. Without `exec`, the shell stays PID 1 and waits for Python as a child.
   Lab measurement of the broken script: `took 10 s`, ExitCode `137`, and the
   logs never show "closing orders file". With `exec`: `took 0 s`, ExitCode
   `0`, and the closing line is there.

Because CMD is just arguments to the script, one-off commands still work and
still get the preparation step:

```
$ docker run --rm shop:wrap2 python -c 'print("hello from a one-off")'
entrypoint: preparing /app/data
hello from a one-off
```

### 7. Writing the handler

Exec form only gets the signal **to** your app; the app must act on it. In
Python:

```python
def bye(signum, frame):
    print(f"shop: got signal {signum}, closing orders file", flush=True)
    sys.exit(0)
signal.signal(signal.SIGTERM, bye)
```

Go uses `signal.NotifyContext(ctx, syscall.SIGTERM)` and `server.Shutdown`;
most web frameworks and servers (gunicorn, nginx) already handle SIGTERM.
Finish in-flight requests, close connections, then exit 0, well inside the
grace period.

## Do it
Open the lab: you will time `docker stop` on a shell-form image (about 10 s,
exit 137) and on an exec-form image (under a second, exit 0), see `--init`
turn a 10-second kill into a fast exit 143, build an ENTRYPOINT + CMD image
whose `docker run` arguments replace only the CMD, and fix an entrypoint script
with `exec "$@"`.

## Check yourself
Take the quiz: CMD vs ENTRYPOINT with `docker run` arguments, exec vs shell
form, what PID 1 does with SIGTERM, what 137 and 143 mean, and why `exec "$@"`
matters.

## Interview angle
Expect: "difference between CMD and ENTRYPOINT?", "why does my container take
10 seconds to stop?", "what does exit code 137 mean?" (SIGKILL: after a stop
timeout or from the OOM killer, check `State.OOMKilled`) and "what is tini
for?". Strong answers name PID 1, the exec form, `exec "$@"` in wrapper
scripts, a SIGTERM handler that drains work, and how you prove it: time
`docker stop` and read `docker inspect -f '{{.State.ExitCode}}'`.
