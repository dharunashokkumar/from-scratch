### Q: How do you look at a 10 GB log file without killing the server?
**Mode:** no-ai

Never `cat` it or open it in a normal editor: that floods the terminal or
loads it into memory. Use:
- `tail -n 200 app.log` for the newest lines, `tail -f` (or `tail -F` to
  survive rotation) to follow it live.
- `less app.log`: it reads pages on demand; `G` jumps to the end, `?ERROR`
  searches backwards, `q` quits.
- `grep -n 'ERROR' app.log | tail` to find matches, or
  `grep -c ERROR app.log` to count.
- `head`, `wc -l` and `ls -lh` for size and shape.

On systemd machines, `journalctl -u app --since '10 min ago' -f`.

**Follow-ups:**
- What is the difference between `tail -f` and `tail -F`? (-F reopens the file by name after logrotate replaces it.)
- How would you see logs between two times? (`journalctl --since/--until`, or `sed -n '/10:00/,/10:05/p'` on timestamped lines.)

### Q: A config change broke a service. How do you find what changed?
**Mode:** no-ai

Compare with a known-good copy: `diff -u app.conf.bak app.conf` (or the
package default, or Git: `git diff`, `etckeeper`). `-u` shows context with
`-`/`+` lines. Also check timestamps: `ls -l --time-style=full-iso` and
`find /etc -mmin -60 -type f` for files edited in the last hour. Then roll
back the one line, validate with the service's own check (`nginx -t`,
`sshd -t`), reload, and watch its log.

**Follow-ups:**
- Why validate before restart? (A bad config can stop the service from starting at all; `nginx -t` catches it while the old process still serves.)
- How do you keep /etc under version control? (etckeeper, or config management like Ansible so the repo is the source of truth.)

### Q: How do you exit vim, and how do you make a quick edit in it?
**Mode:** no-ai

Esc to make sure you are in Normal mode, then `:q` (quit), `:q!` (quit and
discard), `:wq` or `:x` (save and quit). Quick edit: `vim +/port app.conf`
opens at the first match, `i` to insert, type, Esc, `:wq`. Useful keys: `dd`
delete line, `u` undo, `/text` search, `n` next. On a box with only `vi`
(vim-tiny or busybox), the same keys work.

**Follow-ups:**
- How do you open a file read-only? (`view file` or `vim -R file`.)
- Which editor do `crontab -e` and `git` use? (The one in `$VISUAL` or `$EDITOR`; set `export EDITOR=nano` in your shell profile.)

### Q: How do you write a multi-line config file from a script?
**Mode:** no-ai

Use a heredoc:
```
cat > /etc/myapp/app.conf <<'EOF'
port=8080
log_dir=/var/log/myapp
EOF
```
Quote the delimiter (`'EOF'`) to keep `$` literal; leave it unquoted when you
want variables expanded. With `sudo`, the redirect is opened by your own
unprivileged shell, so write through tee instead:
`sudo tee /etc/myapp/app.conf >/dev/null` followed by the same heredoc. For a
single value in an existing file, `sed -i.bak 's/^port=.*/port=9090/' app.conf`
edits in place and keeps a backup.

**Follow-ups:**
- Why does `sudo echo x > /etc/file` fail with permission denied? (The redirect is opened by your unprivileged shell, not by sudo.)
- What does `<<-EOF` do? (Strips leading tab characters, so you can indent the heredoc body in scripts.)

### Q: An AI assistant wrote this to change the port in a config: `sed 's/8080/9090/g' app.conf > app.conf`. Review it.
**Mode:** ai-pair

Two bugs:
1. `> app.conf` truncates the file **before** sed reads it, so you end up
   with an empty config. Never redirect into the file you are reading.
2. `s/8080/9090/g` replaces every 8080 anywhere: a `metrics_port=18080` or an
   upstream URL would change too.

Fixed:
```
cp app.conf app.conf.bak
sed -i 's/^port=8080$/port=9090/' app.conf
diff app.conf.bak app.conf      # must show exactly one changed line
```
Anchor the pattern (`^`, `$`) to the exact key, edit in place with `-i`, and
verify with `diff`. In an interview, say how you caught it: run the AI's
command on a copy first and look at the result before touching the real file.

**Follow-ups:**
- How else can you safely write to the same file? (Write to a temp file and `mv` it over the original, which is also atomic.)
- How would you make the change idempotent in automation? (Ansible's `lineinfile`, or a sed that sets `port=` to the value whatever it was before.)
