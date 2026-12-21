### Q: Our containers take exactly 10 seconds to stop on every deploy. Why, and how do you fix it?
**Mode:** no-ai

Exactly 10 seconds is Docker's default grace period: `docker stop` sends
SIGTERM to PID 1, waits 10 s, then sends SIGKILL. So SIGTERM is not reaching,
or not being acted on by, the app. The usual causes:

1. **Shell form** `CMD python app.py && ...` or a wrapper script: `/bin/sh` is
   PID 1 and does not forward SIGTERM to the app (its child).
2. **Wrapper script without `exec`**: same thing, the script's shell stays
   PID 1.
3. **App is PID 1 but has no SIGTERM handler**: the kernel ignores signals
   with the default action for PID 1 of a namespace.

How I check: `docker exec <c> ps` to see who is PID 1, then
`time docker stop <c>` and `docker inspect -f '{{.State.ExitCode}}' <c>`
(137 = killed after the timeout).

Fixes: exec-form `CMD ["python", "app.py"]`, `exec "$@"` at the end of
entrypoint scripts, a SIGTERM handler that drains in-flight work and exits 0,
and `--init` (or tini in the image) when the app cannot be changed. In my lab
that took stop time from 10 s / exit 137 to 0.15 s / exit 0.

**Follow-ups:**
- Why not just lower the timeout with `docker stop -t 1`? (The app still gets killed without cleaning up; you hide the bug and lose data faster.)
- What is the equivalent in Kubernetes? (SIGTERM, then `terminationGracePeriodSeconds`, default 30, then SIGKILL; a `preStop` hook can run first.)
- Your app needs 40 s to drain. What do you change? (Raise the grace period: `--stop-timeout 45`, `stop_grace_period` in Compose, or the pod setting.)

### Q: Explain CMD vs ENTRYPOINT, and when you would use each.
**Mode:** no-ai

The container runs `ENTRYPOINT + CMD`. `CMD` is the default and is replaced
by anything after the image name in `docker run`. `ENTRYPOINT` is fixed;
`docker run` arguments are appended to it, and only `--entrypoint` replaces it.

- Image that is one tool: `ENTRYPOINT ["python", "greet.py"]`,
  `CMD ["--name", "world"]`. `docker run greet --name Ravi` gives
  `hello Ravi`.
- General app image where people also run `sh` or a migration: just
  `CMD ["python", "app.py"]`.
- Image that needs set-up steps: `ENTRYPOINT ["/entrypoint.sh"]` ending in
  `exec "$@"`, with the real command in `CMD`.

Always the exec (JSON) form: shell-form ENTRYPOINT ignores CMD and run
arguments, and shell form puts `/bin/sh` in front of the app.

**Follow-ups:**
- Two CMD lines in one Dockerfile? (Only the last counts.)
- How do you get a shell in an image whose ENTRYPOINT is a server? (`docker run --rm -it --entrypoint sh img`.)
- Does a variable like `$PORT` work in exec form? (No shell, so no expansion; use a shell form, a script, or have the app read the env var itself.)

### Q: What do exit codes 0, 137 and 143 tell you after a container stops?
**Mode:** no-ai

Exit codes above 128 mean "killed by signal (code - 128)".

- `0`: the app exited on its own, normally after handling SIGTERM. Best case.
- `143` = 128 + 15: killed by SIGTERM with the default action. It stopped fast,
  but no clean-up code ran (typical with `--init` and no handler).
- `137` = 128 + 9: SIGKILL. After `docker stop` this means the grace period ran
  out. Without a stop, check `docker inspect -f '{{.State.OOMKilled}}'`: the
  kernel's out-of-memory killer also sends SIGKILL.
- `130` = 128 + 2: SIGINT, e.g. Ctrl+C in an attached container.

**Follow-ups:**
- How do you tell an OOM kill from a stop timeout? (`State.OOMKilled` true, `docker events`, `dmesg` on the host.)
- Which code does a restart policy `on-failure` react to? (Any non-zero exit code.)

### Q: What is PID 1's special job in a container, and what does tini do?
**Mode:** no-ai

In its PID namespace the first process acts as init. Two consequences:

1. **Signals**: signals with the default action are ignored for PID 1, so an app
   without handlers cannot be stopped with SIGTERM.
2. **Zombie reaping**: orphaned processes are re-parented to PID 1, which must
   `wait()` for them. An app that spawns children and never waits fills the
   process table with zombies.

tini (`docker run --init`, `/sbin/docker-init`) is a tiny init made for this:
it runs as PID 1, starts your command as a child, forwards signals to it and
reaps zombies. Your app is then a normal process again (SIGTERM kills it by
default). It does not replace a real handler if the app must clean up.

**Follow-ups:**
- Should you run systemd inside an app container? (No; one main process per container, the platform supervises it.)
- How would you include tini without `--init`? (`ENTRYPOINT ["tini", "--", "python", "app.py"]` with tini installed in the image.)

### Q: An AI assistant wrote this entrypoint for your Go API. Review it.
**Mode:** ai-pair

```sh
#!/bin/sh
echo "waiting for db..."
until nc -z db 5432; do sleep 1; done
/app/api --port $PORT
```

```dockerfile
ENTRYPOINT /entrypoint.sh
CMD ["--log-level", "info"]
```

The assistant says it "starts the API after the database is up".

Problems:
1. Last line has no `exec`: the shell stays PID 1, the API never gets
   SIGTERM, every stop takes 10 s and ends in SIGKILL (exit 137).
2. Shell-form `ENTRYPOINT`: becomes `/bin/sh -c /entrypoint.sh`, so `CMD`
   and `docker run` arguments are silently dropped (`--log-level` never
   arrives).
3. The script hard-codes the command, so `docker run img sh` for debugging is
   impossible.
4. `$PORT` unquoted, and the wait loop has no timeout (a missing db hangs
   forever instead of failing fast).

Fixed:

```sh
#!/bin/sh
set -e
echo "waiting for db..."
for i in $(seq 1 30); do nc -z db 5432 && break; sleep 1; done
nc -z db 5432 || { echo "db not reachable"; exit 1; }
exec "$@"
```

```dockerfile
ENTRYPOINT ["/entrypoint.sh"]
CMD ["/app/api", "--port", "8080", "--log-level", "info"]
```

How I verify: `docker exec <c> ps` shows `/app/api` as PID 1;
`time docker stop <c>` is well under 10 s; exit code 0 (with a handler) or
143; `docker run --rm img /app/api --version` and `docker run --rm -it img sh`
both work.

**Follow-ups:**
- Is a wait loop in the entrypoint the right place to wait for the db? (It is OK as a guard, but the app should also retry connections; Compose `depends_on: condition: service_healthy` helps too.)
- How do you test the shutdown path in CI? (Start the container, send a request, `docker stop`, assert exit code and a "shutdown complete" log line.)
