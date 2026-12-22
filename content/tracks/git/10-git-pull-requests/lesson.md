---
id: git-pull-requests
title: "Pull requests, review and your first open-source change"
track: git
level: 1
minutes: 30
prerequisites: [git-remotes-github]
skills: [pull-requests, code-review, forks, open-source]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In most teams you do not push straight to `main`. You open a pull request, a
colleague reads it, automatic checks run, and then it is merged. A new developer
is judged a lot by these pull requests: are they small, clear, and easy to
review? The same steps let you help an open-source project before your first job.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You are a reporter at a **newspaper**. You do not walk
to the printing machine with your text. You put the draft on the editor's desk
with a slip: "please print this, and here is why".

- `main` = the printed newspaper, what readers see
- branch = your draft
- `git push` of the branch = you put the draft on the shared desk
- pull request (PR) = the slip: "please take this draft into the paper"
- review = the editor's remarks in the margin
- a new commit = a corrected draft, with the same slip
- checks = the spelling machine that reads each draft
- merge = the text goes to print
- fork = a freelancer without a key to the office works on his own copy of the archive

Who does what, and where:

```
step                      where            command or button
------------------------  ---------------  ------------------------------
make a branch, commit     your computer    git switch -c, git commit
send the branch           your computer    git push -u origin <branch>
open the pull request     GitHub website   "Compare & pull request"
review, ask for changes   GitHub website   comments, Approve
answer with a new commit  your computer    git commit, git push
merge                     GitHub website   "Merge pull request"
clean up                  your computer    git switch main, git pull
```

🎬 **What happens, step by step.** Ravi adds a combo offer.

```
event                          main on server  branch on server  pull request #1
-----------------------------  --------------  ----------------  -------------------------------
Ravi: push the branch          474fd32         7f8984a           does not exist
Ravi: opens it on GitHub       474fd32         7f8984a           open, 1 commit
Anu: "when is it valid?"       474fd32         7f8984a           open, changes requested
Ravi: new commit, git push     474fd32         eccd595           open, 2 commits, no new slip
Anu: Approve                   474fd32         eccd595           approved
Anu: Merge                     d920652         deleted           merged
Ravi: git pull on main         d920652         deleted           his laptop has the offer too
```

If Ravi starts a second pull request for the correction, Anu has to read
everything again. New commits on the same branch join the open request.

## Learn

### 1. What a pull request is

A **pull request** says: "please pull my branch into yours". It is a page on the
website, not a Git command. It shows the title, the description, the commits, the
diff, the comments and the results of automatic checks. GitLab calls it a
**merge request**.

It gives the team four things:

1. A second pair of eyes before the change reaches `main`.
2. A place to ask "why?".
3. Automatic tests on each push.
4. A record. In a year somebody can read why the change was made.

Many teams protect `main`: a merge is possible only after an approval and green
checks.

### 2. Branch, commit, push

```
$ git switch -c feat/combo-offer
Switched to a new branch 'feat/combo-offer'
$ echo "Tea and samosa: 22" > offers.txt
$ git add offers.txt
$ git commit -m "Add tea and samosa combo offer"
[feat/combo-offer 7f8984a] Add tea and samosa combo offer
 1 file changed, 1 insertion(+)
 create mode 100644 offers.txt
$ git push -u origin feat/combo-offer
To /home/ravi/remote/tea-shop.git
 * [new branch]      feat/combo-offer -> feat/combo-offer
branch 'feat/combo-offer' set up to track 'origin/feat/combo-offer'.
```

Start from a fresh `main`: `git switch main`, `git pull`, then make the branch.
GitHub's answer to such a push also contains a link that opens the form for a new
pull request. Our server is a plain folder, so there is no link here.

### 3. Review yourself first

Before you ask others, read your own change the way they will see it:

```
$ git log --oneline main..feat/combo-offer
7f8984a Add tea and samosa combo offer
$ git diff main...feat/combo-offer --stat
 offers.txt | 1 +
 1 file changed, 1 insertion(+)
```

Two dots in `git log` mean "commits that the branch has and `main` does not".
Three dots in `git diff` mean "what changed on the branch since it left `main`".
That second view is what GitHub shows on the page "Files changed".

Look for debug lines, commented-out code, passwords, and files that do not
belong. Then run the tests. Finding your own mistake costs a minute. If a
colleague finds it, it costs both of you a round.

### 4. Write a title and description that help

A reviewer opens your page between two other tasks. Help them:

```
Title: Add tea and samosa combo offer

What: a new file offers.txt with one offer for 22.
Why: customers ask for a small set in the afternoon (issue #14).
How to test: open the offers page, the new line is at the top.
```

- **What** changed, in one or two lines.
- **Why** it is needed. Link the issue. On GitHub, the text "Fixes #14" in the
  description closes issue 14 when the request is merged into the default branch.
- **How to test** it, as steps.
- A screenshot if something looks different.

Keep the request small. Fifty changed lines get a careful review, two thousand
get a quick "looks good". If you want early feedback, open it as a **draft**.

### 5. Answer a review

Anu writes: "When is this offer valid?" Ravi changes the file and pushes to the
**same** branch:

```
$ echo "Valid 4 pm to 6 pm" >> offers.txt
$ git commit -am "Say when the combo offer is valid"
[feat/combo-offer eccd595] Say when the combo offer is valid
 1 file changed, 1 insertion(+)
$ git push
To /home/ravi/remote/tea-shop.git
   7f8984a..eccd595  feat/combo-offer -> feat/combo-offer
```

The open request shows the new commit at once. Answer each comment: "done in
eccd595", or explain why you see it differently. A review is about the code, not
about you. When you review others, ask questions ("what happens with an empty
cart?"), say what is good, and mark small wishes as optional.

### 6. Merge and clean up

On GitHub the merge button has three forms: a merge commit, squash, and rebase.
You know the first two from lesson 7, and lesson 11 covers the third. After the
merge, update your computer:

```
$ git switch main
Switched to branch 'main'
Your branch is up to date with 'origin/main'.
$ git pull
From /home/ravi/remote/tea-shop
   474fd32..d920652  main       -> origin/main
Updating 474fd32..d920652
Fast-forward
 offers.txt | 2 ++
 1 file changed, 2 insertions(+)
 create mode 100644 offers.txt
$ git branch -d feat/combo-offer
Deleted branch feat/combo-offer (was eccd595).
$ git fetch --prune
From /home/ravi/remote/tea-shop
 - [deleted]         (none)     -> origin/feat/combo-offer
```

`--prune` removes your notes about branches that no longer exist on the server.
Start the next task from the new `main`.

### 7. Your first open-source change

In a project of strangers you may read but not push. So you make a **fork**, your
own copy on GitHub, with one click.

1. Read `CONTRIBUTING.md` and pick a small issue, often labelled "good first
   issue". A comment such as "I would like to try this" avoids double work.
2. Fork, then clone **your** fork.
3. Add the original as a second remote, usually called `upstream`.
4. Make a branch, commit, push to `origin` (your fork), and open the pull request
   towards the original.

When the original moves on, update your fork:

```
$ git fetch upstream
From /home/ravi/remote/upstream
 * [new branch]      main       -> upstream/main
$ git merge upstream/main
Updating d920652..e2d4a4b
Fast-forward
 hours.txt | 1 +
 1 file changed, 1 insertion(+)
 create mode 100644 hours.txt
```

Fixing a wrong sentence in the documentation is a real contribution. Changing
spaces just to get your name in is not: it costs volunteers time.

## Do it
Open the lab. You play a full pull request without the website: branch, push, a
written description, a review comment to answer, and the clean-up after the merge.

## Check yourself
Take the quiz: where a pull request lives, how to answer a review, and what a fork
is for.

## Interview angle
"Walk me through your workflow in a team." Go from a fresh `main` to a branch,
small commits, push, pull request with what, why and how to test, review, checks,
merge, clean-up. Then give one real example, such as a comment that improved your
code.
