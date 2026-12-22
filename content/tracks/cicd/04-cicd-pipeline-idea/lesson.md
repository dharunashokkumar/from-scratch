---
id: cicd-pipeline-idea
title: "The idea of a pipeline: build your own small one"
track: cicd
level: 1
minutes: 35
prerequisites: [cicd-tests]
skills: [pipelines, ci-basics, git-hooks]
interview_modes: [no-ai]
---

## Why it matters
GitHub Actions, GitLab CI and Jenkins look different, but inside they do the same
five things. If you know the idea, a new tool costs you an afternoon. If you only
copy files from the internet, each red run is a mystery. In this lesson you build
a pipeline runner of about a dozen lines. After that, no CI product is magic.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of the **car inspection** station in your town.

- trigger = a car drives onto the yard (an event that starts everything, for example a push)
- pipeline = the fixed inspection plan on the wall
- stage = one station of the plan: lights, brakes, exhaust
- job = the work that is done at a station
- runner = the hall with the tools (the computer that does the work)
- clean machine = the hall is swept and empty before each car
- log = the written report
- green, red = the sticker: passed, or not passed

What can pull the trigger:

```
trigger         when it starts                 typical use
--------------  -----------------------------  -----------------------------
push            somebody sends commits         check every change
pull request    a merge is proposed            check before the merge
schedule        at a fixed time, each night    slow tests, updates
tag             a version is named             make a release
manual          a person presses a button      deploy to production
```

🎬 **What the system does, step by step.** Ravi pushes a commit with a mistake.

```
event                          folder on the runner    state of the run
-----------------------------  ----------------------  ----------------
push arrives at the server     nothing yet             waiting
runner makes an empty folder   empty                   running
runner gets the commit         app.py, test_app.py     running
stage lint: exit code 0        the same                running
stage test: exit code 1        the same                RED at test
stage build                    the same                skipped
runner deletes the folder      nothing left            RED, log is kept
Ravi pushes the repair         a new empty folder      running again
```

If the runner kept the folder of the last run, an old file could hide a mistake,
and green would mean "it works on the server's old mess".

## Learn

### 1. Four words that every tool uses

A **pipeline** is a plan in a file: *when this happens, do these steps in this
order, and stop if one fails*. The file lies in the repository next to the code.
So a change of the plan goes through the same review as a change of the code.

- A **trigger** starts it. A push is the most common one.
- **Stages** give the order: check, test, build, deploy.
- A **runner** is a computer that waits for work, fetches your commit and runs the commands. It can belong to GitHub or to your company.
- The **status**, green or red, is attached to the commit, so everybody sees it.

The stages are ordinary commands, the same ones that you type at home. Keep it
that way. If the logic lives in scripts such as `make test`, you can repeat each
red run on your laptop, and you can move to another CI tool without pain.

### 2. The runner starts with nothing

Ravi's tests are green on his laptop:

```
$ make test
1 test passed
$ git clone -q ~/server/tea-app.git ~/clean
$ cd ~/clean
$ make test 2>&1 | tail -n 2
ModuleNotFoundError: No module named 'offers'
make: *** [Makefile:5: test] Error 1
```

A fresh clone is what a runner gets, and there the test fails. The reason is
visible in one line:

```
$ cd ~/tea-app
$ git status --short
?? offers.py
```

`??` means that Git does not know the file. `offers.py` exists only on his laptop.
This is the most common first red run of a beginner. A **clean machine** finds
files that were never committed, libraries that you installed by hand a year ago,
and settings in your own home folder.

The price is time: each run must fetch and install everything again. Lesson 7 shows
how a cache makes this faster without giving up the clean start.

### 3. A runner in a few lines

```
$ cat ~/ci/run.sh
#!/bin/bash
# usage: run.sh REPOSITORY BRANCH
unset GIT_DIR
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git clone -q --branch "$2" "$1" "$work" || exit 1
cd "$work"
for stage in lint test build; do
  echo "== $stage"
  make "$stage" || { echo "RED at $stage"; exit 1; }
done
echo "GREEN"
```

Read it slowly, every CI product does this in some form. It makes an empty folder,
gets the commit, runs the stages in order, stops at the first failure, and reports.
`trap ... EXIT` removes the folder at every end, also after a failure. Ravi commits
the forgotten file and tries the runner:

```
$ git add offers.py
$ git commit -q -m "Add the forgotten offers file"
$ git push -q
$ ~/ci/run.sh ~/server/tea-app.git main
== lint
== test
1 test passed
== build
packed into dist
GREEN
```

The real products add what a team needs: a web page with logs, many runners at the
same time, users and rights, and safe storage for passwords.

### 4. The trigger: a push starts the run

Until now Ravi starts the runner himself, and one day he will forget. A **Git
hook** is a script that Git starts at a certain event. The hook `post-receive` lies
in the repository on the server and runs after a push has arrived:

```
$ cat ~/server/tea-app.git/hooks/post-receive
#!/bin/bash
while read old new ref; do
  ~/ci/run.sh "$PWD" "${ref#refs/heads/}"
done
$ sed -i 's/count \*/count +/' price.py
$ git commit -q -am "Tidy the formula"
$ git push
remote: == lint
remote: == test
remote: test failed: total(10, 10) must be 90
remote: make: *** [Makefile:5: test] Error 1
remote: RED at test
To /home/ravi/server/tea-app.git
   e7014a2..7a0951c  main -> main
```

Lines with `remote:` come from the server.
Git gives the hook three words per branch: the old commit, the new commit, and the
full name of the branch.

GitHub works in the same spirit, but the run does not happen inside your push. The
push returns at once, a free runner takes the work, and you see the result on the
website a little later.

### 5. What green and red mean for the team

The push above was accepted although the run is red. `post-receive` runs *after*
the commits are stored. That is normal for CI: it reports, it does not block a
push. The gate comes later, at the **merge**. On GitHub a team marks a check as
**required**, and then a pull request cannot be merged while this check is red.
You will do this in lesson 6.

So a team lives by three simple rules:

1. A red branch is no shame. It is what the check is for.
2. A red `main` is everybody's problem, and it is repaired first: with a quick fix, or by taking the change back with `git revert`.
3. Nobody deploys from red.

Green means "all checks that we wrote have passed". It does not mean "there are no
bugs". When a bug reaches the users, add a test for it, and green means a little
more from that day on.

### 6. Why small merges often

Suppose that one of a hundred changed lines contains a mistake. With 50 lines in a
merge, a red run points to 50 lines, and you find the cause in minutes. With 5000
lines, several mistakes are mixed, and one can hide another.

Small merges also have fewer conflicts. Two people who changed the same file
yesterday remember why. After six weeks nobody does.

Two habits make small merges possible:

- **Split the work.** First the function with its tests, then the page that uses it. Each part keeps `main` green, even if users see nothing yet.
- **Keep the pipeline fast.** If a run takes 40 minutes, people collect changes to save time, and the merges get big again. Ten minutes for the checks of a pull request is a common goal.

## Do it
Open the lab. You find out why a clean clone is red, write your own runner, connect
it to a push, and let it guard the way to `main`.

## Check yourself
Take the quiz: triggers, runners, the clean machine, and what red blocks.

## Interview angle
"What happens after a push?" Tell it as a chain: trigger, free runner, clean
folder, fetch the commit, stages in order, stop at the first red, status on the
commit. Mention that you once wrote a small runner yourself.
