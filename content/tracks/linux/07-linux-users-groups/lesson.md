---
id: linux-users-groups
title: Users, groups and sudo
track: linux
level: 1
minutes: 25
prerequisites: [linux-permissions]
skills: [uid-gid, passwd-shadow-group, useradd-usermod, service-users, sudo-sudoers, least-privilege]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every process on a server runs as some user, and that user decides what it can
touch. Adding a teammate, giving a service its own account, letting on-call
restart one service without full root: this is daily admin work, and a classic
interview topic, because one wrong flag can lock someone out or hand out root.

## Picture
![diagram](diagram.d2)

How `sudo` decides:

![sudo](diagram-sudo.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A Linux server is an **office building with ID
badges**. The security system at every door reads only the **badge number**,
never the name printed on it. HR keeps the lists that say which number belongs
to which person and which teams they are in.

- user = a person who works in the building
- UID = the **badge number** (the door system checks only this number)
- user name = the **name printed on the badge** (a label for humans)
- root (UID 0) = the **building owner** with a master key
- /etc/passwd = **HR's staff register**: name, badge number, home team, desk, how they enter
- /etc/shadow = the **locked safe** with everyone's scrambled PIN (only root opens it)
- /etc/group = the **team lists** on the notice board
- primary group = the **home team** printed on the badge (new papers you create get this team)
- supplementary groups = extra **team stickers** on the badge
- useradd = HR **hires** someone and prints a badge; `-m` also gives them a **desk** (home folder)
- usermod -aG = **add one more sticker**; `-G` without `-a` = **peel off all stickers** and put on only the new ones
- service user + nologin shell = a badge for a **machine** (the coffee robot): it works inside, but the front door refuses to let it walk in as a person
- passwd -l = **cancel the PIN**: the badge still exists, the desk stays, but the PIN no longer opens the door
- sudo = the **security desk**: you show your own badge, the guard looks in the rule book and lends you the master key for **one listed job only**, and writes it in the logbook
- /etc/sudoers and /etc/sudoers.d/ = the **rule book** at the security desk
- visudo = the clerk who **checks the spelling** of a new rule before filing it
- su = **borrowing someone else's badge** with their PIN
- group change needs a new login = your badge is printed when you walk in; new stickers appear only on the **next** badge print

Number ranges and common flags:

```
name / flag                   plain meaning                          consequence
----------------------------  -------------------------------------  ----------------------------------------
UID 0                         root, the owner                        skips most permission checks
UID 1-999                     system users (www-data 33, postgres)   for services, nobody logs in
UID 1000+                     human users (ubuntu 1000, sam 1001)    real people, get a home folder
useradd -m                    make the home folder too               without it: no /home/name
useradd -s /bin/bash          set the login shell                    default shell may be /bin/sh
useradd -r                    system account                         UID below 1000, no home made
-s /usr/sbin/nologin          shell that refuses to start            "This account is currently not available."
usermod -aG devs alice        APPEND devs to her groups              old groups kept
usermod -G devs alice         SET her groups to only devs            every other extra group is lost
passwd -l alice               lock the password ("!" in shadow)      password login stops, files kept
NOPASSWD:                     sudo rule needs no password            handy for one safe command only
```

🎬 **What the system does, step by step.** The lab starts with group `ops`
and user `sam` (in ops), and `olduser`. The image already has user `ubuntu`
with UID 1000, so new numbers start after it.

```
command (as root)                            state after it
-------------------------------------------  ---------------------------------------------------------
groupadd ops; useradd -m -s /bin/bash        /etc/passwd  sam:x:1001:1002::/home/sam:/bin/bash
   -G ops sam                    (setup)     /etc/group   ops:x:1001:sam   sam:x:1002:
id sam                                       uid=1001(sam) gid=1002(sam) groups=1002(sam),1001(ops)
useradd -m -s /bin/bash maya                 maya:x:1003:1004::/home/maya:/bin/bash
                                             /home/maya  drwxr-x---  maya maya
groupadd deploy                              /etc/group   deploy:x:1005:
usermod -aG deploy sam                       deploy:x:1005:sam   id sam -> groups sam,ops,deploy
usermod -G deploy sam      (the mistake)     ops:x:1001:          id sam -> groups sam,deploy  (ops LOST)
usermod -aG ops sam        (the repair)      ops:x:1001:sam       id sam -> groups sam,ops,deploy
useradd -r -s /usr/sbin/nologin appsvc       appsvc:x:999:999::/home/appsvc:/usr/sbin/nologin
                                             (UID 999 = first free system number; no home folder made)
su appsvc                                    "This account is currently not available."  exit code 1
echo 'sam ALL=(root) NOPASSWD: /usr/bin/      /tmp/sam-nginx holds the one rule
   systemctl restart nginx' > /tmp/sam-nginx
visudo -cf /tmp/sam-nginx                    "/tmp/sam-nginx: parsed OK"
install -m 0440 -o root -g root              /etc/sudoers.d/sam-nginx  -r--r-----  root root
   /tmp/sam-nginx /etc/sudoers.d/sam-nginx
sudo -l -U sam                               (root) NOPASSWD: /usr/bin/systemctl restart nginx
sudo systemctl restart nginx       (sam)     rule matches, no password asked, runs as root, logged
sudo cat /etc/shadow               (sam)     no rule matches: asks sam's password, then
                                             "Sorry, user sam is not allowed to execute
                                              '/usr/bin/cat /etc/shadow' as root on <host>."
passwd -S olduser                            olduser P 2026-12-21 0 99999 7 -1    (P = usable password)
passwd -l olduser                            /etc/shadow hash now starts with "!"  olduser:!$y$j9T$...
passwd -S olduser                            olduser L 2026-12-21 0 99999 7 -1    (L = locked)
```

What if you type `usermod -G deploy sam` and forget the `a`? sam is silently
removed from `ops` (and `docker`, `sudo`, anything else he had). Nothing warns
you. He finds out on his next login when a command says "Permission denied".

## Learn

### 1. A user is a number

To the kernel a user is just a number, the **UID** (user ID). A group is a
number too, the **GID** (group ID). Names like `alice` are only labels kept in
text files. Every process carries a UID, and the permission checks from the
last lesson compare that number with the file's owner number.

| Who | UID | Notes |
|---|---|---|
| root | 0 | The superuser. Skips most permission checks. |
| system users | 1-999 | For services (`www-data`, `postgres`). No human logs in. |
| human users | 1000+ | Real people. On Ubuntu `UID_MIN` is 1000 in `/etc/login.defs`. |

### 2. The three account files, field by field

Three plain-text files hold the accounts:

```
/etc/passwd  alice:x:1001:1001:Alice:/home/alice:/bin/bash
             name :pw:UID :GID :comment:home      :shell
/etc/shadow  alice:$y$j9T...:20443:0:99999:7:::   (password hash, root-only)
/etc/group   devs:x:1002:alice,bob                (group: members)
```

Walk through sam's real line from the lab, `sam:x:1001:1002::/home/sam:/bin/bash`:
1. `sam`: the user name.
2. `x`: "the password is in /etc/shadow". `/etc/passwd` must stay readable by
   everyone (programs like `ls` use it to turn numbers into names), so the
   hash lives elsewhere.
3. `1001`: the UID.
4. `1002`: the primary GID (group `sam`).
5. empty: the comment (often the full name).
6. `/home/sam`: the home folder.
7. `/bin/bash`: the program started when sam logs in.

In `/etc/shadow` the second field is the password **hash** (a one-way
scramble; `$y$` means yescrypt). `!` or `*` there means "no password login".
The third field counts days since 1 Jan 1970: `20808` is 2026-12-21, the day
the password was last changed. Look up entries safely with
`getent passwd sam` and `getent group ops`.

### 3. Primary and supplementary groups

Each user has one **primary group** (the GID in `/etc/passwd`, used for new
files) and any number of **supplementary groups** (listed in `/etc/group`).
`id sam` prints all of them:

```
$ id sam
uid=1001(sam) gid=1002(sam) groups=1002(sam),1001(ops)
```

Read it as: badge 1001, home team `sam` (1002), extra team `ops` (1001).
`useradd` on Ubuntu makes a private group with the same name for each new
user; that is why sam's primary group is `sam`, not `ops`. `id -nG sam` prints
only the names: `sam ops`.

### 4. Creating users

| Task | Command |
|---|---|
| New human user | `useradd -m -s /bin/bash alice` (`-m` makes the home folder) |
| Set a password | `passwd alice` |
| New group | `groupadd devs` |
| Add to a group | `usermod -aG devs alice` |
| Service user | `useradd -r -s /usr/sbin/nologin appsvc` |
| Lock an account | `passwd -l alice` (`usermod -L` does the same) |

What `useradd -m -s /bin/bash maya` does, step by step:
1. Picks the next free UID at or above 1000 (1003 in the lab).
2. Creates group `maya` with the next free GID (1004).
3. Adds lines to `/etc/passwd`, `/etc/shadow` (password `!`: none set yet)
   and `/etc/group`.
4. Creates `/home/maya`, copies the starter files from `/etc/skel` into it,
   and makes maya its owner (`drwxr-x---` on Ubuntu 24.04).

Ubuntu also has `adduser`, a friendly wrapper that asks questions. In scripts
and interviews, `useradd` with explicit flags is clearer.

### 5. Changing groups without breaking them

`usermod -aG deploy sam` **appends** `deploy` to sam's list. The `-a` is the
whole story.

**The classic mistake:** `usermod -G devs alice` without `-a` *replaces* all of
alice's supplementary groups with just `devs`. She silently loses `docker`,
`sudo` or whatever else she had. Always use `-aG` (append).

To remove one group only: `gpasswd -d sam deploy`.

Group changes apply to **new** logins only. A running shell keeps its old groups
until the user logs in again (or runs `newgrp`). So "I added him to docker and
it still says permission denied" usually means "he has not logged in again".

### 6. Service accounts

Services should never run as root or as a person. Give each one its own
account:

```
$ useradd -r -s /usr/sbin/nologin appsvc
$ getent passwd appsvc
appsvc:x:999:999::/home/appsvc:/usr/sbin/nologin
$ su appsvc
This account is currently not available.
```

1. `-r` picks a system UID (below 1000; the first free one counts down from 999)
   and does not create the home folder, even though one is listed.
2. A **nologin shell** (`/usr/sbin/nologin`) refuses interactive logins. Even
   if someone learns the password, they get no shell.
3. If the service is hacked, the attacker gets only what `appsvc` can touch.

### 7. Passwords and locking

1. `passwd alice` sets a password (root can set anyone's).
2. `passwd -S alice` shows the status: `P` usable password, `L` locked, `NP` no
   password.
3. `passwd -l alice` puts `!` in front of the hash, so no typed password can
   ever match it. The account, its files and its UID stay. `passwd -u` unlocks.

Surprise: a locked password does **not** stop SSH key logins, because key
logins never check the password. To block an account completely, also expire
it (`usermod -e 1 alice`) or give it the nologin shell.

### 8. sudo: one command as another user

**sudo** runs one command as another user (root by default) after checking
rules in `/etc/sudoers` and the drop-in files in `/etc/sudoers.d/`. Each run
is logged (on Ubuntu in `/var/log/auth.log` and the journal). Rule format:

```
sam   ALL=(root)  NOPASSWD: /usr/bin/systemctl restart nginx
who   host=(as whom)  options: exact command allowed
```

How sudo decides when sam types `sudo systemctl restart nginx`:
1. It finds the full path of the command: `/usr/bin/systemctl`.
2. It reads the rules and looks for one that matches sam (or a group of his,
   written `%ops`), this host, the target user root and this exact command
   with these exact arguments.
3. Match with `NOPASSWD:` runs it at once. Match without it asks for **sam's
   own** password first.
4. No match: it still asks for the password, then refuses with
   "Sorry, user sam is not allowed to execute ...". The attempt is logged.

`sudo -l` lists your own rules; root can check anyone with `sudo -l -U sam`.

### 9. Editing sudo rules safely

Never edit sudoers with a plain editor. A typo can break sudo for everyone.
Use `visudo` (or `visudo -f /etc/sudoers.d/name`), which checks syntax before it
saves. Check a file with `visudo -cf FILE`. Drop-in files must be mode `0440`,
and their names must not contain a dot.

A missing colon after `NOPASSWD` is caught like this:

```
$ visudo -cf /tmp/bad
/tmp/bad:1:43: syntax error
sam ALL=(root) NOPASSWD /usr/bin/systemctl
                                          ^
```

Safe workflow: write the rule into a temp file, `visudo -cf` it, then
`install -m 0440 -o root -g root` it into `/etc/sudoers.d/`, then confirm with
`sudo -l -U sam`. Keep a root shell open in another window until you have
tested it.

### 10. su vs sudo, and least privilege

**su vs sudo:** `su - bob` starts a shell as bob and needs *bob's* password.
`sudo cmd` needs *your* password and only does what the rules allow, with a log.
That is why servers use sudo and often lock the root password.

**Least privilege:** give each person and service the smallest access that
works. A rule for one exact command beats membership in the `sudo` group,
which on Ubuntu means "may run anything as root".

## Do it
Open the lab: read UIDs with `id`, create a user and a group, fix group
membership without breaking it, make a service account, write a one-command
sudo rule, and lock an old account.

## Check yourself
Take the quiz: passwd fields, UID ranges, the `-G` without `-a` trap, and sudo
rules.

## Interview angle
Expect "how do you give a developer access to restart one service?" and "a user
lost access to docker after you added them to a group, why?". Answer with least
privilege: a narrow sudoers drop-in checked with `visudo`, `usermod -aG`, and a
nologin service account, never "just add them to sudo".
