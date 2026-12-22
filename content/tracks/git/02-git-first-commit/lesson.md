---
id: git-first-commit
title: "Your first commit"
track: git
level: 0
minutes: 25
prerequisites: [git-why-version-control]
skills: [git-config, git-init, git-add, git-commit, commit-messages]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Everything else in Git is built on one small loop: change a file, choose it,
save it with a message. You will repeat this loop many times a day at work.
After this lesson you can put any folder of yours under version control and
read its history.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You run a small **photo studio** for your project.
You buy an album, you call the people who should be in the picture, you press
the button, and you write one line under the photo.

- `git config user.name` = your name stamp (printed on each photo you take)
- `git init` = buying an empty album and putting it in the folder
- `.git` = the album itself (a hidden folder)
- `git status` = looking through the camera: who is in the frame, who is not
- `git add` = calling a file in front of the camera
- `git commit` = pressing the button
- `-m "..."` = the line under the photo
- `git log` = turning the pages, newest photo first

What Git can say about a file:

```
word in git status              plain meaning                     what you do next
------------------------------  --------------------------------  ---------------------
Untracked files                 Git has never saved this file     git add, or ignore it
Changes to be committed         in front of the camera, ready     git commit
Changes not staged for commit   saved before, edited since then   git add, then commit
working tree clean              nothing new since the last photo  keep working
```

🎬 **What Git does, step by step.** Ravi has a folder `tea-shop` with one file
`menu.txt` (tea 10, coffee 20).

```
Ravi types                            menu.txt is            history after it
------------------------------------  ---------------------  ------------------------------
(nothing yet)                         a plain file           there is no album
git init                              untracked              empty album
git add menu.txt                      ready for the photo    still empty
git commit -m "Add menu with ..."     saved                  ad12fea
echo "samosa 15" >> menu.txt          edited, not ready      ad12fea
git add menu.txt                      ready again            ad12fea
git commit -m "Add samosa at ..."     saved                  ad12fea <- cf743ca
git commit -m "nothing"               saved, no new edit     no new commit: Git refuses
```

If Ravi had skipped the second `git add`, Git would have answered "no changes
added to commit", and the samosa line would not be in the history.

## Learn

### 1. Tell Git who you are

Each commit carries a name and an email. You set them once per computer:

```
$ git config --global user.name "Ravi Kumar"
$ git config --global user.email "ravi@example.com"
$ git config --global init.defaultBranch main
$ git config --global user.name
Ravi Kumar
```

`--global` means "for all my projects on this computer". Git writes the
answers into a small text file, `.gitconfig`, in your home folder. The third
line says that new projects start on a line of work called `main`. Branches
come in lesson 6; for now `main` is just a name.

This is not a login. Git does not check the name, and there is no password.
It is a label, so use your real one: teammates search the history by it. On
GitHub, use the email of your account, because GitHub matches commits to
people by email. The last command, with no value after it, reads the setting
back.

### 2. Turn a folder into a repository

A **repository** (short: repo) is a folder whose history Git keeps. Before
that, Git says so clearly:

```
$ git status
fatal: not a git repository (or any of the parent directories): .git
$ git init
Initialized empty Git repository in /home/ravi/tea-shop/.git/
$ ls
menu.txt
$ ls -A
.git
menu.txt
```

`git init` made one hidden folder, `.git`. Names that start with a dot are
hidden, and `ls -A` shows them. The full history lives inside `.git`. Your own
files stay where they were.

Two warnings. Do not delete `.git`: the files stay, but the local history is
gone. And run `git init` inside the project folder, not in your home folder,
or Git will look at all your private files.

### 3. Choose files with git add

`git status` is the command to type when you are unsure. It changes none of
your files, and it often tells you the next command.

```
$ git status
On branch main

No commits yet

Untracked files:
  (use "git add <file>..." to include in what will be committed)
	menu.txt

nothing added to commit but untracked files present (use "git add" to track)
```

**Untracked** means that Git sees the file but has not saved it yet. Now
choose it:

```
$ git add menu.txt
$ git status
On branch main

No commits yet

Changes to be committed:
  (use "git rm --cached <file>..." to unstage)
	new file:   menu.txt
```

The file is now **staged**: chosen for the next commit. `git add` prints
nothing when it works. You can name several files, `git add a.txt b.txt`.
`git add .` takes everything below the current folder, so look at the status
first.

### 4. Save with git commit

```
$ git commit -m "Add menu with tea and coffee"
[main (root-commit) ad12fea] Add menu with tea and coffee
 1 file changed, 2 insertions(+)
 create mode 100644 menu.txt
$ git status
On branch main
nothing to commit, working tree clean
```

Read the answer piece by piece. `main` is the branch. `root-commit` marks the
first commit, the one without a parent. `ad12fea` is the short **hash**, the
commit's name. Yours will differ, because the hash is computed from the
content, the author, the time, the message and the parent. "2 insertions" are two new
lines.

`-m` gives the message. Without `-m`, Git opens a text editor and waits. If
that is `nano`, type the message, then Ctrl+O, Enter, Ctrl+X. If it is `vim`,
type `:q!` and Enter to leave, and the commit is cancelled.

### 5. Do the loop again and read the history

```
$ echo "samosa 15" >> menu.txt
$ git add menu.txt
$ git commit -m "Add samosa at 15 rupees"
[main cf743ca] Add samosa at 15 rupees
 1 file changed, 1 insertion(+)
$ git log --oneline
cf743ca Add samosa at 15 rupees
ad12fea Add menu with tea and coffee
```

You need `git add` again, even though Git knows the file. Adding chooses this
new version. Plain `git log` shows more: the full hash, author and date.

```
$ git log
commit cf743ca7c4f83171cfd73f0a8262d4f566a057cc
Author: Ravi Kumar <ravi@example.com>
Date:   Tue Dec 1 11:35:00 2026 +0530

    Add samosa at 15 rupees
...
```

A long log opens in a viewer. Space goes down, `q` leaves.

### 6. Messages that help, and small commits

Write the message as an order: "Add samosa", "Fix total for empty cart". A
good test: "If applied, this commit will **add samosa at 15 rupees**."

| Weak | Better |
|---|---|
| update | Raise tea price to 12 |
| fixed bug | Fix crash when the cart is empty |
| final final | Add opening hours for Sunday |

Keep the first line short, about 50 letters. If the reason is not clear from
it, leave an empty line and explain why below.

Put one idea in one commit. A price change and a new page are two commits.
Small commits are easier to read, and easier to undo one by one. A good moment
to commit is when one small thing works.

### 7. Two answers you will meet

```
$ git commit -m "nothing"
On branch main
nothing to commit, working tree clean
```

This is not a problem. There is nothing new to save.

```
$ git commit -m "no identity"
Author identity unknown

*** Please tell me who you are.
...
```

Git has no name or email for you. Run the two `git config` lines from chunk 1
and commit again. Your staged files are still staged. Git often prints the
exact command you need in its message, so read the answer before you search the
web. People who do this look calm in interviews, because they do not guess:
they read, then act.

## Do it
Open the lab. You get a folder with a list of books and no Git. Set your name,
make the repository, save two commits with good messages and store the history
in a file.

## Check yourself
Take the quiz: what each command of the loop does, and what `git status` tells
you.

## Interview angle
"What happens when you run `git add` and then `git commit`?" Say: add chooses
the version of a file for the next snapshot, commit saves the snapshot with
author, time, message and a link to the commit before it. Then mention that
the hash names the commit.
