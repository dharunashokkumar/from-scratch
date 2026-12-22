---
id: git-history-diff
title: "Read the history: log, show and diff"
track: git
level: 0
minutes: 25
prerequisites: [git-three-areas]
skills: [git-log, git-show, git-diff, git-blame, history-search]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
On your first day in a team you will read far more history than you write. "Who
changed this price, and why?" is a normal question at work. Git can answer it
in seconds if you can read a log and a diff. Reviews on GitHub use the same
diff format.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The tea shop keeps a **register**, a thick book.
Every change gets a new page: date, signature, one line why. The old pages stay
as they are.

- commit = one page of the register
- `git log` = turning the pages from the newest to the oldest
- HEAD = the bookmark on the page you are on
- `HEAD~1` = the page one before the bookmark, `HEAD~2` = two before it
- `git show` = opening one page and reading what changed that day
- `git diff` = holding two pages next to each other
- minus line = a line crossed out in red
- plus line = a line written in green
- `git blame` = the small signature in the margin of each line

Which question needs which command:

```
question                                command                         it compares
--------------------------------------  ------------------------------  -------------------------
what did I edit and not stage yet?      git diff                        folder with staging area
what will the next commit contain?      git diff --staged               staging area with HEAD
everything since the last commit?       git diff HEAD                   folder with HEAD
what did one commit do?                 git show 3dfc5fb                a commit with its parent
what changed between two commits?       git diff HEAD~2 HEAD            two commits
```

🎬 **What Git does, step by step.** Four pages exist: `fac7427` (tea 10, coffee
20), `d955c81` (opening hours), `3dfc5fb` (samosa), `bbbc2fd` (tea 12). Git
builds the answer of `git blame menu.txt`, one line at a time.

```
line of menu.txt   Git walks back                                    result
-----------------  ------------------------------------------------  -----------------
tea 12             bbbc2fd changed this line -> stop                 Anu, bbbc2fd
coffee 20          bbbc2fd no, 3dfc5fb no, d955c81 no, fac7427 yes   Ravi, fac7427
samosa 15          bbbc2fd no, 3dfc5fb added it -> stop              Ravi, 3dfc5fb
(no line left)     finished                                          three lines printed
```

If you read a diff backwards, you will tell your team that tea became cheaper:
minus is the old line, plus is the new one.

## Learn

### 1. git log and its useful options

```
$ git log --oneline
bbbc2fd Raise tea price, milk costs more
3dfc5fb Add samosa
d955c81 Add opening hours
fac7427 Add menu with tea and coffee
$ git log --oneline --stat -2
bbbc2fd Raise tea price, milk costs more
 menu.txt | 2 +-
 1 file changed, 1 insertion(+), 1 deletion(-)
3dfc5fb Add samosa
 menu.txt | 1 +
 1 file changed, 1 insertion(+)
```

- `--oneline`: one line per commit.
- `-2`: only the two newest commits.
- `--stat`: which files changed, and how much.
- `-p`: the full change of each commit.

You can combine them. A replaced line counts as one insertion and one deletion,
because Git compares line by line. If the output opens in a viewer, `q` leaves.

### 2. Names for a commit

Many commands need to know which commit you mean. You have several ways to say
it:

- The full hash, 40 letters and digits in most projects.
- The short hash, `3dfc5fb`. The first letters are enough while no other
  object in the project starts the same way.
- `HEAD`: the commit you are on.
- `HEAD~1`: its parent, one step back. `HEAD~3` is three steps back.
- A branch name such as `main`: the newest commit of that branch.

The **parent** is the commit that came just before. In our shop, `HEAD~1` is
`3dfc5fb` today. After the next commit, `HEAD~1` will be `bbbc2fd`. So `HEAD~1`
moves with you, while a hash keeps naming the same commit. For a note to a
teammate, use the hash.

### 3. git show: one commit

```
$ git show HEAD
commit bbbc2fdbf740941740ba0c0fd6356e0aa0d60e24
Author: Anu Das <anu@example.com>
Date:   Tue Dec 1 10:20:00 2026 +0530

    Raise tea price, milk costs more

diff --git a/menu.txt b/menu.txt
index 705ff37..8a49c96 100644
--- a/menu.txt
+++ b/menu.txt
@@ -1,3 +1,3 @@
-tea 10
+tea 12
 coffee 20
 samosa 15
```

The top says who, when and why. The bottom, the **diff**, says what. `git show`
can also print a whole file as it was at a commit. Write the commit, a colon
and the file name:

```
$ git show HEAD~2:hours.txt
Open 8 to 20
```

This only prints. Your own files do not change.

### 4. Read a diff line by line

Take the diff above:

- `--- a/menu.txt` is the old version, `+++ b/menu.txt` the new one.
- `@@ -1,3 +1,3 @@` starts a **hunk**, one changed piece. It says: in the old
  file this piece starts at line 1 and is 3 lines long, and the same for the
  new file.
- A line with `-` was in the old version only.
- A line with `+` is in the new version only.
- A line that starts with a space did not change. It is there so you can see
  where you are.

A changed line appears twice, as `-tea 10` and `+tea 12`. Git has no "edited"
mark. On GitHub the same signs come with red and green colours.

The line `index 705ff37..8a49c96` holds internal names of the two file
versions. You can skip it.

### 5. Three diffs for work in progress

```
$ echo "juice 30" >> menu.txt
$ git add menu.txt
$ git diff
$ git diff --staged
diff --git a/menu.txt b/menu.txt
index 8a49c96..f7cbbd2 100644
--- a/menu.txt
+++ b/menu.txt
@@ -1,3 +1,4 @@
 tea 12
 coffee 20
 samosa 15
+juice 30
```

Plain `git diff` printed nothing, although there is a change. It compares the
folder with the staging area, and after `git add` those two are equal. This
surprises many beginners.

- `git diff`: what I have not staged yet.
- `git diff --staged`: what the next commit will contain. `--cached` is an
  older name for the same option.
- `git diff HEAD`: both together.

Read `git diff --staged` before each commit. It catches forgotten test lines
and passwords. New files that were never added do not appear in `git diff`,
only in `git status`.

### 6. Compare two commits

```
$ git diff HEAD~2 HEAD
diff --git a/menu.txt b/menu.txt
index eaaf4e4..8a49c96 100644
--- a/menu.txt
+++ b/menu.txt
@@ -1,2 +1,3 @@
-tea 10
+tea 12
 coffee 20
+samosa 15
```

Old first, new second. If you swap the two names, plus and minus swap too. You
see the total result of both commits, not each step. To look at one file only,
put two dashes and its name at the end: `git diff HEAD~3 HEAD -- menu.txt`. The
two dashes tell Git that only file names follow.

For a first look at a big change, add `--stat`: `git diff --stat HEAD~2 HEAD`
lists the changed files with a count of lines, and you can then open the files
that matter. Branch names work in the same places as hashes, because a branch
name also means a commit.

### 7. Search the history

```
$ git log --oneline -- hours.txt
d955c81 Add opening hours
$ git log --oneline --author=Anu
bbbc2fd Raise tea price, milk costs more
d955c81 Add opening hours
$ git log --oneline -S "samosa"
3dfc5fb Add samosa
$ git blame menu.txt
bbbc2fdb (Anu Das    2026-12-01 10:20:00 +0530 1) tea 12
^fac7427 (Ravi Kumar 2026-12-01 10:05:00 +0530 2) coffee 20
3dfc5fb5 (Ravi Kumar 2026-12-01 10:15:00 +0530 3) samosa 15
```

`-S "samosa"` finds commits that added or removed that text. `git blame` shows
the last commit that touched each line; `^` marks the very first commit. Blame
tells you who to ask, not who is guilty: the last person may only have fixed
the spacing. Open the commit with `git show` and read the reason.

## Do it
Open the lab. A small salary program got a wrong number some commits ago. Find
the commit, its author and the old value, only by reading the history.

## Check yourself
Take the quiz: which diff compares what, how to read plus and minus, and how to
name a commit.

## Interview angle
"How do you find out who changed a line, and why?" Say: `git blame` for the
line, then `git show` with that hash for the message and the full change. Add
`git log -S` for a line that no longer exists, because blame shows only lines
that are still there.
