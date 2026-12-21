---
id: linux-logs
title: Logs and journalctl
track: linux
level: 2
minutes: 25
prerequisites: [linux-systemd]
skills: [journalctl, log-priorities, logger, logrotate, journal-retention]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Logs are your evidence. In an incident the first question is "what do the
logs say?", and the second is often "why is the disk full?", because nobody
set up rotation. Being fast with `journalctl` filters and knowing how logs are
kept small is core SRE work.

## Picture
![diagram](diagram.d2)

How logrotate keeps files small, and why the app must reopen its file:

![diagram](diagram-rotate.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A server is a busy factory. Every program is a
worker who keeps shouting short notes about its work: "started", "slow
order", "card declined". The factory has a **record clerk** who writes every
shout into one big **register**, with the time, the worker's name, and a
coloured sticker for how serious it is. Some workshops also keep their **own
notebook** on the wall. Notebooks fill up, so a **night cleaner** comes every
day, takes the full notebook away, packs old ones into boxes, and throws out
the oldest box.

- log = the list of notes, each with a time
- systemd-journald = the record clerk (collects notes from every service, the kernel and `logger`)
- the journal = the clerk's register (binary files in `/var/log/journal/` or `/run/log/journal/`)
- journalctl = the search desk in front of the register (you ask, it reads the register for you)
- tag / identifier (`-t payments`) = the worker's name written next to each note
- priority (`-p err`) = the coloured sticker: 0 is red alert, 7 is a pencil scribble
- logger = a shell command that lets YOU shout a note into the register
- `/var/log/myapp/app.log` = a workshop's own notebook on the wall (plain text, `cat` works)
- logrotate = the night cleaner
- `app.log.1`, `app.log.2.gz` = yesterday's notebook, and an older notebook packed in a box (gzip)
- `rotate 7` = keep 7 old notebooks, throw out the 8th
- copytruncate = photocopy the notebook, then rub out its pages; the worker keeps the same notebook
- create + postrotate reload = hand over a fresh notebook and TELL the worker to switch
- SystemMaxUse = the biggest shelf the register may use; old pages are thrown out to stay under it

The stickers (priorities). Lower number = worse. `-p X` means "X and worse":

```
#  name     plain meaning                   journalctl -p <name> shows
0  emerg    the whole system is unusable    0 only
1  alert    a human must act right now      0-1
2  crit     a critical part failed          0-2
3  err      an error, a request failed      0-3   <- the one you use most
4  warning  may become a problem            0-4
5  notice   normal, but worth noting        0-5
6  info     normal work                     0-6
7  debug    detail for developers           0-7   (everything)

-p warning..err   only 4 down to 3 (a range: crit and worse are NOT shown)
```

🎬 **What the system does, step by step.** The lab writes 13 notes with
`logger`. Then you ask: how many notes from `payments` are err or worse?

```
event (who)                                   state after it
--------------------------------------------  ---------------------------------------------------
13 x logger -t ... -p ... "..."   (setup)     register holds 13 new entries, oldest first
journalctl -t payments -p err -o cat  (you)   clerk reads every entry, top to bottom:
  entry 1   payments         info    (6)        6 is milder than 3 -> skip
  entry 2   payments         debug   (7)        skip
  entry 3   payments         warning (4)        skip
  entry 4   payments         err     (3)        KEEP  card declined: gateway timeout order=1001
  entry 5   payments         info    (6)        skip
  entry 6   payments-worker  err     (3)        name is not exactly "payments" -> skip
  entry 7   inventory        err     (3)        wrong name -> skip
  entry 8   payments         err     (3)        KEEP  db connection refused host=db1
  entry 9   payments         notice  (5)        skip
  entry 10  payments         crit    (2)        2 is worse than 3 -> KEEP  payment queue full, dropping orders
  entry 11  inventory        warning (4)        wrong name -> skip
  entry 12  payments         err     (3)        KEEP  card declined: gateway timeout order=1002
  entry 13  payments         info    (6)        skip
  end of register                               4 lines printed; "| wc -l" prints 4
logrotate -f /etc/logrotate.d/myapp  (day 1)  app.log (3 lines) copied -> app.log.1 -> gzip -> app.log.1.gz (74 bytes)
                                              app.log emptied to 0 bytes; the app keeps writing into it
app writes "order 1004 accepted"              app.log: 1 line
logrotate -f ...                     (day 2)  app.log.1.gz -> app.log.2.gz; app.log -> app.log.1.gz; app.log 0 bytes
logrotate -f ...                     (day 3)  app.log is empty + notifempty -> nothing happens
days 4 to 8, one busy day each               app.log.1.gz ... app.log.7.gz exist (7 copies)
rotation on day 9                             app.log.7.gz is deleted, every other copy moves up by one
```

What if you rotate with a plain rename and never tell the app to reopen? The
app keeps writing into the file it still holds open: with `compress`,
logrotate gzips and deletes that file, so new lines go into a deleted file
nobody can read, and its disk space does not come back until the app restarts.

## Learn

### 1. What a log is and where it lives

A **log** is a list of messages a program writes about what it is doing, each
with a time. On Ubuntu there are two places:

- **The journal**, kept by **systemd-journald** (a systemd service). It
  collects the output of every service, kernel messages and anything sent with
  `logger`. Its files are binary: read them with `journalctl`, not `cat`.
- **Text files in `/var/log/`**, written by programs themselves (nginx, your
  app) or by rsyslog (`/var/log/syslog`, if installed). Read these with `less`,
  `tail -f`, `grep`.

A quick test of where to look: if the program runs as a systemd service, try
`journalctl -u <name>` first. If its config names a log file, read that file.

### 2. Priorities: how serious a message is

Every message has a **priority** (how serious it is). Lower number = worse:

| # | Name | Meaning |
|---|---|---|
| 0 | emerg | system unusable |
| 1 | alert | act now |
| 2 | crit | critical failure |
| 3 | err | error |
| 4 | warning | might become a problem |
| 5 | notice | normal but worth noting |
| 6 | info | normal |
| 7 | debug | detail for developers |

`-p err` means "err **and worse**" (3, 2, 1, 0). Real output from the lab data:

```
$ journalctl -t payments -p err -o cat --no-pager
card declined: gateway timeout order=1001
db connection refused host=db1
payment queue full, dropping orders
card declined: gateway timeout order=1002
```

The `crit` line ("payment queue full") is included because crit is worse than
err. If you want a band, give a range: `-p warning..err` shows only 4 and 3,
so the crit line disappears and "slow response from gateway 1200ms" appears.

### 3. Reading one journal line

Without `-o cat`, each line has four parts:

```
Dec 21 14:14:36 1bd56655a202 payments[362]: card declined: gateway timeout order=1001
└── time ─────┘ └─ host ───┘ └─ tag[PID] ─┘ └─ message ──────────────────────────────┘
```

1. **Time**: when journald received it. `-o short-iso` prints
   `2026-12-21T14:14:36+00:00`, which is easier to compare across servers.
2. **Host**: the machine's name.
3. **Tag and PID**: who sent it. The **tag** (also called identifier) is the
   name the sender gave; the **PID** is the process number.
4. **Message**: the text itself.

Under the hood each entry is a set of **fields**. `-o json-pretty` shows them
all; the useful ones are `MESSAGE`, `PRIORITY` (`"6"` for info),
`SYSLOG_IDENTIFIER` (the tag), `_PID`, `_SYSTEMD_UNIT` and `_HOSTNAME`.
`journalctl -F SYSLOG_IDENTIFIER` lists every tag the journal has seen, which
is how you discover names like `payments-worker`.

### 4. Filters you will use every day

| Command | Shows |
|---|---|
| `journalctl -u nginx` | one unit |
| `journalctl -t payments` | one tag (identifier), matched exactly |
| `journalctl -p err` | err and worse |
| `journalctl --since "10 min ago"` / `--until "2026-12-21 10:00"` | a time window |
| `journalctl -b` / `-b -1` | this boot / the boot before (`--list-boots` lists them) |
| `journalctl -n 50` / `-f` | last 50 lines / follow live |
| `journalctl -r` | newest first |
| `journalctl -g 'order=100'` | only messages matching a pattern (grep built in) |
| `journalctl -o cat` / `-o json` | message text only / every field as JSON |
| `journalctl -k` | kernel messages |

Different filters combine with AND: `journalctl -u nginx -p warning --since today`.
The same option twice means OR: `-u nginx -u php-fpm` shows both units.
Two surprises:

- `-t payments` does **not** match `payments-worker`. That is why the lab
  answer is 4, not 5.
- The journal prints **oldest first**. `head -n 1` gives the first error of the
  window; `-r` or `-n 1` gives the latest. Add `--no-pager` in scripts so
  `journalctl` does not wait for you to press `q`.

### 5. Writing your own messages with logger

**logger** sends a message to the journal from the shell or a script:

```
logger -t backup -p user.err "disk full"
```

`-t` sets the tag. `-p` takes `facility.priority`. The **facility** is an old
syslog word for "which part of the system": use `user` for your own scripts.
Then `journalctl -t backup -p err` finds it. Scripts that log this way get
filtering for free.

### 6. Keeping the journal on disk, and small

1. **Where it is stored.** If `/var/log/journal/` exists (or
   `Storage=persistent` is set), logs are written to disk and survive a
   reboot. Otherwise they live in `/run/log/journal/`, which is in RAM and
   vanishes at reboot.
2. **How big it may grow.** Do not edit `/etc/systemd/journald.conf`. Make a
   **drop-in**: a small extra file that overrides one setting.

```
mkdir -p /etc/systemd/journald.conf.d
printf '[Journal]\nSystemMaxUse=50M\n' > /etc/systemd/journald.conf.d/size.conf
chmod 644 /etc/systemd/journald.conf.d/size.conf
systemctl restart systemd-journald
```

3. **Prove it worked.** journald logs its own limits when it starts:

```
$ journalctl -u systemd-journald -o cat --no-pager | tail -n 1
System Journal (/var/log/journal/e17a...) is 8.0M, max 50.0M, 42.0M free.
```

4. **See and shrink the size now.** `journalctl --disk-usage` prints
   `Archived and active journals take up 8.0M in the file system.`
   `journalctl --vacuum-size=200M` deletes **archived** (closed) journal files
   until the total is under 200M. It never deletes the file being written, so
   on a young journal it reports `freed 0B`.

If the drop-in is writable by everyone, journald warns
`... is marked world-writable. Please remove world writability permission bits.`
That is why the lab says `chmod 644`.

### 7. logrotate: keeping text logs small

**logrotate** runs once a day (on Ubuntu from `logrotate.timer`). For each
file that matches a config in `/etc/logrotate.d/`, it renames the file
(`app.log` becomes `app.log.1`), optionally compresses old copies (`.gz`) and
deletes copies past the limit.

```
/var/log/myapp/*.log {
    daily          <- rotate once a day
    rotate 7       <- keep 7 old copies
    compress       <- gzip old copies
    missingok      <- no error if no file matches
    notifempty     <- skip empty files
    copytruncate   <- copy then empty the file (see picture)
}
```

Walkthrough with the lab's app:

1. Write the file above to `/etc/logrotate.d/myapp`, owned by root, mode 644.
   With 664 logrotate refuses it:
   `error: Ignoring /etc/logrotate.d/myapp because it is writable by group or others.`
2. Dry run: `logrotate -d /etc/logrotate.d/myapp`. It prints the plan and
   changes nothing. Look for
   `rotating pattern: /var/log/myapp/*.log  after 1 days (7 rotations)`.
   Surprise: on the very first run it also says
   `log does not need rotating (log has already been rotated)`, because there is
   no history yet in the **state file** `/var/lib/logrotate/status`, where
   logrotate notes when it last rotated each file.
3. Force a real rotation: `logrotate -f /etc/logrotate.d/myapp`. Result:

```
-rw-r----- 1 root root  0 Dec 21 14:14 app.log
-rw-r----- 1 root root 74 Dec 21 14:14 app.log.1.gz
```

4. `zcat app.log.1.gz` shows the three old order lines. `app.log` still
   exists, empty, so the app keeps writing.
5. Force again after the app has written: the old `.1.gz` moves to `.2.gz`.
   Force again with an empty `app.log`: nothing happens, because of `notifempty`.

### 8. Why the app must reopen its file

A program holds its log file **open**: it keeps a handle to the file itself,
not to the name. If logrotate only renames it, the program keeps writing into
the renamed file. Two fixes:

| Way | What logrotate does | Cost |
|---|---|---|
| `create` + `postrotate` | rename, make a new empty file, then run a reload (for example `systemctl reload nginx` or `kill -HUP`) so the app reopens | the app must support reopening |
| `copytruncate` | copy the file, then empty the original in place | lines written between the copy and the empty step are lost |

### 9. Recipe: "the disk is full, is it logs?"

1. `df -h` to find the full filesystem.
2. `du -xh --max-depth=1 /var/log | sort -h` for the biggest folders.
3. `journalctl --disk-usage` for the journal.
4. Free space now: `journalctl --vacuum-size=...`, or `truncate -s 0` on a
   live text log (never `rm` a file an app holds open).
5. Stop it happening again: `SystemMaxUse=` for the journal, a logrotate config
   for each text log, and an alert on disk usage.

## Do it
Open the lab: answer questions from the journal with filters, write a
logrotate config and force a rotation, and cap the journal's disk use.

## Check yourself
Take the quiz: priorities, journalctl filters, persistent storage and
copytruncate vs create.

## Interview angle
Expect "the disk is full on a server, what do you check?" (often logs and
the journal) and "show me only the errors from nginx in the last hour". Name
exact filters, show you know why rotation needs a reopen, and fix retention so
it does not happen again.
