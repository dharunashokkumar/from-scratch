### Q: How does the shell find the program to run when you type a command?
**Mode:** no-ai

Bash checks, in order: aliases, shell keywords, functions, builtins, then
searches each directory in `$PATH` from left to right and runs the first
executable file with that name (it caches hits in a hash table; `hash -r`
clears it). If nothing matches you get `command not found` and exit code 127.
`type -a name` shows every match in order, `command -v name` prints what would
run. A command with a `/` in it (`./deploy.sh`, `/usr/bin/ls`) skips the
search entirely.

**Follow-ups:**
- Why is `.` (the current folder) not in root's PATH? (Someone could drop a fake `ls` in /tmp and you would run it as root.)
- You installed a tool but the shell still runs the old version. Why? (Earlier PATH entry, or bash's hash cache: run `hash -r` or open a new shell.)

### Q: You need a flag you have never used, on a server with no internet. How do you find it?
**Mode:** no-ai

`cmd --help` first, piped through `grep` for a keyword (`ls --help | grep -i
size`). Then `man cmd` and search inside with `/word`. `apropos keyword` finds
which command does something. For builtins, `help cd`. On minimal images where
man pages are stripped, `--help` and `help` still work, and packages often
ship docs in `/usr/share/doc`.

**Follow-ups:**
- What do the numbers in `man 5 passwd` mean? (Manual sections: 1 commands, 5 file formats, 8 admin commands.)
- How do you search man page names offline? (`man -k word`, same as apropos.)

### Q: What is the difference between single and double quotes in bash?
**Mode:** no-ai

Both stop word splitting, so `"my file.txt"` is one argument. Single quotes
are fully literal: nothing inside is expanded. Double quotes still expand
`$VAR`, `$(command)` and backslash escapes. Rule of thumb: always
double-quote variables (`rm "$file"`), so a value with spaces or an empty
value does not break the command.

**Follow-ups:**
- What happens with `rm $file` when file="my notes.txt"? (rm gets two arguments, `my` and `notes.txt`, and may delete the wrong files.)
- How do you put a single quote inside single quotes? (End, escape, reopen: `'it'\''s'`, or use double quotes.)

### Q: Show me how you move fast in a terminal.
**Mode:** no-ai

Tab to complete names (twice to list choices), Ctrl-R to search history and
re-run an old command, Up arrow to edit the last one, Ctrl-A / Ctrl-E to jump
along the line, Ctrl-C to abort, Ctrl-L to clear, `!!` for the last command
(`sudo !!`), `history | grep docker` to find something you ran last week. In a
live interview this matters: typing slowly and retyping long paths burns
minutes.

**Follow-ups:**
- Where is history stored, and when is it written? (`~/.bash_history`, written when the shell exits unless `PROMPT_COMMAND='history -a'`.)
- How do you stop a secret you typed from staying in history? (Start the line with a space when `HISTCONTROL=ignorespace`, or `history -d N`; better, never type secrets on the command line.)

### Q: An AI assistant wrote this to clean old logs: `for f in $(ls /var/log/app/*.log); do rm $f; done`. Review it.
**Mode:** ai-pair

It works on simple names but is fragile:
- `$(ls ...)` output is split on spaces, so `my app.log` becomes two words, and
  `rm my` could delete a different file. Parsing `ls` is a known anti-pattern.
- `$f` is unquoted, same problem again.
- If no file matches, the glob stays literal and `rm` errors.
- It does not even filter "old" files.

Safer: let the shell expand the glob and quote the variable, or use `find`:
```
find /var/log/app -name '*.log' -type f -mtime +7 -print   # dry run first
find /var/log/app -name '*.log' -type f -mtime +7 -delete
```
Verify by running the `-print` version first and checking the list, and test
with a file name that has a space in it.

**Follow-ups:**
- Why print before delete? (A dry run catches a wrong path or pattern before it costs data.)
- How would you keep the newest 5 logs instead of using age? (`ls -t` is still fragile; use `find -printf '%T@ %p\n' | sort -n` or logrotate.)
