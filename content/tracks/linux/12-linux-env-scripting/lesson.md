---
id: linux-env-scripting
title: Environment variables and shell scripting
track: linux
level: 1
minutes: 35
prerequisites: [linux-text-tools, linux-processes-signals]
skills: [env-vars, path, bash-scripts, script-arguments, exit-codes, strict-mode]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every server job you automate is a small shell script: a health check, a
backup, a deploy step, a disk alert. Many outages start with a script that
kept going after a command failed, or a variable that was empty. Knowing how
variables, `PATH` and exit codes really work turns "it works on my laptop" into
scripts you can trust at 3 a.m.

## Picture
![diagram](diagram.d2)

How the shell finds a command you type:

![diagram](diagram-path.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Your shell is an **office desk**. On the desk are
**sticky notes** with a name and a value (`name=alice`). When you need a job
done, you send a **runner** (a child process) with a **written job card** (a
script). The runner gets a **photocopy** of the notes you marked "copy for
runners", never the others. The runner can scribble on the copy, but your notes
on the desk never change. When the runner comes back, they give you **one
number**: 0 means "done", anything else means "something went wrong".

- variable = a sticky note on the desk (`name=alice`, read it with `$name`)
- environment variable = a note marked "photocopy for runners" (`export name`)
- child process = a runner you send out (any program the shell starts)
- PATH = the list of cupboards the desk searches, in order, for a tool you name
- `~/.bashrc` = the notes you stick on the desk every morning (each new interactive shell)
- script = a job card: commands written down, top to bottom
- shebang `#!/bin/bash` = "give this card to bash" written at the top
- arguments `$1 $2` = the items you hand over with the card, in order
- `$#` = how many items you handed over
- `"$@"` = all items, each still in its own bag
- quoting `"$file"` = keep `my file.txt` in ONE bag (without quotes it spills into two)
- exit code = the one number the runner brings back (`$?` reads the last one)
- `set -e` = the runner stops at the first failed step instead of carrying on
- `set -u` = the runner refuses to use a blank note
- `set -o pipefail` = a conveyor belt fails if ANY station on it fails
- `source file` = you do the job card yourself at your own desk (no runner, so changes stay)

The special names and switches:

```
name         plain meaning                       example / effect
$1 $2 ...    items by position                   disk-alert.sh 90 web1.df -> $1=90, $2=web1.df
$#           how many items                      2
"$@"         all items, each kept whole          "90" "web1.df"
$?           exit code of the last command       0 ok, 1 failed/found problem, 2 used wrongly
$0           the script's own name               ./disk-alert.sh
${x%\%}      x with a trailing % cut off         95% -> 95
${x// /_}    every space in x replaced by _      "IMG 001" -> IMG_001
${1:?msg}    stop with msg if $1 is empty        "1: usage: rename.sh DIR", non-zero exit

set -e       stop at the first failing command   no "backup done" after a failed cd
set -u       unset variable = error              "$1: unbound variable", exit 1
set -o pipefail  pipe fails if any part fails    false | true  -> $? = 1 (not 0)

exit codes you will see: 126 found but not executable, 127 command not found,
                         128+N killed by signal N (130 Ctrl+C, 143 TERM)
```

🎬 **What the shell does, step by step.** The lab's finished alert script runs
as `./disk-alert.sh 90 fixtures/web1.df`. The report file has a header line,
then three filesystems: `/` at 95%, `/data` at 43%, `/run` at 1%.

```
line or event                              state after it
-----------------------------------------  ------------------------------------------------
shell finds ./disk-alert.sh                path has a /, so PATH is not searched; x bit ok
#!/bin/bash                                a new bash (child process) runs the file
set -euo pipefail                          strict mode on
[ "$#" -eq 2 ] || usage                    $# = 2 -> test is true, usage() not called
threshold="$1"; report="$2"                threshold=90   report=fixtures/web1.df
[[ "$threshold" =~ ^[0-9]+$ ]]             "90" is all digits -> ok
[ -r "$report" ]                           file is readable -> ok
alert=0                                    alert=0
tail -n +2 "$report"                       header dropped; 3 lines go into the loop
round 1: read fs ... pct mount             fs=/dev/sda1 pct=95% mount=/
         pct="${pct%\%}"                   pct=95
         [ 95 -gt 90 ] -> true             prints "ALERT / 95%"; alert=1
round 2: read ...                          fs=/dev/sdb1 pct=43% mount=/data -> pct=43
         [ 43 -gt 90 ] -> false            nothing printed; alert stays 1
round 3: read ...                          fs=tmpfs pct=1% mount=/run -> pct=1
         [ 1 -gt 90 ] -> false             nothing printed; alert stays 1
round 4: read finds no more lines          read returns 1 -> while loop stops
[ "$alert" -eq 1 ] -> true                 exit 1   ("OK" is never printed)
back in your shell: echo $?                1
```

What if the backup script has no strict mode and no quotes, and you run it with
no argument? `cd $src` becomes a bare `cd`, which goes to the HOME folder, so
it quietly backs up `/root` instead and still prints "backup done" with exit
code 0.

## Learn

### 1. Variables

A **variable** is a name with a text value: `name=alice`. Read it with `$name`
or `${name}` (the braces help when text follows: `${name}_old`). There must be
**no spaces** around `=`:

```
$ name = alice
bash: name: command not found
```

With spaces, bash thinks you are running a command called `name` with the
arguments `=` and `alice`.

### 2. Environment variables and child processes

A plain variable lives only in the current shell. An **environment variable**
is copied into every **child process** (a program this shell starts).
`export name` marks it for copying. Real output:

```
$ name=alice; bash -c 'echo "child sees: [$name]"'
child sees: []
$ export name; bash -c 'echo "child sees: [$name]"'
child sees: [alice]
$ bash -c 'name=bob'; echo "parent still: $name"
parent still: alice
$ GREETING=hi bash -c 'echo "one-shot: $GREETING"'; echo "after: [$GREETING]"
one-shot: hi
after: []
```

Three rules come out of this:
1. Without `export`, children do not see the variable.
2. The copy goes one way. A child can change its copy; the parent never sees it.
   That is why a script cannot `cd` or set variables in the shell that ran it.
3. `VAR=x cmd` sets VAR for that one command only.

The exception is **source** (or `.`): it runs a file inside the *current*
shell, so its changes stay. Standing in `/tmp`, if `c.sh` contains `cd /etc`, then
`./c.sh; pwd` still prints `/tmp`, but `source ./c.sh; pwd` prints `/etc`.

| Command | What it shows |
|---|---|
| `env` / `printenv HOME` | exported variables |
| `echo "$PATH"` | one variable |
| `declare -p name` | a variable and whether it is exported (`-x`) |

### 3. PATH: how a command is found

**PATH** is a list of folders separated by `:`. On Ubuntu 24.04 as root:

```
/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
```

When you type `ls`, bash works through these steps:
1. If the name contains a `/` (like `./run.sh`), run that exact file. No search.
2. Is it an alias or a function? Use it.
3. Is it a **builtin** (a command inside bash itself, like `cd`)? Use it.
4. Otherwise look in each PATH folder, left to right, and run the first match.
5. No match anywhere: `command not found`, exit code 127.

`type cd` prints `cd is a shell builtin`; `type ls` prints `ls is /usr/bin/ls`;
`command -v ls` prints just `/usr/bin/ls`. The current folder is **not** in
PATH, which is why you type `./script.sh`, not `script.sh`.

### 4. Making it permanent

An interactive bash reads `~/.bashrc` every time it starts. A **login shell**
(SSH, `su -`, `runuser -l`) reads `~/.profile`, and on Ubuntu that file reads
`~/.bashrc` too. So the usual place is the end of `~/.bashrc`:

```
echo 'export PATH="$PATH:$HOME/tools"' >> /home/dev/.bashrc
```

Two surprises:
- Use **single quotes** around the line. With double quotes your own shell
  expands `$PATH` and `$HOME` *now*, and you write root's values into dev's file.
- Ubuntu's `.bashrc` starts with "If not running interactively, don't do
  anything". A plain `bash -c` script never gets your line; `bash -ic` does.
  That is why the lab tests with `bash -ic "command -v mytool"`.

### 5. A script, line by line

```
#!/bin/bash            <- shebang: which program runs this file
set -euo pipefail      <- strict mode (section 9)
threshold="$1"         <- first argument
echo "got $# args: $@"
```

Make it runnable with `chmod +x script.sh`, then run `./script.sh 90`. Errors
you will meet: `Permission denied` with exit 126 (no x bit; `bash script.sh`
still works) and `No such file or directory` with exit 127 (wrong path).

### 6. Arguments and quoting

| Variable | Meaning |
|---|---|
| `$1 $2 ...` | arguments by position |
| `$#` | how many arguments |
| `"$@"` | all arguments, each kept whole |
| `$?` | exit code of the last command |

Run `./args.sh 90 "my file.txt"` with a loop over `"$@"` and one over bare
`$@`:

```
count: 2
quoted: [90]
quoted: [my file.txt]
unquoted: [90]
unquoted: [my]
unquoted: [file.txt]
```

Without quotes the shell splits on spaces. The same thing breaks `ls -l /tmp/$f`
when `f="my file.txt"`: ls looks for `/tmp/my` and `file.txt`. **Quote every
variable**: `"$f"`.

### 7. Exit codes

Every command ends with a number. `0` means success, anything else failure. By
habit `1` means "it failed / found a problem" and `2` means "you used it
wrong". Real values:

```
ls /nope            -> 2      grep -q root /etc/passwd -> 0
grep -q zzz /etc/passwd -> 1  (no match is not a crash, just "no")
```

`a && b` runs b only if a succeeded; `a || b` runs b only if a failed. End your
script with `exit 1` to report failure, so cron, CI and monitoring can react.

### 8. Decisions, loops, functions

```
if [ "$#" -lt 2 ]; then echo "usage: $0 N PATH" >&2; exit 2; fi
for f in /lab/*.log; do echo "$f"; done
while read -r line; do echo "$line"; done < list.txt
greet() { echo "hi $1"; }
```

`[ ... ]` is the `test` command: `-f file` (is a file), `-d dir`, `-r file`
(readable), `-z "$s"` (empty), `-lt -gt -eq` (numbers), `=` (text). `>&2`
sends a message to stderr, so it does not mix with real output. Surprise: if a
`for` pattern matches nothing, the loop runs once with the literal text
`*.JPG`; guard with `[ -e "$f" ] || continue`.

### 9. Strict mode

`set -euo pipefail`:
- `-e` stop at the first failing command,
- `-u` treat an unset variable as an error,
- `-o pipefail` a pipe fails if any part fails, not only the last.

The lab's backup script before and after:

```
before: ./backup.sh /nope  -> "cd: /nope: No such file..." then "backup done", exit 0
after:  ./backup.sh /nope  -> "cd: /nope: No such file...", exit 1
after:  ./backup.sh        -> "$1: unbound variable", exit 1
```

`-e` has a blind spot: a failure inside an `if` condition or on the left of
`&&` does not stop the script. Check those yourself.

Run **shellcheck** (`apt install shellcheck`) on every script. On the old
backup script it warns `SC2086: Double quote to prevent globbing and word
splitting` and `SC2164: Use 'cd ... || exit'`.

## Do it
Open the lab: put a tool on a user's PATH for good, harden a backup script
that lies about success, write a disk alert that other tools can trust, and
rename files with spaces in their names.

## Check yourself
Take the quiz: export and child processes, PATH order, arguments, quoting and
exit codes.

## Interview angle
Expect "write a small script that alerts when disk is above N%" and "why did
this cron script delete the wrong folder?". Interviewers look for quoting,
argument checks with a usage message, meaningful exit codes and strict mode.
In AI-pair rounds, review generated scripts for unquoted variables and missing
error handling before you run them.
