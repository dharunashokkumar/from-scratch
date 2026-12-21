### Q: A container exits right after it starts. How do you debug it?
**Mode:** no-ai

1. `docker ps -a` to find it and read the status: `Exited (code) X ago`, and
   whether a restart policy keeps restarting it.
2. `docker logs <name>` (or `--tail 50`) for the last thing it printed. Most
   crashes explain themselves: missing env var, cannot connect to the DB, port
   in use, syntax error.
3. Interpret the exit code:
   - 0: the main process just finished. Often a server started in background
     mode (it forks and PID 1 exits) or a shell with no input.
   - 1 or an app code: the app failed; logs say why.
   - 125/126/127: Docker could not run it / not executable / command not found.
   - 137: SIGKILL. `docker inspect -f '{{.State.OOMKilled}}'` true means the
     memory limit was hit.
   - 143: SIGTERM, someone stopped it.
4. `docker inspect` for the real command (`Config.Entrypoint`, `Config.Cmd`),
   env, mounts and the state block.
5. Reproduce by hand: `docker run -it --rm --entrypoint sh image`, then run the
   start command yourself and watch it fail.

**Follow-ups:**
- How do you see logs of a container that was started with --rm and is gone? (You cannot from Docker; they are deleted with it. Use a logging driver that ships logs elsewhere, or run without --rm while debugging.)
- Why does `nginx` as a command exit immediately but `nginx -g 'daemon off;'` stays up? (Plain nginx daemonizes: the master forks and the original PID 1 exits, which ends the container.)

### Q: What exactly does `docker stop` do, and how is it different from `docker kill`?
**Mode:** no-ai

`docker stop` sends the container's stop signal (SIGTERM unless the image sets
`STOPSIGNAL`, nginx uses SIGQUIT) to PID 1, waits for a grace period (10 s by
default, `-t` to change), and if the process is still alive sends SIGKILL. A
well-behaved app catches SIGTERM, finishes in-flight requests, closes DB
connections and exits (code 0 or 143). `docker kill` sends SIGKILL at once (or
another signal with `-s`), with no chance to clean up: exit code 137.

Real example from the lab: Python sleeping as PID 1 ignored SIGTERM, so
`docker stop` took 10.15 s and the code was 137; with `--init` it took 0.18 s
and the code was 143.

**Follow-ups:**
- Why might PID 1 ignore SIGTERM? (The kernel does not apply default signal actions to PID 1 in a namespace; the app must install a handler. Lesson 08.)
- How do you give a slow app more time to shut down? (`docker stop -t 30`, or `--stop-timeout` on run, or `stop_grace_period` in Compose.)

### Q: What is the difference between docker run, docker start and docker exec?
**Mode:** no-ai

- `docker run` creates a **new** container from an image and starts it.
- `docker start` starts an **existing**, stopped container again (same ID,
  same writable layer, same config).
- `docker exec` runs an **extra process** inside a container that is already
  running.

A common bug: people `docker run` again to "restart" and end up with many
stopped copies, or lose files written in the old container. Use `docker start`
(or `docker restart`) to bring back the same one.

**Follow-ups:**
- Can you change the port mapping of an existing container with docker start? (No, config is fixed at create time; you remove and run a new one.)

### Q: What do the exit codes 125, 126, 127 and 137 tell you?
**Mode:** no-ai

- 125: the `docker run` command itself failed (bad flag, invalid name), the
  container never ran.
- 126: the command exists but cannot be executed (not executable, a directory).
- 127: the command was not found in the image's PATH.
- 137: 128 + 9, killed by SIGKILL: the stop timeout, `docker kill`, or the OOM
  killer.

Any other code is the app's own choice (0 success, non-zero failure). Since
`docker run` without `-d` returns the container's exit code, CI pipelines can
use containers as test steps.

**Follow-ups:**
- What does 143 mean? (128 + 15: the process died from SIGTERM.)

### Q: An AI assistant suggested this script to "restart the shop container after a deploy". Review it.
**Mode:** ai-pair

```bash
docker run -it --name shop shop:1.0
docker logs shop > shop.log
docker rm shop
docker run -it --name shop shop:1.1
```

Problems:
1. `-it` in a deploy script: there is no terminal in CI, so it fails with "the
   input device is not a TTY"; and without `-d` the script blocks forever on
   the first server. Use `-d`.
2. The first line creates a **new** container every run; if `shop` already
   exists it fails with "name already in use".
3. `docker rm shop` on a running container fails; it needs `docker stop` first
   (graceful) or `-f`.
4. `docker logs shop > shop.log` captures only stdout; most servers log to
   stderr too. Use `2>&1`.
5. No check that the new one actually came up (state, exit code, logs, a curl).

Fixed version:

```bash
docker logs shop > shop-old.log 2>&1 || true
docker stop shop && docker rm shop || true
docker run -d --name shop shop:1.1
sleep 2
test "$(docker inspect -f '{{.State.Running}}' shop)" = true || { docker logs shop; exit 1; }
```

How I would verify: run it twice in a row (must not fail on the second run),
`docker ps -a` shows exactly one `shop` on `shop:1.1`, and the old logs file
contains nginx/app start-up lines from stderr.

**Follow-ups:**
- How would you make this zero-downtime? (Start the new container next to the old one, health-check it, switch traffic, then stop the old one; or let Compose/Kubernetes do a rolling update.)
