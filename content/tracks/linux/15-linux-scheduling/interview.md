### Q: Write a cron line that runs a cleanup script every weekday at 6 pm and keeps its output.
**Mode:** no-ai

```
0 18 * * 1-5 /usr/local/bin/cleanup.sh >> /var/log/cleanup.log 2>&1
```
Minute 0, hour 18, any day of month, any month, Monday to Friday. Full path
because cron's PATH is minimal, and output appended to a log because otherwise
it is lost (or mailed to a local mailbox nobody reads). In `/etc/cron.d/`
it needs a user column: `0 18 * * 1-5 root /usr/local/bin/cleanup.sh ...`.
Check the server's time zone (`timedatectl`), because cron uses it.

**Follow-ups:**
- How do you make sure two runs never overlap? (`flock -n /run/cleanup.lock /usr/local/bin/cleanup.sh`, or use a systemd timer.)
- What does `@reboot` do? (Runs once when cron starts at boot.)

### Q: A cron job works when you run it by hand but not from cron. How do you debug it?
**Mode:** no-ai

1. Did cron run it at all? `journalctl -u cron` (or `grep CRON /var/log/syslog`)
   shows "(root) CMD (...)" lines. Is cron running? `systemctl status cron`.
2. Capture its output: add `>> /tmp/job.log 2>&1` and wait for the next run.
3. Reproduce cron's environment: `env -i HOME=/root PATH=/usr/bin:/bin sh -c '/path/job.sh'` (cron's own default PATH; on Ubuntu PAM may add the system PATH from /etc/environment, but never what your .bashrc adds).
4. Usual causes: PATH (command not found), missing variables from `.bashrc`,
   `sh` not bash (bash-only syntax fails), an unescaped `%`, the wrong user,
   relative paths (cron starts in the home directory), a cron.d file with a
   dot in its name, wrong mode or no final newline.
5. Fix, then prove it: schedule it for the next minute once, read the log,
   then set the real schedule.

**Follow-ups:**
- How would you get alerted when a scheduled job fails? (Non-zero exit to a monitor, a healthcheck ping at the end, or a systemd timer plus OnFailure= unit.)
- Where does cron's output go if there is no mail server? (It is discarded; cron logs "No MTA installed".)

### Q: cron vs systemd timers: which would you use for a production backup, and why?
**Mode:** no-ai

A systemd timer, usually:
- Logs: `journalctl -u backup.service` with the exit code; no lost output.
- State: `systemctl list-timers` shows last and next run; failures show in
  `systemctl --failed` and can trigger `OnFailure=` alerts.
- Test it now with `systemctl start backup.service`, the exact same way the
  timer runs it.
- Never runs twice at once; `Persistent=true` catches up after downtime;
  `RandomizedDelaySec=` spreads load across a fleet.
- Resource limits and sandboxing from the service unit (`MemoryMax=`,
  `Nice=`, `User=`).

cron is fine for simple jobs, it is everywhere, and one line is quick to
write. Containers and some minimal images have neither, so there you use the
platform's scheduler (Kubernetes CronJob, cloud scheduler).

**Follow-ups:**
- How do you check an OnCalendar expression before you ship it? (`systemd-analyze calendar --iterations=5 'Mon..Fri 09:00'`.)
- How is a Kubernetes CronJob similar? (Same 5-field cron syntax, plus concurrencyPolicy for overlaps.)

### Q: Write the units for a job that runs every night at 02:30 and catches up after downtime.
**Mode:** no-ai

```ini
# /etc/systemd/system/backup.service
[Unit]
Description=Nightly backup

[Service]
Type=oneshot
User=backup
ExecStart=/usr/local/bin/backup.sh

# /etc/systemd/system/backup.timer
[Unit]
Description=Nightly backup at 02:30

[Timer]
OnCalendar=*-*-* 02:30:00
Persistent=true
RandomizedDelaySec=10m

[Install]
WantedBy=timers.target
```
Then `systemctl daemon-reload`, `systemctl enable --now backup.timer`,
`systemctl list-timers backup.timer`, and a test run with
`systemctl start backup.service` followed by `journalctl -u backup.service`.

**Follow-ups:**
- Why Type=oneshot? (The service runs to completion; systemd waits for it to finish and records the result.)
- What happens if the timer fires while the last backup is still running? (Nothing new starts; the unit is already active.)

### Q: An AI assistant generated this crontab entry for "back up the database every 15 minutes". Review it.
**Mode:** ai-pair

```
15 * * * * pg_dump mydb > /backups/mydb-$(date +%H%M).sql
```
Problems:
- `15 * * * *` runs once an hour at minute 15, not every 15 minutes. That
  needs `*/15 * * * *`.
- `%` is special in crontab: the command is cut at `%H`, so the file name
  breaks. Escape it (`\%H\%M`) or, better, move the command into a script.
- Use full paths (`/usr/bin/pg_dump`, `/backups/...`): cron's PATH is not
  your shell's PATH (no .bashrc, no ~/.local/bin), so a tool found by hand may not be found there.
- Wrong user and no credentials: run it as `postgres` (or with a `.pgpass`),
  in that user's crontab or an `/etc/cron.d` line with a user column.
- No error handling: a failed dump still leaves a (partial) file and nobody
  is told. Use a script with `set -euo pipefail`, write to a temp file and
  rename on success, log output, alert on failure.
- `%H%M` names repeat every day, so old dumps are silently overwritten; no
  retention policy.

Verify: `systemd-analyze calendar` or a cron expression checker for the
schedule, a test run as the target user with a minimal environment, then
check that a restore from the dump works (a backup you never restored is not
a backup).

**Follow-ups:**
- How would you keep only the last 7 days of dumps? (`find /backups -name 'mydb-*.sql.gz' -mtime +7 -delete` at the end of the script.)
- How would you know the job stopped running? (Alert on the age of the newest backup file, not only on errors.)
