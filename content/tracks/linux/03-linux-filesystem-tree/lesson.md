---
id: linux-filesystem-tree
title: The filesystem tree and paths
track: linux
level: 0
minutes: 20
prerequisites: [linux-terminal-basics]
skills: [fhs, absolute-relative-paths, navigation, hidden-files]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Where is the nginx config?", "where do the logs go?", "why did my script
write the file somewhere else?" On a server you spend half your time finding
things. Once you know the standard layout and how paths work, you can walk
onto any Linux box and know where to look.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The filesystem is **one city** where every road
starts at a single **central square** called `/`. Roads split into smaller
roads, which split again, until you reach a **house** (a file). The city has a
**zoning plan** that says which district holds what: rule books in one
district, diaries in another, homes in a third. You are always standing on
some road, and a **"you are here" sign** tells you which.

- `/` (root directory) = the central square: every road starts here
- directory = a road (the Linux word for folder); a road can hold houses and smaller roads
- file = a house at the end of a road
- path = directions to a place, roads joined by `/`
- absolute path (`/var/log/syslog`) = the full address, starting from the square: works from anywhere
- relative path (`log/syslog`) = directions from where you stand: "go into log, then syslog"
- current directory = the road you are standing on now
- `pwd` = read the "you are here" sign
- `cd` = walk to another road
- `ls` = look around at what is on this road; `ls -a` = also look behind the curtains
- hidden file (`.key`, `.bashrc`) = a house behind a curtain: there, just not shown by plain `ls`
- `realpath` = ask the city office to write the clean full address
- `find` = send a search party down every road below a point
- FHS = the zoning plan: `/etc` rule books (config), `/var/log` diaries (logs), `/home` houses of people, `/root` the admin's house, `/tmp` a public bench cleared now and then

Short names you can use in directions (standing on `/lab/maze/north/cave`):

```
you write       plain meaning                        lands on
--------------  -----------------------------------  ---------------------------------
/lab/maze       full address from the square          /lab/maze (from anywhere)
deep            relative: a road inside where I am     /lab/maze/north/cave/deep
.               here                                   /lab/maze/north/cave
..              one road back (the parent)             /lab/maze/north
../..           two roads back                         /lab/maze
../river        one back, then into river              /lab/maze/north/river
~               my home (root's home)                  /root    (NOT /)
-               (cd only) the road I was on before     whatever $OLDPWD says, and cd prints it
.key            name starts with a dot: hidden         plain ls skips it, ls -a shows it
```

🎬 **What the shell does, step by step.** The lab maze: `/lab/maze` has
`north/cave/deep`, `north/river`, `south/forest`, `south/desert/oasis`
(with `treasure.txt`), `east/castle/tower` and `west/village` (with
`sign.txt` and a hidden `.key`). You are root.

```
you type                            current dir (PWD) after it      OLDPWD after it          printed
----------------------------------  ------------------------------  -----------------------  ------------------------------
cd /lab/maze/north/cave             /lab/maze/north/cave            (where you started)
pwd                                 /lab/maze/north/cave            unchanged                /lab/maze/north/cave
cd ..                               /lab/maze/north                 /lab/maze/north/cave
cd ../south/desert                  /lab/maze/south/desert          /lab/maze/north
cd -                                /lab/maze/north                 /lab/maze/south/desert   /lab/maze/north
cd cave/../../south/desert/oasis    /lab/maze/south/desert/oasis    /lab/maze/north
cat treasure.txt                    unchanged                       unchanged                you found the treasure
cd /lab/maze/west/village           /lab/maze/west/village          /lab/maze/south/desert/oasis
ls                                  unchanged                       unchanged                sign.txt
ls -a                               unchanged                       unchanged                .  ..  .key  sign.txt
cd /nope                            unchanged (cd failed)           unchanged                cd: /nope: No such file or directory
cd                                  /root                           /lab/maze/west/village
```

How `realpath /lab/maze/north/../south/./forest/..` cleans a messy path, one
piece at a time:

```
round  piece    rule                         position after it
-----  -------  ---------------------------  ----------------------
start  /        start at the square          /
1      lab      go into lab                  /lab
2      maze     go into maze                 /lab/maze
3      north    go into north                /lab/maze/north
4      ..       one road back                /lab/maze
5      south    go into south                /lab/maze/south
6      .        stay here                    /lab/maze/south
7      forest   go into forest               /lab/maze/south/forest
8      ..       one road back                /lab/maze/south
9      (none)   no pieces left -> stop       answer: /lab/maze/south
```

What if a cron job runs a script that writes to `log/out.txt` (a relative
path)? Cron starts the job in the user's home (`/root`), not in the folder you
tested from, so the file lands in `/root/log/out.txt`, or the job fails with
`No such file or directory`.

## Learn

### 1. One tree, one root

Windows has drives (`C:`, `D:`). Linux has **one tree** that starts at the
**root directory**, written `/`. Every file, every disk, even devices, hang
somewhere under it. (A **directory** is the Linux word for folder.)

A second disk does not get a letter. It is **mounted** (attached) onto an
empty directory, say `/mnt/data`, and from then on its files simply appear
under that path. You will meet mounting in a later lesson; for now, just know
that "which disk is this on?" is a separate question from "where is it in the
tree?".

Here is the top of the tree in our lab, from `ls /`:

```
bin  boot  dev  etc  home  lab  lib  lib64  media  mnt  opt
proc  root  run  sbin  srv  sys  tmp  usr  var
```

(`lab` is ours; the rest is standard.)

### 2. The standard layout (FHS)

The **FHS** (Filesystem Hierarchy Standard) says what goes where:

| Path | What lives there |
|---|---|
| `/etc` | system config files (text): `/etc/ssh/sshd_config`, `/etc/hosts` |
| `/var` | data that changes: logs in `/var/log`, caches, databases |
| `/home` | one folder per normal user: `/home/alice` |
| `/root` | the root user's home (not `/`!) |
| `/tmp` | temporary files, may be wiped on reboot |
| `/usr` | installed programs and libraries: `/usr/bin`, `/usr/lib` |
| `/bin`, `/sbin` | basic commands (on Ubuntu, links into `/usr`) |
| `/opt` | add-on software installed as one bundle |
| `/srv` | data a server publishes, e.g. websites |
| `/proc` | live info about processes and the kernel (not on disk) |
| `/dev` | devices as files: disks `/dev/sda`, `/dev/null` |

A few more you will see:

| Path | What lives there |
|---|---|
| `/boot` | the kernel file and what the machine needs to start |
| `/mnt`, `/media` | where extra disks and USB sticks get mounted |
| `/run` | small files about the running system (PID files, sockets), wiped at boot |
| `/sys` | another live kernel view, for devices and settings |

On Ubuntu, `/bin` is not a real folder any more. `ls -ld /bin` shows
`lrwxrwxrwx ... /bin -> usr/bin`: a link (a signpost) to `/usr/bin`.

A quick map for daily work:
1. "Where is the config?" -> `/etc/<program>/`, e.g. `/etc/nginx/`.
2. "Where are the logs?" -> `/var/log/`, e.g. `/var/log/nginx/`.
3. "Where is the program itself?" -> `/usr/bin/` (find it with `which`).
4. "Where does the website live?" -> often `/var/www/` or `/srv/`.

### 3. Paths: absolute and relative

**Paths** name a spot in the tree.
- An **absolute path** starts with `/` and works from anywhere:
  `/var/log/syslog`.
- A **relative path** has no leading `/` and starts from your **current
  directory** (where your shell is now): `log/syslog` means "the `log` folder
  inside where I am".

How the system reads a path, step by step:
1. Look at the first character. `/` means "start at the root". Anything else
   means "start at the current directory".
2. Cut the rest at each `/` into pieces.
3. Walk the pieces left to right: a name means "go into it", `.` means "stay",
   `..` means "go up one".
4. If any piece does not exist, stop with `No such file or directory`.

So the same relative path means different places from different folders.
`south/forest` works from `/lab/maze`, but from `/lab/maze/north/cave` it
points to `/lab/maze/north/cave/south/forest`, which does not exist.

### 4. Special names

| Name | Means |
|---|---|
| `.` | this directory |
| `..` | the parent directory (one level up) |
| `~` | your home directory (`/root` for root) |
| `-` | with `cd`: the directory you were in before |

```
you are in /var/log
  cd ..          -> /var
  cd ../../etc   -> /etc
  cd ./nginx     -> /var/log/nginx
```

`..` at the very top stays at the top: `cd /..` leaves you in `/`.

### 5. Moving around

- `pwd` prints where you are (print working directory).
- `cd path` moves you. `cd` alone goes home. `cd -` goes back to the previous
  folder and prints its name.
- The shell keeps your place in two variables: `$PWD` (here) and `$OLDPWD`
  (before). `cd -` simply swaps them.

Real session from the lab maze:

```
$ cd /lab/maze/north/cave
$ pwd
/lab/maze/north/cave
$ cd ../../south/desert/oasis
$ pwd
/lab/maze/south/desert/oasis
$ cd /nope
bash: cd: /nope: No such file or directory
```

### 6. Listing, and hidden files

- `ls` lists a directory. `ls -l` long form (size, owner, date),
  `ls -a` also shows **hidden files**: names that start with a dot, like
  `.bashrc`. They are normal files, just hidden from plain `ls` to reduce
  clutter. `ls -la` combines both.

```
$ ls /lab/maze/west/village
sign.txt
$ ls -la /lab/maze/west/village
total 16
drwxr-xr-x 2 root root 4096 Dec 21 14:14 .
drwxr-xr-x 3 root root 4096 Dec 21 14:14 ..
-rw-r--r-- 1 root root   10 Dec 21 14:14 .key
-rw-r--r-- 1 root root   23 Dec 21 14:14 sign.txt
```

Notice `.` and `..` in the list: every directory really contains these two
entries. That is why `cd ..` works everywhere.

### 7. Finding things

- `realpath somepath` prints the absolute path, with `.` and `..` cleaned up.
- `find /path -name 'file'` searches a whole subtree by name.

```
$ find /lab/maze -name treasure.txt
/lab/maze/south/desert/oasis/treasure.txt
$ find /lab/maze -name '*.txt'
/lab/maze/west/village/sign.txt
/lab/maze/south/desert/oasis/treasure.txt
$ realpath /lab/maze/north/../south/./forest/..
/lab/maze/south
```

Quote the pattern (`'*.txt'`) so the shell passes it to `find` untouched.
`find` prints absolute paths when you give it an absolute starting point, so
its output can go straight into a file.

### 8. Two surprises

- **`~` is not `/`.** Root's home is `/root`. The `/` directory is the top of
  the whole tree. Also, the shell expands `~` only when it is unquoted:
  `echo '~'` prints a plain `~`.
- **Scripts do not run "from here".** Cron jobs and services start in another
  current directory (often the user's home or `/`). A relative path in a
  script then points somewhere else. Use absolute paths in automation.

## Do it
Open the lab: you will explore a maze of directories, find a treasure file,
write a relative path that the checker follows, dig out a hidden key, and
name the standard places for config and logs.

## Check yourself
Take the quiz: absolute vs relative, what `..` and `~` mean, and which FHS
directory holds what.

## Interview angle
Expect "where are config files and logs?" and "what is the difference
between absolute and relative paths?" The real-world trap: a cron job or
service runs with a different current directory than your shell, so relative
paths in scripts break. Use absolute paths in automation.
