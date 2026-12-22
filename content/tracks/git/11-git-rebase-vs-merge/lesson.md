---
id: git-rebase-vs-merge
title: "Rebase or merge, and the golden rule"
track: git
level: 2
minutes: 30
prerequisites: [git-merge, git-conflicts, git-pull-requests]
skills: [git-rebase, force-with-lease, interactive-rebase, cherry-pick]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Merge or rebase?" is one of the best-known Git interview questions. Many people
answer with a feeling. After this lesson you can answer with a reason: both bring
two lines of work together, merge keeps the history as it was, and rebase writes
your commits again. That difference also leads to one safety rule.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You wrote two pages of **notes** on top of the second
edition of a school book. Now the third edition comes out. You can staple your old
notes and the new edition together, or you can copy your notes by hand into the new
edition.

- the book = `main`
- a new edition = new commits on `main`
- your two pages of notes = the commits on your branch
- merge = staple both together with a slip "these two belong together"
- rebase = copy your pages, one after the other, into the new edition; the old pages go into a box
- new hash = each copied page gets a new page number
- conflict in a rebase = one page does not fit the new text, so you correct it while you copy
- golden rule = do not copy pages again that you have already handed out to others

Side by side:

```
question                   merge                             rebase
-------------------------  --------------------------------  ----------------------------------
do old commits change?     no                                yes, they are written again
extra commit?              yes, with two parents             no
shape of the history       lines that fork and join          one straight line
conflicts                  solved once, in the merge commit  may come up for each copied commit
safe on a shared branch?   yes                               no
undo before you push       git reset --hard ORIG_HEAD        git reflog, then git reset (lesson 13)
```

🎬 **What Git does, step by step.** `main` is at `6a5aa28`. Ravi's branch has two
commits, `a270e53` and `6f8ff97`, and both started from the older `70ce5e1`. He runs
`git rebase main`.

```
round  Git does                                     new branch so far
-----  -------------------------------------------  -------------------------------------------
start  finds the commits that main does not have    a270e53, 6f8ff97 wait in a list
0      goes to the tip of main                      6a5aa28
1      applies the change of a270e53, commits       6a5aa28 <- b60b1f8
2      applies the change of 6f8ff97, commits       6a5aa28 <- b60b1f8 <- c9b25a6
3      list is empty -> stop, move the label        feat/offers points to c9b25a6
```

If Anu had already built on `6f8ff97`, her work would now hang on a commit that is
no longer on Ravi's branch, and the same change would exist twice.

## Learn

### 1. The situation: main moved on

```
$ git log --oneline --graph --all
* 6a5aa28 Add hours
| * 6f8ff97 Add student offer
| * a270e53 Add combo offer
|/
* 70ce5e1 Add menu
```

Ravi started `feat/offers` from "Add menu". Meanwhile Anu added the hours to `main`.
His branch does not know about them. He wants the newest `main` under his work,
because he wants to test both together and because the reviewer wants a branch
without conflicts.

There are two ways. Below, Ravi tries each of them on his own copy of this same
starting point, so you can compare the pictures.

### 2. The merge way

```
$ git merge --no-edit feat/offers
Merge made by the 'ort' strategy.
 offers.txt | 2 ++
 1 file changed, 2 insertions(+)
 create mode 100644 offers.txt
$ git log --oneline --graph
*   3d2c679 Merge branch 'feat/offers'
|\
| * 6f8ff97 Add student offer
| * a270e53 Add combo offer
* | 6a5aa28 Add hours
|/
* 70ce5e1 Add menu
```

The commits `a270e53` and `6f8ff97` kept their hashes. One new commit joins the two
lines. The history shows what really happened: two people worked at the same time.

The price: with twenty busy branches the graph gets hard to read. The same works in
the other direction, `git merge main` while you stand on your branch. That brings
your branch up to date without rewriting anything.

### 3. The rebase way

```
$ git switch feat/offers
Switched to branch 'feat/offers'
$ git rebase main
Successfully rebased and updated refs/heads/feat/offers.
$ git log --oneline --graph --all
* c9b25a6 Add student offer
* b60b1f8 Add combo offer
* 6a5aa28 Add hours
* 70ce5e1 Add menu
```

**Rebase** means: give my commits a new base. Note where Ravi stands: on his own
branch, the one that gets rewritten. `main` does not move.

The messages are the same, but the hashes are new: `a270e53` became `b60b1f8`. The
parent changed, so the hash changed, and it is a different commit. The old ones still
exist for a while in the reflog, without a branch.

Now `main` can take the branch with a fast-forward, and the history is one line:

```
$ git switch main
Switched to branch 'main'
$ git merge feat/offers
Updating 6a5aa28..c9b25a6
Fast-forward
 offers.txt | 2 ++
 1 file changed, 2 insertions(+)
 create mode 100644 offers.txt
```

### 4. A conflict during a rebase

```
$ git rebase main
Auto-merging menu.txt
CONFLICT (content): Merge conflict in menu.txt
error: could not apply 694c280... Raise tea to 12
...
$ cat menu.txt
<<<<<<< HEAD
tea 15
=======
tea 12
>>>>>>> 694c280 (Raise tea to 12)
coffee 20
$ printf 'tea 12\ncoffee 20\n' > menu.txt
$ git add menu.txt
$ git rebase --continue
Successfully rebased and updated refs/heads/feat/tea12.
```

You solve it as in lesson 8, with one difference: you finish with `git rebase
--continue`, not with `git commit`. Git then goes on to the next commit, so there may
be another stop. `git rebase --abort` brings back the state before the rebase.

One trap: HEAD is the new base here, so the upper part is `main`, and the lower part is
**your** commit. The words "ours" and "theirs" are swapped compared with a merge.

### 5. The golden rule

**Do not rebase commits that other people may have built on.**

After a rebase the server still has the old commits, and you have the new ones:

```
$ git push
To /home/ravi/r.git
 ! [rejected]        feat/tea12 -> feat/tea12 (non-fast-forward)
error: failed to push some refs to '/home/ravi/r.git'
...
$ git push --force-with-lease
To /home/ravi/r.git
 + 7e8d948...508f418 feat/tea12 -> feat/tea12 (forced update)
```

On your own branch, where you work alone, this is normal. `--force-with-lease`
replaces the server's branch only if it is still where your `origin/feat/tea12` says.
If a teammate pushed since your last fetch, Git refuses. Plain `--force` does not
check.

On `main`, or on a branch that you share, do not do it. Use merge there. If you are
unsure whether somebody uses your branch, ask.

### 6. Tidy your own commits before a review

Ravi has three commits: "Add cake", "wip", "fix typo". They belong together.

```
$ git log --oneline --reverse main..HEAD
b07961f Add cake
320e69e wip
8afe453 fix typo
$ git rebase -i main
Successfully rebased and updated refs/heads/feat/cake.
$ git log --oneline -3
60c1c74 Add cake
935cb7f Add x
b4bece2 Raise tea to 15
```

`-i` means interactive. Git opens your editor with a list, oldest commit first:

```
pick b07961f Add cake
fixup 320e69e wip
fixup 8afe453 fix typo
```

At first each line says `pick`. Ravi changed two of them to `fixup`: melt this commit
into the one above and drop its message. `squash` does the same but keeps the message
text, `reword` lets you change a message, `drop` removes the commit. Save and close the
editor to start. The golden rule holds here too.

### 7. Cherry-pick, and which one to choose

Sometimes you want one commit from another branch, not all of it:

```
$ git cherry-pick feat/cake
[main efcfe8e] Add cake
 Date: Tue Dec 1 12:20:00 2026 +0530
 1 file changed, 2 insertions(+)
```

`git cherry-pick` applies the change of one commit again on your current branch, as a
new commit with a new hash. A typical use is a bug fix that an older release needs too.

A simple choice for daily work:

- Update your own branch, nobody else uses it: `git rebase main`.
- Update a branch that others use: `git merge main`.
- Bring a finished branch into `main`: the way your team has chosen, often a button on
  the pull request.
- Not sure: merge. It rewrites nothing.

`git pull --rebase` uses the same idea: it puts your unpushed commits on top of what
came from the server.

## Do it
Open the lab. A news site has several branches. Rebase one, pick a single fix, solve a
rebase conflict, push the rewritten branch safely, and melt three commits into one.

## Check yourself
Take the quiz: what happens to the hashes, when a rebase is unsafe, and how to go on
after a conflict.

## Interview angle
"Merge or rebase?" Say: merge keeps the commits and adds a merge commit, rebase writes
my commits again on a new base and gives a straight line. I rebase my own branch before
the review, and I do not rebase shared commits, because their hashes change and
teammates still have the old ones.
