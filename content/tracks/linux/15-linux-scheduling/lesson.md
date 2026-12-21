---
id: linux-scheduling
title: "Scheduling: cron and systemd timers"
track: linux
level: 2
minutes: 25
prerequisites: [linux-systemd]
skills: [crontab, cron-d, systemd-timers, oncalendar, scheduled-job-debugging]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Backups, certificate renewals, cleanups and reports all run on a schedule.
When a scheduled job silently stops, nobody notices until the day you need
the backup. You must be able to write a schedule correctly, prove it runs,
and debug "it works when I run it by hand but not from cron".

## Picture
![diagram](diagram.d2)

The systemd way: a timer starts a service.

![diagram](diagram-timer.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A school has a **caretaker** who looks at the wall
clock once every minute. Next to the clock hang **timetables**. Each line on a
timetable says "at this minute, of this hour, on these days, do this job". When
the clock matches a line, the caretaker does the job, then goes back to
watching the clock. The modern wing of the school uses something else: an
**alarm clock wired to a machine**. When the alarm rings, it switches the
machine on; the machine does one job, writes the result in its **diary**, and
switches itself off.

- cron = the caretaker (a **daemon**: a program that runs in the background all the time)
- crontab line = one line on a timetable: 5 time fields, then the command
- `crontab -e` = your own timetable (jobs run as you, no "who" column)
- `/etc/cron.d/<file>` = the office's timetable, with a "who does it" column (the user)
- cron's environment = the caretaker's tiny toolbox: not your tools, not your notes (`.bashrc`)
- `%` = a secret "new line" mark on the timetable: the caretaker stops reading the command there
- systemd timer (`backup.timer`) = the alarm clock
- systemd service (`backup.service`, `Type=oneshot`) = the machine: runs once, then stops
- `OnCalendar=` = the time the alarm is set to
- `Persistent=true` = if the school was closed when the alarm should have rung, ring once as soon as it opens
- `systemctl enable --now backup.timer` = plug in the alarm clock (not the machine)
- `systemctl start backup.service` = press the machine's button by hand, to test it now
- journal (`journalctl -u backup.service`) = the machine's diary: output, success or failure
- `systemctl list-timers` = a board with every alarm's next and last ring

How to write the time, in cron and in a timer:

```
cron field / symbol    plain meaning                      example -> runs
minute (0-59)          which minute                       30 2 * * *     -> 02:30 every day
hour (0-23)            which hour                         0 18 * * 1-5   -> 18:00 Mon to Fri
day of month (1-31)    which date                         0 0 1 * *      -> midnight on the 1st
month (1-12)           which month                        0 9 1 1 *      -> 09:00 on 1 January
day of week (0-7)      0 and 7 = Sunday, 1 = Monday       0 8 * * 1      -> 08:00 every Monday
*                      every value                        * * * * *      -> every minute
*/15                   every 15th value                   */15 * * * *   -> :00 :15 :30 :45
1-5                    a range                            1-5 in day of week = Mon..Fri
1,15                   a list                             1,15 in day of month = 1st and 15th
@reboot                once when cron starts              @reboot /path/job

systemd OnCalendar=    plain meaning                      next run (from Sat 2027-01-02 00:00 UTC)
daily                  every day at 00:00                 Sun 2027-01-03 00:00:00 UTC
*-*-* 02:30:00         02:30 every day                    Sat 2027-01-02 02:30:00 UTC
*:0/15                 every 15 minutes                   Sat 2027-01-02 00:15:00 UTC
Mon..Fri 09:00         09:00 on weekdays                  Mon 2027-01-04 09:00:00 UTC
Persistent=true        catch up ONE missed run at boot    (cron has no such thing)
```

🎬 **What the system does, step by step.** Monday 4 January 2027. Root's
crontab has `30 2 * * * /lab/backup.sh >> /var/log/backup-cron.log 2>&1`, and
`/etc/cron.d/weekly-report` has `0 8 * * 1 report /usr/local/bin/report.sh`.
Later the same day you build `backup.timer` with `OnCalendar=*:0/15`.

```
time / event (who)                  what happens                                   state after it
----------------------------------  ---------------------------------------------  -------------------------------------
02:28  cron wakes up                "30 2 * * *": minute 28 is not 30              nothing runs
02:29  cron wakes up                minute 29 is not 30                            nothing runs
02:30  cron wakes up                minute 30, hour 2, any date, any weekday: match
                                    runs /bin/sh -c '/lab/backup.sh >> ... 2>&1'   last-run.txt: +1 "backup ok ..." line
                                    as root, HOME=/root, in /root                  backup-cron.log: whatever it printed
02:31  cron wakes up                minute 31 is not 30                            nothing; next match tomorrow 02:30
07:59  cron wakes up                weekly-report: minute 59 is not 0              nothing runs
08:00  cron wakes up                0 8 * * 1 and today is Monday (1): match
                                    runs report.sh as user report, HOME=/home/report  /home/report/report.log: +1 line
10:07  systemctl enable --now backup.timer   timer is active; next elapse 10:15     list-timers: NEXT 10:15, LAST -
10:15  timer elapses                starts backup.service (Type=oneshot)           service: activating -> runs backup.sh
10:15  backup.sh exits 0            journal: "Finished backup.service - Lab backup."  service inactive again; next 10:30
10:30  timer elapses                same again                                     last-run.txt: one more line; next 10:45
10:41  machine is switched off      no timers, no cron                             (10:45 is missed)
11:20  machine boots                Persistent=true: last run 10:30 < missed 10:45 -> run ONCE now
                                    backup.service runs at boot                    next elapse 11:30
11:30  timer elapses                normal run again                               next 11:45
```

What if you write `date +%F` in a crontab line? cron treats `%` as a new line
and cuts the command there. The lab container showed it exactly: the line
`echo bad date +%F >> /tmp/pct.txt` ran as `(root) CMD (echo bad date +)`, and
`/tmp/pct.txt` was never created. Write `date +\%F` instead.

## Learn

### 1. cron: the minute-by-minute checker

**cron** is a small program (the cron **daemon**, a background service) that
wakes up every minute, reads all the timetables, and runs every job whose time
fields match the current minute. On Ubuntu the package is `cron` and the
service is `cron.service`:

```
systemctl is-active cron     # active
journalctl -u cron -o cat    # one "CMD (...)" line for each job it started
```

The `CMD` lines are the first thing to check when a job "did not run": if cron
started it, you will see `(root) CMD (env > /tmp/cronenv.txt)`.

### 2. The five time fields

A **crontab** (cron table) line is five time fields, then a command:
minute, hour, day of month, month, day of week. `*` means "every". Examples:

| Line | Runs |
|---|---|
| `*/15 * * * * cmd` | every 15 minutes |
| `30 2 * * * cmd` | 02:30 every day |
| `0 8 * * 1 cmd` | 08:00 every Monday |
| `0 18 * * 1-5 cmd` | 18:00 Monday to Friday |
| `0 0 1 * * cmd` | midnight on the 1st of each month |

How to build one, step by step, for "every weekday at 6 pm":
1. Minute: on the hour, so `0`.
2. Hour: 6 pm in 24-hour time, so `18`.
3. Day of month: any, so `*`.
4. Month: any, so `*`.
5. Day of week: Monday to Friday, so `1-5`.
Result: `0 18 * * 1-5`.

Surprise: if you restrict **both** day of month and day of week
(`0 9 1 * 1`), cron runs when **either** matches: on the 1st **and** on every
Monday, not "the 1st if it is a Monday".

### 3. Where cron jobs live

| Where | How | User column? |
|---|---|---|
| your crontab | `crontab -e` (edit), `crontab -l` (list), `crontab -u bob -l` (root only) | no |
| `/etc/cron.d/<name>` | a file, owned by root, mode 644 | **yes**, after the 5 fields |
| `/etc/cron.daily/` etc. | executable scripts, run by `run-parts` | no (run as root) |

Your crontab is stored in `/var/spool/cron/crontabs/root` (mode 600, group
`crontab`). Never edit that file directly; `crontab` checks the syntax and
tells cron to reload. Without an editor you can pipe a new table in:

```
$ crontab -l
no crontab for root
$ ( crontab -l 2>/dev/null || true; echo '30 2 * * * /lab/backup.sh >> /var/log/backup-cron.log 2>&1' ) | crontab -
$ crontab -l
30 2 * * * /lab/backup.sh >> /var/log/backup-cron.log 2>&1
```

`/etc/cron.d` rules, each one tested in the lab container:
1. File names may only use letters, digits, `-` and `_`. `test.job` was
   ignored; `testjob` ran.
2. Each line needs the user column. A file with
   `* * * * * touch /tmp/nouser-ran` (no user) was rejected:
   `Error: bad username; while reading /etc/cron.d/nouser`, then
   `ERROR (Syntax error, this crontab file will be ignored)`.
3. The file must be owned by root and not writable by group or others. Mode
   664 gave `INSECURE MODE (group/other writable) (/etc/cron.d/gw)` and the
   job never ran.
4. The last line must end with a newline. Without it cron logged
   `ERROR (Missing newline before EOF, this crontab file will be ignored)`.

A job with the user column runs fully as that user: the line
`report id -un; pwd` printed `report` and `/home/report`.

### 4. cron's environment: why "it works by hand"

cron does not start your login shell. This is what a job really sees (output
of `env` from a root crontab on Ubuntu 24.04):

```
HOME=/root
LOGNAME=root
PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin:/usr/games:/usr/local/games:/snap/bin
LANG=C.UTF-8
SHELL=/bin/sh
PWD=/root
```

What that means:
- **PATH** is not your shell's PATH. On Ubuntu, PAM (`pam_env`) loads the
  system default from `/etc/environment`; cron itself only knows
  `/usr/bin:/bin`. Either way, anything you added in `.bashrc` or a profile
  (like `/opt/aws/bin` or `~/.local/bin`) is missing. Use full paths, or put a
  `PATH=` line at the top of the crontab.
- No `.bashrc`, no variables from your shell. The command runs with `sh`
  (dash), not bash, so bash-only syntax like `[[ ]]` fails in the line itself.
- The working directory is the user's home, so relative paths point there.
- `%` means "new line" in a crontab: write `\%` (for example `date +\%F`).
- Output is mailed to the user. With no mail server, cron logs
  `(CRON) info (No MTA installed, discarding output)` and it is gone.
  Redirect it: `>> /var/log/backup.log 2>&1`.
- Times are in the server's time zone. Check with `timedatectl`.

To reproduce cron's world by hand:
`env -i HOME=/root PATH=/usr/bin:/bin /bin/sh -c '/lab/backup.sh'`.

### 5. systemd timers: the same job, the systemd way

You write two units with the same name:

```
# /etc/systemd/system/backup.service
[Unit]
Description=Lab backup

[Service]
Type=oneshot
ExecStart=/lab/backup.sh
```

```
# /etc/systemd/system/backup.timer
[Unit]
Description=Run lab backup every 15 minutes

[Timer]
OnCalendar=*:0/15
Persistent=true

[Install]
WantedBy=timers.target
```

`Type=oneshot` means "run once and finish"; the service is not supposed to
stay up. Step by step:

1. `systemctl daemon-reload` so systemd reads the new files.
2. Test the job now: `systemctl start backup.service`. The command waits until
   the script ends. Then `journalctl -u backup.service -o cat` shows:

```
Starting backup.service - Lab backup...
backup.service: Deactivated successfully.
Finished backup.service - Lab backup.
```

3. Start the schedule: `systemctl enable --now backup.timer`. You enable the
   **timer**, not the service. It prints
   `Created symlink /etc/systemd/system/timers.target.wants/backup.timer → ...`.
4. Check it: `systemctl list-timers` shows a row like

```
NEXT                         LEFT  LAST PASSED UNIT         ACTIVATES
Mon 2026-12-21 14:30:00 UTC 13min  -    -      backup.timer backup.service
```

If the script fails, you see it at once. A test unit with `ExecStart=/bin/false`
printed `Job for broken.service failed because the control process exited with error code.`
and appeared in `systemctl --failed` as `loaded failed failed`. A cron job
that fails just stays quiet.

### 6. Calendar expressions and other timer settings

`OnCalendar=` takes a **calendar expression**:

| Expression | Means |
|---|---|
| `daily` | every day at 00:00 |
| `*-*-* 02:30:00` | 02:30 every day |
| `*:0/15` | every 15 minutes |
| `Mon..Fri 09:00` | 09:00 on weekdays |

Never guess: ask systemd. `--base-time` pretends the clock shows another time.

```
$ systemd-analyze calendar --base-time='2027-01-02 00:00:00 UTC' 'Mon..Fri 09:00'
  Original form: Mon..Fri 09:00
Normalized form: Mon..Fri *-*-* 09:00:00
    Next elapse: Mon 2027-01-04 09:00:00 UTC
```

2 January 2027 is a Saturday, so the next weekday 09:00 is Monday the 4th.

Other settings worth knowing:
- `Persistent=true`: if the machine was off at the planned time, run once at
  the next boot.
- `RandomizedDelaySec=10m`: start up to 10 minutes late, so 500 servers do not
  hit the backup store in the same second.
- `OnBootSec=5min` and `OnUnitActiveSec=1h`: "5 minutes after boot, then every
  hour after the last run" instead of clock times.

### 7. cron or timer?

| | cron | systemd timer |
|---|---|---|
| Logs | none unless you redirect | `journalctl -u backup.service` |
| Failures | silent | `systemctl --failed`, exit code kept |
| Test now | copy the command into a shell | `systemctl start backup.service` |
| Two runs overlap? | yes, if a run is slow | no, a running service is not started again |
| Missed while off | lost | `Persistent=true` catches up |
| Effort | one line | two small files |

### 8. Recipe: "it works by hand but not on schedule"

1. Did it start? `journalctl -u cron | grep CMD`, or `systemctl list-timers`
   and `journalctl -u name.service`.
2. Did it fail? Read the output you redirected, or the unit's journal.
3. Run it the way the scheduler does: the `env -i` line above, or
   `systemctl start name.service`.
4. Fix the usual causes: PATH, missing variables, `%`, relative paths, file
   permissions, a bad `/etc/cron.d` file name or user column.
5. Watch the next real run before you call it fixed.

## Do it
Open the lab: schedule a nightly backup with crontab, add a system cron file
for a report user, build a timer and service pair, run the job by hand, and
let `systemd-analyze` check a schedule for you.

## Check yourself
Take the quiz: read cron lines, crontab vs /etc/cron.d, cron's environment,
and timers vs cron.

## Interview angle
Expect "write a cron line for every weekday at 6 pm" and "a cron job works by
hand but not from cron, why?". Strong answers name PATH, environment, `%`,
permissions and missing output, then show how to prove a fix: run it the way
cron does, check the logs, and watch the next run.
