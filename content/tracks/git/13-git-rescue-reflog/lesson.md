---
id: git-rescue-reflog
title: "Rescue: reflog, detached HEAD and leaked secrets"
track: git
level: 2
minutes: 30
prerequisites: [git-undo, git-branches, git-remotes-github]
skills: [git-reflog, detached-head, branch-recovery, secret-rotation]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
One day you will type `git reset --hard` in the wrong place, or delete a branch that you
still needed. In most cases the commits are still there, and you can have them back in a
minute if you know where to look. A leaked password is different: there the order of your
steps matters, and interviewers like to test it.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a big **library**. A book without a card in the
catalogue is hard to find, but it is still on the shelf. And you have your own
**borrowing list**, with each book you held in your hands, in order.

- commit = a book on the shelf
- branch = a catalogue card that says where a book stands
- deleted branch = the card is thrown away, the book is still on the shelf
- reflog = your borrowing list: each commit that HEAD was on, newest first
- `HEAD@{1}` = the book you held just before this one
- detached HEAD = you took a book straight from the shelf, without a card
- garbage collection = the clear-out: books without a card and without an entry in a list are removed after some weeks
- leaked secret = somebody read your PIN in a book; tearing out the page does not change the PIN

What happened, and the way back:

```
accident                              way back                                     works when
------------------------------------  -------------------------------------------  -----------------------
reset --hard, commits are gone        git reflog, git reset --hard HEAD@{1}        they were committed
branch deleted with -D                git branch name <hash>                       you find the hash
commit on the wrong branch            new branch here, then move the old one back  not pushed yet
commit made in detached HEAD          git branch name <hash>                       you find the hash
edits never added, never committed    no way back in Git                           (ask your editor)
secret in a pushed commit             change the secret first                      in any case
```

🎬 **What Git does, step by step.** Ravi resets two commits too far.

```
Ravi types                    main points to       reflog, newest first
----------------------------  -------------------  --------------------------------------------
(three commits made)          d5c2892 Add samosa   d5c2892, da31806, c3324ee
git reset --hard HEAD~2       c3324ee Add tea      c3324ee (reset), d5c2892, da31806, c3324ee
git log --oneline             c3324ee              unchanged; log shows only one commit
git reflog                    c3324ee              prints the list: HEAD@{1} is d5c2892
git reset --hard HEAD@{1}     d5c2892 Add samosa   d5c2892 (reset), c3324ee (reset), d5c2892...
```

If Ravi panics, deletes the folder and clones again, his own commits and the reflog are
gone for good: a clone does not contain the reflog.

## Learn

### 1. The reflog: where HEAD has been

```
$ git reset --hard HEAD~2
HEAD is now at c3324ee Add tea
$ git log --oneline
c3324ee Add tea
$ git reflog
c3324ee HEAD@{0}: reset: moving to HEAD~2
d5c2892 HEAD@{1}: commit: Add samosa
da31806 HEAD@{2}: commit: Add coffee
c3324ee HEAD@{3}: commit (initial): Add tea
$ git reset --hard HEAD@{1}
HEAD is now at d5c2892 Add samosa
```

`git log` starts at your commit and follows the parents, so it cannot show commits that
come after it. The **reflog** is a different list: a local diary of each place where HEAD
has been. `HEAD@{1}` means "where HEAD was one move ago".

Look before you jump: `git show HEAD@{1}` tells you whether it is the right one. The
numbers shift with each move, so for a longer rescue use the hash. And `reset --hard`
erases uncommitted edits, so check `git status` first.

### 2. Bring back a deleted branch

```
$ git branch -D feat/cake
Deleted branch feat/cake (was e369232).
$ git reflog -5
d5c2892 HEAD@{0}: checkout: moving from feat/cake to main
e369232 HEAD@{1}: commit: Add pastry
796f5db HEAD@{2}: commit: Add cake
d5c2892 HEAD@{3}: checkout: moving from main to feat/cake
d5c2892 HEAD@{4}: reset: moving to HEAD@{1}
$ git branch feat/cake HEAD@{1}
$ git log --oneline feat/cake -3
e369232 Add pastry
796f5db Add cake
d5c2892 Add samosa
```

Git even prints the hash when it deletes: "was e369232". If that line is gone from your
screen, the reflog has it. `git branch name commit` hangs a new label on the old commit,
and the older commits come along through the parents.

If the branch was pushed, there is an easier way: `git fetch`, then `git switch
feat/cake` makes it again from the server's copy.

### 3. The commit is on the wrong branch

Ravi committed the juice on `main`, but it belongs on a feature branch. Nothing is
pushed.

```
$ git log --oneline -2
fb3a2a3 Add juice
d5c2892 Add samosa
$ git branch feat/juice
$ git reset --hard HEAD~1
HEAD is now at d5c2892 Add samosa
$ git switch feat/juice
Switched to branch 'feat/juice'
```

Three steps: hang a new label on the commit, move `main` one step back, go to the new
branch. The order matters. The label comes first, so the commit keeps a name.

What if the right branch exists already? Go there and copy the commit with `git
cherry-pick`, then go back to `main` and reset it. And if the commit is already pushed to
a shared `main`, do not reset. Revert it there.

### 4. Detached HEAD

```
$ git switch --detach HEAD~1
HEAD is now at da31806 Add coffee
```

Usually HEAD points to a branch, and the branch points to a commit. When you go to a
commit directly, HEAD is **detached**: you are on no branch. It is not an error. It is
useful for looking at an old version. The older command `git checkout da31806` does the
same and prints a long explanation.

The risk starts when you commit there, because no branch moves along:

```
$ git switch main
Warning: you are leaving 1 commit behind, not connected to
any of your branches:

  ae9e871 Add biscuit

If you want to keep it by creating a new branch, this may be a good time
to do so with:

 git branch <new-branch-name> ae9e871

Switched to branch 'main'
```

Git tells you the exact rescue. If you know beforehand that you want to keep the work,
type `git switch -c new-name` before you leave.

### 5. A secret in your last commit, not pushed

You committed `.env` with a key in it. It is only on your laptop, and it is the newest
commit:

```
$ git rm --cached .env
rm '.env'
$ echo ".env" > .gitignore
$ git add .gitignore
$ git commit --amend -m "Ignore .env"
[main cfe2e2b] Ignore .env
 Date: Tue Dec 1 13:05:00 2026 +0530
 1 file changed, 1 insertion(+)
 create mode 100644 .gitignore
$ git log --oneline --all -- .env
```

The last command asks which commits on any branch touched `.env`. No answer means none.
The old commit still sits in your local reflog for a while, but a normal push does not
send it.

A second commit "Remove .env" would not be enough. The first one would still be in the
history, and `git show` would print the key to anybody who has a clone.

### 6. A secret that was pushed

Now assume that somebody has read it. Programs search public repositories for keys all
day, and a push may be found within minutes. The order is:

1. **Rotate** the secret: make a new key at the service and switch the old one off. From
   this moment the leaked text is worthless.
2. Tell your team or your lead. Hiding it makes the damage bigger.
3. Look into the logs of the service: was the key used?
4. Put the new key in a place outside Git, and add the file to `.gitignore`.
5. Only then think about cleaning the history.

Cleaning means rewriting all commits since the leak, with a separate tool such as `git
filter-repo`, then a forced push, and all teammates must clone again. Forks, old clones and
stored pages on the website may still have the text. So cleaning does not replace step 1.
Making the repository private does not either.

### 7. What the rescue cannot do

- Edits that were never staged or committed are not in Git. Your editor may have a local
  history.
- Something you staged but never committed can sometimes be found: `git fsck
  --lost-found` lists objects that nothing points to.
- The reflog is local. A teammate does not see yours, and a new clone starts with an empty
  one.
- It does not last forever. By default Git keeps entries for 90 days, and 30 days for
  commits that no branch reaches any more. After that the clean-up may remove them.

So the best rescue is boring: commit often, push your branch at the end of the day, and
make a spare label before a risky command, for example `git branch backup`. It costs
nothing, and you delete it when all went well.

## Do it
Open the lab. Three repositories had an accident: a reset that went too far, a deleted
branch, a commit in the wrong place, and a key that must not leave the laptop.

## Check yourself
Take the quiz: what the reflog knows, what detached HEAD means, and the first step after a
leak.

## Interview angle
"You ran git reset --hard and lost a commit. What now?" Say: `git reflog`, find the entry
before the reset, check it with `git show`, then reset to it or put a branch on it. For a
leaked key the first words must be "I rotate the key", and the clean-up comes later.
