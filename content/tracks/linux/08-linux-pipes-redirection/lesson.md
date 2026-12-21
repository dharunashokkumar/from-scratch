---
id: linux-pipes-redirection
title: Pipes, redirection and exit codes
track: linux
level: 1
minutes: 25
prerequisites: [linux-view-edit]
skills: [std-streams, redirection, pipes, tee, here-docs, exit-codes, pipefail]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every log you save, every script that checks "did it work?", every one-liner that
chains `grep | sort | uniq` uses the ideas in this lesson. Get them wrong and
errors vanish, cron jobs fail silently, and a broken pipeline still reports
success. Interviewers love the `2>&1` question because it shows if you really
understand streams.

## Picture
![diagram](diagram.d2)

Why the order of `2>&1` matters:

![order](diagram-order.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A running program is a **worker at a desk** with
one in-tray and two out-chutes. Paper comes in through the in-tray. Good
results go down one chute, complaints go down the other. Out of the box,
the in-tray is fed by your keyboard and **both chutes empty onto the same
window** (your screen), so they look like one stream. They are not.

- stdin (fd 0) = the **in-tray** (what the worker reads)
- stdout (fd 1) = the **results chute** (normal output)
- stderr (fd 2) = the **complaints chute** (errors and warnings)
- fd (file descriptor) = the **number painted on each chute**: 0, 1, 2
- `>` = point a chute at a **bin** (a file), emptying the bin first
- `>>` = point a chute at a bin and **keep what is already in it**
- `<` = fill the in-tray from a **folder** (a file) instead of the keyboard
- `2>&1` = bend the complaints chute so it goes **wherever the results chute goes right now**
- /dev/null = a **shredder**: whatever goes in is gone
- `|` (pipe) = a **conveyor belt** from one worker's results chute to the next worker's in-tray
- tee = a **photocopier on the belt**: one copy into a folder, one copy rides on
- here-doc (`<<'END'`) = a **note you write on the spot** and drop into the in-tray
- exit code = the **slip** each worker leaves when done: 0 = all good, 1-255 = something went wrong
- `$?` = the **latest slip on the board**; the next worker's slip covers it
- `&&` = "next worker starts **only if** the slip says 0"; `||` = "**only if** it does not"
- pipefail = the manager reads **every** slip on the belt, not just the last one

The wiring options:

```
syntax              plain meaning                         consequence
------------------  ------------------------------------  ------------------------------------------
cmd > f             results -> f (same as 1> f)           f emptied first, errors still on screen
cmd >> f            results -> end of f                   old lines kept
cmd 2> f            complaints -> f                       results still on screen
cmd 2> /dev/null    complaints -> shredder                errors silently gone
cmd > f 2>&1        results -> f, then complaints -> f    both in f, in the order they happened
cmd 2>&1 > f        complaints -> screen, results -> f    order trap: errors still on screen
cmd &> f            bash short form of > f 2>&1           both in f
cmd < f             in-tray filled from f                 cmd sees no file name, only data
a | b               a's results -> b's in-tray            a's errors still go to the screen
a 2>&1 | b  (a |& b) results AND complaints -> b          b sees everything
a | tee f | b       copy into f, and pass on to b         f saved, pipeline continues
a && b              b only if a returned 0                stop on first failure
a || b              b only if a returned non-zero         fallback / error message
a ; b               b always                              ignores a's result
```

🎬 **What the shell does, step by step.** The lab's `mixed.sh` prints 3 `OK`
lines on stdout, 2 lines (`ERROR`, `WARN`) on stderr, and exits with code 3.

```
command (root, in /lab)                    wiring and state after it
-----------------------------------------  -------------------------------------------------------
./mixed.sh                                 fd1 -> screen, fd2 -> screen: all 5 lines on screen, $? = 3
./mixed.sh > out.txt 2> err.txt            shell empties out.txt, fd1 -> out.txt
                                           shell empties err.txt, fd2 -> err.txt, then starts mixed.sh
   echo "OK: config loaded"                out.txt: OK: config loaded
   echo "ERROR: disk /data not found" >&2  err.txt: ERROR: disk /data not found
   echo "OK: listening on 8080"            out.txt: 2 lines
   echo "WARN: cache is cold" >&2          err.txt: 2 lines
   echo "OK: ready"                        out.txt: 3 lines
   exit 3                                  screen shows nothing, $? = 3
./mixed.sh >> out.txt 2> /dev/null        out.txt: 6 lines (3 old + 3 new), errors shredded
./mixed.sh > all.txt 2>&1                  step 1: fd1 -> all.txt   step 2: fd2 -> copy of fd1 = all.txt
                                           all.txt: OK, ERROR, OK, WARN, OK (5 lines, real order)
./mixed.sh 2>&1 > wrong.txt                step 1: fd2 -> copy of fd1 = SCREEN   step 2: fd1 -> wrong.txt
                                           screen: ERROR, WARN    wrong.txt: 3 OK lines
./mixed.sh 2>/dev/null | tee tee.txt       tee.txt: 3 OK lines; tee passes the same 3 lines on;
   | wc -l > count.txt                     count.txt: 3
./mixed.sh &>/dev/null; echo $?            prints 3
echo $?                                    prints 0  (the slip of the previous echo; 3 is gone)
./mixed.sh 2>/dev/null | sort -r           sorted.txt: OK: ready / OK: listening on 8080 / OK: config loaded
   > sorted.txt; echo $?                   prints 0  (only sort's slip counts; PIPESTATUS = 3 0)
set -o pipefail                            shell option on
same pipeline again; echo $?               prints 3  (the last non-zero slip in the pipeline)
```

What if your cron job runs `backup.sh 2>&1 > /var/log/backup.log`? The order
is backwards: the log file gets only the normal output, and every error goes
to where stdout pointed before, which for cron is an email nobody reads. Write
`backup.sh >> /var/log/backup.log 2>&1`.

## Learn

### 1. Three streams, three numbers

Every program starts with three open **streams** (channels for data), each with
a number called a **file descriptor** (fd):

| fd | Name | Default | Used for |
|---|---|---|---|
| 0 | stdin | keyboard | input |
| 1 | stdout | screen | normal output |
| 2 | stderr | screen | errors and warnings |

Both 1 and 2 go to the screen, so they look the same, but they are separate.
You can see them: `ls -l /proc/self/fd/` lists the fds of the `ls` process
itself, with `0`, `1` and `2` pointing at your terminal (or at a pipe or a file
if you redirected them).

### 2. Send stdout to a file: `>` and `>>`

**Redirection** points a stream somewhere else. The **shell** does it before
the program even starts; the program just writes to fd 1 as usual.

1. `./mixed.sh > out.txt`: the shell opens `out.txt`, **empties it**, connects
   fd 1 to it, then runs the script. The 3 `OK` lines go into the file; the
   `ERROR` and `WARN` lines still appear on the screen.
2. `./mixed.sh >> out.txt`: same, but opens the file for **append**, so the
   old 3 lines stay and the file now has 6.
3. `> file` with no command empties a file (or creates an empty one).

A safety net: `set -o noclobber` makes `>` refuse to overwrite an existing
file; `>|` forces it.

### 3. Send stderr somewhere else: `2>`

Put the fd number in front: `2> err.txt`. Worked example with one good and one
bad path:

```
$ ls /lab /nope > l.txt
ls: cannot access '/nope': No such file or directory
```

The error reached the screen even though stdout went to `l.txt`. Add
`2> /dev/null` to throw errors away. `/dev/null` is a special device file that
accepts anything and keeps nothing (reading it gives an empty file).

### 4. Both into one file, and the order trap

| Syntax | Meaning |
|---|---|
| `cmd > out.txt` | stdout to a file (overwrite). Same as `1>` |
| `cmd >> out.txt` | stdout to a file (append) |
| `cmd 2> err.txt` | stderr to a file |
| `cmd > all.txt 2>&1` | stdout to the file, then stderr to *where stdout points now* |
| `cmd &> all.txt` | bash shortcut for the line above |
| `cmd < in.txt` | stdin from a file |
| `cmd 2> /dev/null` | throw errors away (`/dev/null` swallows everything) |

**The order trap:** redirections run left to right. `2>&1` means "make 2 a copy
of 1 *as it is right now*". So `cmd 2>&1 > file` sends stderr to the screen
(where 1 pointed at that moment) and only stdout to the file.

Step by step for the right order, `> all.txt 2>&1`:
1. `> all.txt`: fd 1 now points at `all.txt`.
2. `2>&1`: fd 2 becomes a copy of fd 1, so it also points at `all.txt`.

And for the wrong order, `2>&1 > all.txt`:
1. `2>&1`: fd 2 becomes a copy of fd 1, which is still the **screen**.
2. `> all.txt`: fd 1 moves to the file. fd 2 does not follow; it was a copy,
   not a link.

### 5. Feed stdin from a file: `<`

`wc -l < out.txt` prints `6`, while `wc -l out.txt` prints `6 out.txt`. With
`<` the shell opens the file and the program only sees data on fd 0, never the
name. Use it when you want just the number.

### 6. Pipes

A **pipe** `|` connects stdout of one command to stdin of the next:
`grep 500 access.log | wc -l`. Only stdout goes through the pipe; stderr still
goes to the screen. Use `2>&1 |` (or `|&`) to send both.

With the lab script:

```
$ ./mixed.sh | wc -l
ERROR: disk /data not found
WARN: cache is cold
3
$ ./mixed.sh 2>&1 | wc -l
5
```

All commands in a pipeline start **at the same time** and the data flows as
it is produced, so `tail -f app.log | grep ERROR` shows errors live.

### 7. `tee`: save and keep going

`tee` is a T-junction: it copies its input to a file *and* to stdout, so you can
save and keep piping: `make 2>&1 | tee build.log | tail -5`. `tee -a` appends.

A real-world use: `sudo echo "x" > /etc/app.conf` fails with "Permission
denied", because the **shell** (running as you) opens the file, not sudo. The
fix is `echo "x" | sudo tee /etc/app.conf > /dev/null`: now `tee`, running as
root, opens the file.

### 8. Here-docs

A **here-doc** feeds several lines into a command as stdin:

```
cat > app.conf <<'END'
home=$HOME
END
```

With quotes around `'END'` the text is taken literally (`$HOME` stays as is).
Without quotes, bash expands variables first. Run as root, `<<END` writes
`home=/root`, while `<<'END'` writes `home=$HOME`. The end word must be alone on
its line. A one-line cousin, the **here-string**, is `wc -w <<< "one two"`
(prints `2`).

### 9. Exit codes

**Exit codes:** every command ends with a number. `0` means success, anything
else (1-255) means failure. `$?` holds the last one. Read it right away, because
the next command replaces it.

| Code | Usual meaning | Real example |
|---|---|---|
| 0 | success | `true` |
| 1 | general failure, or "no" | `false`; `grep` found nothing |
| 2 | serious trouble / wrong usage | `ls /nope` |
| 126 | found but not executable | running a file without `x` |
| 127 | command not found | a typo in the command name |
| 128+N | killed by signal N | 130 after Ctrl-C (signal 2) |

### 10. Chaining with `&&`, `||` and `;`

| Operator | Runs the next command when |
|---|---|
| `a && b` | a succeeded (exit 0) |
| `a \|\| b` | a failed |
| `a ; b` | always |

`mkdir -p /srv/app && cd /srv/app` never `cd`s into a folder that failed to
appear. Gotcha: `a && b || c` is not an if/else. `c` also runs when `a`
succeeded but `b` failed.

### 11. Pipelines hide failures: `pipefail`

In a pipeline, `$?` is the exit code of the **last** command only. So
`failing-cmd | sort` reports 0, success. `set -o pipefail` makes the pipeline
fail if any command in it fails. Put it at the top of scripts, often as
`set -euo pipefail`.

1. Without it, `./mixed.sh 2>/dev/null | sort -r > sorted.txt; echo $?` prints
   `0`, though `mixed.sh` failed with 3.
2. Bash keeps every code in the array `PIPESTATUS`: right after that pipeline,
   `echo "${PIPESTATUS[@]}"` prints `3 0`.
3. With `set -o pipefail` the same line prints `3`: the rightmost non-zero code.
4. In `set -euo pipefail`, `-e` exits the script on the first failure and `-u`
   treats an unset variable as an error.

## Do it
Open the lab: split a noisy script's output and errors, append, combine, use
`tee`, capture exit codes, see `pipefail` change the result, and write a config
with a here-doc.

## Check yourself
Take the quiz: stream numbers, the `2>&1` order trap, `&&` vs `||`, and pipeline
exit codes.

## Interview angle
Expect "what does `> file 2>&1` do, and why is `2>&1 > file` different?" and
"your cron job fails but you see no error, where did it go?". Show you know that
stderr is separate, that redirections run left to right, and that pipelines hide
failures without `pipefail`.
