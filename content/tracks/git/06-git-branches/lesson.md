---
id: git-branches
title: "Branches: work on the side without breaking main"
track: git
level: 1
minutes: 25
prerequisites: [git-history-diff, git-undo]
skills: [git-branch, git-switch, head, branch-naming]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In a team, the `main` branch should keep working, because others build on it
and the live product often comes from it. So you do new work on a branch. Many
teams ask for one branch per task. If you see what a branch really is, a small
label, you lose the fear of them.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **string of beads**. Each bead is a commit,
and it is tied to the bead before it. A **paper tag** hangs on the newest bead
of a string. You hold one tag in your hand.

- commit = a bead, tied to the bead before it
- branch = a paper tag with a name, hanging on one bead
- `main` = the tag that people agreed to treat as the official one
- HEAD = your hand, holding one tag
- `git branch name` = hang a second tag on the same bead
- `git switch name` = let go of this tag and hold the other one
- a new commit = thread a new bead; the tag in your hand moves to it, the other tags stay
- `git branch -d` = take a tag off; the beads stay

The commands and their older names:

```
command                     plain meaning                          older form in interviews
--------------------------  -------------------------------------  ----------------------------
git branch                  list the branches, * marks yours       same
git switch feat/juice       go to a branch that exists             git checkout feat/juice
git switch -c feat/juice    make a branch here and go to it        git checkout -b feat/juice
git branch -m old new       rename a branch                        same
git branch -d feat/juice    delete it if its work is merged        same
git branch -D feat/juice    delete it even if it is not merged     same
```

🎬 **What Git does, step by step.** Two commits exist: `70ce5e1` and `fdc5b60`.

```
Ravi types                      main points to   feat/juice points to   HEAD         lines in menu.txt
------------------------------  ---------------  ---------------------  -----------  -----------------
(start)                         fdc5b60          does not exist         main         3
git switch -c feat/juice        fdc5b60          fdc5b60                feat/juice   3
echo "juice 30" >> menu.txt     fdc5b60          fdc5b60                feat/juice   4 (not saved)
git commit -am "Add juice"      fdc5b60          ae4270e                feat/juice   4
git switch main                 fdc5b60          ae4270e                main         3
(new file hours.txt, git add)   fdc5b60          ae4270e                main         3
git commit -m "Add hours"       e00e35b          ae4270e                main         3
```

If Ravi forgets `git switch -c` and commits the juice on `main`, unfinished work
sits on the branch that everyone trusts. Lesson 13 shows how to move it.

## Learn

### 1. Why teams use branches

A **branch** is a separate line of work with its own name. While you build the
juice menu on `feat/juice`, `main` stays as it is. If a customer finds a bug,
you go back to `main`, fix it there, and nobody sees your half-finished menu.

A common routine at work:

1. Start from an up-to-date `main`.
2. Make a branch for one task.
3. Commit in small steps.
4. Ask for a review.
5. Merge the branch into `main` and delete it.

Short branches are easier. A branch that lives for a day or two seldom causes
trouble. One that lives for two months is hard to join again, because `main`
has moved on.

### 2. A branch is only a label

```
$ git branch
* main
$ cat .git/HEAD
ref: refs/heads/main
$ cat .git/refs/heads/main
fdc5b60b711904f85c78d8fa310cd3f6bde4e8e9
```

This is all there is. The branch `main` is a tiny file with one hash in it, the
hash of its newest commit. HEAD says which branch you are on. (Git may store
these labels in another form in some repositories, but the idea is the same.)

So making a branch copies no files and takes no time, even in a huge project.
Git finds the older commits by following the parents from that one hash. This
also explains why deleting a branch does not delete commits at once: you only
take a label away.

### 3. Make a branch and go there

```
$ git switch -c feat/juice
Switched to a new branch 'feat/juice'
$ git branch
* feat/juice
  main
$ cat .git/HEAD
ref: refs/heads/feat/juice
$ git log --oneline
fdc5b60 Add samosa
70ce5e1 Add menu
```

`-c` means "create". The new branch starts at the commit you are on, so the
history looks the same as before. Only HEAD changed.

Older guides write `git checkout -b feat/juice`. Say both names in an
interview. You can also start from another place: `git switch -c fix/total
main` makes the new branch at the newest commit of `main`, no matter where you
stand. `git branch feat/juice` without `switch` makes the branch but leaves
you where you are, a common reason for "why is my commit on main?".

### 4. Commit there, and main does not move

```
$ echo "juice 30" >> menu.txt
$ git commit -am "Add juice"
[feat/juice ae4270e] Add juice
 1 file changed, 1 insertion(+)
$ git switch main
Switched to branch 'main'
$ cat menu.txt
tea 10
coffee 20
samosa 15
```

The juice line is gone from the file. It is not lost: it is safe in commit
`ae4270e` on the other branch. When you switch, Git changes the files in your
folder to match the branch you go to. Your editor may tell you that the file
changed on disk. That is normal.

Go back with `git switch feat/juice` and the line is there again. `git switch -`
jumps to the branch you were on before.

### 5. Two lines grow apart

Now `main` gets a commit of its own:

```
$ echo "Open 8 to 20" > hours.txt
$ git add hours.txt
$ git commit -m "Add hours"
[main e00e35b] Add hours
 1 file changed, 1 insertion(+)
 create mode 100644 hours.txt
$ git log --oneline --all --graph
* e00e35b Add hours
| * ae4270e Add juice
|/
* fdc5b60 Add samosa
* 70ce5e1 Add menu
```

`--all` shows all branches, `--graph` draws the lines at the left. Read it from
the bottom: two shared commits, then a fork. The branches have **diverged**:
each has a commit that the other does not have. That is the everyday state in a
team, not a problem. Lesson 7 joins them.

### 6. Switching with unsaved work

```
$ echo "tea 99" > menu.txt
$ git switch feat/juice
error: Your local changes to the following files would be overwritten by checkout:
	menu.txt
Please commit your changes or stash them before you switch branches.
Aborting
```

Git protects your edit. `menu.txt` differs between the two branches, so the
switch would overwrite it. You have three ways out: commit the edit, throw it
away with `git restore menu.txt`, or put it aside with `git stash` (lesson 12).

If the edited file is the same in both branches, Git lets you switch and carries
the edit along. That can surprise you: the change was made on `main`, and now it
shows up in `git status` on another branch. A `git status` before each switch
avoids this.

### 7. Names, renaming and deleting

Good names say the kind of work and the topic: `feat/juice`, `fix/menu-typo`.
Teams have their own patterns, so ask on day one. Spaces are not allowed.

```
$ git branch fix/typo
$ git branch -m fix/typo fix/menu-typo
$ git branch -d fix/menu-typo
Deleted branch fix/menu-typo (was e00e35b).
$ git branch -d feat/juice
error: the branch 'feat/juice' is not fully merged
hint: If you are sure you want to delete it, run 'git branch -D feat/juice'
hint: Disable this message with "git config advice.forceDeleteBranch false"
```

`-d` is careful. It refuses, because the juice commit is on no other branch and
would be left without a label. `-D` deletes anyway. Use it when you are sure.
Older Git versions word this message a little differently. Also, you cannot delete the branch you are standing on. Switch away first.

## Do it
Open the lab. You get a small blog with badly named and old branches. Make your
own branch, commit on it while `main` moves on, then rename and clean up.

## Check yourself
Take the quiz: what a branch is, what HEAD does, and what happens to your files
when you switch.

## Interview angle
"What is a branch in Git?" The strong answer is short: a movable label that
points to one commit. It moves forward when you commit on it, and HEAD tells Git
which label is yours now. So branches are cheap to create and delete.
