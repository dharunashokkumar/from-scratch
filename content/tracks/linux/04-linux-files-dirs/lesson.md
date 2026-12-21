---
id: linux-files-dirs
title: "Files and directories: create, copy, move, delete, find"
track: linux
level: 0
minutes: 25
prerequisites: [linux-filesystem-tree]
skills: [touch-mkdir, cp-mv-rm, globbing, links-inodes, find]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Deploys copy files, cleanup jobs delete them, and releases switch a symlink
from the old version to the new one. These few commands run half of all ops
work, and one careless `rm -rf` can take a server down. Learn them well and
learn where the sharp edges are.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The disk is a big **room of numbered lockers**. Each
locker holds the papers (the file's data) plus a **sheet on the door**: size,
owner, dates, and how many index cards point at this locker. A directory is a
**drawer of index cards**. Each card says only two things: a name and a
locker number. A **clerk** (the shell) helps you pull the right cards out of
the drawer before any job starts.

- inode = a locker: its number, plus the sheet on the door (size, owner, dates, link count)
- file name = an index card in a drawer: name -> locker number
- directory = a drawer of index cards (and it can hold smaller drawers)
- `touch` = make a new empty locker with a card, or re-stamp the date on an existing one
- `mkdir` = make a new drawer; `mkdir -p` = also build every missing drawer on the way
- `cp` = photocopy the papers into a new locker with a new card
- `mv` = move or rewrite the card; the locker and its papers stay where they are
- `rm` = tear up a card; when the last card for a locker is torn, the locker is emptied
- `rmdir` = throw away a drawer, but only if it is empty
- glob (`*.log`) = the clerk pulls every card that fits a pattern, then hands the list to the job
- hard link (`ln`) = a second card with the same locker number
- symbolic link (`ln -s`) = a card that says "go and look at card /lab/project"
- `find` = a helper who walks through every drawer and checks each card against your list of rules

The tools and their switches:

```
command          plain meaning                           consequence
---------------  --------------------------------------  ---------------------------------------
cp a b           photocopy a into b                      b is replaced silently if it exists
cp -i a b        photocopy, ask first                    "cp: overwrite 'b'?" before replacing
cp -r d1 d2      copy a whole drawer tree                if d2 already exists you get d2/d1
mv a b           rename (rewrite the card)               b is replaced silently; same locker
rm f             tear up the card                        no recycle bin: gone
rm -i f          tear up, ask first                      asks once per file
rm -r d          tear up a whole drawer tree             everything below d is gone
rm -rf d         same, never ask, hide errors            the most dangerous command on a server
rmdir d          remove an empty drawer                  fails with "Directory not empty" otherwise
ln t n           second card, same locker (hard link)    same data; not for directories
ln -s t n        signpost card (symbolic link)           breaks ("dangles") if t is removed
ln -sfn t n      replace the signpost in one move        how releases switch "current"
```

🎬 **What the shell does, step by step.** The lab inbox `/lab/inbox` holds
`app.log db.log error.log notes.txt todo.txt photo.jpg cache1.tmp cache2.tmp
upload.tmp report.tmp.bak data.bin` (data.bin is 3 MiB). `/lab/archive` holds
`old-backup.tar` (2 MiB) and `small.tar` (100 KiB). You are root in `/lab/inbox`.

```
command                                state after it
-------------------------------------  ---------------------------------------------------------
mkdir -p /lab/sorted/logs /lab/sorted/text
                                       /lab/sorted, /lab/sorted/logs, /lab/sorted/text all exist
mv *.log /lab/sorted/logs/             shell expands first: mv app.log db.log error.log /lab/sorted/logs/
                                       sorted/logs: app.log db.log error.log   inbox: no .log left
mv *.txt /lab/sorted/text/             expands to: mv notes.txt todo.txt /lab/sorted/text/
echo *.tmp                             preview only, deletes nothing: cache1.tmp cache2.tmp upload.tmp
                                       (report.tmp.bak does not END in .tmp, so it is not listed)
rm *.tmp                               cache1.tmp cache2.tmp upload.tmp gone; report.tmp.bak stays
ls -i photo.jpg                        663879 photo.jpg   (locker 663879)
mv photo.jpg holiday-2026.jpg          ls -i: 663879 holiday-2026.jpg  (same locker, new card)
ls                                     data.bin  holiday-2026.jpg  report.tmp.bak
echo "buy milk" > /lab/list.txt        /lab/list.txt -> locker 665009, link count 1
ln /lab/list.txt /lab/list-hard.txt    two cards -> locker 665009, link count 2
rm /lab/list.txt                       one card left, link count 1
cat /lab/list-hard.txt                 prints "buy milk": the data was never deleted
ln -s /lab/project /lab/current        ls -l: /lab/current -> /lab/project
find /lab/inbox /lab/archive -type f -size +1M
   round 1: data.bin         3 MiB     bigger than 1 MiB -> print /lab/inbox/data.bin
   round 2: holiday-2026.jpg 11 bytes  too small -> skip
   round 3: report.tmp.bak   8 bytes   too small -> skip
   round 4: old-backup.tar   2 MiB     bigger than 1 MiB -> print /lab/archive/old-backup.tar
   round 5: small.tar        100 KiB   too small -> skip
   no files left                       find stops; 2 paths printed
```

(`find` walks each folder in the order the disk stores it, so on your machine
the rounds may come in a different order. The answer is the same.)

What if `DIR` is empty when a cleanup script runs `rm -rf $DIR/*`? The shell
turns it into `rm -rf /*` and starts deleting `/bin`, `/etc`, `/home` and every
other top-level folder; `rm`'s built-in guard only protects a bare `/`.

## Learn

### 1. Create files and directories

- `touch file.txt` makes an empty file (or updates the time on an existing one).
- `mkdir logs` makes a directory. `mkdir -p app/src/utils` makes the whole
  chain at once and does not complain if it exists.

What the plain and `-p` forms do, with real output:

```
$ mkdir /lab/a/b/c
mkdir: cannot create directory '/lab/a/b/c': No such file or directory
$ mkdir -p /lab/a/b/c            # makes a, then b, then c. No output = success.
$ mkdir /lab/a
mkdir: cannot create directory '/lab/a': File exists
$ mkdir -p /lab/a                # already there: fine, exit status 0
```

`mkdir -p` also takes many paths in one go:
`mkdir -p /lab/project/src /lab/project/docs /lab/project/tests/unit`.

### 2. Copy, move, delete

| Command | Does | Watch out |
|---|---|---|
| `cp a b` | copy file a to b | overwrites b silently |
| `cp -r dir1 dir2` | copy a directory and everything inside (-r = recursive) | if dir2 exists, you get dir2/dir1 |
| `mv a b` | move, or **rename** (same thing in Linux) | overwrites b silently |
| `rm file` | delete a file | no recycle bin, it is gone |
| `rm -r dir` | delete a directory tree | `rm -rf` never asks |
| `rmdir dir` | delete an empty directory | safe: fails if not empty |

Add `-i` to `cp`, `mv` and `rm` to be asked before overwriting or deleting.
Before any `rm` with a pattern, run `ls` with the same pattern first.

Worked example of the `cp -r` surprise, step by step:

```
$ cp -r /lab/project /lab/project-backup     # backup does not exist yet
$ ls /lab/project-backup
README.md  docs  src  tests                  # a copy, as expected
$ cp -r /lab/project /lab/project-backup     # run it AGAIN
$ ls /lab/project-backup
README.md  docs  project  src  tests         # a copy INSIDE the copy
```

1. First run: the target does not exist, so `cp` creates it as the copy.
2. Second run: the target exists, so `cp` puts the source **inside** it.

The error messages for "wrong tool for a directory":

```
$ cp /lab/project /tmp/x
cp: -r not specified; omitting directory '/lab/project'
$ rm /lab/project
rm: cannot remove '/lab/project': Is a directory
$ rmdir /lab/project/tests
rmdir: failed to remove '/lab/project/tests': Directory not empty
```

### 3. Why `mv` is fast and `cp` is not

`mv` inside one filesystem only rewrites the name card. The data does not
move, so even a 50 GB file "moves" instantly. `ls -i` proves it:

```
$ ls -i photo.jpg
663879 photo.jpg
$ mv photo.jpg holiday.jpg
$ ls -i holiday.jpg
663879 holiday.jpg          # same inode number
$ cp holiday.jpg c.jpg
$ ls -i c.jpg
664434 c.jpg                # new inode: real copy of the data
```

Across two filesystems (two disks), `mv` has to copy the data and then
delete the original, so it becomes as slow as `cp`.

### 4. Globbing: let the shell pick names

**Globbing** lets the shell pick many names with a pattern. The shell
expands it before the command runs:

| Pattern | Matches | Example |
|---|---|---|
| `*` | any characters (not a leading dot) | `*.log` |
| `?` | exactly one character | `file?.txt` -> file1.txt |
| `[abc]`, `[0-9]` | one character from the set | `report[12].pdf` |

`mv *.log logs/` moves every `.log` file. If nothing matches, bash passes the
pattern as plain text and the command errors:

```
$ echo *.pdf
*.pdf
$ mv *.pdf /tmp
mv: cannot stat '*.pdf': No such file or directory
```

Because the shell does the work, `echo` is a perfect preview: `echo *.tmp`
prints exactly the list that `rm *.tmp` would get. Two details:
1. `*` skips hidden names. `echo *` never shows `.hidden`; `echo .*` does.
2. A pattern matches whole names. `*.tmp` means "ends in .tmp", so
   `report.tmp.bak` is safe.

### 5. Inodes and links

A file's data and details (size, owner, where its blocks are) live in an
**inode**, a record with a number. A name in a directory just points to an
inode (`ls -i` shows the numbers). The second column of `ls -l` is the
**link count**: how many names point at that inode.

- **Hard link** (`ln target name`): a second name for the same inode. Delete
  one name, the data stays until the last name is gone. Same filesystem only,
  not for directories (`ln: e: hard link not allowed for directory`).
- **Symbolic link** (symlink, `ln -s target name`): a tiny file that holds a
  path. Works across filesystems and for directories. If the target is
  deleted the link is **broken** (dangling). `ls -l` shows `name -> target`.

```
$ ln todo.txt todo-hard.txt
$ ls -li todo.txt todo-hard.txt
665009 -rw-r--r-- 2 root root 9 Dec 21 14:14 todo-hard.txt
665009 -rw-r--r-- 2 root root 9 Dec 21 14:14 todo.txt
$ ln -s /lab/inbox/notes.txt /lab/n-link
$ rm /lab/inbox/notes.txt
$ cat /lab/n-link
cat: /lab/n-link: No such file or directory
$ ls -l /lab/n-link
lrwxrwxrwx 1 root root 20 Dec 21 14:14 /lab/n-link -> /lab/inbox/notes.txt
```

Same inode, link count 2 for the hard links. The symlink still exists, but it
points at nothing. `readlink /lab/current` prints where a link points;
`readlink -f` follows every link to the final real path.

Releases often use `ln -sfn /opt/app/v2 /opt/app/current` to switch versions
in one step. Why the `-n`? Without it, `ln -sf` follows the old `current`
link into the `v1` directory and creates `/opt/app/v1/v2` there, leaving
`current` still pointing at `v1`. `-n` treats the old link as a plain file and
replaces it.

### 6. find: search a tree and act on it

**find** searches a tree and can act on what it finds:
```
find /var/log -name '*.gz'           by name (quote the pattern!)
find /lab -type f -size +1M          files bigger than 1 MiB
find /tmp -type f -mtime +7          last changed over 7 whole days ago
find . -name '*.tmp' -delete         delete what matched
find . -name '*.sh' -exec chmod +x {} +   run a command on matches
```
`-type f` means regular files, `-type d` directories. Run without `-delete`
first to see what would go.

How `find` thinks, step by step:
1. Start at each folder you named and visit every file and folder below it.
2. For each one, test the rules left to right. If one fails, skip to the next
   file.
3. If all pass, do the action. With no action, the action is `-print`.

Two surprises:
- `-size +1M` counts in whole MiB, rounded up. A 1,500 KiB file counts as 2
  and matches; a file of exactly 1 MiB counts as 1 and does not.
- `-exec chmod +x {} +` puts many file names into one `chmod` run (fast).
  With `\;` instead of `+`, it starts `chmod` once per file.

### 7. A safe cleanup routine

1. Preview: `ls /lab/inbox/*.tmp` or `find /lab -name '*.tmp'`.
2. Read the list. Is anything there you want to keep?
3. Run the same thing with the action: `rm /lab/inbox/*.tmp` or add `-delete`.
4. In scripts, stop on an empty variable: `rm -rf "${DIR:?}"/*` aborts with
   `DIR: parameter null or not set` instead of touching `/`.

## Do it
Open the lab: you will build a project skeleton, sort a messy inbox with
globs, delete only temp files, make a backup copy and a `current` symlink, and
hunt down the big files.

## Check yourself
Take the quiz: cp vs mv, what a glob matches, and hard vs symbolic links.

## Interview angle
Expect "hard link vs soft link" and "how do you find and clean big or old
files safely?" Interviewers like to hear: preview first (`ls`, `find -print`),
then delete, and never `rm -rf` with an unchecked variable.
