---
id: git-three-areas
title: "The three areas: folder, staging area, repository"
track: git
level: 0
minutes: 25
prerequisites: [git-first-commit]
skills: [working-tree, staging-area, git-status, partial-commits]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Most confusion about Git comes from one hidden fact: a file can exist in three
versions at once. Once you see the three places, `git status` reads like plain
English, and every undo command in lesson 5 becomes easy. Interviewers ask for
the three areas by name.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You work in an office with a **desk**, an **open
envelope** and a **shelf** of sealed envelopes. You write on pages at the desk.
When a page is good, you put a **photocopy** of it into the open envelope. When
the envelope is right, you seal it, sign it and put it on the shelf.

- working tree = the desk (your real files, the ones you edit)
- staging area = the open envelope (the version chosen for the next commit; its older name is "index")
- repository = the shelf (all sealed envelopes, that is all commits)
- `git add` = put a photocopy of the page into the envelope
- `git commit` = seal the envelope, sign it, put it on the shelf
- `git restore --staged` = swap the photocopy for the one from the last sealed envelope
- HEAD = a sticky note on the envelope you sealed last
- `git status` = compare desk, envelope and shelf

The short status has two columns of letters:

```
git status -s   left: envelope       right: desk         plain meaning
--------------  -------------------  ------------------  -----------------------------
 M menu.txt     same as last commit  edited              edited, not staged
M  menu.txt     new version inside   same as envelope    staged, ready to commit
MM menu.txt     new version inside   edited again        staged, then edited again
A  offers.txt   a new file inside    same as envelope    new file, staged
?? todo.txt     not inside           exists              untracked
```

🎬 **What Git does, step by step.** The number is how many lines `menu.txt`
has in each place.

```
Ravi types                       desk   envelope  shelf (HEAD)   status -s
-------------------------------  -----  --------  -------------  ------------
(start)                          2      2         2              (empty)
echo "samosa 15" >> menu.txt     3      2         2               M menu.txt
git add menu.txt                 3      3         2              M  menu.txt
echo "juice 30" >> menu.txt      4      3         2              MM menu.txt
git commit -m "Add samosa"       4      3         3               M menu.txt
git add menu.txt                 4      4         3              M  menu.txt
git restore --staged menu.txt    4      3         3               M menu.txt
git commit -am "Add juice"       4      4         4              (empty)
```

If Ravi believes that commit saves what is on the desk, he will look for the
juice line in the commit "Add samosa" and not find it.

## Learn

### 1. Three places for one file

- **Working tree**: the files in your folder. Your editor changes these.
- **Staging area**: the version of each file that the next commit will use.
- **Repository**: the commits, stored inside `.git`.

**HEAD** is Git's name for "the commit I am on now". Right after a commit it is
that new commit.

When all three hold the same version, Git says the tree is **clean**:

```
$ git status
On branch main
nothing to commit, working tree clean
```

Why the extra step in the middle? Because you often edit more than you want to
save together. The staging area lets you build a commit on purpose, file by
file. Some other tools save every changed file at once.

### 2. Move a change through the areas

```
$ echo "samosa 15" >> menu.txt
$ git status
On branch main
Changes not staged for commit:
  (use "git add <file>..." to update what will be committed)
  (use "git restore <file>..." to discard changes in working directory)
	modified:   menu.txt

no changes added to commit (use "git add" and/or "git commit -a")
$ git add menu.txt
$ git status
On branch main
Changes to be committed:
  (use "git restore --staged <file>..." to unstage)
	modified:   menu.txt
```

First the change is only on the desk. After `git add` it is in the envelope
too. The two headings are the whole idea: "not staged for commit" compares the
desk with the envelope, and "to be committed" compares the envelope with the
shelf.

### 3. One file, three versions

Ravi edits the file again after `git add`:

```
$ echo "juice 30" >> menu.txt
$ git status -s
MM menu.txt
$ git show HEAD:menu.txt
tea 10
coffee 20
$ git show :menu.txt
tea 10
coffee 20
samosa 15
$ cat menu.txt
tea 10
coffee 20
samosa 15
juice 30
```

`git show HEAD:menu.txt` prints the version in the last commit. With nothing
before the colon you get the staged version. `cat` prints the real file.

So `git add` does not mean "watch this file". It copies the version of this
moment. If you edit after `add`, add again, or the new edit stays out:

```
$ git commit -m "Add samosa"
[main 31775e5] Add samosa
 1 file changed, 1 insertion(+)
$ git status -s
 M menu.txt
```

The juice line is safe in the file, but it is not in the commit.

### 4. Take a file out of the envelope

You staged too early? Nothing is lost:

```
$ git add menu.txt
$ git restore --staged menu.txt
$ git status -s
 M menu.txt
$ cat menu.txt
tea 10
coffee 20
samosa 15
juice 30
```

`git restore --staged` puts the version from HEAD back into the staging area.
Your file on the desk keeps its edits. In older guides and in interviews you
will hear `git reset HEAD menu.txt`. It does the same job.

A dot instead of a name, `git restore --staged .`, empties the envelope of all
changes below the current folder. In a new repository without any commit there
is no HEAD to copy from, so Git suggests `git rm --cached menu.txt` there. That
one also leaves the file on your desk.

Take care with the shorter command `git restore menu.txt`, without `--staged`.
That one overwrites the file on the desk. Lesson 5 covers it.

### 5. Two ideas, two commits

Ravi changed the opening hours and also added vada. He made a private note
too. These are two ideas, so he makes two commits:

```
$ git status -s
 M hours.txt
 M menu.txt
?? todo.txt
$ git add hours.txt
$ git commit -m "Open one hour earlier"
[main 669c459] Open one hour earlier
 1 file changed, 1 insertion(+), 1 deletion(-)
$ git add menu.txt
$ git commit -m "Add vada"
[main 0d738f9] Add vada
 1 file changed, 1 insertion(+)
$ git status -s
?? todo.txt
```

The note was never added, so no commit contains it. Two ideas in **one** file
can be split as well. `git add -p menu.txt` shows each changed piece and asks:
`y` puts it into the envelope, `n` leaves it on the desk, `q` stops.

### 6. The shortcut commit -a

`git commit -a` stages every edited file that Git already knows, then commits.
People often write it together with the message: `git commit -am "Add juice"`.
It does not take new files:

```
$ git commit -am "Add todo"
On branch main
Untracked files:
  (use "git add <file>..." to include in what will be committed)
	todo.txt

nothing added to commit but untracked files present (use "git add" to track)
```

The shortcut is fine for one small edit. It is a bad habit when several things
changed, because everything goes into one commit without a look. A safe routine
is `git status`, then `git add` by name, then `git status` once more, then
commit. It costs a few seconds and saves many repairs. If you want to see the
lines too and not only the file names, `git diff --staged` prints them. The
next lesson teaches you to read that output.

## Do it
Open the lab. A hotel folder has mixed changes on the desk and one wrong file
in the envelope. Sort them into clean commits and read a staged version
without opening the file.

## Check yourself
Take the quiz: which version goes into a commit, and what the two columns of
the short status mean.

## Interview angle
"What are the three areas in Git?" Name them in order (working tree, staging
area, repository), say which command moves a change to the next one, and give
one reason for the staging area: it lets you commit part of your work.
