---
id: linux-terminal-basics
title: "Terminal basics: commands, options and help"
track: linux
level: 0
minutes: 20
prerequisites: [linux-what-is-os]
skills: [command-anatomy, getting-help, type-which, shell-shortcuts, quoting-basics]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
On a server there is no mouse and no menu. Everything you do is a line of
text. If you can read any command, find its options without Googling, and
type fast with the right shortcuts, every later lesson gets easier. Nobody
remembers every flag; good engineers know how to look them up in seconds.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Typing a command is handing a **slip to a clerk at
a post office counter**. On the slip you write which **service** you want, tick
some **boxes** (express, insured), and list the **parcels**. The clerk cuts the
slip at every space, then decides who does the job: first he checks his
**sticky notes of nicknames**, then whether he can **do it himself** at the
counter, and only then walks down a **fixed list of back rooms**, in order,
until he finds a worker with that name.

- prompt (`root@lab:/lab#`) = the "next please" sign: the clerk is waiting for you
- shell (bash) = the clerk who reads and cuts your slip
- command = the service you ask for (`ls`, `cd`, `echo`)
- options (`-S`, `--all`) = the tick boxes that change how the job is done
- arguments (`/lab/docs`) = the parcels: what the job works on
- alias = a sticky note: "when someone says `ls`, they mean `ls --color=auto`"
- builtin (`cd`, `echo`, `pwd`, `type`) = a job the clerk does himself at the counter
- program (`/usr/bin/uname`) = a worker in a back room
- `$PATH` = the list of back rooms, walked in order; first match wins
- `--help` = the leaflet the worker hands out: short list of tick boxes
- `help` = the clerk's own pocket card for the jobs he does himself
- `man` = the full rulebook (often removed from small servers and containers)
- quotes = envelopes that stop the clerk cutting your words apart
- exit status (`$?`) = the receipt: 0 means done, anything else means a problem
- Tab = the clerk finishes the word you started; Ctrl-C = "cancel that"

How the clerk treats your words (here `HOME=/root` and `x=5`):

```
you type          plain meaning                                  the command receives
----------------  ---------------------------------------------  ---------------------------
my notes.txt      no quotes: cut at every space                  2 words: "my" "notes.txt"
'my notes.txt'    sealed envelope: exactly as typed              1 word:  "my notes.txt"
"my notes.txt"    window envelope: keep spaces, fill in $ blanks 1 word:  "my notes.txt"
my\ notes.txt     backslash: do not cut at this one space        1 word:  "my notes.txt"
'$HOME'           sealed: the $ blank is NOT filled              $HOME
"$HOME"           window: the $ blank is filled                  /root
"$x apples"       window: filled, spaces kept                    5 apples
a    b     c      no quotes: extra spaces vanish                 3 words: a b c
"a    b     c"    quoted: spaces kept exactly                    1 word:  "a    b     c"
```

🎬 **What the shell does, step by step.** You are root in `/lab`. The folder
`/lab/docs` holds `apple.txt` (300 bytes), `banana.txt` (10 bytes) and
`cherry.txt` (5000 bytes). `PATH` is
`/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin`.

```
you type                         what bash does                                  result
-------------------------------  ----------------------------------------------  -------------------------------------------
ls /lab/docs                     sticky note: ls = "ls --color=auto"             apple.txt  banana.txt  cherry.txt     $?=0
ls -S /lab/docs                  option -S = sort by size, largest first         cherry.txt  apple.txt  banana.txt     $?=0
ls -z                            ls does not know option z                       ls: invalid option -- 'z'             $?=2
type cd                          cd is done at the counter                        cd is a shell builtin                 $?=0
type uname                       no sticky note, not a builtin -> walk $PATH
   room 1: /usr/local/sbin/uname   not there
   room 2: /usr/local/bin/uname    not there
   room 3: /usr/sbin/uname         not there
   room 4: /usr/bin/uname          FOUND -> stop (rooms 5-6 never checked)       uname is /usr/bin/uname               $?=0
lss                              no note, no builtin, walk all 6 rooms
   rooms 1-6                       not in any of them -> give up                 bash: lss: command not found          $?=127
echo "Hello, Linux" > g.txt      > empties g.txt, then echo writes into it       g.txt: Hello, Linux
echo again >> g.txt              >> adds at the end, keeps old lines             g.txt: Hello, Linux / again
echo new > g.txt                 > empties g.txt again first                     g.txt: new
touch my notes.txt               cut at the space -> 2 arguments                 two files: "my" and "notes.txt"
touch 'my notes.txt'             quotes -> 1 argument                            one file: "my notes.txt"
```

What if you save two answers with `type cd > types.txt` and then
`type uname > types.txt`? The second `>` empties the file before writing, so
only `uname is /usr/bin/uname` is left; the second line needed `>>`.

## Learn

### 1. The prompt

The **prompt** (`root@lab:/lab#`) means the shell is waiting. Read it left to
right:

1. `root`: the user you are.
2. `lab`: the machine's name (hostname).
3. `/lab`: the current folder (directory) you are in.
4. `#`: you are root, the all-powerful admin. A normal user sees `$` instead.

If there is no prompt, the shell is still busy with your last command. Wait,
or press Ctrl-C to stop it.

### 2. Reading any command line

A command line has three kinds of parts, split by spaces:

```
ls   -l -a    /etc /var
│    └─┬──┘   └───┬───┘
cmd  options   arguments
```

- **command**: the program or builtin to run. Always the first word.
- **options** (flags): change how it behaves. Short form `-l`, can be
  combined (`-la` is the same as `-l -a`); long form `--all`. Some take a
  value: `head -n 5` or the long form `head --lines=5`.
- **arguments**: what to work on, often file names.

Two rules that make reading easier:
1. Options usually come before arguments, but GNU tools accept them anywhere:
   `ls /etc -l` works too.
2. `--` means "no more options after this". `rm -- -n` deletes a file whose
   name really is `-n`.

### 3. The receipt: exit status

Every command ends with a number, its **exit status**. The shell keeps the
last one in `$?`.

| `$?` | Means | Example |
|---|---|---|
| 0 | success | `ls /lab` |
| 1 | general failure | `cat /lab/nope.txt` |
| 2 | wrong usage (bad option) | `ls -z` |
| 127 | command not found | `lss` |

```
$ cat /lab/nope.txt
cat: /lab/nope.txt: No such file or directory
$ echo $?
1
```

Scripts and automation tools decide "did it work?" only from this number.

### 4. Getting help without Google

From fastest to fullest:

| Tool | Use it for | Example |
|---|---|---|
| `cmd --help` | a quick list of options | `ls --help` |
| `help name` | shell builtins (cd, echo, pwd) | `help cd` |
| `man cmd` | the full manual (q to quit) | `man ls` |
| `apropos word` | search manuals by topic | `apropos copy` |

Minimal images (Docker, our lab) strip the manuals, so `--help` and `help`
are what you can count on. In our lab, `man ls` only prints
`This system has been minimized by removing packages and content...`, and
`apropos` gives `command not found`.

How to read a `--help` page, step by step:

1. The first line is the **usage**: `Usage: ls [OPTION]... [FILE]...`.
   Square brackets mean optional, `...` means "you may give several".
2. Each option line shows the short form, the long form, and what it does:
   `-a, --all   do not ignore entries starting with .`
3. The list is long, so search it with a pipe (`|` sends one command's output
   into the next): `ls --help | grep -i size` prints the line
   `-S   sort by file size, largest first`.

For builtins, `help -d` gives a one-line summary:

```
$ help -d cd pwd
cd - Change the shell working directory.
pwd - Print the name of the current working directory.
```

`help pwd` shows its two options: `-L` (the default) and `-P`, "print the
physical directory, without any symbolic links".

### 5. Builtin or program? How bash finds a command

Some commands live inside the shell (**builtins**, like `cd`, `echo`, `pwd`,
`type`); others are files on disk. Bash looks for a name in this order:

1. **alias**: a nickname you or your `.bashrc` defined (`alias` lists them).
2. **builtin**: a command built into bash itself.
3. Each folder in **`$PATH`** (a list of folders separated by `:`), left to
   right. First match wins and the search stops.
4. Nothing found: `command not found`, exit status 127.

```
$ echo $PATH
/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
$ type cd
cd is a shell builtin
$ type ls
ls is aliased to `ls --color=auto'
$ type uname
uname is /usr/bin/uname
$ which tail
/usr/bin/tail
```

- `type` knows about aliases and builtins. Use it first.
- `which` only searches `$PATH`, so `which cd` prints nothing and returns 1.
- `type -a echo` shows every match: `echo is a shell builtin`, then
  `echo is /usr/bin/echo` and `echo is /bin/echo`. The builtin wins.

Why must `cd` be a builtin? A program runs in its own process. If `cd` were a
program, it would change its own folder and exit, and your shell would not
move.

One more message you may see: after you run a program once, bash remembers
where it was. `type uname` then prints `uname is hashed (/usr/bin/uname)`.
Same answer, just cached. `hash -r` makes bash forget.

### 6. Keys that save hours

| Key | Does |
|---|---|
| Tab | complete a command or file name (twice: show choices) |
| Up / Down | previous / next command |
| Ctrl-R | search your history; type part of an old command |
| Ctrl-C | stop the running command |
| Ctrl-L | clear the screen (same as `clear`) |
| Ctrl-A / Ctrl-E | jump to start / end of line |
| Ctrl-U | delete from the cursor back to the start of the line |
| Ctrl-W | delete the word before the cursor |
| Ctrl-D | on an empty line: end the shell (log out) |

`history` lists past commands with numbers; `!42` re-runs number 42 and `!!`
re-runs the last one (`sudo !!` is a classic after "Permission denied").

### 7. echo, saving output, and quoting

`echo Hello` prints its arguments. Two arrows send output into a file:

1. `echo Hello > hi.txt`: `>` **empties** `hi.txt` first (or creates it),
   then writes `Hello`.
2. `echo World >> hi.txt`: `>>` **adds** at the end, keeping old lines.
   Now the file has two lines.

The shell splits on spaces, so `touch my file.txt` makes **two** files, `my`
and `file.txt`. Quotes keep words together:
- `'single quotes'`: exactly as typed, nothing expanded.
- `"double quotes"`: keeps spaces but still expands `$VARIABLES`.
- `echo "home is $HOME"` -> `home is /root`; `echo 'home is $HOME'` -> `home is $HOME`.

Two surprises that catch everyone:
- Without quotes, extra spaces disappear: `echo a    b` prints `a b`, because
  the shell cut it into two words and `echo` puts one space between words.
- The **shell** removes the quotes before the command runs. `echo` never sees
  them, so `echo "Hello, Linux"` writes `Hello, Linux` with no quote marks.

## Do it
Open the lab: you will dig options out of `--help`, tell builtins from
programs, find where a program lives, and handle a file name with a space.

## Check yourself
Take the quiz: command parts, where help lives, and single vs double quotes.

## Interview angle
Interviewers watch how you work as much as what you know. Using `--help`,
Tab and Ctrl-R calmly looks senior. Expect "how does the shell find a
command?" (PATH) and small quoting traps.
