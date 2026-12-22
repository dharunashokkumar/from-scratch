---
id: git-interview-drill
title: "Git interview drill, bisect and your GitHub profile"
track: git
level: 2
minutes: 35
prerequisites: [git-rebase-vs-merge, git-stash-tags-ignore, git-rescue-reflog]
skills: [git-bisect, git-interview, github-profile, debugging]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Git questions come up in many junior interviews, and they are easy points if you have
practised. The interviewer wants to hear three things: you know what a command does, you
know what it can break, and you stay calm. This lesson adds one new tool, `git bisect`, and
then trains the whole track once more.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You are a young **doctor**, and a senior doctor stands behind you. The
project is the patient. The senior wants to see how you think, not how fast you hand out
pills.

- interviewer = the senior doctor who watches
- `git status` = look at the patient before you do anything
- `git log`, `git show`, `git blame` = read the patient's file
- `git bisect` = ask "did it already hurt on Wednesday?", and halve the week with each question
- `git revert` = a medicine that cancels an earlier one, written into the file
- `git reset` on a shared branch = tearing pages out of the file that other doctors use
- reflog = the notebook in your pocket when the file is gone
- GitHub profile = the certificates on your wall

Ten situations and the first command to name:

```
situation                              first command                      because
-------------------------------------  ---------------------------------  --------------------------
"I do not know what is going on"       git status                         it only reads
"undo my unsaved edit in one file"     git restore file                   erases that edit
"undo a commit that others have"       git revert <hash>                  adds, rewrites nothing
"fix the last message, not pushed"     git commit --amend                 replaces the last commit
"I need another branch right now"      git stash push -m "..."            clean folder in a second
"what is new on the server?"           git fetch                          your files stay
"push was rejected"                    git fetch, then look               somebody was faster
"commits vanished after a reset"       git reflog                         the old hashes are there
"which commit broke it?"               git bisect                         halves the search
"password was pushed"                  no Git command: change it          copies may exist
```

🎬 **What git bisect does, step by step.** Coffee should cost 20, but the file says 2. The first
commit was good, the newest is bad. That leaves seven suspects.

```
round  Git goes to            test: coffee 20?   suspects that are left
-----  ---------------------  -----------------  ------------------------------------------
start  (70ce5e1 is good)      d4477f6 is bad     7: fdc5b60 to d4477f6
1      04b2d7b Add vada       yes -> good        4: e2da1c2, 3b13664, 19bd3be, d4477f6
2      3b13664 Add juice      no  -> bad         2: e2da1c2, 3b13664
3      e2da1c2 Tidy the menu  no  -> bad         1: e2da1c2 is the first bad commit
stop   nothing left to test                      three tests instead of seven
```

If you mark one round wrong, good for bad, Git walks into the wrong half and accuses an
innocent commit. So use a test that gives a clear yes or no.

## Learn

### 1. How to answer a Git question

Use three short parts, about thirty seconds in all:

1. **What it does**, in one sentence.
2. **When you use it**, with a small real example.
3. **What can go wrong**, or how it differs from its neighbour.

Example, "What is git stash?": "It puts my uncommitted edits aside and gives me a clean
folder. I use it when I must fix something on `main` while a feature is half done. It is
local and easy to forget, so for longer breaks I commit on my branch."

If you do not know something, say so and say how you would find out: `git help stash`, or a
try in a test folder. That is a better answer than a guess, because on a real server a guess
costs data.

### 2. Bisect: find the commit that broke it

You know a good old commit and a bad new one. **Bisect** tests the middle, throws away half,
and repeats. A thousand commits need about ten tests.

By hand you type `git bisect start`, `git bisect bad`, `git bisect good 70ce5e1`. Git goes to a
commit in the middle. You test, and answer `git bisect good` or `git bisect bad`, until Git
names the first bad commit.

With a command as a test it runs alone. Exit code 0 means good, and most other codes mean
bad:

```
$ git bisect start HEAD HEAD~7
Bisecting: 3 revisions left to test after this (roughly 2 steps)
[04b2d7bf4cce47e8fb51e860bcd815314a529b44] Add vada
$ git bisect run grep -qx "coffee 20" menu.txt
...
e2da1c2cb3f865f12b54c1e9cde20a8ced10417b is the first bad commit
commit e2da1c2cb3f865f12b54c1e9cde20a8ced10417b
Author: Ravi Kumar <ravi@example.com>
...
$ git bisect reset
Previous HEAD position was e2da1c2 Tidy the menu
Switched to branch 'main'
```

`start` takes the bad commit first, then the good one. `git bisect reset` brings you back to your
branch. Do not forget it.

### 3. Fix it without drama

Now you know the commit. Read it before you act:

```
$ git show HEAD~3
...
    Tidy the menu
...
-coffee 20
+coffee 2
 samosa 15
 vada 12
$ git revert --no-edit HEAD~3
Auto-merging menu.txt
[main b29218e] Revert "Tidy the menu"
 Date: Tue Dec 1 11:20:00 2026 +0530
 1 file changed, 1 insertion(+), 1 deletion(-)
```

The message said "Tidy the menu", and the change broke a price. This is a real lesson from
practice: the message tells you the plan, the diff tells you the truth.

Why revert, and not reset? Three commits came later and others may have them. If the bad commit
also contained good changes, do not revert it. Make a new commit that corrects only the wrong line.
Say this in the interview, because it shows that you weigh your options.

### 4. A typical live task: the rejected push

Many interviewers give you a small repository and a push that fails. Talk while you type:

```
$ git fetch
From /home/ravi/r
   b29218e..b5b705a  main       -> origin/main
$ git status
On branch main
Your branch and 'origin/main' have diverged,
and have 1 and 1 different commits each, respectively.
  (use "git pull" if you want to integrate the remote branch with yours)

nothing to commit, working tree clean
$ git pull --rebase
Successfully rebased and updated refs/heads/main.
$ git push
To /home/ravi/r.git
   b5b705a..40fa99d  main -> main
```

Say: "Somebody pushed before me. I fetch and look. My one commit is not shared yet, so I may put it on
top with a rebase. A merge would be right too. I do not force." The words count as much as the
commands.

### 5. Questions with a trap

- "Does `git pull` only download?" No, it also joins the work into your branch.
- "Is `git revert` the same as `git reset`?" No. Revert adds a commit, reset moves the branch.
- "Are Git and GitHub the same?" No. One is a program, the other a website.
- "Does deleting a branch delete the commits?" Not at once. They lose a label.
- "Is a file safe after `git rm --cached` and a commit?" No. Old commits still have it.
- "Is a rebase bad?" No. On your own branch it is fine. On a shared branch it hurts others.
- "Does a merge without conflicts mean the program works?" No. Only a test tells you that.

A common mistake is to list commands without a reason. For each command you name, add "because".
If the interviewer asks "are you sure?", do not change your answer in panic. Explain how you would
check it.

### 6. A tidy GitHub profile for placement

Some recruiters and many interviewers open your GitHub link. They look for a minute or two. Make that
minute easy:

1. Your real name, a short line about you, and a way to contact you. Use an e-mail address that is meant
   to be public.
2. Pin your best projects, three or four are plenty (GitHub allows six). Finished and small beats huge
   and broken.
3. Each pinned project has a README: what it does, a screenshot, how to run it, and what you learned.
4. Clear commits, a `.gitignore`, no passwords, no `node_modules`.
5. Say honestly what came from a course or a team, and which part is yours.

A special repository with the same name as your user name shows its README on top of your profile. Do not
fake activity for green squares. One good project that you can explain is worth more, and you will be
asked about it.

### 7. Your plan for the last two days

1. Make a test folder and play each row of the table above once with your own hands.
2. Break things on purpose: reset too far, delete a branch, create a conflict. Then repair them.
3. Say the answers in the interview part aloud, with a clock. Thirty seconds each.
4. Prepare one true story: a conflict, a bad commit or a review that taught you something. Situation, what
   you did, what you changed afterwards.
5. Open your own GitHub page as a stranger, in a private browser window, and check that the links work.

If you can explain the three areas, merge and rebase, reset and revert, and fetch and pull without notes,
you are ready for most junior Git questions.

## Do it
Open the lab. It is a small practical exam: find the commit that broke the tax, undo it for the team, get a
rejected push through, send a branch for review and mark a release.

## Check yourself
Take the quiz. It mixes questions from the whole track, as an interviewer would.

## Interview angle
Before you type in a live task, say what you see and what you plan: "First I check the status." Give a reason
for each step, and name the risk before a dangerous command. Interviewers remember a calm person who looks
first.
