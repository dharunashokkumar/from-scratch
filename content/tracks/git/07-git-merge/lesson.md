---
id: git-merge
title: "Merge: bring the work together"
track: git
level: 1
minutes: 25
prerequisites: [git-branches]
skills: [git-merge, fast-forward, three-way-merge, squash-merge]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A branch is useful only if its work comes back. Merging does that. There are two
kinds of merge, fast-forward and three-way, and "explain the difference" is a
popular interview question. It is also the reason why some histories are one
straight line and others look like a railway map.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A restaurant has one **official recipe card** on the
wall. A cook who wants to try something takes a photocopy, writes on it, and
later the change goes back to the wall card.

- `main` = the card on the wall
- feature branch = the cook's photocopy
- merge base = the card as it was when the photocopy was made
- fast-forward = nobody touched the wall card meanwhile, so the cook's copy simply becomes the wall card
- three-way merge = the wall card changed too, so you look at three cards: the old one, the wall card now and the photocopy
- merge commit = the new wall card, with a note "made from these two"
- squash = the cook's five small notes are copied to the wall card as one clean note

Which merge you get:

```
situation or option           plain meaning                      what the history shows
----------------------------  ---------------------------------  ---------------------------------
main did not move             fast-forward                       a straight line, no extra commit
both sides moved              three-way merge                    a merge commit with two parents
git merge --no-ff             force a merge commit               the branch stays visible
git merge --ff-only           only if fast-forward is possible   straight line, or Git refuses
git merge --squash            all changes as one new commit      one normal commit, one parent
```

🎬 **What Git does, step by step.** `main` got opening hours, `feat/offers` got a
combo offer. The merge base is `4817abd`. Git looks at each file three times.

```
file         in the base   on main now      on feat/offers   result
-----------  ------------  ---------------  ---------------  -----------------------------
menu.txt     5 lines       same             same             keep it
hours.txt    not there     added            not there        take it from main
offers.txt   not there     not there        added            take it from feat/offers
(all done)                                                   commit 6fa01ac, two parents
```

If you stand on the wrong branch, you merge in the wrong direction: on
`feat/offers`, the command `git merge main` changes `feat/offers`, and `main`
stays without the offer.

## Learn

### 1. Stand on the branch that receives

`git merge X` means: bring the commits of X into the branch I am on. So there
are two steps:

1. Go to the branch that should receive the work: `git switch main`.
2. Name the branch that gives: `git merge feat/juice`.

Only the receiving branch moves. `feat/juice` stays as it is. You can merge it
again later if it gets new commits.

Before a merge, run `git status`. The tree should be clean. If you have edits in
a file that the merge must change, Git stops before it starts. With a clean tree
you also know that everything you see after the merge came from the merge.

### 2. Fast-forward: slide the label

```
$ git log --oneline --graph --all
* 4817abd Add cake
* 9db30c3 Add juice
* fdc5b60 Add samosa
* 70ce5e1 Add menu
$ git merge feat/juice
Updating fdc5b60..4817abd
Fast-forward
 menu.txt | 2 ++
 1 file changed, 2 insertions(+)
```

`main` was on `fdc5b60`. The branch has two commits after it, and `main` has
none of its own. So there is nothing to combine. Git slides the label `main`
forward to `4817abd`. No new commit is made. That is a **fast-forward**.

The picture of the history is the same before and after. Only the label moved.
In plain words: the photocopy became the wall card.

If you want Git to accept this kind only, use `git merge --ff-only feat/juice`.
When a fast-forward is not possible, Git then stops and changes nothing, and you
can decide what to do. Some people use this option to be sure that a merge
commit does not appear by surprise.

### 3. Three-way merge: both sides moved

This time each branch has a commit of its own:

```
$ git log --oneline --graph --all
* 8f3d95c Add hours
| * 6d408ae Add combo offer
|/
* 4817abd Add cake
* 9db30c3 Add juice
* fdc5b60 Add samosa
* 70ce5e1 Add menu
$ git merge --no-edit feat/offers
Merge made by the 'ort' strategy.
 offers.txt | 1 +
 1 file changed, 1 insertion(+)
 create mode 100644 offers.txt
```

Sliding is not possible, because `main` would lose "Add hours". Git compares
three versions: the **merge base** (the last shared commit), `main` now, and the
branch. If only one side changed a place, that side wins. If both sides changed
the same place in different ways, Git asks you. That is a conflict, the topic of
lesson 8.

Without `--no-edit`, Git opens the editor with a ready message. Save and close.

### 4. The merge commit has two parents

```
$ git log --oneline --graph --all
*   6fa01ac Merge branch 'feat/offers'
|\
| * 6d408ae Add combo offer
* | 8f3d95c Add hours
|/
* 4817abd Add cake
* 9db30c3 Add juice
* fdc5b60 Add samosa
* 70ce5e1 Add menu
$ git show --no-patch --format='%h parents: %p' HEAD
6fa01ac parents: 8f3d95c 6d408ae
```

A normal commit has one parent. A **merge commit** has two. The first parent is
the branch you stood on, the second is the branch you brought in. So `HEAD~1`
after this merge is `8f3d95c`, the older state of `main`.

This matters when you cancel a merge that is already shared: `git revert -m 1
6fa01ac` tells Git to keep the side of parent 1.

### 5. Keep the branch visible with --no-ff

```
$ git merge --no-ff --no-edit fix/hours
Merge made by the 'ort' strategy.
 hours.txt | 2 +-
 1 file changed, 1 insertion(+), 1 deletion(-)
$ git log --oneline --graph
*   b4d3bdf Merge branch 'fix/hours'
|\
| * ecb4f72 Open at 7
|/
*   6fa01ac Merge branch 'feat/offers'
...
```

A fast-forward was possible here, but `--no-ff` made a merge commit anyway. Some
teams like this, because you can see which commits belonged to one task, and one
revert can cancel the whole task. The button "Create a merge commit" on GitHub
does the same.

Other teams prefer a straight line. Neither is wrong. Follow the project you
work in.

### 6. Squash: many small commits become one

Ravi's branch `feat/wifi` has two commits, "wip" and "wip 2". (WIP means "work
in progress".) Nobody needs them in `main`:

```
$ git merge --squash feat/wifi
Updating b4d3bdf..bb30ff3
Fast-forward
Squash commit -- not updating HEAD
 wifi.txt | 2 ++
 1 file changed, 2 insertions(+)
 create mode 100644 wifi.txt
$ git status -s
A  wifi.txt
$ git commit -m "Add wifi info"
[main f2c5a38] Add wifi info
 1 file changed, 2 insertions(+)
 create mode 100644 wifi.txt
```

`--squash` stages the total change and stops, so you must commit yourself. The
result is one ordinary commit. Git does not record that the branch was merged,
so `git branch -d feat/wifi` refuses and you need `-D`. After a squash, do not
continue on the old branch. Start a new one.

### 7. After the merge

```
$ git branch --merged
  feat/offers
* main
$ git branch -d feat/offers
Deleted branch feat/offers (was 6d408ae).
```

`git branch --merged` lists branches whose commits are all in your current one.
You can delete those, apart from the ones you still use.

Then test the program. Git joins text. It does not know whether the result
works. One side may rename a function while the other side calls the old name in
a different file: no conflict, and still a broken program.

A wrong merge that is not pushed can be taken back with `git reset --hard
ORIG_HEAD`. **ORIG_HEAD** is the place where your branch was before the merge.
Check first that you have no uncommitted edits.

## Do it
Open the lab. A recipe has three branches, and each needs a different merge:
fast-forward, three-way and squash. Clean up the branches at the end.

## Check yourself
Take the quiz: which merge happens when, which way it goes, and what a merge
commit has that others do not.

## Interview angle
"Fast-forward or three-way merge, what is the difference?" Say: fast-forward
happens when the target has no new commits, so Git moves the pointer. Otherwise
Git compares both tips with their common ancestor and makes a merge commit with
two parents.
