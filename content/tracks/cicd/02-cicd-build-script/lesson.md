---
id: cicd-build-script
title: "One command builds the project"
track: cicd
level: 1
minutes: 30
prerequisites: [cicd-what-is-devops]
skills: [build-scripts, exit-codes, make]
interview_modes: [no-ai]
---

## Why it matters
A CI server is a machine without common sense. It runs a command and looks at one
number to decide between green and red. If your build needs seven steps from a
chat message, no server can do it, and a new colleague loses a day. If your script
hides a failure, the server shows green for a broken program. So the first real
piece of a pipeline is a small, honest build script.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You ask a **helper** to pack a lunch box from a list.

- script = the list of steps
- command = one step on the list
- exit code = the helper's answer after a step: 0 means "done", any other number means "there was a problem"
- `set -e` = the rule "if a step fails, stop and tell me"
- `set -u` = the rule "if a word on the list is unknown, stop, do not guess"
- `pipefail` = the rule "if two helpers work hand in hand, report the one who failed"
- `dist` folder = the packed lunch box
- Makefile = a card on the wall with short names for several lists

What each rule changes:

```
rule              without it                           with it
----------------  -----------------------------------  ----------------------------
set -e            a failed step is ignored             the script stops there
set -u            an unknown variable is empty text    the script stops there
set -o pipefail   only the last part of a pipe counts  a failure in any part counts
```

🎬 **What the program does, step by step.** The list has a typing mistake in step 2.

```
step                          exit code   without set -e        with set -e
----------------------------  ----------  --------------------  ----------------
1  mkdir -p dist              0           go on                 go on
2  cp app.py prcies.py dist/  1           go on, box half full  STOP
3  echo "Build finished"      0           says "finished"       never reached
end of the script             -           0 = green, a lie      1 = red, the truth
```

Without `set -e`, the last line decides, so a half empty box is reported as ready.

## Learn

### 1. One command, from a clean start

**Building** means making something that can run from the files you wrote. For C++
it is compiling. For a small Python app it can be: check the files, collect them,
pack them. The result goes into one folder, often called `dist` or `build`.

A good build has four habits:

1. **One command**, for example `./build.sh`, without questions to the user.
2. **A clean start.** It deletes its old result first, so no old file slips in.
3. **The result is not in Git.** `dist/` stands in `.gitignore`, because anybody can build it again.
4. **It works from any folder.** The line `cd "$(dirname "$0")"` moves to the folder of the script first.

The same command is used by you, by a new colleague and by the CI server. If only
the server can build, you search for mistakes in the dark.

### 2. The exit code is the answer

Each program ends with a number, the **exit code**. The variable `$?` holds the
one of the last command:

```
$ grep -q tea menu.txt
$ echo $?
0
$ grep -q juice menu.txt
$ echo $?
1
```

`0` means success. Every other number, from 1 to 255, means "not successful", and
each program decides what its numbers mean. For `grep`, 1 is "nothing found" and 2
is a real error, such as a missing file.

The words `&&` and `||` use the same number. `./build.sh && ./deploy.sh` starts the
second script only if the first one returned 0.

A script ends with the exit code of its last command, or with the number you give:
`exit 1`. Print the reason for a failure as well, best with `>&2`. That sends the
text to the error output, so it does not get mixed with the real result.

### 3. A script that lies

By default the shell runs the next line, whatever happened before:

```
$ cat bad.sh
#!/bin/bash
mkdir -p dist
cp app.py prcies.py dist/
echo "Build finished"
$ ./bad.sh
cp: cannot stat 'prcies.py': No such file or directory
Build finished
$ echo $?
0
```

The copy failed, because `prices.py` is misspelled. Still the script says
"finished" and returns 0. A CI server reads only the number, so it shows green and
the next step may deploy a broken folder. The message in the log helps nobody,
because few people read the log of a green run.

This is worse than a script that crashes. A crash costs minutes today. A false
green costs hours next week, when users report the problem and nobody suspects the
build. So the first line after `#!/bin/bash` should change this behaviour.

### 4. The line set -euo pipefail

```
$ sed -i 's/^mkdir/set -euo pipefail\nmkdir/' bad.sh
$ ./bad.sh
cp: cannot stat 'prcies.py': No such file or directory
$ echo $?
1
```

Now it stops at the failed copy with exit code 1. The line has three parts. `-e`
stops at a failed command. `-u` stops at a variable that was never set, for
example a misspelled `$FODLER`. `-o pipefail` concerns pipes:

```
$ cat sales.txt | sort
cat: sales.txt: No such file or directory
$ echo $?
0
$ set -o pipefail
$ cat sales.txt | sort
cat: sales.txt: No such file or directory
$ echo $?
1
```

A **pipe** `|` sends the output of one program into the next. Normally only the
last one counts, and `sort` was happy to sort nothing.

You will meet one surprise with `-e`: a `grep` that finds nothing returns 1 and
stops the script, although nothing is broken. If "not found" is allowed, say so:
`grep juice menu.txt || true`. The part after `||` runs only when the left side
fails, and `true` always succeeds. Use it for single commands that may fail, never
as a habit to make red lines disappear.

### 5. The limits of set -e

`set -e` is a seat belt, not a driver. Where the shell *asks* whether a command
works, a failure does not stop the script: after `if`, after `!`, and on the left
side of `&&` or `||`. That rule also covers everything inside a function that is
called there:

```
$ cat trap.sh
#!/bin/bash
set -euo pipefail
check() {
  grep -q juice menu.txt
  echo "check done"
}
if check; then echo "juice is on the menu"; fi
$ bash trap.sh
check done
juice is on the menu
```

The `grep` failed, but the function went on, and its last command, `echo`, was
successful. The way out is to say it yourself: `grep -q juice menu.txt || return 1`.

One more trap is `local x=$(command)`: here `local` succeeds and hides the failure.
Write `local x` and `x=$(command)` on two lines.

### 6. Short names with make

`make` is an old and widely used tool. A **Makefile** lists **targets** (names),
what they need, and the commands:

```
$ cat Makefile
.PHONY: build clean
build: dist/tea-app.tar.gz

dist/tea-app.tar.gz: app.py prices.py
	mkdir -p dist
	tar -czf dist/tea-app.tar.gz app.py prices.py

clean:
	rm -rf dist
$ make build
mkdir -p dist
tar -czf dist/tea-app.tar.gz app.py prices.py
$ make build
make: Nothing to be done for 'build'.
```

The second run does nothing, because the packed file is newer than its sources.
That saves time in big projects. Each command line must begin with a **tab**, not
with spaces. `make` stops at the first command that fails.

`.PHONY` says: `build` and `clean` are only names, not files. Without it, a file
called `clean` would make `make clean` do nothing. A server can now run `make
build` and does not need to know what is behind it.

## Do it
Open the lab. You write a build script that cannot lie, repair one that does, and
put a Makefile in front of both.

## Check yourself
Take the quiz: exit codes, the three rules, and where they do not help.

## Interview angle
"What does `set -euo pipefail` do?" Name the three parts with one example each.
Then add a limit, for example a function called inside `if`. That second half
shows that you have really used it.
