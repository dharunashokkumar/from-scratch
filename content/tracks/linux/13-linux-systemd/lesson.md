---
id: linux-systemd
title: systemd services
track: linux
level: 2
minutes: 35
prerequisites: [linux-processes-signals, linux-env-scripting]
skills: [systemd-units, systemctl, unit-files, drop-in-overrides, service-debugging]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Almost every Linux server runs its software as systemd services: nginx,
Postgres, Docker, your own API. "The service won't start" and "it didn't come
back after the reboot" are daily SRE work and a classic interview break-fix.
With `systemctl status` and `journalctl -u` you can usually find the cause in
under a minute.

## Picture
![diagram](diagram.d2)

How to debug a service that will not start:

![diagram](diagram-debug.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A server is an **office building**, and systemd is
the **building manager** who arrives first every morning and opens everything.
The manager keeps a **binder of job cards**, one card per job: "keep a person at
the front desk", "ring the alarm at 02:00", "send someone when the doorbell
rings". The manager reads the binder once and then works **from memory**. Every
worker keeps a line in the manager's **logbook**.

- systemd = the building manager (PID 1, the first process; starts and watches all the others)
- unit = one job card in the binder
- unit file = the written card (`/etc/systemd/system/hello-web.service`)
- `.service` = "keep a worker at this desk" (a program to run)
- `.timer` = an alarm clock that sends a worker at set times
- `.socket` = a doorbell: call the worker only when someone rings (connects)
- `.target` = a milestone like "building open for business" (`multi-user.target`)
- `User=www-data` = the badge the worker wears (what they may touch)
- `After=` = "open this desk after the lobby is open" (order only)
- `Wants=` / `Requires=` = "also call in the lobby staff" (soft / hard pull-in)
- start = put a worker at the desk now (today only)
- enable = add the job to the morning opening checklist (every boot)
- daemon-reload = the manager re-reads the binder (cards changed on paper)
- drop-in = a sticky note on a card that overrides some lines; the card itself stays as it was
- `Restart=` = "if the worker collapses, send a new one" (after `RestartSec=`)
- journal = the logbook (`journalctl -u hello-web` shows one worker's lines)

Settings and states you will read every day:

```
setting / state                  plain meaning                        consequence
systemctl start X                worker at the desk now               gone after the next reboot
systemctl enable X               on the morning checklist             symlink in multi-user.target.wants/
systemctl enable --now X         both at once                         runs now AND after reboot
Restart=no                       never send a new worker (default)    crash = stays down
Restart=on-failure               new worker after a crash             non-zero exit, kill -9, timeout
Restart=always                   new worker after ANY exit            even a clean exit 0 (not a stop)

active (running)                 worker at the desk                   all good
activating (auto-restart)        worker collapsed, new one coming     waiting RestartSec, then retry
inactive (dead)                  nobody at the desk                   stopped, or never started
failed                           gave up                              e.g. 5 starts in 10 s; reset-failed

status=203/EXEC                  could not run ExecStart=             program path wrong or not executable
status=200/CHDIR                 could not enter WorkingDirectory=    folder missing
status=217/USER                  could not become User=               user does not exist
status=1 (any non-200 code)      your program ran and exited 1        read the program's own log lines
code=killed, status=9/KILL       killed by a signal                   someone or the OOM killer sent SIGKILL
```

🎬 **What the system does, step by step.** The lab's broken
`hello-web.service` (ExecStart uses `/usr/bin/python`, WorkingDirectory is
`/srv/hello-web`, Restart=on-failure, RestartSec=5). Real output from one run.

```
command or event (who)                     state after it
-----------------------------------------  ------------------------------------------------------
daemon-reload; start hello-web (setup)     card loaded; Loaded: ...; disabled
try 1 at 14:16:30                          "Main process exited, code=exited, status=203/EXEC"
                                           Active: activating (auto-restart)
try 2 at 14:16:35 (5 s later)              "Scheduled restart job, restart counter is at 1" -> 203/EXEC
try 3 at 14:16:40                          counter 2 -> 203/EXEC ... a new try every 5 s, until fixed
ls /usr/bin/python               (you)     No such file or directory: fault 1 found (Ubuntu has python3)
sed ExecStart -> python3; restart (you)    STILL 203/EXEC + "Warning: The unit file ... changed on disk.
                                           Run 'systemctl daemon-reload' to reload units."
daemon-reload; restart           (you)     status=200/CHDIR; journal: "Changing to the requested
                                           working directory failed: No such file or directory"
sed WorkingDirectory=/srv/hello; daemon-reload; restart
                                           Active: active (running); Main PID: 469 (python3); try loop ends
                                           Loaded: ...; disabled   (would be down after a reboot)
enable --now hello-web           (you)     "Created symlink .../multi-user.target.wants/hello-web.service"
                                           Loaded: ...; enabled
curl http://127.0.0.1:8080/      (you)     <h1>hello from hello-web</h1>   process user: www-data
override.conf + daemon-reload    (you)     Restart=always  RestartUSec=2s  NRestarts=0
kill -9 469                      (you)     "code=killed, status=9/KILL", "Failed with result 'signal'"
                                           Active: activating (auto-restart)
2 s later                        (systemd) "Scheduled restart job, restart counter is at 1"
                                           Main PID 547, NRestarts=1, curl works again
systemctl stop hello-web         (you)     inactive (dead); no restart: a stop is on purpose
```

What if you fix the file but skip `systemctl daemon-reload`? systemd keeps
running the old card from memory: the restart fails with the same 203/EXEC and
you think your fix was wrong.

## Learn

### 1. systemd is PID 1

**systemd** is the first program the kernel starts, so it has process ID 1
(**PID 1**). It starts everything else, restarts what crashes, and collects
logs (through its helper **journald**). Every service it runs sits in its own
**cgroup** (a kernel group of processes), so systemd always knows every child of
a service, even ones that tried to escape.

### 2. Units and where their files live

It manages **units**. A unit is one thing it knows how to handle, described in
a small text file:

| Unit type | What it is | Example |
|---|---|---|
| `.service` | a program to run | `nginx.service` |
| `.timer` | start a service on a schedule | `backup.timer` |
| `.socket` | start a service on the first connection | `ssh.socket` |
| `.target` | a group of units, a "goal state" | `multi-user.target` |

Your own unit files go in `/etc/systemd/system/`. Packages put theirs in
`/usr/lib/systemd/system/`, and yours win when both have the same name.

### 3. A unit file, line by line

```
[Unit]
Description=Hello web demo
After=network.target          <- start order only
Wants=network-online.target   <- also pull this in (soft)

[Service]
User=www-data                 <- run as this user, not root
WorkingDirectory=/srv/hello
ExecStart=/usr/bin/python3 -m http.server 8080
Restart=on-failure            <- start it again if it crashes
RestartSec=5

[Install]
WantedBy=multi-user.target    <- used by "enable"
```

1. `[Unit]` describes the unit and its relations to others.
2. `[Service]` says how to run it. `ExecStart=` needs a **full path**; systemd
   does not search your PATH the way a shell does.
3. `[Install]` is read only by `enable`: `WantedBy=multi-user.target` means
   "start me when the normal multi-user system comes up".

`After=` only sets **order**. `Wants=` (soft) or `Requires=` (hard) decide
what gets **pulled in**. You often need both. With `Requires=` plus `After=`, if
the other unit fails to start, this one is not started either; with `Wants=`
it starts anyway.

### 4. The commands

| Command | What it does |
|---|---|
| `systemctl start / stop / restart X` | now, this boot only |
| `systemctl reload X` | ask the program to re-read its config, no restart |
| `systemctl enable X` | start at every boot (`--now` = also start now) |
| `systemctl status X` | state, main PID, exit code, last log lines |
| `systemctl is-active X` / `is-enabled X` | one-word answer, good for scripts |
| `systemctl cat X` | show the unit file and its drop-ins |
| `systemctl show -p Restart,MainPID X` | exact values systemd is using now |
| `systemctl daemon-reload` | re-read unit files after you change them |
| `journalctl -u X` | all logs of that unit |

`is-active` also sets an exit code: 0 for active, 3 for inactive. `status`
returns 3 too when the unit is not running, so scripts can test it.

### 5. Reading `systemctl status`

Real output of the broken lab unit:

```
● hello-web.service - Hello web demo (static site on port 8080)
     Loaded: loaded (/etc/systemd/system/hello-web.service; disabled; preset: enabled)
     Active: activating (auto-restart) (Result: exit-code) since Mon 2026-12-21 14:16:30 UTC; 1s ago
    Process: 390 ExecStart=/usr/bin/python -m http.server 8080 --bind 127.0.0.1 (code=exited, status=203/EXEC)
   Main PID: 390 (code=exited, status=203/EXEC)
```

Read it top to bottom:
1. `Loaded:` which file systemd read, and `disabled` = not started at boot.
2. `Active:` the state. `auto-restart` means it crashed and a retry is coming.
3. `Process:` the exact command it ran and how it ended: `status=203/EXEC`.
4. The last log lines follow (here they come from `journalctl -u`).

### 6. Exit codes: who failed?

When a start fails, `status` shows a code like `status=203/EXEC`. Codes in the
200s come from systemd itself before your program even ran (bad path, missing
folder, unknown user): 203/EXEC, 200/CHDIR, 217/USER. Other codes are your
program's own exit code, so read the program's own log lines. `code=killed`
means a signal ended it (`status=9/KILL` is SIGKILL).

### 7. start is not enable

`start` runs it now. `enable` makes it start at boot. It creates a link from
the target's `.wants` folder:

```
$ systemctl enable --now hello-web
Created symlink /etc/systemd/system/multi-user.target.wants/hello-web.service → /etc/systemd/system/hello-web.service.
```

A fixed service that is not enabled is down again after the next reboot.

### 8. daemon-reload

systemd keeps unit files in memory. After you edit one, run
`systemctl daemon-reload`, or your change does nothing. `status` warns you when
you forget: `Warning: The unit file, source configuration file or drop-ins of
hello-web.service changed on disk. Run 'systemctl daemon-reload' to reload
units.`

### 9. Drop-ins

**Drop-ins** change a unit without editing its main file. `systemctl edit X`
creates `/etc/systemd/system/X.service.d/override.conf` and reloads for you
when you save. Put only the lines you change under their section. Package
updates replace the main file but keep your drop-in. `systemctl cat` shows
both, in the order they apply:

```
# /etc/systemd/system/hello-web.service
[Service]
...
Restart=on-failure
RestartSec=5
...
# /etc/systemd/system/hello-web.service.d/override.conf
[Service]
Restart=always
RestartSec=2
```

The later file wins: `systemctl show -p Restart,RestartUSec hello-web` prints
`Restart=always` and `RestartUSec=2s`.

### 10. Restarts and the start limit

After a crash systemd waits `RestartSec=` and starts the service again,
writing `Scheduled restart job, restart counter is at N` in the journal. A
safety brake stops endless loops: by default **5 starts within 10 seconds**
puts the unit in `failed` with "Start request repeated too quickly". Clear it
with `systemctl reset-failed X`, fix the cause, then start it again.

### 11. A debug recipe

1. Scope: one service or many? `systemctl --failed` lists failed units.
2. `systemctl status X`: state and exit code.
3. `journalctl -u X -n 50 --no-pager`: the story in order (`-f` follows live,
   `-b` this boot only).
4. `systemctl cat X`: what it really runs. Check every path exists.
5. Fix the smallest thing, `daemon-reload`, `restart`.
6. Verify: `is-active`, `is-enabled`, and a real request (`curl`).
7. Prevent it: `systemd-analyze verify X.service` in CI catches a bad path:
   `Command /usr/bin/python is not executable: No such file or directory`.

## Do it
Open the lab: a teammate wrote `hello-web.service` and it will not stay up.
Find out why with `status` and `journalctl`, fix it, make it start at boot,
then harden it with a drop-in and prove that systemd restarts it.

## Check yourself
Take the quiz: unit types, start vs enable, After vs Wants, daemon-reload and
reading exit codes.

## Interview angle
"A service fails to start after a deploy, go" is a standard SRE round. Show
scope first (one service or many?), then evidence: `systemctl status`,
`journalctl -u X -n 50`, `systemctl cat X`. Fix the smallest thing, reload,
restart, verify with a real request, and say how you would stop it happening
again.
