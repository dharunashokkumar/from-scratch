---
id: docker-first-container
title: Running containers - the lifecycle from create to rm
track: docker
level: 0
minutes: 40
prerequisites: [docker-vms-vs-containers]
skills: [docker-run, docker-ps, docker-logs, docker-exec, container-lifecycle, exit-codes]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Everything you will ever do with Docker, from a local test to a production
incident, starts with a dozen commands: `run`, `ps`, `logs`, `exec`, `stop`,
`start`, `rm`. On call at 2 AM you will type `docker ps -a` to see what died,
`docker logs` to see why, and read an **exit code** like 137 to know whether it
crashed or was killed. Interviewers ask "a container keeps exiting right after
start, how do you debug it?" and "what does exit code 137 mean?" because the
answer shows whether you have really run containers. In this lesson you drive
nginx and alpine containers through every state of their life.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A container is a **food stall** that a franchise
sets up from a **stall kit** (the image). The kit never changes; you can set up
any number of stalls from it.

- image = the stall kit in the warehouse (read-only; many stalls from one kit)
- container = one stall built from the kit (has its own name, its own little storeroom)
- `docker create` = assemble the stall but keep the shutter down (state: created)
- `docker start` = open the shutter, the cook starts working (state: running)
- `docker run` = create + start in one go (most common)
- `-d` (detached) = open the stall and walk away; it keeps working without you
- `-it` = sit at the counter and talk to the cook (interactive input + a terminal)
- main process (PID 1) = the cook; when the cook goes home, the stall closes
- `docker stop` = ask the cook politely to finish and leave (SIGTERM, then force after 10 s)
- `docker kill` = drag the cook out at once (SIGKILL)
- state exited = shutter down for the night, everything inside still there
- exit code = the cook's closing note (0 = good day, anything else = something went wrong)
- `docker logs` = the stall's diary (everything the cook said out loud: stdout and stderr)
- `docker exec` = walk into an OPEN stall and do one more job (an extra process inside)
- `docker rm` = dismantle the stall (its storeroom is thrown away; the kit is untouched)
- `--rm` = a stall that dismantles itself the moment it closes
- `--name web` = the name board on the stall (otherwise Docker paints a random one)

The states a container can be in:

```
state       what it means                                 how you get there
----------  --------------------------------------------  --------------------------------------
created     built, never started, no process              docker create (or run that failed to start)
running     main process (PID 1) is alive                 docker start / docker run
paused      process frozen in place, uses no CPU          docker pause (docker unpause to resume)
exited      main process ended; files kept on disk        process finished, crashed, stop or kill
(removed)   gone; not listed even by docker ps -a         docker rm, or --rm when it exits

exit codes you will meet:
0      success                     1     app error (general)
3      any app-chosen code         125   docker run itself failed (bad flag)
126    command found, not runnable 127   command not found in the image
137    killed by SIGKILL (128+9)   143   ended by SIGTERM (128+15)
       docker stop timeout, docker kill, or the out-of-memory killer
```

🎬 **What Ravi's commands do to the `web` and `job` containers, step by step.**

```
command                                        state after it
---------------------------------------------  ---------------------------------------------------
docker run -d --name web nginx:1.27-alpine     web: running, ID 9b11cec7bffc..., PID 1 = nginx master
                                               4 nginx workers; prompt returns at once (-d)
docker logs web                                prints nginx's start-up lines ("start worker process ...")
docker exec web ps                             a SECOND process (ps) runs inside web, lists 6 processes,
                                               ends; web keeps running
docker stop web                                SIGQUIT (nginx's stop signal) -> nginx exits cleanly
                                               web: exited (0); files kept; docker ps no longer shows it
docker ps -a                                   web   Exited (0) Less than a second ago
docker start web                               SAME container (same ID) runs again: running
docker run --name job alpine:3.20 \            job: created -> running -> prints "processing order 42"
   sh -c "echo processing order 42; exit 3"    -> sh exits with 3 -> job: exited (3); your $? = 3
docker create --name later alpine:3.20 \       later: created (never started, no process)
   echo "I ran later"
docker start -a later                          later: running -> prints "I ran later" -> exited (0)
docker rm job                                  job: removed (gone from docker ps -a)
docker rm web                                  ERROR: container is running; stop it first or use -f
docker run --rm alpine:3.20 echo tidy          prints tidy, exits, and is removed at once
docker ps -a                                   later Exited (0) / web Up 1 second (nothing else)
```

What if you run `docker run -d alpine:3.20` with no command? Alpine's default
command is `/bin/sh`; with no terminal attached the shell reads nothing, exits
at once, and the container is `Exited (0)` a moment after you started it: a
container lives only as long as its main process.

## Learn

### 1. docker run: create + start

`docker run [options] IMAGE [command] [args]` does two things: **create** a
container from the image, then **start** its main process. The options you use
most:

1. `--name web`: choose the name. Names are unique; a second `--name web` fails
   until you remove the first.
2. `-d`: detached. Docker prints the full container ID and gives your prompt
   back. Use it for servers.
3. `-it`: `-i` keeps standard input open, `-t` gives it a terminal. Use both for
   an interactive shell: `docker run -it --rm alpine:3.20 sh` drops you at a
   `/ #` prompt; `exit` ends the shell, which ends the container.
4. `--rm`: remove the container automatically when it exits.
5. Anything after the image name replaces the image's default command:
   `docker run alpine:3.20 cat /etc/os-release`.

`-t` without a real terminal fails. In a script, `docker run -it ... </dev/null`
says `the input device is not a TTY`. Use `-i` alone to pipe input in:

```
$ docker run -i --rm alpine:3.20 sh -c 'read x; echo got $x' <<< "Ravi"
got Ravi
```

### 2. Walkthrough: a long-running server

1. Start nginx in the background:

   ```
   $ docker run -d --name web nginx:1.27-alpine
   9b11cec7bffc5e3ad39c7c4d6f4290c931f575e10f5b4c1eea04bde532c562da
   ```

2. See it running:

   ```
   $ docker ps --format "table {{.Names}}\t{{.Image}}\t{{.Status}}\t{{.Ports}}"
   NAMES     IMAGE               STATUS                  PORTS
   web       nginx:1.27-alpine   Up Less than a second   80/tcp
   ```

   `80/tcp` means the image says nginx listens on port 80 **inside** the
   container. It is not reachable from outside yet (publishing ports is lesson 11).

3. Read its logs. Docker stores everything the main process writes to stdout and
   stderr:

   ```
   $ docker logs --tail 3 web
   2026/12/21 14:45:22 [notice] 1#1: start worker process 21
   2026/12/21 14:45:22 [notice] 1#1: start worker process 22
   2026/12/21 14:45:22 [notice] 1#1: start worker process 23
   ```

   Useful flags: `--tail 50` (last 50 lines), `-f` (follow live, Ctrl+C to quit),
   `--since 10m`, `-t` (timestamps). nginx writes these notices to **stderr**, so
   to save them to a file you need `docker logs web > web.log 2>&1`.

4. Run a command inside the running container with `exec`:

   ```
   $ docker exec web ps
   PID   USER     TIME  COMMAND
       1 root      0:00 nginx: master process nginx -g daemon off;
      20 nginx     0:00 nginx: worker process
      21 nginx     0:00 nginx: worker process
      22 nginx     0:00 nginx: worker process
      23 nginx     0:00 nginx: worker process
      24 root      0:00 ps
   $ docker exec web nginx -v
   nginx version: nginx/1.27.5
   $ docker exec web sh -c "wget -qO- localhost | head -4"
   <!DOCTYPE html>
   <html>
   <head>
   <title>Welcome to nginx!</title>
   ```

   `exec` starts an **extra** process in the same container. It does not restart
   anything. `docker exec -it web sh` gives you a shell inside, the usual way to
   poke around while debugging. `exec` only works on a **running** container.

### 3. Stop, start, remove

1. Stop it:

   ```
   $ docker stop web
   web
   $ docker ps -a --format "{{.Names}} {{.Status}}"
   web Exited (0) Less than a second ago
   ```

   `docker stop` sends the image's stop signal (SIGTERM by default; nginx's
   image sets SIGQUIT), waits up to **10 seconds**, then sends **SIGKILL**.
   nginx shuts down cleanly, so exit code 0.

2. Start the same container again: `docker start web`. Same ID, same writable
   layer, same name. Anything written inside it before the stop is still there.
   (`docker restart web` = stop + start.)

3. Remove: `docker rm web` refuses while it runs:

   ```
   $ docker rm web
   Error response from daemon: cannot remove container "web": container is
   running: stop the container before removing or force remove
   ```

   `docker stop web && docker rm web`, or `docker rm -f web` (kill + remove).
   Removing a container deletes its writable layer. The image stays.

### 4. One-shot containers and exit codes

1. A batch job that "fails" with code 3:

   ```
   $ docker run --name job alpine:3.20 sh -c "echo processing order 42; exit 3"
   processing order 42
   $ echo "exit code: $?"
   exit code: 3
   $ docker ps -a --format "{{.Names}} {{.Status}}"
   job Exited (3) Less than a second ago
   ```

   Without `-d`, `docker run` waits and returns the **container's** exit code to
   your shell, so scripts and CI can react to it. Read it later with
   `docker inspect -f '{{.State.ExitCode}}' job`.

2. Codes produced by Docker itself, all from real runs in the lab:

   ```
   $ docker run --badflag alpine:3.20          -> unknown flag: --badflag     rc=125
   $ docker run --rm alpine:3.20 /etc/passwd   -> exec: "/etc/passwd": permission denied   rc=126
   $ docker run --name nocmd alpine:3.20 nosuchcmd
     -> exec: "nosuchcmd": executable file not found in $PATH   rc=127
   ```

   `nocmd` never really ran: `docker inspect` shows state `created`, exit code 127.

3. Codes from signals, 128 + signal number:

   ```
   $ docker run -d --name t2 python:3.12-alpine python -c "import time; time.sleep(300)"
   $ time docker stop t2
   real    0m10.155s                -> exit code 137
   $ docker run -d --init --name t5 alpine:3.20 sleep 300
   $ time docker stop t5
   real    0m0.183s                 -> exit code 143
   ```

   `t2`: Python as PID 1 did not react to SIGTERM, so Docker waited the full
   10 seconds and sent SIGKILL (9): 128 + 9 = **137**. `t5`: `--init` puts a tiny
   init in front that forwards SIGTERM, `sleep` died from it: 128 + 15 = **143**.
   137 also appears when the kernel's out-of-memory killer ends a container
   (lesson 04 shows `OOMKilled: true`). Lesson 08 explains PID 1 and signals.

### 5. The created state and docker create

```
$ docker create --name later alpine:3.20 echo "I ran later"
d15117f5f295c94a25c053da34628030da7fff38177991c487a3d63289d4a758
$ docker ps -a --format "{{.Names}} {{.Status}}"
later Created
$ docker start -a later
I ran later
```

`create` prepares everything without starting. `start -a` attaches your
terminal so you see the output (plain `docker start` runs it in the background).

### 6. Debugging "my container exits immediately"

1. `docker ps -a`: find it and its exit code.
2. `docker logs <name>`: the last thing it printed usually says why.
3. Exit 0 right away: the main process simply finished (a shell with no input,
   a server started in background mode like `nginx` without `daemon off`).
4. 127: wrong command or missing binary in the image. 126: not executable.
5. 137: killed (OOM or `docker stop` timeout); `docker inspect -f '{{.State.OOMKilled}}'`.
6. To look around, start the image with a shell instead:
   `docker run -it --rm --entrypoint sh image`.

### 7. Housekeeping

1. `docker ps -a -q` prints only IDs; `docker rm $(docker ps -aq -f status=exited)`
   removes all stopped containers.
2. `docker container prune` does the same after a confirmation.
3. Use `--rm` for one-off commands so they never pile up.

## Do it
Open the lab: you will start nginx in the background and save its ID, read its
logs (both streams) and its process list, stop it and see it as `Exited (0)`,
run a batch job that fails with exit code 3, create a container without
starting it, then start everything again, prove the restarted `web` is the same
container, and clean up with `rm` and `--rm`.

## Check yourself
Take the quiz: run vs create vs start, what `-d`, `-it` and `--rm` do, which
command shows stopped containers, what exit codes 0, 127 and 137 mean, and why
a container exits as soon as its main process ends.

## Interview angle
Expect "a container keeps restarting or exits immediately, walk me through
debugging it". Answer with the order above: `docker ps -a` for the status and
exit code, `docker logs` for the last words, `docker inspect` for `OOMKilled`
and the command, then reproduce with a shell. Know by heart: a container lives
as long as PID 1; `stop` = SIGTERM then SIGKILL after 10 s; 137 = SIGKILL
(often OOM), 143 = SIGTERM, 127 = command not found.
