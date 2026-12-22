### Q: What does set -euo pipefail do?
**Mode:** no-ai

It makes a bash script stop on problems. With `-e` it stops when a command fails.
With `-u` it stops when I use a variable that was never set, for example after a
typing mistake. With `-o pipefail` a pipe counts as failed when any part fails, not
only the last one. I put it at the top of build and deploy scripts, because
otherwise a script can fail in the middle and still end with 0.

**Follow-ups:**
- Where does `-e` not help? (In the condition of an `if`, on the left side of `&&` or `||`, and inside functions that are called there.)
- A `grep` without a match stops my script. Why? (`grep` returns 1 when it finds nothing. If that is allowed, handle it with `if` or `||`.)

### Q: What is an exit code, and why does it matter in CI?
**Mode:** no-ai

It is a number from 0 to 255 that each program returns when it ends. 0 means
success, everything else means a problem. A CI server cannot understand the text
in a log. It checks this number after each step and turns the run red when it is
not 0. So my own scripts must pass failures on, for example with `exit 1` and a
clear message.

**Follow-ups:**
- How do you see it in the terminal? (`echo $?` directly after the command.)

### Q: What makes a good build script?
**Mode:** no-ai

1. One command without questions.
2. It starts clean, so old files cannot hide a problem.
3. It stops at the first failure and says why.
4. It does not depend on my current folder or on settings of my laptop.
5. It puts the result in one place that Git ignores.

The same script runs on my laptop and in CI. Then a red run is easy to repeat at
home.

**Follow-ups:**
- What belongs into the README? (The command, and the tools with their versions that must be installed.)

### Q: Why would you use make when you already have shell scripts?
**Mode:** no-ai

`make` gives short names to tasks, so each project can be used the same way: `make
build`, `make test`. It knows which task needs which other task, and it can skip
work when a result is newer than its sources. The long logic can stay in shell
scripts, and the Makefile only calls them. For a tiny project one script is enough.

**Follow-ups:**
- What is `.PHONY` for? (It marks names that are not files, so a file with the same name does not stop the target from running.)
