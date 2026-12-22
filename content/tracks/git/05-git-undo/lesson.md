---
id: git-undo
title: "Undo a mistake, calmly"
track: git
level: 1
minutes: 30
prerequisites: [git-three-areas, git-history-diff]
skills: [git-restore, git-amend, git-revert, git-reset]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Everyone breaks things. What makes you a safe teammate is that you know how to
go back without breaking more. Git has a different undo for each place where
the mistake can be, and one of them can erase your work. This lesson shows
which is which.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You write **letters** at your office desk. A mistake
is cheap while the letter is on the desk. It gets harder at each step until the
letter is in other people's hands.

- edit in your folder = a scribble on the page on your desk
- `git restore file` = throw the page away and take a clean copy from the last sealed letter
- staged change = the page is already in the open envelope
- `git restore --staged file` = take the page out of the envelope, keep it on the desk
- commit = the envelope is sealed and in your own drawer
- `git commit --amend` = open the newest envelope, fix it, seal a new one in its place
- `git reset` = take the newest envelopes out of the drawer
- pushed commit = the letter was posted, other people have a copy
- `git revert` = post a second letter: "please cancel the last one"

The options, from gentle to dangerous:

```
command                        plain meaning                         what you can lose
-----------------------------  ------------------------------------  ------------------------------
git restore --staged f         take f out of the staging area        nothing in your folder
git revert <commit>            new commit that does the opposite     nothing
git commit --amend             replace the last commit               the old version of that commit
git reset --soft HEAD~1        take back the commit, keep it staged  only the commit
git reset HEAD~1               take back the commit, keep the files  only the commit and the staging
git restore f                  overwrite f with the staged version   your unstaged edits in f
git reset --hard HEAD~1        commit, staging and files go back     all edits not yet committed
```

🎬 **What Git does, step by step.** Ravi raised the tea price to 100 by mistake
and the commit is already shared.

```
Ravi types                 menu.txt says   history (newest first)
-------------------------  --------------  --------------------------------------------
(start)                    tea 100         fa2b9e8 Raise tea price, b409b61 Add vada
git show HEAD              tea 100         same. He sees: -tea 10 +tea 100
git revert --no-edit HEAD  tea 10          42f3f6d Revert "Raise tea price", fa2b9e8,
                                           b409b61
teammate updates           tea 10          the same three commits, no trouble
```

If Ravi had used `git reset --hard HEAD~1` here instead, his history would no
longer fit the shared one, and his unsaved work would be erased too.

## Learn

### 1. First ask: where is the mistake?

Do not start with a command from the web. Start with `git status` and `git log
--oneline -3`, then find your row:

| Where is the mistake? | Undo |
|---|---|
| in a file, not staged | `git restore file` |
| staged | `git restore --staged file` |
| in the last commit, not pushed | `git commit --amend` |
| a few commits, not pushed | `git reset HEAD~2` |
| in a commit that others have | `git revert <commit>` |

The big border is the last one. **Pushed** means that you sent the commit to a
shared copy, for example on GitHub. Until then the history is yours and you may
rewrite it. After that, other people build on it, so you add a correction
instead of changing the past.

### 2. Throw away an edit

```
$ echo "oops" > menu.txt
$ cat menu.txt
oops
$ git restore menu.txt
$ cat menu.txt
tea 10
coffee 20
samosa 15
```

`git restore menu.txt` copies the staged version over your file. If you have
staged nothing, that is the same as the last commit. The word "oops" is gone,
and Git cannot bring it back, because it was never added or committed. So look
at `git diff` first.

Older guides and many interviewers write `git checkout -- menu.txt`. It does
the same. Since 2019 Git has `restore` and `switch`, because `checkout` had too
many jobs.

To get a file from an older commit, name the source: `git restore
--source=HEAD~2 menu.txt`.

### 3. Take back a git add

```
$ echo "vada 12" >> menu.txt
$ git add menu.txt
$ git restore --staged menu.txt
$ git status -s
 M menu.txt
```

The vada line is still in the file. Only the staging area went back. You know
this from lesson 3, and it is the safest undo of all.

What if the change is staged and you want it gone completely? Do both steps:
unstage, then `git restore menu.txt`. Two small commands are easier to control
than one strong one, because after the first you can look at `git diff` and
decide again.

The order matters. If you run `git restore menu.txt` first, nothing seems to
happen: the file is overwritten with the staged version, and the staged version
still has the vada line in it.

### 4. Repair the last commit

You see a typo in your message, or you forgot a file:

```
$ git commit -am "Add vda"
[main 439c5a9] Add vda
 1 file changed, 1 insertion(+)
$ git commit --amend -m "Add vada"
[main bfcaa4f] Add vada
 Date: Tue Dec 1 10:55:00 2026 +0530
 1 file changed, 1 insertion(+)
$ echo "Open 8 to 20" > hours.txt
$ git add hours.txt
$ git commit --amend --no-edit
[main b409b61] Add vada
 Date: Tue Dec 1 10:55:00 2026 +0530
 2 files changed, 2 insertions(+)
 create mode 100644 hours.txt
```

`--no-edit` keeps the message. Look at the hash: `439c5a9`, then `bfcaa4f`,
then `b409b61`. Amend does not edit a commit. It makes a new one and moves your
branch to it. That is why you amend only what you have not pushed.

### 5. Undo a shared commit with revert

```
$ git log --oneline
fa2b9e8 Raise tea price
b409b61 Add vada
fdc5b60 Add samosa
70ce5e1 Add menu
$ git revert --no-edit HEAD
[main 42f3f6d] Revert "Raise tea price"
 Date: Tue Dec 1 11:45:00 2026 +0530
 1 file changed, 1 insertion(+), 1 deletion(-)
$ cat menu.txt
tea 10
coffee 20
samosa 15
vada 12
```

`git revert` reads what the commit changed and makes a new commit with the
opposite change. The wrong commit stays in the history, and so does the
correction. Teammates just receive one more commit.

You can revert an older commit too, by its hash. The commits after it stay. If
one of them touched the same lines, Git stops and asks you to solve a conflict,
which is lesson 8.

### 6. git reset in three strengths

`git reset HEAD~1` moves your branch one commit back. The option decides what
happens to the change. Ravi has just committed "Add juice", and tries each form
on a fresh copy:

```
$ git reset --soft HEAD~1
$ git status -s
M  menu.txt
```

```
$ git reset HEAD~1
Unstaged changes after reset:
M	menu.txt
$ git status -s
 M menu.txt
```

```
$ git reset --hard HEAD~1
HEAD is now at 42f3f6d Revert "Raise tea price"
$ git status -s
```

- `--soft`: the change is still staged.
- no option (its name is `--mixed`): the change is only in your folder.
- `--hard`: the change is gone from the folder as well.

`--hard` also erases edits that you never committed, without asking. The commit
itself can usually be found again for some weeks, and lesson 13 shows how. The
uncommitted edits cannot. Files that Git never tracked stay where they are.

### 7. Reset or revert?

- Not pushed yet: `reset` or `amend` gives a clean history, as if it never
  happened.
- Pushed to a branch that others use: `revert`.

Why not reset a shared branch? Your copy would be missing a commit that the
others still have. Git refuses your next normal push. If you force it, you
remove the commit from the server while your teammates still have it, and their
work no longer fits.

One more calm rule: commit before you try something risky. Work that is
committed is hard to lose, and work that is only in the folder is easy to lose.

## Do it
Open the lab. A clinic's folder has one mistake in each place: on the desk, in
the staging area, in the last message and in a shared commit. Choose the right
undo for each.

## Check yourself
Take the quiz: match the situation to the undo, and know which command erases
work.

## Interview angle
"What is the difference between git reset and git revert?" Reset moves the
branch back and rewrites history, so it is for local commits. Revert adds a new
commit that cancels an old one, so it is safe for shared branches. Then name
the three modes of reset.
