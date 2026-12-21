### Q: A service fails to start after a deploy. Walk me through how you debug it.
**Mode:** no-ai

1. Scope: is it one service or many? `systemctl --failed`. Is the user impact
   total or partial?
2. State: `systemctl status myapp` gives the Active line, main PID, the exit
   code (`status=203/EXEC`, `200/CHDIR`, `217/USER` are systemd failing before
   the program starts; other codes are the program's own) and the last log
   lines.
3. Story: `journalctl -u myapp -n 100 --no-pager`, or `-b` for this boot only.
4. What exactly runs: `systemctl cat myapp` (main file plus drop-ins). Run the
   ExecStart command by hand as the same user: `runuser -u app -- /path/bin ...`.
5. What changed: the deploy diff, a config file, an env file, a port now in
   use (`ss -ltnp`).
6. Smallest fix, then `daemon-reload` if a unit changed, `restart`, and verify
   with `is-active` plus a real request. If it is customer-facing and the fix
   is not obvious, roll back the deploy first, debug after.

**Follow-ups:**
- It says "start request repeated too quickly". What does that mean? (Start rate limit hit: by default 5 starts in 10 s. Fix the cause, then `systemctl reset-failed myapp`.)
- It runs fine by hand but not under systemd. Why? (Different user, no shell profile so different PATH and variables, different working directory, sandboxing options.)

### Q: What is the difference between start, enable, restart and reload?
**Mode:** no-ai

- `start`: run it now, this boot only.
- `enable`: create the `WantedBy=` link so it starts at every boot. Does not
  start it now unless you add `--now`.
- `restart`: stop then start: new process, dropped connections.
- `reload`: run the unit's `ExecReload=` (often a SIGHUP) so the program
  re-reads its config without stopping; only works if the program supports it.
- `daemon-reload`: different thing: systemd itself re-reads unit files.

For nginx a config change is `nginx -t && systemctl reload nginx`: test
first, then reload with no downtime.

**Follow-ups:**
- What does `systemctl mask` do? (Links the unit to /dev/null so nothing can start it, not even as a dependency.)
- How do you check a unit file for mistakes before you ship it? (`systemd-analyze verify myapp.service`.)

### Q: Write a unit file for a small Go API that must run as a non-root user and come back if it crashes.
**Mode:** no-ai

```ini
[Unit]
Description=Orders API
Wants=network-online.target
After=network-online.target

[Service]
User=orders
Group=orders
WorkingDirectory=/opt/orders
EnvironmentFile=/etc/orders/env
ExecStart=/opt/orders/orders-api --port 8080
Restart=on-failure
RestartSec=3
NoNewPrivileges=yes
ProtectSystem=strict
ReadWritePaths=/var/lib/orders

[Install]
WantedBy=multi-user.target
```
Then `systemctl daemon-reload && systemctl enable --now orders-api`, and
verify with `curl localhost:8080/health`. Talking points: dedicated user
(least privilege), secrets in an env file with mode 600 rather than in the unit,
Wants+After for ordering, a restart policy, simple hardening.

**Follow-ups:**
- Why not Restart=always for everything? (A clean exit may be intended, e.g. a one-shot job; on-failure only restarts real failures.)
- How would you limit memory? (`MemoryMax=512M` in [Service], enforced by cgroups.)

### Q: What is PID 1 and why does it matter which program it is?
**Mode:** no-ai

PID 1 is the first process the kernel starts. It is the parent of everything
else, it adopts orphaned processes and must reap them (collect their exit
status) or they stay as zombies, and if it dies the kernel panics. On a
normal server that is systemd, which also supervises services, handles
dependencies and collects logs. In a Docker container PID 1 is often your
app, which does not reap zombies or forward signals, so people use `--init`
(tini) or a proper init.

**Follow-ups:**
- Why might `docker stop` take 10 seconds for your app? (PID 1 ignores SIGTERM unless it installs a handler; Docker waits, then sends SIGKILL.)
- How does systemd know which processes belong to a service? (Each service gets its own cgroup; `systemd-cgls`.)

### Q: An AI assistant suggested this fix for a service that will not start. Review it.
**Mode:** ai-pair

Unit after the AI's change:
```ini
[Service]
User=root
ExecStart=/opt/app/run.sh
Restart=always
RestartSec=0
```
plus the advice: "edit /usr/lib/systemd/system/app.service and reboot".

Review:
- `User=root` hides the real problem (probably a file owned by the wrong user
  or a permission) and gives the app full control of the box. Find the real
  error in `journalctl -u app` and fix ownership instead.
- `Restart=always` with `RestartSec=0` turns a crash into a tight restart
  loop that hits the start limit and floods the journal. Use
  `Restart=on-failure` and `RestartSec=3` or more.
- Editing under `/usr/lib` is lost on the next package upgrade. Use
  `systemctl edit app` (drop-in in /etc).
- Rebooting is not needed and causes downtime: `systemctl daemon-reload`
  then `systemctl restart app`.
- Verify: `systemctl status app`, `systemctl cat app`, a real request, and
  `systemd-analyze verify`.

When pairing with an AI in an interview, say what you kept, what you rejected
and why, and how you proved the fix.

**Follow-ups:**
- How would you find what the app actually needed root for? (Read the error, check file owners with `namei -l`, try running as the app user with `runuser`.)
- How would you stop this class of mistake from reaching production? (Review unit files in CI with `systemd-analyze verify`, health checks after deploy.)
