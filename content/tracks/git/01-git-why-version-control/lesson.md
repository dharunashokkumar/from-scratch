---
id: git-why-version-control
title: "Why version control, and your first five terminal commands"
track: git
level: 0
minutes: 20
prerequisites: []
skills: [version-control-basics, terminal-navigation, git-vs-github]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Almost every software team uses Git, from a two-person startup to very large
companies. It answers the questions that hurt most: who changed this, when,
why, and how do we get the old version back? You type Git commands in a
terminal, so this lesson also gives you the five commands you need to feel at
home there. You need no knowledge before this page.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Your project is a growing child, and Git is the
**family photo album**. You do not film every second. At a good moment you
take a photo, write one line under it, and stick it in the album. Years later
you can open any page and see exactly how things looked that day.

- project folder = the child as it looks right now (your files)
- commit = one photo (a saved copy of the files you gave to Git, at one moment)
- commit message = the line written under the photo (why you saved)
- author and date = who held the camera, and when
- commit hash = the number printed on the back of the photo (a name like `f8a8b41`)
- repository = the whole album (every photo, in order)
- clone = a full second album at grandmother's house (nothing is missing)
- GitHub = a shelf in a safe public place where the family keeps one album to share

Three ways people keep old versions:

```
way               plain meaning                            consequence
----------------  ---------------------------------------  ------------------------------------
copy and rename   report_v2.docx, report_final_REAL.docx   nobody knows which one is right
cloud drive       keeps old versions of ONE file           no reason why, no group of files together
Git               a photo of ALL files, with a message     any old version back in one command
```

🎬 **What happens, step by step.** Ravi writes the menu of his tea shop and
saves three photos of it.

```
Ravi does                            menu.txt now              album (repository)
-----------------------------------  ------------------------  --------------------------------------
starts                               does not exist            empty
writes "tea 10"                      tea 10                    empty (nobody took a photo yet)
saves commit "Add menu with tea"     tea 10                    f8a8b41
adds "coffee 20"                     tea 10 / coffee 20        f8a8b41
saves commit "Add coffee"            tea 10 / coffee 20        f8a8b41 <- 9ae3645
adds "samosa 15"                     tea / coffee / samosa     f8a8b41 <- 9ae3645
saves commit "Add samosa"            tea / coffee / samosa     f8a8b41 <- 9ae3645 <- 4b45146
deletes menu.txt by mistake          (gone)                    all three photos are still there
asks Git for 4b45146                 tea / coffee / samosa     nothing was lost
```

If Ravi had forgotten to save the last commit, the samosa line would be gone
for good: Git can bring back a version that you committed, not one that you
never saved.

## Learn

### 1. What version control means

**Version control** is a tool that remembers the versions of your files
that you tell it to keep. Pressing Ctrl+S is not enough: you make a **commit**. A commit stores four things:

1. What the files that Git looks after were like.
2. Who saved it.
3. When.
4. Why, in one short message.

It also remembers which commit came just before it, its **parent**. That is
how the commits form one line, from the newest back to the first. Later, with
branches, two lines can join, and such a commit has two parents.

So you can compare today with last week, find the change that broke the
program, or go back. A team can also work on the same files at the same time,
and Git joins the work.

Git works best with text: code, notes, settings. Big videos are a bad fit,
because Git keeps every committed version and the project becomes huge. Keep
files with passwords out of Git too. Lesson 12 shows how.

### 2. Git is not GitHub

Beginners mix these two up, and interviewers like to ask.

| | Git | GitHub |
|---|---|---|
| What | a program on your computer | a website |
| Job | saves versions, joins work | stores a shared copy, adds reviews and issues |
| Internet needed | no | yes |
| Similar tools | Mercurial, Subversion | GitLab, Bitbucket |

You can use Git for years with no GitHub account. The other way round does
not work well: GitHub is built around Git projects, so its pages make sense
once you know what a commit is. Linus Torvalds, who made Linux, wrote Git in 2005.
GitHub started in 2008 as a place to put Git projects online.

This whole track works without an account. Lesson 9 shows how to connect to
GitHub when you want to.

### 3. Open a terminal and look around

A **terminal** is a window where you type commands instead of clicking.

- Windows: install Git from git-scm.com, then open **Git Bash**.
- Mac: open **Terminal**. If Git is missing, type `git --version` and macOS
  offers to install it.
- Linux: open the app called Terminal. On Ubuntu, Ctrl+Alt+T opens it.

You see a **prompt**, often ending in `$`. It means "your turn". Type a
command, press Enter, read the answer. In this track `$` marks the lines you
type; do not type the `$` itself.

Your terminal is always standing inside one folder. Two commands tell you
where you are and what is around you:

- `pwd` prints the folder you are in ("print working directory").
- `ls` lists what is inside it.

```
$ pwd
/home/ravi
$ ls
$ mkdir tea-shop
$ ls
tea-shop
```

The first `ls` printed nothing because the folder was empty. In a terminal,
silence usually means "all fine".

### 4. Make a folder and walk into it

- `mkdir name` makes a folder ("make directory").
- `cd name` walks into it ("change directory").
- `cd ..` walks one folder up. Two dots always mean "the folder above".

```
$ cd tea-shop
$ pwd
/home/ravi/tea-shop
$ cd ..
$ pwd
/home/ravi
```

The path `/home/ravi/tea-shop` reads like an address: inside `home`, inside
`ravi`, there is `tea-shop`.

If a name is wrong, the terminal tells you and nothing is harmed. Names are
exact on Linux: `Tea-Shop` and `tea-shop` are two different folders there. Two keys
save you typing. Tab completes a name after its first letters: type `cd te`,
press Tab, and the terminal fills in the rest. The up arrow brings back the
command you typed before, so you can fix one letter and try again. When you
are lost, type `pwd`, then `ls`. That pair gets you out of almost every
confusion.

### 5. Write into a file and read it

`cat file` prints what is inside a file. It is the fifth command. To put text
into a file, use `echo` with an arrow:

- `>` writes the file fresh. Old content is erased.
- `>>` adds a line at the end. Old content stays.

```
$ echo "tea 10" > menu.txt
$ cat menu.txt
tea 10
$ echo "coffee 20" >> menu.txt
$ cat menu.txt
tea 10
coffee 20
$ echo "samosa 15" > menu.txt
$ cat menu.txt
samosa 15
```

Look at the last step. One arrow instead of two, and tea and coffee vanished
without a warning. This is the exact pain that Git takes away: if the file had
been committed, one command would bring it back.

If you type a name that does not exist, you get an answer like this:

```
$ cat nope.txt
cat: nope.txt: No such file or directory
```

Read it from the right: what went wrong, for which file, in which command.

### 6. Every copy holds the full history

Older tools (Subversion) keep the history on **one central server**. If the
server is down, you cannot save a version. Git is **distributed**: each copy
of the project holds the complete history.

Here Ravi has three commits. Anu copies the project with `git clone`. Then
Ravi's folder is deleted:

```
$ git clone tea-shop anu-copy
Cloning into 'anu-copy'...
done.
$ rm -rf tea-shop
$ git -C anu-copy log --oneline
4b45146 Add samosa
9ae3645 Add coffee
f8a8b41 Add menu with tea
```

Anu still has every version with its message. (`log --oneline` prints the
history, newest first. `-C anu-copy` means "do it in that folder".) That is
why Git also works on a train with no internet, and why a dead laptop does not
kill a project.

`rm -rf` deletes a folder at once, with no bin to restore from. Use it only
when you are sure.

## Do it
Open the lab. You will move around the terminal, write two files, and meet a
folder full of `report_final_REAL` copies. You need no Git commands yet.

## Check yourself
Take the quiz: Git or GitHub, what a commit stores, and which folder you are in.

## Interview angle
"What is Git and how is it different from GitHub?" is a common warm-up. Say
one clear line for each, then add "distributed: every clone has the full
history". That one word shows you understand it.
