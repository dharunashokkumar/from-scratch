### Q: What is the difference between a shell variable and an environment variable?
**Mode:** no-ai

A shell variable (`x=1`) lives only in the current shell. An environment
variable is one marked with `export`, so it is copied into every child
process the shell starts. The copy goes one way: a child cannot change the
parent's environment. That is why `./script.sh` cannot change your current
directory or variables, but `source script.sh` can (it runs in the same
shell). You can also set a variable for a single command: `TZ=UTC date`.
Check with `env`, `printenv NAME`, or for a running process
`tr '\0' '\n' < /proc/<pid>/environ`.

**Follow-ups:**
- A service works when you start it by hand but not from systemd. Why might that be? (systemd does not read your .bashrc: different PATH and variables. Set them with Environment= or EnvironmentFile=.)
- Why do changes to ~/.bashrc not show in your open terminal? (It is read when a shell starts. Run `source ~/.bashrc` or open a new shell.)

### Q: You get "command not found" for a tool you just installed. How do you debug it?
**Mode:** no-ai

1. Find where it is: `dpkg -L pkg | grep bin`, or `find / -name tool -type f 2>/dev/null`.
2. Look at the search list: `echo "$PATH"`. Is that folder in it?
3. `command -v tool` / `type -a tool` show what the shell would run and any
   other copies earlier in PATH.
4. Check the file is executable (`ls -l`) and its shebang points to a real
   interpreter (a wrong `#!` also gives "not found" style errors).
5. Fix: add the folder to PATH in `~/.bashrc` (user) or `/etc/profile.d/x.sh`
   (all users), or link the tool into `/usr/local/bin`. If the shell cached an
   old location, run `hash -r`.

**Follow-ups:**
- What is exit code 127? (Command not found. 126 means found but not executable.)
- Why is putting `.` (current dir) in PATH a bad idea? (A file named `ls` in any folder you cd into could run instead of the real one.)

### Q: Write a script that alerts when any filesystem is above N percent used.
**Mode:** no-ai

```bash
#!/bin/bash
set -euo pipefail
usage() { echo "usage: $(basename "$0") THRESHOLD" >&2; exit 2; }
[ "$#" -eq 1 ] && [[ "$1" =~ ^[0-9]+$ ]] || usage
threshold="$1"
alert=0
while read -r pct mount; do
  pct="${pct%\%}"
  if [ "$pct" -gt "$threshold" ]; then
    echo "ALERT $mount ${pct}%"
    alert=1
  fi
done < <(df --output=pcent,target -x tmpfs -x devtmpfs | tail -n +2)
exit "$alert"
```
Points the interviewer looks for: argument check with a usage message on
stderr, quoting, exit codes a caller can use (0 OK, 1 alert, 2 usage),
`df --output` for exactly the columns you need (one line per filesystem),
skipping tmpfs, and no parsing of plain
`ls`-style output with fragile `cut` column counts.

**Follow-ups:**
- How would you also alert on inodes? (`df -Pi`, same loop on the IUse% column.)
- How would you run it every 5 minutes and get notified? (cron or a systemd timer; send output to a webhook or the journal with logger.)

### Q: What does `set -euo pipefail` do, and what are its traps?
**Mode:** no-ai

- `-e`: exit when a command fails.
- `-u`: using an unset variable is an error (stops `rm -rf "$DIR/"` with an
  empty DIR from becoming `rm -rf /`).
- `-o pipefail`: a pipe fails if any part fails.

Traps: `-e` is ignored inside `if`, `&&`/`||` lists and functions called from
them; `grep` exits 1 when it finds nothing, which stops the script (use
`grep ... || true` when "no match" is fine); `cmd | head` may fail with
SIGPIPE under pipefail; for optional variables use `${VAR:-default}`. Strict
mode is a safety net, not a substitute for checking what matters.

**Follow-ups:**
- How do you clean up a temp dir even when the script fails? (`trap 'rm -rf "$tmp"' EXIT`.)
- How do you find bugs before running? (`shellcheck script.sh`, and `bash -n` for syntax.)

### Q: An AI assistant wrote this cleanup script for old logs. Review it before it goes into cron.
**Mode:** ai-pair

```bash
#!/bin/bash
LOG_DIR=$1
cd $LOG_DIR
rm -rf $(ls | grep .log)
echo "cleaned"
```
Problems:
- No argument check and no strict mode. If `$1` is empty, `cd` with no
  argument goes to `$HOME`, and the script deletes log-like files there.
- If `cd` fails (typo, missing dir) the script keeps going and deletes in the
  wrong directory. It still prints "cleaned" and exits 0, so cron never
  reports a problem.
- Unquoted `$LOG_DIR` and `$(ls ...)` break on spaces; parsing `ls` is fragile.
- `grep .log` is a regex: `.` matches any character, so `catalog.txt`
  matches. It also ignores age, so it deletes today's logs too.
- `rm -rf` on files is more force than needed.

Safer version:
```bash
#!/bin/bash
set -euo pipefail
dir="${1:?usage: cleanup.sh LOG_DIR}"
[ -d "$dir" ] || { echo "no such dir: $dir" >&2; exit 2; }
find "$dir" -maxdepth 1 -type f -name '*.log' -mtime +7 -print -delete
```
How to verify: run with `-print` and without `-delete` first on a copy, run
`shellcheck`, test with an empty argument and a missing dir and confirm the
exit code is non-zero. Say this out loud in the round: what you checked,
what you changed, and how you proved it.

**Follow-ups:**
- Why might logrotate be a better tool here? (It rotates, compresses and keeps N copies, and handles open files.)
- How do you make the cron job report failures? (Non-zero exit plus output to the journal or mail; or a systemd timer, whose failures show in `systemctl --failed`.)
