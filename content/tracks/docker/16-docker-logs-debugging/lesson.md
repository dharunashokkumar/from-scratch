---
id: docker-logs-debugging
title: Logs, exit codes and debugging crashed containers
track: docker
level: 2
minutes: 45
prerequisites: [docker-cmd-entrypoint-signals, docker-dockerfile-basics, linux-logs, linux-processes-signals]
skills: [docker-logs, log-rotation, docker-inspect, exit-codes, docker-events, container-debugging, restart-policies]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Sooner or later a container "just dies". `docker ps` shows nothing, the
website is down, and someone asks you "why?". On a real on-call shift you have
minutes, not hours. The good news: Docker records almost everything you need.
The app's own words are in `docker logs`, the reason it stopped is in
`docker inspect` (exit code, error, OOM flag, restart count), and the history
of starts and deaths is in `docker events`. This lesson teaches you to read
those three sources in a fixed order, to recognise the famous exit codes
(1, 125, 126, 127, 137, 139, 143) on sight, and to open a shell inside an image
that crashes too fast to `exec` into. It also teaches the boring setting that
saves disks: log rotation. "A container keeps crashing, walk me through it" is
one of the most common DevOps interview questions.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A container is a **night-shift worker locked in a
room**. You cannot see inside. Three things help you find out what happened:

1. A **tape recorder** in the room records everything the worker says out
   loud. Normal talk goes on one track, shouting on the other.
2. When the worker leaves, a **card is pinned on the door**: a number that says
   why they left ("finished", "fell ill", "was thrown out").
3. The **security guard's logbook** at the building entrance lists every time
   someone entered, left or was thrown out, with the time.

If the worker leaves too fast to talk to, you can walk into the same room
yourself with a **torch** and look around, without waking the worker.

- container = the worker in the locked room (one main process, PID 1)
- stdout = normal talking voice (track 1 of the tape)
- stderr = shouting about problems (track 2 of the tape)
- `docker logs` = play the tape back (both tracks, from the log file on the host)
- log driver = which recorder is used (json-file = tape kept on this host's disk)
- log rotation = a rack with room for only 3 tapes of 1 MB; when full, the oldest tape is thrown away
- exit code = the number on the card on the door
- `docker inspect` = read the full report pinned to the door (exit code, error text, OOM flag, how many restarts)
- `docker events` = the guard's logbook (create, start, die, kill, stop, with times)
- restart policy = the manager who sends the worker back into the room after they leave
- crash loop = the worker walks in, falls over, is sent back, falls over again
- `--entrypoint sh` = you walk into a fresh copy of the room with a torch instead of the worker

The numbers on the door card you must know by heart:

```
exit code  plain meaning                            typical cause
---------  ---------------------------------------  ----------------------------------------
0          finished normally                        a job that did its work and ended
1          the app itself said "I failed"           exception, missing env var, bad config
125        docker could not even create it          wrong docker run flag, bad option
126        command found but cannot be executed     script without +x, a file that is not a program
127        command not found                        typo in CMD/ENTRYPOINT, missing binary in image
137        killed by SIGKILL (128 + 9)              OOM killer, docker kill, docker stop timeout
139        segmentation fault, SIGSEGV (128 + 11)   native code crashed (C library, bad binary)
143        stopped by SIGTERM (128 + 15)            docker stop and the app exited on the signal
```

Rule of thumb: above 128 means "killed by signal number (code - 128)".

🎬 **What Docker does, step by step.** Anu's `notes` API reads `DB_URL` from the
environment but nobody passed it. She starts it with
`docker run -d --name notes --restart on-failure:3 -p 5000:5000 notes:1.0`.

```
event                                    state after it
---------------------------------------  ------------------------------------------------
docker run ... notes:1.0                 container created, process started
                                         stdout: "notes: starting"
start 1: os.environ["DB_URL"]            stderr: Traceback ... KeyError: 'DB_URL'
                                         process exits 1 -> State.ExitCode=1, RestartCount=0
policy check: on-failure, 0 < 3          non-zero exit -> restart (after a short delay)
start 2 (restart 1)                      same KeyError, exit 1, RestartCount=1
start 3 (restart 2)                      same KeyError, exit 1, RestartCount=2
start 4 (restart 3)                      same KeyError, exit 1, RestartCount=3
policy check: 3 retries used up          STOP: Docker gives up, Status=exited
docker ps                                notes is NOT listed (only running ones)
docker ps -a                             notes   Exited (1) 6 seconds ago
docker logs notes                        4 x "notes: starting" + 4 tracebacks
                                         (logs survive restarts: same container, same tape)
docker inspect notes                     ExitCode=1  OOMKilled=false  RestartCount=3
docker rm notes; docker run -e DB_URL=.. new container, new empty tape, stays Up
```

What if you only ran `docker ps`? You would see nothing at all and might think
the container was never started, because `docker ps` hides stopped containers:
always start with `docker ps -a`.

## Learn

### 1. Where container logs come from

Docker does not read files inside your container. It captures the two output
streams of the **main process** (PID 1): **stdout** (normal output) and
**stderr** (errors). The **logging driver** stores them. The default driver is
`json-file`: one JSON line per output line in
`/var/lib/docker/containers/<id>/<id>-json.log` on the host.

1. Check the default driver: `docker info -f '{{.LoggingDriver}}'` prints
   `json-file` in the lab.
2. One raw line from the notes container's file looks like this:

   ```
   {"log":"Traceback (most recent call last):\n","stream":"stderr","time":"2026-12-21T14:38:27.405933641Z"}
   ```

3. Consequence: if your app writes only to `/var/log/app.log` inside the
   container, `docker logs` shows nothing. Container apps log to stdout/stderr.
   (The official nginx image links its log files to `/dev/stdout` and
   `/dev/stderr` for exactly this reason.)

### 2. Reading logs: the flags you need

| Command | What it shows |
|---|---|
| `docker logs notes` | everything since the container was created, all restarts included |
| `docker logs -f notes` | keep following new lines (Ctrl-C to stop) |
| `docker logs --tail 20 notes` | only the last 20 lines |
| `docker logs --since 10m notes` | lines from the last 10 minutes (also `--since 2026-12-21T14:00`) |
| `docker logs -t notes` | add the timestamp Docker recorded for each line |

Real output from the lab, last three lines with timestamps:

```
$ docker logs --tail 3 -t notes
2026-12-21T14:38:28.619875318Z   File "<frozen os>", line 715, in __getitem__
2026-12-21T14:38:28.619854292Z notes: starting
2026-12-21T14:38:28.619913666Z KeyError: 'DB_URL'
```

Notice that `notes: starting` is printed in the middle: the two streams are
stored separately and can come back slightly out of order. `docker logs` also
writes them back to **your** terminal on two streams. So:

```
$ docker logs notes 2>/dev/null          # stdout only
notes: starting
notes: starting
notes: starting
notes: starting
$ docker logs notes > crash.log          # the traceback still lands on your screen!
$ docker logs notes > crash.log 2>&1     # both streams in the file
```

Forgetting `2>&1` is the classic "my log file has no error in it" mistake.

### 3. docker inspect: the report on the door

`docker inspect` prints the full JSON for a container. For a crash you want
four fields, pulled out with `-f` (a Go template):

```
$ for c in notes worker report; do docker inspect -f '{{.Name}} exit={{.State.ExitCode}} status={{.State.Status}} restarts={{.RestartCount}} oom={{.State.OOMKilled}}' $c; done
/notes exit=1 status=exited restarts=3 oom=false
/worker exit=127 status=exited restarts=0 oom=false
/report exit=126 status=created restarts=0 oom=false
```

1. `.State.ExitCode`: the number from the table above.
2. `.State.Error`: filled when **Docker** failed to start the process (not the
   app). For report it says
   `exec: "/app/report.sh": permission denied`.
3. `.State.OOMKilled`: `true` means the kernel's out-of-memory killer ended it
   (next lesson).
4. `.RestartCount`: how many times the restart policy brought it back.

Also useful: `{{.State.StartedAt}}`, `{{.State.FinishedAt}}`,
`{{json .HostConfig.RestartPolicy}}` (prints
`{"Name":"on-failure","MaximumRetryCount":3}` for notes) and
`{{.LogPath}}`.

### 4. The three crash types in the lab, walked through

1. **App error (exit 1).** The process started, ran Python, and Python itself
   gave up. The logs tell you why: `KeyError: 'DB_URL'`. Fix the config
   (`-e DB_URL=...`), not the image.
2. **Command not found (exit 127).** worker's logs say
   `/app/entrypoint.sh: exec: line 3: pyhton: not found`. The script ran, but
   the program it called does not exist. Status is `exited`.
3. **Cannot execute (exit 126).** report never ran. Status is `created`, not
   `exited`, and the logs are empty because no process ever started. The only
   evidence is `.State.Error`: `permission denied`. The script was copied
   without its execute bit.

127 and 126 can also come from Docker itself when the CMD path is wrong or not
executable: then `docker run` prints the error, the status stays `Created`,
and `.State.Error` explains it. A wrong **flag** to `docker run`
(`docker run --nope alpine:3.20`) fails before any container exists and the
`docker` command returns 125.

### 5. Getting a shell in an image that crashes

`docker exec -it worker sh` only works on a **running** container. worker
dies in under a second, so there is nothing to exec into. Instead, start a
**new** throwaway container from the same image and replace the start command
with a shell:

```
$ docker run --rm --entrypoint sh worker:1.0 -c 'ls -l /app; cat /app/entrypoint.sh; which python pyhton'
total 8
-rwxr-xr-x    1 root     root            73 Dec 21 14:38 entrypoint.sh
-rw-r--r--    1 root     root           155 Dec 21 14:38 worker.py
#!/bin/sh
echo "entrypoint: launching worker"
exec pyhton /app/worker.py
/usr/local/bin/python
```

`which` finds `python` but not `pyhton`: bug found. Use `-it` and no `-c` to
get an interactive shell. Two more tricks: `docker cp worker:/app/entrypoint.sh .`
copies a file out of a stopped container, and `docker debug` (a Docker
Desktop feature, not part of plain Docker Engine) attaches a toolbox shell even to images that have no shell at
all, such as distroless ones.

### 6. Crash loops and restart policies

With `--restart always`, a broken container is started again and again, and
Docker waits longer between tries (the delay doubles, starting at 100 ms).
Real lab output for `sh -c "echo starting; sleep 1; exit 1"`:

```
loop Up 1 second                    restarts=5 status=restarting
loop Restarting (1) 2 seconds ago   restarts=7 status=restarting
loop Restarting (1) 1 second ago    restarts=9 status=restarting
```

A climbing `RestartCount` with status `restarting` is the signature of a crash
loop. The restart policy hides the crash from users for a moment; it never
fixes it. The fix is always in the logs of the earlier runs.

### 7. docker events: the timeline

`docker events` streams what the daemon does, live, until you press Ctrl-C.
Add `--since` to replay the past and `--until 0s` to stop at "now":

```
$ docker events --since 10m --until 0s --filter container=s137 --format '{{.Action}} {{.Actor.Attributes.name}} exit={{.Actor.Attributes.exitCode}}'
create s137 exit=<no value>
start s137 exit=<no value>
kill s137 exit=<no value>
kill s137 exit=<no value>
stop s137 exit=<no value>
die s137 exit=137
```

That container was `sleep 300` without `--init`. `docker stop -t 3` sent
SIGTERM (first `kill`), PID 1 ignored it, and 3 s later Docker sent SIGKILL
(second `kill`): exit 137. The same command with `--init` died at once with
exit **143**, because the init process forwarded SIGTERM to `sleep`. A tiny
Python program that touched memory address 0 exited **139** (segfault).

### 8. Log rotation: protect the disk

`json-file` keeps everything forever by default. A chatty app can fill the
host's disk and take every container down with it. Rotate per container:

```
$ docker run -d --name chatty --log-opt max-size=1m --log-opt max-file=3 busybox:1.36 sh -c '...print forever...'
$ docker inspect -f '{{json .HostConfig.LogConfig}}' chatty
{"Type":"json-file","Config":{"max-file":"3","max-size":"1m"}}
$ ls -l /var/lib/docker/containers/<id>/
   224063  <id>-json.log
  1000076  <id>-json.log.1
  1000024  <id>-json.log.2
```

After 6 seconds it had printed about 2.66 million lines, but only about 2.2 MB
was kept: `docker logs chatty | head -1` started at line 2653666. For all new
containers, set it once in `/etc/docker/daemon.json`:
`{"log-driver": "json-file", "log-opts": {"max-size": "10m", "max-file": "3"}}`
and restart dockerd (existing containers keep their old settings). Other
drivers (`local`, `journald`, `syslog`, `fluentd`, `awslogs`) ship logs
elsewhere; with `--log-driver none`, `docker logs` fails with
`configured logging driver does not support reading`.

### 9. The debugging order (memorise it)

1. `docker ps -a` - is it running, restarting, exited or only created?
2. `docker logs --tail 50 <name>` - what did the app say last?
3. `docker inspect -f '{{.State.ExitCode}} {{.State.Error}} {{.State.OOMKilled}} {{.RestartCount}}'` - why did it stop?
4. Map the exit code with the table.
5. `docker run --rm -it --entrypoint sh <image>` - look inside the image.
6. `docker events --since 30m --filter container=<name>` - when did it die, how often?
7. Fix the cause (config, image, limits), then verify from the user's side (`curl`).

## Do it
Open the lab: three containers (notes, worker, report) are already dead. You
will record their exit codes, capture notes' crash log with both streams and
fix its missing setting, find worker's typo from a shell in the image, fix
report's execute permission, and start a chatty container with log rotation.

## Check yourself
Take the quiz: the exit code table, which source answers which question
(logs, inspect, events), why `docker exec` fails on a dead container, and how
log rotation is configured.

## Interview angle
"A container keeps restarting, what do you do?" is asked in almost every
DevOps and SRE loop. Interviewers want a calm, ordered method (ps -a, logs,
inspect, exit code, shell in the image, events), the exit codes 137 and 143
explained as signals, and the fact that a restart policy is not a fix.
Mentioning log rotation and logging to stdout shows production experience.
