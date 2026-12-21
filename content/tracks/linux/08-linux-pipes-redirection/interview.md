### Q: What is the difference between `cmd > file 2>&1` and `cmd 2>&1 > file`?
**Mode:** no-ai

Redirections are processed left to right, and `2>&1` means "point fd 2 at
whatever fd 1 points at right now".

- `cmd > file 2>&1`: fd 1 goes to the file, then fd 2 copies it. Both streams
  land in the file. This is the one you want in cron jobs and scripts.
- `cmd 2>&1 > file`: fd 2 copies fd 1 while it is still the terminal, then
  only fd 1 moves to the file. Errors still appear on the screen.

In bash, `cmd &> file` is a shortcut for the first form. `cmd 2>&1 | other`
is how you send both streams into a pipe (or `|&`).

**Follow-ups:**
- How do you swap stdout and stderr? (`cmd 3>&1 1>&2 2>&3`: use a spare fd as a temporary.)
- Why might lines from stdout and stderr appear in a strange order in a shared log file? (Programs often buffer stdout when it is not a terminal but write stderr at once.)

### Q: A nightly cron job has stopped working and nobody saw an error. How do you investigate?
**Mode:** no-ai

1. Cron mails output or drops it; often there is no log at all. Check
   `grep CRON /var/log/syslog` or `journalctl -u cron` to see if it ran.
2. Make the job capture both streams with a timestamp:
   `0 2 * * * /opt/backup.sh >> /var/log/backup.log 2>&1`.
3. Run it by hand in a cron-like environment (`env -i /bin/bash -c /opt/backup.sh; echo $?`),
   because cron has a tiny PATH and no profile.
4. Check the exit code. If it is 0 but the backup is missing, a pipeline probably
   hid the failure (`pg_dump db | gzip > db.gz` returns gzip's 0). Add
   `set -euo pipefail` to the script.
5. Make failures visible next time: alert on a non-zero exit or on a stale
   success marker.

**Follow-ups:**
- What does `set -e` not catch? (Failures inside `if` conditions, on the left of `&&`/`||`, and in a pipeline without pipefail.)
- How does a systemd timer improve on cron here? (Output goes to the journal automatically and `systemctl status` shows the last exit code.)

### Q: What does `$?` hold, and what are typical exit codes you see in practice?
**Mode:** no-ai

`$?` is the exit status of the last command that finished. `0` is success;
`1` is a general error; `2` is often a usage error (bash builtins, grep for a
real error); `126` means found but not executable; `127` means command not
found; `128+N` means killed by signal N (`130` = Ctrl+C / SIGINT, `137` =
SIGKILL, often the OOM killer, `143` = SIGTERM). `grep` returns 1 when nothing
matched, which is not an error but stops a `set -e` script.

Read `$?` straight away (`rc=$?`), because the next command overwrites it.
For a pipeline, `${PIPESTATUS[@]}` gives every command's code.

**Follow-ups:**
- A container exits with code 137. What do you check first? (Memory limit and OOM kills: `docker inspect` OOMKilled, `dmesg`.)
- How do you make `grep` not stop a `set -e` script when no match is fine? (`grep ... || true`, or test the code explicitly.)

### Q: Explain what `tee` is for, and how you would write to a root-owned file from a sudo pipeline.
**Mode:** no-ai

`tee` copies stdin to stdout and to one or more files, so you can save output
and still see or pipe it: `./deploy.sh 2>&1 | tee deploy.log`. `-a` appends.

`sudo echo x > /etc/file` fails, because the redirection is done by *your*
shell, not by sudo. Use `echo x | sudo tee /etc/file > /dev/null` (or
`sudo tee -a` to append), so the process that opens the file runs as root.

**Follow-ups:**
- Why add `> /dev/null` after `sudo tee`? (To stop the content from also printing to the terminal, e.g. secrets.)
- What is another way? (`sudo sh -c 'echo x > /etc/file'`, but quoting gets messy.)

### Q: An AI assistant wrote this backup line for our script. It "works" in testing. Review it.
**Mode:** ai-pair

```
#!/bin/bash
pg_dump appdb | gzip > /backup/appdb.sql.gz 2>&1 && echo "backup ok" >> /var/log/backup.log
```

Issues:
1. No `pipefail`. If `pg_dump` fails (bad password, DB down), `gzip` still
   succeeds on empty input, the pipeline returns 0, and it logs "backup ok"
   with an almost empty file. That is the dangerous part.
2. `2>&1` is placed after `> file`, so it redirects **gzip's** stderr into the
   compressed file, not pg_dump's. pg_dump's errors go to the terminal (or
   nowhere under cron).
3. It overwrites the last good backup before knowing the new one is good.

Fixed:

```
#!/bin/bash
set -euo pipefail
out=/backup/appdb-$(date +%F).sql.gz
pg_dump appdb 2>> /var/log/backup.log | gzip > "$out.tmp"
mv "$out.tmp" "$out"
echo "$(date -Is) backup ok $out" >> /var/log/backup.log
```

How I verify instead of trusting it: break it on purpose (`pg_dump nosuchdb`),
check that `$?` is non-zero, that "backup ok" is not logged, and that the old
backup is untouched. Then test that `gunzip -t` passes on a good run.

**Follow-ups:**
- How would you check every stage's exit code without pipefail? (`"${PIPESTATUS[@]}"` right after the pipeline.)
- How do you notice if the backup job silently stops running? (Alert when the newest backup is older than a day, not only on failures.)
