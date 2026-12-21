---
id: linux-permissions
title: File permissions and ownership
track: linux
level: 1
minutes: 25
prerequisites: [linux-files-dirs, linux-view-edit]
skills: [permission-bits, chmod, chown, umask, special-bits]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Permission denied" is one of the most common errors on a server. A web server
that cannot read its files, an SSH key that is too open, a script that will not
run: all of them are permission problems. You fix them in seconds once you can
read the ten characters that `ls -l` prints.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A file is a room in an office building. Every room
has a **name plate on the door** (the owner), a **team sign** (the group), and
a **guard** who holds three lists of what people may do: one list for the room's
owner, one for the owner's team, and one for every other visitor.

- owner (u) = the person whose name is on the door
- group (g) = the team written on the team sign
- other (o) = every other visitor in the building
- r = may **look** at what is inside (read)
- w = may **change** what is inside: write on the papers, add or throw away papers (write)
- x = may **use** it: run the machine in the room, or for a corridor (directory) **walk through it** (execute)
- chmod = the manager rewrites the guard's lists
- chown = the manager changes the name plate or the team sign
- root = the building manager with a master key: the guard waves them through

The guard asks **one question at a time and stops at the first "yes"**:

```
1. Is your name on the door?      yes -> use the OWNER list only. Stop.
2. Are you on the team sign?      yes -> use the GROUP list only. Stop.
3. Otherwise                           -> use the OTHER list.
```

Ways to write the guard's lists:

```
r = 4      look inside                 (cat, ls on a directory)
w = 2      change inside               (edit, create, delete, rename)
x = 1      use / walk through          (run a program, cd into a directory)
- = 0      not allowed

7 = 4+2+1  rwx   everything
6 = 4+2    rw-   read and change, cannot run
5 = 4+1    r-x   read and run, cannot change
4 = 4      r--   read only
0 = 0      ---   nothing at all

chmod 640 f    owner rw-, group r--, other ---    (set all three lists at once)
chmod u+x f    add x to the owner list only        (others unchanged)
chmod go-w f   remove w from group and other       (owner unchanged)
chmod 2770 d   setgid: new files inside get the directory's team sign
chmod 1777 d   sticky: in a shared room you may only throw away YOUR papers
```

🎬 **What the system does, step by step.** Users: alice (in team `devs`),
bob (not in `devs`). File `report.txt` is owned by alice, group devs.

```
command (who runs it)                      state after it
-----------------------------------------  ---------------------------------------------
echo hi > report.txt        (alice)        report.txt  -rw-r--r--  alice devs   (umask 022: 666-022=644)
chmod 640 report.txt        (alice)        report.txt  -rw-r-----  alice devs
cat report.txt              (bob)          guard: bob not owner -> not in devs -> OTHER list "---"
                                           result: "Permission denied"
cat report.txt              (carol, devs)  guard: carol not owner -> in devs -> GROUP list "r--"
                                           result: prints "hi"
echo more >> report.txt     (carol)        GROUP list has no w -> "Permission denied", file unchanged
chmod 000 report.txt        (alice)        report.txt  ----------  alice devs
cat report.txt              (alice)        guard: alice IS owner -> OWNER list "---" -> stop
                                           result: "Permission denied" (group/other lists never checked)
chmod 600 report.txt        (alice)        report.txt  -rw-------  alice devs
mkdir team; chmod 770 team  (alice)        team/  drwxrwx---  alice devs
cd team                     (bob)          OTHER list on team/ has no x -> "Permission denied"
chmod 2770 team             (alice)        team/  drwxrws---  (s = setgid on)
touch team/plan.txt         (carol)        team/plan.txt  owner carol, group devs (copied from team/)
cat report.txt              (root)         master key: prints "hi" even though mode is 600
```

What if you run `chmod -R 777 /var/www` to "fix" a permission error? Every user
and every program on the server can now change your website's code, and you
still don't know what the real problem was.

## Learn

### 1. Reading the ten characters of `ls -l`

Every file has **one owner** (a user), **one group**, and **three sets of
permissions**: for the owner (u), for the group (g), and for everyone else (o).
Run `ls -l` and read the first column left to right:

```
-rw-r----- 1 alice devs 120 Dec 21 10:00 notes.txt
│└┬┘└┬┘└┬┘   └─┬─┘ └┬─┘
│ u  g  o    owner group
└ type: - file, d directory, l link
```

Step by step for `-rw-r-----`:
1. Character 1 is `-`: a regular file (a `d` would mean directory).
2. Characters 2-4 `rw-`: the owner (alice) may read and write, not run.
3. Characters 5-7 `r--`: members of group devs may only read.
4. Characters 8-10 `---`: everyone else may do nothing.

### 2. What r, w and x mean (files vs directories)

| Letter | On a file | On a directory | Value |
|---|---|---|---|
| r | read the contents | list the names inside | 4 |
| w | change the contents | create, delete, rename inside | 2 |
| x | run it as a program | enter it (`cd`) and reach files inside | 1 |

Two surprises that catch everyone:
- Deleting a file needs **w on the directory**, not on the file. A read-only
  file inside a writable directory can still be deleted.
- To open `/srv/site/index.html` you need **x on every directory on the
  way**: `/`, `/srv`, `/srv/site`. One missing x anywhere and you get
  "Permission denied", even if the file itself is 644. `namei -l <path>` shows
  every step of the path at once.

### 3. Turning letters into numbers (octal)

Add the values in each set to get one digit:

```
rw-  =  4 + 2 + 0  =  6
r--  =  4 + 0 + 0  =  4
---  =  0 + 0 + 0  =  0
rw-r-----  ->  6 4 0  ->  640
```

Common modes worth knowing by heart:

| Mode | Letters | Typical use |
|---|---|---|
| 755 | rwxr-xr-x | directories, programs everyone may run |
| 644 | rw-r--r-- | normal files everyone may read |
| 700 | rwx------ | private directory (e.g. `~/.ssh`) |
| 600 | rw------- | private file (SSH keys, secrets) |
| 640 | rw-r----- | config readable by a service's group |

### 4. How Linux decides, in order

It checks the **owner first**. If you are the owner, only the owner bits count.
If not, and you are in the group, only the group bits count. Otherwise the
"other" bits count. It stops at the first match, so an owner with `---` is
locked out even if "other" has `r`. The root user skips most of these checks,
which is why testing as root proves nothing.

### 5. Changing permissions and ownership

1. Set everything with numbers: `chmod 640 notes.txt`.
2. Add or remove single bits with letters: `chmod u+x run.sh` (owner gets x),
   `chmod go-w file` (group and other lose w), `chmod a+r file` (all get r).
3. Change owner and group: `chown alice:devs notes.txt` (needs root).
   `chown :devs file` changes only the group; so does `chgrp devs file`.
4. Whole trees: `chmod -R` and `chown -R`. Careful: `chmod -R 755` also makes
   every plain file executable. To treat files and directories differently use
   `find dir -type d -exec chmod 755 {} +` and
   `find dir -type f -exec chmod 644 {} +`.
5. Check your work with `stat -c '%A %a %U:%G %n' file`.

### 6. umask: the default for new files

**umask** decides the permissions of new files. New files start from 666 and new
directories from 777, and the umask bits are removed:

```
umask 022:  file 666 - 022 = 644    directory 777 - 022 = 755
umask 077:  file 666 - 077 = 600    directory 777 - 077 = 700
umask 027:  file 666 - 027 = 640    directory 777 - 027 = 750
```

Run `umask` to see yours. Changing it affects only files created afterwards,
never existing ones. Services set their own with `UMask=` in systemd.

### 7. Three special bits

- **setuid** (`4xxx`, shows as `s` in the owner x spot): the program runs as its
  owner. `/usr/bin/passwd` uses it so normal users can change their password.
  Audit them with `find / -perm -4000 -type f 2>/dev/null`.
- **setgid on a directory** (`2xxx`, `s` in the group x spot): new files inherit
  the directory's group. Handy for shared team folders.
- **sticky bit** (`1xxx`, shows as `t`): in a shared folder like `/tmp`, you can
  only delete your own files.

### 8. A debugging recipe for "Permission denied"

1. Who is asking? `id`, or for a service `ps -o user= -p <pid>`.
2. Walk the path: `namei -l /full/path/to/file`.
3. Look at the file: owner, group, mode.
4. Reproduce as that user: `sudo -u www-data cat /path` (or `runuser -u`).
5. Make the smallest fix (a group, one bit, the right owner). Never 777.

## Do it
Open the lab: you will lock down a secrets file, make a script runnable, build a
shared team folder, and prove with a real user that the rules work.

## Check yourself
Take the quiz: reading permission strings, octal math, and what `x` means on a
directory.

## Interview angle
Expect "what does 755 mean?" as a warm-up and a "permission denied" debugging
story as the real test. Interviewers want you to check the whole path (every
parent directory needs `x`), the owner, and the process user, before you reach
for `chmod 777`.
