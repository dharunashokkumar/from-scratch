### Q: A container keeps restarting in production. Walk me through how you debug it.
**Mode:** no-ai

I follow a fixed order, cheapest first:

1. `docker ps -a` to see the state. `Restarting (1) 2 seconds ago` and a
   growing `RestartCount` mean a crash loop.
2. `docker logs --tail 50 <name>` (with `2>&1` if I save it). The logs include
   earlier runs of the same container, so the first error is usually there:
   a stack trace, "connection refused", a missing variable.
3. `docker inspect -f '{{.State.ExitCode}} {{.State.Error}} {{.State.OOMKilled}} {{.RestartCount}}'`.
   The exit code narrows it down: 1 = app error, 126/127 = wrong command or
   permissions, 137 + OOMKilled=true = memory limit, 137 without OOM = killed
   or stop timeout, 139 = segfault.
4. If logs are not enough, `docker run --rm -it --entrypoint sh <image>` to
   look at files, env and the start command by hand.
5. `docker events --since 30m --filter container=<name>` for the timeline,
   for example whether it started after a deploy.
6. Fix the cause (config, image, limit), redeploy, and verify with `curl`
   from the user's side. The restart policy only hides the problem.

**Follow-ups:**
- Where are the logs physically stored? (With json-file: /var/lib/docker/containers/<id>/<id>-json.log on the host.)
- Why can't you `docker exec` into it? (exec needs a running process; the container is between restarts.)
- How do you stop the crash loop while you investigate? (`docker update --restart no <name>` or stop it, so it stops hammering dependencies.)

### Q: Explain exit codes 0, 1, 125, 126, 127, 137, 139 and 143.
**Mode:** no-ai

- 0: the process finished normally.
- 1: generic error from the app itself (exception, bad config).
- 125: the docker command itself failed (unknown flag, daemon error); no container ran.
- 126: the command was found but cannot be executed (no execute bit, not a program).
- 127: command not found (typo, binary missing from the image, wrong PATH).
- 137 = 128 + 9: killed by SIGKILL. OOM killer (`.State.OOMKilled` true), `docker kill`, or `docker stop` after the grace period.
- 139 = 128 + 11: SIGSEGV, a segmentation fault in native code.
- 143 = 128 + 15: SIGTERM; the app exited cleanly-ish because `docker stop` asked it to.

Anything above 128 means "killed by signal number (code - 128)".

**Follow-ups:**
- `docker stop` takes exactly 10 seconds and the code is 137. Why? (PID 1 ignored SIGTERM, often a shell-form CMD or a process without a SIGTERM handler; Docker sent SIGKILL after the 10 s timeout. Fix: exec form, `--init`, or handle SIGTERM.)
- How do you tell an OOM kill from a manual kill? (`.State.OOMKilled`, plus an `oom` event in `docker events`.)

### Q: Why can a busy container take down a whole host through its logs, and how do you prevent it?
**Mode:** no-ai

The default `json-file` driver keeps every line forever under
`/var/lib/docker/containers/`. A container that logs a lot (debug level, an
error loop) can fill `/var/lib/docker`, and then every container on the host
fails to write, and the daemon itself can break. Prevention:

1. Rotate: `--log-opt max-size=10m --log-opt max-file=3` per container, or as
   the default in `/etc/docker/daemon.json` (`log-opts`). New containers only.
2. Or use the `local` driver, which rotates and compresses by default.
3. Ship logs off the host (journald, fluentd, a cloud driver, or a collector
   that reads the files) so you keep history without keeping it on the node.
4. Fix the noisy app: right log level, no logging inside tight loops.

**Follow-ups:**
- You changed daemon.json. Why do old containers still have no rotation? (Log config is fixed when a container is created; recreate them.)
- How do you check what a container uses? (`docker inspect -f '{{json .HostConfig.LogConfig}}' <name>`.)

### Q: An AI assistant suggests this to "fix" a crash-looping container. Review it.
**Mode:** ai-pair

The AI said: "Your container `notes` keeps crashing. Run
`docker update --restart always notes` so it always comes back, and add
`--log-driver none` so the error spam does not fill the disk."

What is wrong:
1. `--restart always` does not fix anything. The app still crashes on every
   start; users still see errors; it just hides the failure and keeps hammering
   any database it talks to.
2. `--log-driver none` throws away the only evidence of why it crashes, and
   `docker logs` stops working (`configured logging driver does not support
   reading`). The disk concern is real but the fix is rotation.
3. It never asks for the cause. The first step is `docker logs --tail 50 notes`
   and `docker inspect` for the exit code.

What I would do instead: read the logs (here `KeyError: 'DB_URL'`), fix the
config (`-e DB_URL=...`), keep a bounded policy like `on-failure:3`, and set
`--log-opt max-size=10m --log-opt max-file=3`.

How I verify: `docker ps` shows Up and `RestartCount` stays 0 for a few
minutes, `curl localhost:5000` answers, and
`docker inspect -f '{{json .HostConfig.LogConfig}}'` shows the rotation.

**Follow-ups:**
- When is `restart: always` the right choice? (For long-running services after the bug is fixed, so they survive host reboots and rare crashes; `unless-stopped` if a manual stop should stick.)
- Why can an unbounded crash loop hurt other services? (Each start may open DB connections, run migrations or send alerts; a fast loop multiplies that load.)

### Q: The image has no shell (distroless) and the container crashes. How do you debug it?
**Mode:** no-ai

1. Logs and inspect still work: they do not need anything inside the image.
2. `docker cp <container>:/path ./` copies files out even from a stopped container.
3. Run the same image with a different entrypoint only if it contains a
   program you can use; distroless has none, so instead:
4. Use a debug variant of the image (many distroless images ship a `:debug`
   tag with busybox), or `docker debug` in Docker Desktop, or start a helper
   container that shares the target's namespaces:
   `docker run --rm -it --pid container:<name> --network container:<name> busybox:1.36 sh`
   (the target must be running for this).
5. In Kubernetes the same idea is `kubectl debug` with an ephemeral container.

**Follow-ups:**
- Why ship images without a shell at all? (Smaller attack surface and size; an attacker who gets code execution has fewer tools.)
