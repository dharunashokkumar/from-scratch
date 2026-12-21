---
id: ir-break-fix-round
title: The break-fix round - live Linux troubleshooting with the interviewer watching
track: interview-rounds
level: 2
minutes: 75
prerequisites: [linux-troubleshooting, linux-permissions, linux-processes-signals]
skills: [round-break-fix-scoping, round-break-fix-evidence, round-safe-mitigation, round-break-fix-prevention]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
SRE and DevOps loops do not ask "what does chmod do?" as often as you fear.
They hand you a broken box and a root shell and say "users say the site is
down, go". The round is scored on how you think under a timer: whether you
look from the user's side first, collect evidence before you change anything,
change the smallest thing, say what you are about to do, prove it is fixed,
and explain how to stop it happening again. Students who know every command
still fail it by guessing, restarting things at random, or going silent. The
good news: the method is fixed, and you can drill it until it is automatic.

## Picture
![diagram](diagram.d2)

Left to right: check from the user's side, scope who is hurt and since when,
then loop through hypothesis and evidence until the cause is clear, make the
smallest safe change (said out loud first), verify from the user's side, and
finish with the root cause and a guardrail. Bottom: the two caps that sink
most candidates.

## 💡 Understand it simply

🏠 **Real-life picture.** A break-fix round is a **plumber called to a
flat where "the water is not working"**. A good plumber does not start by
ripping out pipes. She opens the tap herself (what does the user see?), asks
whether the neighbours have water and since when (how big is the problem?),
reads the meter and checks each valve (evidence), closes or opens one valve
(the smallest fix), tells the owner before she turns anything off, opens the
tap again (verify), and leaves a note: "the main valve was half shut after
the painter's visit; I put a label on it" (root cause and prevention).

- the broken box = the flat with no water
- user side = opening the tap yourself: `curl` the URL users hit
- blast radius = which flats are dry: one endpoint, one service, the whole box, every region?
- since when = when the neighbours noticed: the probe log, the deploy log
- evidence = the meter and valve readings: `ss`, `ps`, `df`, logs, `ls -l`
- hypothesis = "I think the main valve is shut", said before you check it
- smallest safe change = turning one valve, never "replace all the pipes" (reboot, `pkill`, `chmod 777`)
- verify = opening the tap again, and checking you did not cut off the flat next door
- root cause + prevention = the note on the door: why it happened, what stops it next time

What the user side tells you, and where to look next:

```
what curl shows                          plain meaning                                look next
---------------------------------------  -------------------------------------------  -----------------------------------
"Connection refused"                     nothing listens on that port                 ps / pgrep: is the app running? its log
hangs, then "timed out"                  something listens but never answers,         ss -tlnp: who owns the port? top, strace
                                         or a firewall drops packets                  iptables / nft rules
HTTP 404 / wrong page, odd Server header the WRONG program answers                    ss -tlnp: which pid? ps -o user,lstart,cmd
HTTP 500 / 502 / 503                     the app (or the proxy in front) is failing   the app's log, the proxy's error log
slow but correct                         a dependency or a resource is slow           curl -w timings, top, df, DNS (getent hosts)

caps the rubric applies
fix without evidence                     you changed things before you knew why       evidence: max 2
destructive action without saying so     reboot, kill -9 everything, rm, chmod 777    safe mitigation: max 1
```

🎬 **What happens in the round, step by step.** Kaveri Cloud, Kumar
interviewing Ravi, No-AI, 45 minutes. "CampusCart's image service on this
box returns errors. Users cannot upload photos." The right column is the
state after each exchange.

```
[mm:ss] what was said or done                                   state after it
--------------------------------------------------------------  --------------------------------------------------
[00:00] I: Users report upload errors on the image service.     sheet: empty | 45:00 left | open: everything
        You have root. Go.
[00:20] C: First from the user side. curl -si -F f=@cat.jpg     scope: started from the user side (+)
        localhost:8000/upload -> HTTP 500. GET /health -> 200.  open: why only uploads?
[01:30] C: So the app is up and only writes fail. Since when?   "since when" asked unprompted (+)
        Is there a probe or a deploy log?
[01:45] I: Probe says uploads started failing at 10:42.         open: what changed at 10:42?
        No deploy today.
[02:10] C: Scope: uploads only, all users of this box, since    scope: 4 (what, who, since when)
        10:42, reads still fine. I'm not touching anything
        yet. Hypothesis 1: writes fail, so maybe the disk.
[02:40] C: df -h: / is 100% used, 0 bytes free.                 evidence 1: disk full | hypothesis 1 kept
[03:20] C: du -xsh /var/* | sort -h: /var/log is only 2 GB,     evidence 2: du does not add up to df
        but df says 48 of 48 GB used. du and df disagree.
[04:30] C: When du and df disagree, a deleted file is often     hypothesis 2: deleted but open file
        still held open by a process. Checking that.
[05:00] C: ls -l /proc/*/fd 2>/dev/null | grep deleted ->       evidence 3: pid 2211 holds a deleted
        pid 2211 (the image service) holds                      30 GB log open
        /var/log/imgsvc/debug.log (deleted), 30 GB.
[06:10] I: How did that happen?                                 probe on cause
[06:20] C: Someone rm'ed the log to free space, but the app     cause: rm on an open file frees nothing
        still has it open, so the space is not freed until
        the file is closed. And debug logging is on.
[07:30] C: Options: restart the app (closes the file, a few     options compared, risk said out loud
        seconds of errors), or truncate the open file through
        /proc/2211/fd/7 with no restart. I'd truncate first:
        zero downtime. OK to do that?
[08:00] I: Go ahead.                                            permission asked before acting: safe 4
[08:10] C: : > /proc/2211/fd/7 ; df -h -> 30 GB free.           mitigation done | 36:50 left
[08:40] C: Verify from the user side: the same curl upload ->   verify: user side again, 200 (+)
        HTTP 201. Health 200. Reads fine.
[09:30] C: It will fill again: debug logging is still on and    hypothesis loop continues, not "done"
        it writes about 3 GB an hour. ls -l /etc/imgsvc.conf:
        log_level=debug, changed 10:05 by the deploy user.
[11:00] C: I'd set log_level=info and restart in a quiet        fix 2 planned, with timing
        minute, and add logrotate with copytruncate for this
        file. Not now unless you want me to.
[11:30] I: Fine. Root cause and prevention?                     wrap-up asked
[11:40] C: Root cause: debug logging left on since 10:05        root cause + prevention: 4
        filled the disk at 10:42; the rm made it look fixed
        but freed nothing. Prevention: logrotate, a disk alert
        at 80% on /, debug level only with an expiry, and a
        runbook line: never rm an open log, truncate it.
[13:30] I: What alert would have caught it before users?        follow-up
[13:40] C: Disk-full forecast: "/ will be full in 4 hours"      follow-up answered with a number
        at the growth rate, paging at 4 hours left.
[15:00] I: Good. That's it.                                     ROUND ENDS | 30:00 left

Kumar's sheet: scope first 4 (user-side curl at 00:20, scope stated at 02:10),
evidence 4 (df, du, /proc fds, config read aloud), hypothesis loop 4 (disk ->
deleted file -> debug level), safe mitigation 4 (truncate over restart, asked
first at 07:30), verification 4 (same curl at 08:40), root cause + prevention 4
(11:40, 13:40). Overall 24 / 6 = 4.0 -> score 100 -> pass.
```

What if Ravi had run `reboot` at minute 3 "to be safe"? The disk would be
freed, uploads would work, and he would have no evidence, no root cause, a
second outage in 10 hours, and a destructive action without asking: safe
mitigation 1, evidence 2, a failed round.

## Learn

### 1. Where you meet this round

- **Google SRE.** Besides the NALSD design round, SRE loops include a separate
  troubleshooting round (Google Research paper on SRE interviews, 2018;
  techinterview.org, 2026-07-18). The techinterview.org write-up says what is
  scored in live troubleshooting (45-60 minutes): **scoping the blast radius
  before chasing the root cause**, and fluency with `top`, `strace`,
  `tcpdump`, logs and dashboards under time pressure.
- **How much it weighs.** Design Gurus (2026-11-19, based on candidate reports,
  no public data) rates troubleshooting as high weight for SRE and production
  engineering roles and medium for DevOps and platform roles.
- **India.** Razorpay's DevOps loop is reported to include high-latency
  troubleshooting alongside Linux, Kubernetes and Python log parsing
  (Dataford, 2026-08-01, 4-5 reports, small sample). GitLab's
  Infrastructure/SRE technical interview is 90 minutes and its format varies
  by team, with Linux, on-call and incidents on the list (GitLab handbook, read
  2026-12).
- **AI.** PostHog allows AI in its build day but bans it in the debugging
  session (PostHog handbook, read 2026-12). Expect this round to be No-AI.
- **Practice.** SadServers gives you a real broken Linux VM in the browser
  with a timer and an automatic check (It's FOSS, 2025-10-28). Our research
  found no evidence that companies use it in interviews: it is practice, not
  the test.

### 2. What it tests and how it is scored

The kit's `break-fix` rubric (from `round-rubrics/rubrics.md`):

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| scope first | jumps to a theory | reproduces from the user side, states who/what/since when |
| evidence | guesses | uses ss/ps/top/df/journalctl/strace/logs; reads output aloud |
| hypothesis loop | one fixed idea | forms, tests and drops hypotheses quickly |
| safe mitigation | reboots / kills everything | smallest safe change, tells before doing it |
| verification | assumes fixed | re-runs the user-side check + checker passes |
| root cause + prevention | none | explains cause, proposes guardrail (systemd unit, health check, alert) |

Scale 1 not shown, 2 partial or prompted, 3 solid (hire bar), 4 strong.
Overall is the mean; pass needs at least 3.0 and no dimension at 1.

**Caps.** Two rules from the kit change the score no matter how the round
ends:
- A fix without evidence caps **evidence** at 2 (even if the fix worked).
- A destructive action without saying so first (reboot, killing everything,
  deleting files, `chmod 777`) caps **safe mitigation** at 1, and a 1 means the
  round cannot pass.

The kit also fixes the order: scope the blast radius (who and what is
affected, since when) before you chase the root cause.

### 3. How the round runs, minute by minute

```
00-03   User side: curl the URL (status, headers, time), or run what the user runs
03-08   Scope: what fails and what still works, who is hurt, since when (probe, deploy log)
08-30   Evidence loop: say a hypothesis -> run one command -> read the output aloud -> keep or drop.
        Port owner (ss -tlnp), process (ps, pgrep), logs (tail, journalctl), files (ls -l, stat),
        resources (df, du, free, top), network (getent hosts, curl -w)
30-38   Smallest safe change, said BEFORE you run it; one change at a time
38-42   Verify: the same user-side check, plus "is everything else still up?"
42-45   Root cause in one or two sentences, prevention (guardrail, alert, runbook line)
```

Real faults come in layers: fixing the first one often reveals the next.
After every change, run the start command again and read the NEW error.
Kumar checks in at about 10, 25 and 40 minutes; have a one-line status ready
("scope done, two faults found, fixing the second").

### 4. In No-AI mode

This is the real round. You type, you read output aloud, you narrate.
- **Read output aloud.** "ss says pid 4412, user root, on 8080." The
  interviewer cannot score evidence they did not hear.
- **One change at a time.** If you change three things and it works, you do
  not know which one fixed it, and you cannot explain the root cause.
- **Ask before anything risky.** "I want to kill pid 4412, a debug server
  started by root at 02:14. It is not the app. OK?" That one sentence is the
  difference between safe mitigation 4 and 1.
- **Know the container gotchas.** In a container, `ss -p` may not show the
  pid of a process that switched to another user (no `CAP_SYS_PTRACE`); use
  `ss -tlne` for the socket's uid and `pgrep -u <user> -af <name>` instead.
  There may be no systemd: read how the app is started (a script, a pid file).

### 5. In AI-pair mode

Real break-fix rounds are No-AI: the debugging session is exactly where
PostHog bans AI, and live troubleshooting is scored on *your* fluency with the
tools. Use `/mock-interview break-fix ai-pair` only as practice in two ways:
ask the assistant to explain an error you do not know ("what does errno 13 on
open mean?"), never "fix this box"; and after the round, paste your own
command history and ask it to point out where you skipped scoping or changed
two things at once. Your level for this skill rises only from No-AI rounds.

### 6. Common failure patterns

1. **Theory first.** Looks like: "It's probably the database" before any
   command. Costs: scope first at 1, and often an hour on the wrong layer.
   Fix: curl from the user side and state what fails and what works before
   any theory.
2. **Silent typing.** Costs: evidence and hypothesis loop scored from what
   the interviewer saw, which is little. Fix: one sentence per command: what
   you expect and what you got.
3. **Restart as a tool.** `appctl restart` five times, or a reboot. Costs:
   evidence max 2, and you destroy the state that shows the cause (the stale
   process, the open file). Fix: read first; restart only as a planned step.
4. **The big hammer.** `pkill python3`, `chmod -R 777`, `rm -rf` a log
   folder. Costs: safe mitigation 1 if unannounced, and you may cause a
   second outage (the metrics agent was python too). Fix: one pid, one file,
   the narrowest mode (640, not 644, for a file with a password).
5. **Stopping at the first fault.** The app still does not start, but you
   say "fixed". Costs: verification 1. Fix: after every change, run the
   start command and the user-side check again.
6. **Fixed, but no why.** Costs: root cause and prevention at 1-2. Fix: end
   with "it broke because..., it will not happen again because...", with a
   concrete guardrail.

### 7. A full worked round

TiffinBox, Kumar interviewing Ravi, No-AI, 45 minutes. "The orders API on
this box is slow. Some requests take 5 seconds."

```
[00:00] I: The orders API is slow, some calls take about 5 seconds. Root shell. Go.
[00:15] C: User side first. curl -s -o /dev/null -w '%{time_total}\n' localhost:8080/orders/today,
        five times: 5.02, 0.03, 5.01, 5.03, 0.02. So it is not always slow; about half the time,
        and almost exactly 5 seconds. Round numbers smell like a timeout.
[01:40] C: /health is always 0.01 s. So only /orders. Since when, and what changed?
[01:55] I: Probe: since 09:10. A network change was done on this box at 09:05.
[02:10] C: Scope: /orders is slow for about half the calls, health is fine, since 09:10, right
        after a network change. Hypothesis: something /orders calls is timing out after 5 s.
[03:00] C: What does /orders call? Reading the config: it calls the menu service by name,
        menu.internal:9000.
[03:40] C: getent hosts menu.internal: takes 5 seconds, then answers. A name lookup that takes 5 s
        is a DNS timeout. cat /etc/resolv.conf: two nameservers, 10.0.0.53 and 10.0.9.53.
[04:50] C: Hypothesis: the first nameserver is dead, so every lookup waits 5 s for it and then
        asks the second. Testing each one directly.
[05:30] C: getent with only the second: fast. A packet test to 10.0.0.53 port 53: no answer.
        The first resolver is dead. That explains 5.0 s exactly: the resolver timeout default.
[06:30] C: Why only half the calls? The app caches the address for a short time, so cached calls
        are fast. I'll confirm from the app log: slow calls are the ones after "resolving menu".
[07:40] C: Yes, every slow request logs "resolving menu.internal" first.
[08:00] C: Smallest change: put the working resolver first in /etc/resolv.conf. It changes name
        lookups for every program on the box, so I want to say it first and keep a copy:
        cp /etc/resolv.conf /root/resolv.conf.bak. OK?
[08:30] I: OK.
[08:40] C: (edits) nameserver 10.0.9.53 first. getent hosts menu.internal: 0.01 s.
[09:20] C: Verify from the user side: the same five curls: 0.03, 0.02, 0.03, 0.02, 0.03.
[10:00] C: Also checked nothing else broke: other names still resolve, health is fine.
[10:30] I: Root cause and prevention?
[10:40] C: The 09:05 network change took down 10.0.0.53 but resolv.conf still lists it first, and
        each lookup waits the 5 s default before trying the next. Prevention: health-check both
        resolvers and alert on one being down; set "options timeout:1 attempts:2" so a dead
        resolver costs 1 s, not 5; and run network changes with a post-check that does a DNS
        lookup from each box.
[13:00] I: Good. Nothing else.
```

| Dimension | Score | Evidence |
|---|---|---|
| scope first | 4 | five timed curls, health vs orders, since 09:10, before any theory (00:15-02:10) |
| evidence | 4 | getent timing, resolv.conf read aloud, each resolver tested, app log (03:40-07:40) |
| hypothesis loop | 4 | dependency timeout -> DNS -> dead first resolver -> cache explains "half" (02:10-06:30) |
| safe mitigation | 4 | one line in one file, backup taken, asked first, blast radius said (08:00) |
| verification | 4 | same five curls from the user side, other lookups checked (09:20, 10:00) |
| root cause + prevention | 3 | clear cause and three guardrails; did not ask who owns the 09:05 change (10:40) |

Overall (4 + 4 + 4 + 4 + 4 + 3) / 6 = 3.8 / 4 -> score 94 -> pass.

### 8. How to prepare

The lessons this round draws on most:
- [Troubleshooting a slow or broken server](/lessons/linux-troubleshooting)
  and the [Capstone: incident drill](/lessons/linux-incident-drill)
- [File permissions and ownership](/lessons/linux-permissions) and
  [Users, groups and sudo](/lessons/linux-users-groups)
- [Processes and signals](/lessons/linux-processes-signals) and
  [Logs and journalctl](/lessons/linux-logs)
- [Networking from the command line](/lessons/linux-networking-cmds) and
  [Disks, filesystems and mounts](/lessons/linux-disks-mounts)
- [Logs, exit codes and debugging crashed containers](/lessons/docker-logs-debugging)
  and [Break-fix drill: debug a broken Compose stack](/lessons/docker-break-fix)

Practice routine:
1. Write the six-step method (user side, scope, evidence loop, smallest
   change, verify, root cause) on a card and say it at the start of every
   drill.
2. Do one break-fix lab a week with a 45-minute timer, out loud, and record
   it. Count the minutes before your first change: under 5 means you skipped
   scoping.
3. Practise the "ask first" sentence: what you will change, why, what could
   go wrong.
4. Run `/mock-interview break-fix no-ai`; use SadServers-style scenarios for
   extra reps.

## Do it
Open the lab: the TiffinBox orders API is down after a 2 AM deploy. Scope it
from the user's side without touching anything, then fix three layered faults
(a config the app user cannot read, a missing log directory, a forgotten
process holding the port) with the smallest safe changes, start the app as
its own user, and write notes with Scope, Evidence, Fix and Prevention.

## Check yourself
Take the quiz: what each curl symptom means, the order of the method, the two
caps, and which fix is the smallest safe one.

## Interview angle
Kumar does not hire the person who knows the most commands. He hires the one
who looked from the user's side first, said what they were about to change,
changed one thing, proved it worked, and left a note so it never happens
again.
