---
id: linux-incident-drill
title: "Capstone: incident drill"
track: linux
level: 3
minutes: 60
prerequisites: [linux-troubleshooting, linux-systemd, linux-ssh]
skills: [incident-response, severity, mitigate-first, systemd-drop-ins, postmortem]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Real outages are not puzzles you solve alone in silence. People are waiting, the
business is losing money, and a second fault often hides behind the first. SRE
and DevOps interviews now include an incident scenario: they watch whether you
stop the bleeding first, keep people informed, and write it up without blame.
This drill puts everything from the Linux track together under a timer.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** An incident is a restaurant kitchen in the middle of
dinner service when the food stops coming out. Tables are waiting and getting
angry. A good kitchen does not stop to argue about whose fault it is. The head
chef calls the shots, cooks fix the problem, a waiter keeps the tables informed,
and someone writes the times on the whiteboard. Tomorrow morning the team meets
and asks why the kitchen allowed it, not who to shout at.

- incident = the food stopped coming out while tables wait (users are hurt)
- incident commander (IC) = the head chef: decides what happens next, does not disappear behind the stove
- ops / subject experts = the line cooks doing the hands-on work the chef asks for
- comms = the waiter telling the tables what is going on and when the next news comes
- scribe = the person writing every event and its time on the whiteboard
- severity = how many tables are hit (one table, a whole room, the whole restaurant)
- mitigate = serve the tables now (cold menu, backup oven), fix the real oven later
- status update = the waiter's message: what is wrong, who is hit, what we do, next news at...
- unit file (`shop.service`) = the recipe card for the dish
- drop-in (`shop.service.d/override.conf`) = a sticky note on the recipe card that changes one step
- `systemctl cat` = reading the recipe card **with** every sticky note on it
- `systemctl daemon-reload` = the chef rereads all the cards after you change one
- service user `shop` = the cook who must open the pantry; root = the manager with every key
- file permissions = the pantry lock: last night's delivery (the deploy) locked it so the cook has no key
- postmortem = tomorrow's meeting and its written report
- blameless = "the oven had no thermometer", never "Ravi burned the dish"

How loud the response is, and what each part of the answer means:

```
level / part       plain meaning                                consequence
-----------------  -------------------------------------------  -------------------------------------------
SEV1               most users down, data loss or a breach       everyone needed now, updates every 15-30 min
SEV2               a major feature down, or many users hurt     on-call + owners, regular updates
SEV3               minor or partial, a workaround exists        fix in working hours
mitigate           make users happy again, cause unknown        rollback, restart, failover, feature flag off
root cause         the real reason and why nobody caught it     goes in the postmortem
verify             the user's own test now passes               curl from outside, not "status looks green"
follow-up          a change to the system, with an owner        "add a health check", never "be more careful"
```

🎬 **What the system does, step by step.** This is the lab's incident. Night
times come from `/var/log/shop-deploy.log`; morning times are the drill clock.
PIDs come from one real run.

```
time   event or command (who)                    state after it
-----  ----------------------------------------  ---------------------------------------------------------
23:40  deploy runs as root, umask 077 (ci-bot)   /srv/shop drwx------ root root; app.py -rw------- root root
23:41  systemctl restart shop        (ci-bot)    process as user shop: "can't open file '/srv/shop/app.py':
                                                 [Errno 13] Permission denied", exit status 2
23:41  Restart=on-failure, RestartSec=5          systemd retries every 5 s; every round fails the same way
23:41  deploy log: "deploy finished OK"          no health check -> nobody is paged; :8080 has no listener
08:30  curl http://127.0.0.1:8080/   (on-call)   "Couldn't connect to server" (refused) -> outage confirmed
08:31  IC declares SEV1, first status update     "Shop down for all customers. Investigating. Next update 08:45."
08:32  systemctl status shop                     Drop-In: override.conf
                                                 Active: activating (auto-restart) (Result: exit-code)
                                                 ExecStart=... app.py --port 8081 (code=exited, status=2)
08:33  journalctl -u shop -n 8                   "[Errno 13] Permission denied" on /srv/shop/app.py
08:34  namei -l /srv/shop/app.py                 drwx------ root root shop / -rw------- root root app.py
08:35  chown -R root:shop; chmod 750 dir, 640    drwxr-x--- root shop shop / -rw-r----- root shop app.py
08:35  systemctl restart shop                    active (running), Main PID 520
08:36  curl :8080                                STILL refused. Fault 1 fixed, fault 2 now visible
08:37  ss -tlnp                                  0.0.0.0:8081  users:(("python3",pid=520,fd=3))  wrong port
08:38  systemctl cat shop                        override.conf: "ExecStart=" then "ExecStart=... --port 8081"
08:39  rm override.conf; daemon-reload; restart  Main PID 554; journal: "shop listening on :8080"
08:40  curl :8080; ps; is-active; is-enabled     "shop OK"; user shop; active; enabled  -> verified
08:41  IC: resolved update; scribe's notes       timeline ready for /lab/postmortem.md
```

What if you stop after fixing the permissions because `systemctl status` says
`active (running)`? The app is up, but on port 8081, so every customer still
gets errors on 8080. Verify from the user's side with `curl`, not from the
service's side.

## Learn

### 1. What an incident is, and its shape

An **incident** is an unplanned event that hurts users or puts them at risk.
Every incident, big or small, goes through the same phases:

1. **Detect.** An alert fires or a user complains.
2. **Confirm and scope.** Reproduce it yourself. Who is hit, how badly, since when?
3. **Declare.** Pick a severity, name the roles, send the first update.
4. **Mitigate.** Make users happy again, even before you know the cause.
5. **Verify.** The user's own test passes again.
6. **Resolve.** Send the final update; the incident is over.
7. **Learn.** Write a blameless postmortem with follow-ups that change the system.

### 2. Roles

Even with two people, name them out loud.
- **Incident commander (IC)**: decides what happens next and keeps the big
  picture. Does not disappear into a terminal.
- **Ops / subject experts**: do the hands-on work the IC asks for.
- **Comms**: sends status updates to the team, support and customers.
- **Scribe**: writes the timeline with times as things happen.

Alone on call, you wear every hat. Then say which hat you are wearing: "As IC,
I am declaring SEV1. As comms, here is the first update. Now as ops, I am
checking the service."

### 3. Severity

**Severity** sets how loud the response is. A common scale:

| Level | Meaning | Example |
|---|---|---|
| SEV1 | Most users down, or data loss or a security breach | checkout down for everyone |
| SEV2 | A major feature down, or many users hurt | search down, buying still works |
| SEV3 | Minor or partial, a workaround exists | one report page slow |

To choose, ask three questions: how many users, is money or data at risk, is
there a workaround? When unsure, pick the **higher** level. Lowering a severity
later is cheap; finding out you under-reacted is not.

### 4. The first five minutes, in order

1. **Confirm the alert** from the user's side: `curl -s -m 3 http://127.0.0.1:8080/`.
   In the drill it prints `curl: (7) Failed to connect to 127.0.0.1 port 8080
   after 0 ms: Couldn't connect to server`.
2. **Scope**: everyone, or one region? Since when? The deploy log has a time.
3. **Declare** a severity and post the first update.
4. **Save evidence** before you restart: `systemctl status`, `journalctl -u`,
   `ss -tlnp`. A restart can wipe the clues.
5. **Mitigate**: the smallest change that brings users back.

### 5. Mitigate first, investigate second

**Mitigation** means making users happy again, even if you do not understand the
cause yet. Pick the fastest safe option:

| Option | Use it when |
|---|---|
| Roll back the deploy | the trouble started right after a deploy |
| Restart the service | it is stuck, and a restart is known to help |
| Move traffic to a healthy server | one server is bad, others are fine |
| Turn off a feature flag | a new feature is breaking things |
| Fix a small, clear fault | you already see it (a missing permission, a wrong port) |

Never make things worse to go faster: no reboot "just in case", no running the
app as root, no `chmod -R 777`.

### 6. Status updates

Updates go out on a fixed rhythm (every 15-30 minutes for a SEV1) and answer
four things: **what** is broken, **who** is affected, **what we are doing**,
**when** the next update comes. "No news" is still an update. Example:

```
08:31 SEV1: The shop is down for all customers since about 23:41 last night.
We are investigating the service on the shop server. Next update 08:45.
```

### 7. systemd tools for the drill

1. `systemctl status shop` shows the state, the last log lines, and a
   `Drop-In:` line if extra config files change the unit:

   ```
   ● shop.service - Shop web app
        Loaded: loaded (/etc/systemd/system/shop.service; enabled; preset: enabled)
       Drop-In: /etc/systemd/system/shop.service.d
                └─override.conf
        Active: activating (auto-restart) (Result: exit-code) since Mon 2026-12-21 14:16:12 UTC; 2s ago
   ```

   `activating (auto-restart)` means the process died and systemd waits
   `RestartSec` before the next try.
2. `journalctl -u shop -n 50 --no-pager` shows the service's own errors:
   `python3[488]: /usr/bin/python3: can't open file '/srv/shop/app.py': [Errno 13] Permission denied`.
3. `systemctl cat shop` prints the unit file **plus every drop-in** in
   `/etc/systemd/system/shop.service.d/*.conf`. A drop-in can replace
   `ExecStart`, `User` or anything else, so the unit file alone can lie to you.
   An empty `ExecStart=` line first clears the old command; the next line sets
   the new one. `systemd-delta --type=extended` lists every unit that drop-ins
   extend on the whole machine.
4. After you edit or remove unit files: `systemctl daemon-reload`, then restart.
   If you forget, systemd warns you and keeps the old version:
   `Warning: The unit file, source configuration file or drop-ins of shop.service
   changed on disk. Run 'systemctl daemon-reload' to reload units.`
5. `namei -l /path/file` and `runuser -u shop -- cat /path/file` test access as
   the service user, because root skips permission checks:

   ```
   f: /srv/shop/app.py
   drwxr-xr-x root root /
   drwxr-xr-x root root srv
   drwx------ root root shop
   -rw------- root root app.py
   ```

   User `shop` is "other" here and has no `x` on `shop/`, so it cannot even
   reach `app.py`. Giving the group read access is enough: `root:shop`, 750 on
   the folder and 640 on the file. The code stays owned by root, so the app
   cannot change itself.

### 8. When faults stack

Real outages often have **two** faults, and the second hides behind the first.
In the drill, the permission error kills the app before it can open any port,
so the wrong port (8081 from the drop-in) is invisible. Fix the permissions and
the service turns `active (running)`, but `curl` to 8080 still fails. That is
why you verify from the user's side after **every** fix, and check `ss -tlnp`
to see where the process really listens.

### 9. Blameless postmortem

After the fire is out, write down what happened so it does not happen again.
**Blameless** means you describe what the system allowed, not who messed up:
"the deploy ran as root with no health check", not "Ravi broke it". People share
the truth only when they are not punished for it.

```
## Summary      two or three sentences
## Impact       who, how many, how long, money or data lost
## Timeline     times, facts, decisions (from the scribe's notes)
## Root cause   why it happened, including why it was not caught
## Mitigation   what restored service
## Follow-ups   changes to the system, each with an owner
```

Good and bad follow-ups:

| Bad (changes a person) | Good (changes the system) |
|---|---|
| "Be more careful with deploys" | "Deploy sets owner and mode: `install -o root -g shop -m 640`" |
| "Remember to remove canaries" | "Canary drop-ins expire; the pipeline removes them" |
| "Check the site after deploying" | "Post-deploy health check with curl; fail and roll back on error" |

## Do it
Open the break-fix lab: the shop is down after last night's deploy and there is
more than one fault. You have 30 minutes. Restore service the safe way, verify
it, then write the postmortem.

## Check yourself
Take the quiz: roles, severity, mitigate-first, drop-ins, and what makes a
postmortem blameless.

## Interview angle
In an incident round, say your first moves out loud: confirm the alert, scope
the impact, declare a severity, send a first update, then mitigate. Interviewers
mark you down for debugging the root cause while users are still down, and for
follow-ups like "be more careful". Good follow-ups change the system: a health
check, an automated rollback, a permission set by the deploy tool.
