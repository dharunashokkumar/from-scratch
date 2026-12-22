---
id: cicd-jobs-cache-artifacts
title: "Several jobs, cache and artifacts"
track: cicd
level: 1
minutes: 35
prerequisites: [cicd-first-workflow]
skills: [jobs, matrix, caching, artifacts]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A pipeline that takes twenty minutes is a pipeline that people avoid. They push less
often, and they start to merge without waiting. Three tools make it fast: several jobs
at the same time, a cache, and artifacts. Interviewers like the question "your
pipeline is slow, what do you do?", and the difference between cache and artifact is
a favourite of its own.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of the kitchen of a **wedding**.

- job = one cook, with an own kitchen that is empty at the start
- several jobs = several cooks who work at the same time
- `needs` = the helper who fills the plates waits until rice **and** curry are ready
- matrix = the same dish, cooked once for each hall, with a small difference
- cache = onions that were chopped yesterday and wait in the fridge
- cache key = the label on the box: "onions, for the recipe of Monday"
- artifact = the finished pot that is carried from one kitchen to the next

If the fridge is empty, the cook chops new onions. That takes longer, but the food is
the same. If the finished pot gets lost, there is no dinner. That is the whole
difference between a cache and an artifact:

```
              cache                          artifact
------------  -----------------------------  -----------------------------
what          things you can make again      a result of this run
for whom      the next runs                  later jobs, and people
if it is gone a slower run                   the next job fails
found by      its key                        its name
example       downloaded packages            the finished program, a report
```

🎬 **What the system does, step by step.** Ravi pushes. The tests run with two Python
versions, and the package may only be built when everything before it is green.

```
time   lint      test (3.13)   test (3.14)   package
-----  --------  ------------  ------------  -----------------------
0:00   running   running       running       waits for lint and test
0:20   green     running       running       waits for test
1:00   green     green         green         running
1:30   green     green         green         green, run is finished
```

One after the other it would be 20 + 60 + 60 + 30 seconds, nearly three minutes. Now
it is one and a half.

Without `needs`, the package job would start at 0:00 too, and there would be a finished
package before anybody knows whether the tests are green.

## Learn

### 1. Jobs run at the same time

Steps in a job run one after the other. Jobs are different: they all start together,
each on its own runner. You can see the gain at home. `&` starts a command in the
background, and `wait` waits for all of them:

```
$ SECONDS=0; sleep 2; sleep 1; echo "$SECONDS seconds"
3 seconds
$ SECONDS=0; (sleep 2 & sleep 1 & wait); echo "$SECONDS seconds"
2 seconds
```

Side by side, the whole takes only as long as the slowest part. When one job must wait
for another, you say so with `needs`:

```
jobs:
  lint:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v7
      - run: make lint
  test:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v7
      - run: make test
  package:
    needs: [lint, test]
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v7
      - run: make package
```

If `lint` or `test` is red, `package` is **skipped**. That is what you want. But
remember from the last lesson that a skipped job does not block a merge. So the rule
for `main` must require `lint` and `test` themselves, not only the last job.

Each job begins with an empty folder, so each one needs its own checkout. Starting a
runner costs time as well, and in private repositories GitHub counts every job as at
least one full minute. Ten jobs of five seconds are slower and more expensive than one
job of fifty seconds. Split where the parts are long.

### 2. The same job for several versions

Your program should work with two versions of Python. You do not copy the job. You give
it a **matrix**, a list of values, and GitHub makes one job for each:

```
  test:
    runs-on: ubuntu-24.04
    strategy:
      fail-fast: false
      matrix:
        python: ["3.13", "3.14"]
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-python@v7
        with:
          python-version: ${{ matrix.python }}
      - run: make test
```

On the page you see two jobs, `test (3.13)` and `test (3.14)`. The quotes are important,
as you know from the YAML lesson.

With two lists you get every combination: three versions and two systems are six jobs.
So a matrix grows quickly. Test what your users really have.

`fail-fast` is on if you say nothing: as soon as one job of the matrix fails, GitHub
stops the others. That saves time. With `false` all of them finish, and you see whether
**one** version is broken or all.

The names of the checks change with a matrix. A rule that requires `test` waits for
ever, because now there is only `test (3.13)` and `test (3.14)`.

### 3. The cache: do not download it again

Most jobs begin with the same boring minute: download the packages. A **cache** keeps
this folder between the runs. The important part is the **key**:

```
      - uses: actions/cache@v6
        id: packages
        with:
          path: .venv
          key: venv-${{ runner.os }}-py3.14-${{ hashFiles('requirements.txt') }}
      - if: steps.packages.outputs.cache-hit != 'true'
        run: make deps
```

`hashFiles` makes a fingerprint of the package list. We can do the same with
`sha256sum`:

```
$ cat requirements.txt
flask==3.1.2
$ sha256sum requirements.txt | cut -c1-12
050b0d2cc1b2
$ echo "requests==2.32.5" >> requirements.txt
$ sha256sum requirements.txt | cut -c1-12
b1c5cb090429
```

The list has changed, so the fingerprint has changed, so the key is new. That is
exactly right:

- **Hit**: the key exists. The folder is restored, and `make deps` is skipped.
- **Miss**: the key is new. `make deps` runs, and when the job ends green, the folder is stored under this key.

A stored key is never overwritten. If you write only `key: packages`, the first folder
stays there for ever, and after a change of the list your tests run with **old**
packages. So put everything into the key that changes the content: the system, the
version of the language, and the hash of the list.

For the usual languages it is shorter. `actions/setup-python` does all this for the
downloads of pip when you write `cache: pip`.

### 4. When the cache is empty

GitHub removes a cache that nobody has used for seven days. A repository has 10 GB by
default, and when it is full, old ones go. A new branch can read the caches of `main`,
but not those of another branch.

So a cache can be gone at any time. The rule: **the job must also be green without it**,
only slower. Two mistakes break this rule:

- The job has only the restore step and no command that makes the folder. It is green until the day when the cache is gone.
- Somebody uses the cache to hand a finished program to the next job.

And never store a password or a token in it. Whoever can open a pull request can often
read the cache of `main`.

Is it worth it? Measure. Restoring a big folder also takes time. If the download needs
six seconds and the cache needs eight, remove the cache.

### 5. Artifacts: carry a result to the next job

The next job has an empty runner, so it does not see your files. An **artifact** carries
them over:

```
  package:
    needs: [lint, test]
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v7
      - run: make package
      - uses: actions/upload-artifact@v7
        with:
          name: tea-app
          path: dist/
          if-no-files-found: error
          retention-days: 7
  try:
    needs: package
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/download-artifact@v8
        with:
          name: tea-app
          path: dist/
      - run: ls dist
```

Three details:

- `needs` is required here too. Without it the second job starts at once and finds no artifact.
- If the path is wrong, the upload only gives a **warning** and stays green. `if-no-files-found: error` makes it red at the right place.
- Each name can be used once in a run. In a matrix, put the value into the name: `report-${{ matrix.python }}`.

People can download artifacts too, on the page of the run. That is useful for a test
report or a screenshot of a failed test. For this, give the upload step the line
`if: always()`, otherwise it is skipped exactly when you need it.

An artifact is not an archive. GitHub deletes it after 90 days, or after
`retention-days`. A version for users belongs into a release or a registry, as you will
see in lessons 9 and 10.

### 6. Do not waste runs

Ravi pushes three times in two minutes. Only the last run is interesting. **Concurrency**
stops the older ones:

```
concurrency:
  group: checks-${{ github.ref }}
  cancel-in-progress: true
```

Runs in the same group do not run side by side. The group here contains the branch, so
Ravi does not stop the run of Anu.

For a **deploy** choose `cancel-in-progress: false`. Two deploys at the same time are
bad, but a deploy that is stopped in the middle is worse. The next one waits.

A job that hangs is the other waste. The default limit is six hours. Write
`timeout-minutes: 10` into each job, and a stuck test ends after ten minutes.

So when somebody says "our pipeline is slow", go in this order: look which step takes
the time, run the cheap checks first, put long parts side by side, cache the downloads,
and stop runs that nobody needs.

## Do it
Open the lab. One long job becomes several: you order them with `needs`, test two menus
with a matrix, hand over a package, and make the second run faster with a cache.

## Check yourself
Take the quiz: cache or artifact, what `needs` does, and why a key has a hash in it.

## Interview angle
Explain the difference between cache and artifact in two sentences, with one example
for each. Then say what you would look at first when a pipeline takes twenty minutes.
