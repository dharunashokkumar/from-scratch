---
id: cicd-first-workflow
title: "Your first GitHub Actions workflow"
track: cicd
level: 1
minutes: 35
prerequisites: [cicd-yaml]
skills: [github-actions, workflows, required-checks]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
GitHub Actions is built into GitHub, so a student project can have a real pipeline
in ten minutes. A recruiter who opens your repository sees the green tick next to
your commits. The same few words, event, job, step and runner, come back in nearly
every other CI tool. In this lesson you read and write such a file line by line.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of an order in a **restaurant kitchen**.

- workflow = the recipe card in the box `.github/workflows` (one file, one plan)
- event = the bell that starts the cooking (`on:`)
- job = one cook who prepares one dish alone
- runner = a clean kitchen place for this cook (`runs-on:`)
- step = one line of the recipe, done from top to bottom
- `run` = the cook does it himself, with shell commands
- `uses` = the cook takes a ready-made sauce that somebody else prepared (an action)
- `actions/checkout` = fetching the ingredients from the store room, because the place starts empty

The keys that you need on the first day:

```
key        where        plain meaning
---------  -----------  -----------------------------------------
name       top          title on the website
on         top          which events start the workflow
jobs       top          the jobs, each with a name of your choice
runs-on    in a job     the kind of runner
steps      in a job     the list of steps
uses       in a step    take a ready action, with a version
with       in a step    settings for that action
run        in a step    your own shell commands
```

🎬 **What the system does, step by step.** Ravi opens a pull request.

```
event                             folder on the runner      status on the page
--------------------------------  ------------------------  ------------------
pull request opened               no runner yet             waiting
GitHub gives the job a runner     empty                     running
step 1: uses actions/checkout     Makefile, price.py, ...   running
step 2: run make test, code 2     the same                  red cross
runner is thrown away             gone                      red, merge blocked
Ravi pushes a repair              a new, empty runner       running
step 1, step 2, both code 0       Makefile, price.py, ...   green tick
```

Without step 1 the folder is still empty, and `make` says that it has no Makefile.

## Learn

### 1. The file, line by line

GitHub looks for workflow files in one place: `.github/workflows/`, with the ending
`.yml` or `.yaml`.

```
$ cat .github/workflows/checks.yml
name: Checks
on:
  push:
    branches: [main]
  pull_request:

jobs:
  test:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v7
      - name: Unit tests
        run: make test
```

Read it from the top. The workflow is called "Checks". Two events start it. It has
one job with the name `test`. The job runs on a machine with Ubuntu 24.04 and has
two steps: get the code, run the tests.

`v7` was the newest main version of this action when we checked in December 2026.
Versions move on, so look at the release page of an action before you copy a line.

The label `ubuntu-latest` also works. It points to the newest *stable* image and
moves to a newer system from time to time. A fixed label moves only when you say so.

### 2. The events: when does it run?

`on:` lists the events. The most useful ones are:

- `push`: commits arrive. `branches: [main]` limits it to pushes to `main`.
- `pull_request`: a request is opened, reopened, or gets new commits.
- `schedule`: at fixed times, written in cron style. It may start late when GitHub is busy.
- `workflow_dispatch`: a person presses the button "Run workflow".

Why both `push` and `pull_request`? The first checks what is really on `main` after
a merge. The second checks a proposal before the merge. If you write `push` without
`branches`, a commit in an open pull request starts two runs.

For `pull_request`, GitHub does not test your branch alone. It makes a temporary
merge of your branch with `main` and tests that. So a run can be red although your
branch is fine alone, because `main` has moved on. If the request has a merge
conflict, there is nothing to test, and the workflow does not start.

### 3. uses and run

A step is one of two kinds, never both:

- `run:` holds shell commands, the same ones as in your terminal.
- `uses:` takes an **action**, a ready program from another repository. The part after `@` is the version.

Settings for an action go under `with`:

```
      - uses: actions/setup-python@v7
        with:
          python-version: "3.14"
```

This step installs a Python version and makes it the default. The quotes are the
lesson from YAML.

`actions/checkout` is the step that you need almost always. The runner does not get
your code by itself. By default checkout fetches only the newest commit, not the
whole history. If a step needs old commits or tags, set `fetch-depth: 0`.

Do not look for an action for everything. If one line of shell does it, write the
line. An action is foreign code that runs with your rights (more in lesson 8).

### 4. Each run step is a new shell

A trap for almost everybody: two `run` steps do not share a shell. We can play it at
home, because a step is only a script that is given to `bash`:

```
$ bash -e -c 'cd docs; colour=red; ls'
index.txt
$ bash -e -c 'pwd; echo "colour is: $colour"'
/home/ravi/tea-app
colour is:
```

The second shell starts again in the project folder and knows nothing about the
variable. Files stay, because the job keeps its folder until the end. So:

- write commands that belong together in one step, with `run: |`
- or give the step a folder: `working-directory: docs`
- write values for later steps into the file that `$GITHUB_ENV` names: `echo "COLOUR=red" >> "$GITHUB_ENV"`

On Linux, `run` starts bash with `-e`, so it stops at the first failed command. The
rule `pipefail` is **not** on by default. You get it with `shell: bash` in the step,
or with your own `set -o pipefail`.

### 5. Reading a red log

The steps are ordinary commands, so the most important part of the log is what you
know from home (`grep` keeps only the interesting lines):

```
$ make test 2>&1 | grep -e File -e Error
  File "/home/ravi/tea-app/test_price.py", line 7, in test_two_teas
  File "/home/ravi/tea-app/price.py", line 2, in total
NameError: name 'tax' is not defined. Did you mean: 'max'?
make: *** [Makefile:3: test] Error 1
$ make test > /dev/null 2>&1; echo $?
2
```

On the website you open the tab **Actions** or the red cross at the commit, then
the run, then the job. The step that failed is usually open already. GitHub adds one last
line: `Error: Process completed with exit code 2.`

That last line is never the cause. It only says that the command failed. Go
**up** from there to the first real error. Here it is `NameError: name 'tax' is not
defined`, in `price.py`, line 2.

Then repeat exactly this command on your laptop, repair, run it again, and push. If
you cannot repeat it, compare the environments, as in lesson 4.

### 6. The required check on a pull request

A red cross alone stops nobody. Somebody in a hurry can still press "Merge". So the
owner of the repository protects `main`: **Settings**, then **Rules** (or
**Branches**), then a rule for `main` that requires status checks. There you pick
the check by its name. For our file this is the job, `test`.

Three details save you confusion:

- GitHub offers only checks that ran in this repository in the last seven days. So let the workflow run once first.
- If you rename the job, the rule still waits for the old name. The page then shows that it is waiting for a status.
- A job that is skipped by an `if` counts as success. A whole workflow that did not start because of a `paths` filter stays "pending" and blocks the merge.

Now the chain is complete: propose, check, review, merge. For private repositories
some of these rules need a paid plan.

## Do it
Open the lab. You write a workflow, repair two broken ones, and read a red log. A
small program in the lab plays GitHub, so you see each run without an account.

## Check yourself
Take the quiz: events, `uses` and `run`, and what makes a merge impossible.

## Interview angle
Explain your own workflow file from top to bottom in one minute. Say why checkout is
there, why both events are there, and which check is required for a merge.
