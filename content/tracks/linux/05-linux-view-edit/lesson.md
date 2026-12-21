---
id: linux-view-edit
title: Viewing and editing files
track: linux
level: 0
minutes: 20
prerequisites: [linux-files-dirs]
skills: [cat-less, head-tail, wc-file-diff, nano-vim, heredoc]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Servers are run through text files: configs in `/etc`, logs in `/var/log`.
During an incident you read the last lines of a log, compare a config with
the version that worked yesterday, and change one value. You must do this
fast, in a terminal, often inside an editor you did not choose.

## Picture
![diagram](diagram.d2)
![vim modes](diagram-vim.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A text file is a **long register book** kept at a shop
counter. Every line is one entry, written one under the other, newest at the
bottom. The shop never tears pages out; it keeps adding at the end. A log file
is exactly that kind of register.

- cat = photocopy **every page** and dump them on the table at once (short books only)
- less = sit down and read **page by page** with a bookmark; you can search and go back; the book is never changed
- head = read only the **first few entries** (the start of the book)
- tail = read only the **last few entries** (the newest ones)
- tail -f = sit next to the register and **watch new entries being written**, until you stand up (Ctrl-C)
- wc = **count** the entries (lines), the words, or the letters (bytes)
- diff = put **two copies side by side** and mark only the lines that are different
- file = **open the box and look inside**, ignoring the label stuck on the outside (the file name)
- nano = a **pencil** with the instructions printed on its side (the key list at the bottom)
- vim = a **fountain pen with a cap**: cap on (Normal mode) you can only point and move; take the cap off (`i`) to write; put the cap back (Esc); `:wq` = close the book and put it on the shelf
- `>` = tear out **all** the pages, then write fresh; `>>` = turn to the **last page** and add at the end
- heredoc = **dictate a whole page** at once; you say "EOF" when you are done
- .bak copy = a **photocopy kept in the drawer** before you change anything

Which tool to grab:

```
tool              plain meaning                        consequence
----------------  -----------------------------------  -------------------------------------------
cat app.log       print the whole file                 long files fly off the screen
cat -n app.log    print it with line numbers           handy to say "look at line 3"
less app.log      page by page, search with /word      file not changed; q quits
head -n 3 app.log first 3 lines                        default is 10 lines
tail -n 5 app.log last 5 lines                         the newest entries of a log
tail -f app.log   last 10 lines, then keep waiting     runs until you press Ctrl-C
wc -l app.log     count lines, print number + name     "20 app.log"
wc -l < app.log   count lines from stdin               only "20" (no name to print)
diff a b          print only the lines that differ     no output + exit code 0 = identical
file x            say what the bytes really are        ignores the name: "gzip compressed data"
echo x > f        write f, erase old content first     old lines are gone
echo x >> f       add one line at the end of f         old lines are kept
```

Vim's three modes (the cap of the pen):

```
mode           keys do                     get in             get out
-------------  --------------------------  -----------------  ---------------------
Normal         move, delete, give orders   start here, Esc    i (to Insert), : (to command line)
Insert         type text into the file     i  a  o            Esc
Command line   :w save  :q quit  :q! drop  :  (from Normal)   Enter runs it, Esc cancels
```

🎬 **What the system does, step by step.** The lab gives you `app.log`
(20 lines, one per minute from 10:01 to 10:20), two configs that differ in one
line, `app.conf` (4 lines, `port=8080`) and a file called `mystery.dat`.

```
command (root, in /lab)                  state after it
---------------------------------------  ----------------------------------------------------
wc -l < app.log                          prints 20
head -n 1 app.log                        prints 2026-12-21T10:01:00Z INFO GET /api/items/1 200
tail -n 5 app.log > last5.txt            screen: nothing. last5.txt = 5 lines, 10:16 .. 10:20
grep -c ERROR app.log                    prints 2   (10:07 order=1007, 10:14 order=1014)
diff config-old.conf config-new.conf     prints 3c3 / < max_connections=100 / --- / > max_connections=200
                                         exit code 1 (1 = "files differ")
file mystery.dat                         prints mystery.dat: gzip compressed data, from Unix, ...
cp app.conf app.conf.bak                 app.conf.bak = exact copy, port=8080
vi app.conf                              Normal mode, cursor on line 1 "# app settings"
   3G                                    cursor on line 3 "port=8080" (first letter p)
   $                                     cursor on the last character: the final 0
   x  (round 1)                          line 3 = port=808
   x  (round 2)                          line 3 = port=80
   x  (round 3)                          line 3 = port=8
   x  (round 4)                          line 3 = port=    (cursor on "=")
   a                                     Insert mode, typing goes AFTER the "="
   type 9090                             line 3 = port=9090 (still only in vim's memory)
   Esc                                   back to Normal mode
   :wq  Enter                            file written to disk, vim exits
diff app.conf.bak app.conf               prints 3c3 / < port=8080 / --- / > port=9090
cat > motd.txt <<'EOF'                   shell starts collecting lines, prompt shows ">"
   Welcome to the lab                    collected 1 line
   Owner: ops-team                       collected 2 lines
   Port: 9090                            collected 3 lines
   EOF                                   end marker seen: cat writes 3 lines into motd.txt
```

What if you type `echo "port=9090" > app.conf` to "change one line"? The `>`
empties the file first, so `app.conf` now holds one line and the comment, the
host and the workers lines are gone. Use `sed -i` or an editor, and keep the
`.bak` copy.

## Learn

### 1. Print a whole file: `cat`

`cat app.conf` prints every line of the file to the screen, top to bottom.
It is perfect for short files such as a 4-line config. Add `-n` to number the
lines:

```
$ cat -n app.conf
     1	# app settings
     2	host=0.0.0.0
     3	port=8080
     4	workers=4
```

The name comes from "concatenate" (join): `cat a b` prints `a` and then `b`
as one stream. Do not `cat` a 2 GB log: it floods your terminal for minutes.

### 2. Read a big file page by page: `less`

`less file` shows one screen at a time and never changes the file. Inside it:

| Key | Does |
|---|---|
| Space / `b` | next page / back one page |
| `/word` then Enter | search forward for "word" |
| `n` / `N` | next match / previous match |
| `G` / `g` | jump to the end / the start |
| `q` | quit |

`less +F file` starts in follow mode, like `tail -f`. Press Ctrl-C to stop
following and look around, then `F` to follow again.

### 3. The start and the end: `head` and `tail`

Logs grow at the bottom, so the newest lines are the last ones. With the
lab's `app.log`:

```
$ head -n 3 app.log
2026-12-21T10:01:00Z INFO GET /api/items/1 200
2026-12-21T10:02:00Z INFO GET /api/items/2 200
2026-12-21T10:03:00Z WARN slow query took 111ms
$ tail -n 5 app.log
2026-12-21T10:16:00Z INFO GET /api/items/16 200
2026-12-21T10:17:00Z WARN slow query took 629ms
2026-12-21T10:18:00Z INFO GET /api/items/18 200
2026-12-21T10:19:00Z INFO GET /api/items/19 200
2026-12-21T10:20:00Z INFO GET /api/items/20 200
```

1. Without `-n`, both print 10 lines.
2. `tail -f app.log` prints the last 10 lines and then **waits**. Every new
   line the app writes appears at once. Ctrl-C stops it; the file is fine.
3. `tail -F` (capital F) also survives log rotation: when the old file is
   renamed and a new one created, it reopens the new one. `tail -f` would keep
   staring at the old, renamed file.
4. For systemd services the same idea is `journalctl -u name -f`.

### 4. Count: `wc`

`wc` (word count) counts lines, words and bytes:

```
$ wc app.log
 20 105 981 app.log
$ wc -l app.log
20 app.log
$ wc -l < app.log
20
```

Step by step: `20` lines, `105` words (pieces split by spaces), `981` bytes.
`-l` asks for lines only, `-w` for words, `-c` for bytes. The surprise is the
last command: with `<` the shell opens the file and hands its contents to
`wc` on standard input, so `wc` never learns the name and prints only the
number. That is the form you want inside scripts and in the lab.

`wc -l` counts newline characters. A last line with no newline at the end is
not counted.

### 5. What is it really: `file`

A name like `mystery.dat` or `backup.txt` is only a label. `file` reads the
first bytes (the "magic number" every format starts with) and tells you the
truth:

```
$ file mystery.dat
mystery.dat: gzip compressed data, from Unix, original size modulo 2^32 29
$ file app.conf
app.conf: ASCII text
$ file -b mystery.dat
gzip compressed data, from Unix, original size modulo 2^32 29
```

`-b` (brief) leaves out the name. If `cat` shows garbage, run `file` first:
the data may be compressed (`zcat` it) or a program, not text.

### 6. Compare two files: `diff`

`diff old new` prints only the lines that differ. With the lab's configs:

```
$ diff config-old.conf config-new.conf
3c3
< max_connections=100
---
> max_connections=200
```

Read it like this:
1. `3c3`: line 3 of the first file must be **c**hanged into line 3 of the
   second. Other letters: `a` (lines **a**dded), `d` (lines **d**eleted).
2. `<` lines come from the **first** file (old).
3. `---` separates the two sides.
4. `>` lines come from the **second** file (new).

`diff -u` gives the unified format you will see in Git and in code review:

```
$ diff -u config-old.conf config-new.conf
--- config-old.conf	2026-12-21 14:14:30.387005769 +0000
+++ config-new.conf	2026-12-21 14:14:30.387005769 +0000
@@ -1,4 +1,4 @@
 host=0.0.0.0
 port=5432
-max_connections=100
+max_connections=200
 log_level=info
```

Lines with `-` were removed, lines with `+` were added, lines with a space are
unchanged context. `@@ -1,4 +1,4 @@` means "lines 1-4 of the old file, lines
1-4 of the new one".

Exit codes matter for scripts: `0` = identical (and **no output at all**),
`1` = different, `2` = trouble (for example a missing file). `diff -q` only
says whether they differ.

### 7. Edit by hand with `nano`

`nano app.conf` opens the file and you simply type. The bottom two lines list
the keys; `^` means Ctrl and `M-` means Alt.

1. Move with the arrow keys and fix the text.
2. Ctrl-O ("write Out") saves. nano shows the file name; press Enter to accept.
3. Ctrl-X exits. If you did not save, it asks "Save modified buffer?": `Y`
   saves, `N` throws the changes away.
4. Ctrl-W searches ("Where is"), Ctrl-K cuts a line, Ctrl-U pastes it.

### 8. Edit by hand with `vi` / `vim`

`vi` is on almost every Linux system, even tiny containers (the lab has
`vim-tiny`, started with `vi`). It has **modes**, so the same key does
different things depending on where you are:

| You are in | Keys do | Get there |
|---|---|---|
| Normal mode | move and give commands | start here; Esc from anywhere |
| Insert mode | type text | press `i` (before cursor), `a` (after), `o` (new line below) |
| Command line | save, quit | press `:` in Normal mode |

Survival kit, in Normal mode: `i` to type, Esc to stop typing, `:wq` Enter to
save and quit, `:q!` Enter to quit without saving, `/word` to search, `dd` to
delete a line, `x` to delete one character, `u` to undo, `3G` to jump to line 3.

The classic panic: you type `:wq` while still in Insert mode, and the letters
`:wq` land in your file. Fix: Esc first, then `:wq`. Esc never hurts, so when
lost, press it.

### 9. Edit by script: `>`, `>>`, heredoc, `sed -i`

Automation never opens an editor.

1. `echo "line" > file` writes the file. If it existed, it is **emptied first**.
2. `echo "line" >> file` adds one line at the end and keeps the rest.
3. A **heredoc** writes many lines with one command:
   ```
   cat > /etc/app.conf <<'EOF'
   port=8080
   log_level=info
   EOF
   ```
   The shell collects every line up to a line that is exactly `EOF`, then
   feeds them to `cat`, which writes them to the file. The word is your
   choice (`EOF`, `END`); it must stand alone on its line.
4. Quoting the marker matters. With `PORT=9090`, `<<EOF` turns a body line
   `port=$PORT` into `port=9090`; `<<'EOF'` keeps it as the literal text
   `port=$PORT`.
5. `sed -i 's/^port=.*/port=9090/' app.conf` replaces the matching line in
   place and leaves every other line alone. Run it without `-i` first to
   preview the result on the screen. (More on sed in the text tools lesson.)

### 10. The safe-edit habit

1. `cp app.conf app.conf.bak` before you touch a live config.
2. Edit (nano, vi or sed).
3. `diff app.conf.bak app.conf` and confirm that **only** the line you meant
   changed.
4. Reload the service, and if it breaks, `cp app.conf.bak app.conf` puts the
   old one back in one second.

## Do it
Open the lab: you will pull lines out of a log, count it, spot the one
changed line between two configs with `diff`, identify a mystery file, edit
a config in nano or vim, and write a file with a heredoc.

## Check yourself
Take the quiz: head vs tail, reading diff output, and escaping vim.

## Interview angle
"How do you watch a log live?" (`tail -f`, `journalctl -f`) and "how do you
exit vim?" are classic. The deeper test is the habit: read the newest lines
first, compare against a known-good config, back up before you edit.
