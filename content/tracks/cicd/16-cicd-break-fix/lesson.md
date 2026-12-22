---
id: cicd-break-fix
title: "Break and fix: read a red pipeline"
track: cicd
level: 2
minutes: 35
prerequisites: [cicd-jenkins-gitlab]
skills: [troubleshooting, reading-logs, exit-codes, flaky-tests]
interview_modes: [no-ai]
---

## Why it matters
Writing a pipeline takes a day. Repairing it is part of the job for years. Many beginners
press "Re-run" three times, and then they change something at random. In an interview you
often hear: "The pipeline is red. What do you do?" With a fixed order of looking you find
most causes in minutes. This lesson gives you that order and the faults that come back
again and again.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You are the **doctor**, the pipeline is the patient.

- red run = the patient says "it hurts"
- first error in the log = the place where it hurts
- lines after it = pain that comes only from the first problem
- exit code = the number on the thermometer
- last green run = the day on which the patient was still healthy
- diff between green and red = what he has eaten since then
- "works on my machine" = "at home I feel fine": home is different from the practice
- flaky test = a pain that comes and goes without a visible reason
- re-run = "take a painkiller": sometimes right, but it cures nothing

Where to look first:

```
what you see                      look at                          typical cause
--------------------------------  -------------------------------  ---------------------------
no run at all                     triggers, branch name, file      wrong branch, wrong folder
run ends at once, no job          the message about the file       indentation, unknown key
one step is red                   first error of this step         code, missing file, version
red, but green after a re-run     the test, network, time          flaky test, slow service
green, but the app is broken      what was really executed         hidden exit code, old files
```

🎬 **What you do, step by step.** One red run, from the message to the repair.

```
step  what you do                          what you learn
----  -----------------------------------  ----------------------------------------
1     open the run, look at the job list   build is red, deploy was skipped
2     open the first red step              "make test", exit code 2
3     go up to the first error             data/menu.csv: No such file
4     compare with the last green run      the commit added a reader for this file
5     guess: the file is not in Git        a guess that you can test
6     test it in a fresh clone             same error at home: the guess is right
7     add the file, push                   green
8     ask: how do we notice it earlier?    a fresh clone before the push
```

If you skip step 3 and read only the last line, you see "Error 2" and know nothing.

## Learn

### 1. Read the log from the first error

The last line of a red step says only *that* it failed. The reason stands higher. Here is a
log with 9 lines. A real one can have 3000:

```
$ grep -n -i error run.log | head -n 1
3:ERROR: data/menu.csv: No such file or directory
$ tail -n 1 run.log
Error: Process completed with exit code 2.
```

Three tests have failed, but there is one cause. Repair the first error, and the others often go away
with it. But read the lines around it: some tools also print the word in a harmless message, such as "0 errors".

On GitHub you can search in the log of a job. When you re-run, you can also switch on **debug logging**.
Then the log shows more detail.

### 2. What the exit code tells you

The number at the end gives a first hint:

```
$ bash -c 'pyhton3 app.py'; echo "exit code $?"
bash: line 1: pyhton3: command not found
exit code 127
$ ls -l build.sh | cut -c1-10
-rw-r--r--
$ bash -c './build.sh'; echo "exit code $?"
bash: line 1: ./build.sh: Permission denied
exit code 126
$ timeout 1 sleep 5; echo "exit code $?"
exit code 124
```

```
code   usual meaning                        first idea
-----  -----------------------------------  --------------------------------------
1, 2   the program itself reports a fault   read its message
126    found, but it may not be executed    the right x is missing
127    command not found                    typing mistake, or not installed here
124    the command timeout stopped it       something hangs or is slow
137    killed from outside, signal 9        often: not enough memory
143    asked to stop, signal 15             cancelled, or a time limit
```

Above, the first command has a typing mistake in its name. The second file is there, but its rights show no `x`. The third one was stopped after a second.

`make` hides the original number. It prints "Error 1" with the code of the command and ends itself
with 2. So look at the line of `make` as well.

These meanings are habits, not laws. A program may use a number in its own way.

### 3. Works on my machine

The runner has a fresh machine and knows only what is **committed**. Your laptop has more. So
ask what is different:

- **Files**: not added, or named in `.gitignore`. Also `Menu.csv` and `menu.csv` are two files on Linux, but usually one on Windows and macOS.
- **Rights**: the execute right is stored in Git. It gets lost easily on Windows.
- **Versions**: another Python, or a package without a fixed version.
- **Settings**: a variable that you have set at home a year ago.
- **Place and time**: time zone, language, a service that runs only on your laptop.

A fresh clone shows the first two at home:

```
$ make test
tea,12
$ git status --short
?? data/
$ git clone -q . ../fresh
$ make -C ../fresh -s test
cat: data/menu.csv: No such file or directory
make: *** [Makefile:2: test] Error 1
```

`??` means that Git sees the file but does not track it. Ignored files are not even shown here. You see them
with `git status --ignored`.

### 4. The workflow does not start, or is invalid

If there is **no run**, the problem is before the first job. Go through this list:

1. Is the file in `.github/workflows/`, with the ending `.yml` or `.yaml`, and pushed?
2. Does the trigger fit? `branches: [master]` never fits a push to `main`.
3. Is there a filter with `paths` that leaves this change out?
4. For a pull request: is there a merge conflict? Then `pull_request` workflows do not run.
5. For a schedule: is the file on the default branch? In a public repository, GitHub also switches schedules off after 60 days without activity.

If the run is **red at once and has no job**, GitHub could not read the file. The page of the run shows a message
about it. Typical are a wrong indentation, a tab, or a key with a typing mistake, such as `runs_on`.

A secret with a wrong name gives no such message. It is simply empty. The step that uses it fails later, with a
message such as "login failed".

### 5. Green, but wrong

This is the worst kind, because nobody looks. In a chain with `|`, the shell takes the exit code of the *last*
command by default:

```
$ bash -e -c 'cat missing.csv | tee test.log; echo "the step goes on"'
cat: missing.csv: No such file or directory
the step goes on
$ bash -e -o pipefail -c 'cat missing.csv | tee test.log; echo "the step goes on"'
cat: missing.csv: No such file or directory
```

The first line hides the failure and goes on. With `pipefail` the chain fails if any part fails, and the step stops.
Other ways to a false green:

- `make test || true`, once added "for a moment"
- `continue-on-error: true` on a step that matters
- a test command that finds no tests and says OK
- a job that was **skipped** because of its `if`, while everybody thinks that it ran
- old files from a cache are tested instead of the new ones

The cure is a **counter-test**: break something on purpose on a branch. If the pipeline stays green, it does not
protect you.

### 6. Flaky tests

A test is **flaky** if it is sometimes green and sometimes red with the same code. Usual causes:

- **Order**: the test expects an order that nobody has promised, for example from a set.
- **Time**: `sleep 2` was enough on your laptop. Tests around midnight fail, too.
- **Chance**: random values without a fixed start value.
- **Neighbours**: two tests use the same file or the same port.
- **Outside**: the test calls a real service on the internet.

First make the fault repeatable. Run only this test many times:

```
for i in $(seq 1 50); do make test > /dev/null 2>&1 || echo "run $i is red"; done
```

Then repair the cause. If that takes longer, take the test out of the required checks, with a ticket and a name.
Do not get used to "just press re-run". People who do this also press it when the failure is real.

A re-run is fine if the cause is clearly outside, for example a download that broke off. If it happens often,
build in a retry for exactly this download.

### 7. Repair in small steps

- **Is `main` red and are others blocked?** Take the change back first with `git revert`, and search in peace.
- **One guess, one change.** With five changes at once, you do not know which one helped.
- **Test at home, if you can.** `make test` in a fresh clone is usually much faster than a push and a wait.
- **Do not repair the test instead of the code.** Change a test only if its expectation is really wrong.
- **Write down the cause** in the commit message: "Add menu.csv, it was ignored by Git".
- **Ask what would have shown it earlier**, and add that.

## Do it
Open the lab. Five small projects have a sick pipeline: red, not started, green but wrong, and flaky. You find each
cause and repair it without cheating the test.

## Check yourself
Take the quiz: exit codes, first error, false green, and flaky tests.

## Interview angle
Tell your order: which job, which step, first error, what changed since the last green run, one guess, one test. Add
one real story from this lab. That is worth more than a list of tools.
