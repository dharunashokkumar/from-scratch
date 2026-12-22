---
id: git-remotes-github
title: "Remotes and GitHub: share your commits"
track: git
level: 1
minutes: 30
prerequisites: [git-merge]
skills: [git-remote, git-push, git-fetch, git-pull, ssh-keys]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
So far your commits live on one laptop. Work in a team means that you send
commits to a shared copy and receive the commits of others. "What is the
difference between fetch and pull?" is asked in many junior interviews, and a
rejected push happens to everybody in the first week.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The family has a **shared cupboard** at grandmother's
house with one photo album in it. Everyone has a full album at home too. Now and
then people drive there to bring new photos or to copy the ones they miss.

- remote = the cupboard (another copy of the repository, somewhere else)
- `origin` = the usual name for that address in your phone book
- `git clone` = your first visit: you copy the complete album
- `git push` = you put your new photos into the shared album
- `origin/main` = your note at home: "this was the last page when I looked"
- `git fetch` = you look into the cupboard, bring the new photos home in an envelope and update the note
- `git pull` = fetch, and then you also stick the photos into your own album
- rejected push = somebody added pages since your last visit: get those first

The commands side by side:

```
command                     talks to the server  changes origin/main  changes your files
--------------------------  -------------------  -------------------  ------------------
git status                  no                   no                   no
git fetch                   yes, reads           yes                  no
git pull                    yes, reads           yes                  yes
git push                    yes, writes          yes                  no
git merge origin/main       no                   no                   yes
```

🎬 **What Git does, step by step.** Anu pushes the commit `e7736ad` (juice). Ravi
has `fdc5b60` as his newest commit.

```
event                 server main  Ravi: origin/main  Ravi: main  Ravi's menu.txt
--------------------  -----------  -----------------  ----------  ---------------
before                fdc5b60      fdc5b60            fdc5b60     3 lines
Anu: git push         e7736ad      fdc5b60 (old)      fdc5b60     3 lines
Ravi: git status      e7736ad      fdc5b60 (old)      fdc5b60     says "up to date"
Ravi: git fetch       e7736ad      e7736ad            fdc5b60     3 lines
Ravi: git status      e7736ad      e7736ad            fdc5b60     says "behind by 1"
Ravi: git pull        e7736ad      e7736ad            e7736ad     4 lines, with juice
```

If Ravi trusts "up to date" without a fetch, he builds on old work: `git status`
only compares with his last note and does not ask the server.

## Learn

### 1. A remote is a name for another copy

A **remote** is a repository somewhere else, saved under a short name. It can be
a web address on GitHub or, as here, a folder on the same machine. Git treats
both the same way.

```
$ git remote add origin ~/remote/tea-shop.git
$ git remote -v
origin	/home/ravi/remote/tea-shop.git (fetch)
origin	/home/ravi/remote/tea-shop.git (push)
```

`origin` is only a custom, not a special word. For a GitHub project the address
looks like `git@github.com:ravi/tea-shop.git` or
`https://github.com/ravi/tea-shop.git`.

A server copy is usually **bare**: it holds the history but no working files,
because nobody edits there. Its folder name often ends in `.git`. You make one
with `git init --bare`, and the lab uses exactly that in place of GitHub.

### 2. The first push

```
$ git push -u origin main
To /home/ravi/remote/tea-shop.git
 * [new branch]      main -> main
branch 'main' set up to track 'origin/main'.
$ git status
On branch main
Your branch is up to date with 'origin/main'.

nothing to commit, working tree clean
```

Read it as "send my branch `main` to `origin`". Push sends commits, not files
that you have only edited. `-u` (long form `--set-upstream`) makes Git remember
the pair, so from now on `git push` and `git pull` are enough. That connected
branch is called the **upstream** branch.

If you forget `-u` on a new branch, Git answers "has no upstream branch" and
prints the full command to copy.

### 3. Clone: start from the shared copy

Most of the time the project exists already. Then you do not need `git init`:

```
$ git clone ~/remote/tea-shop.git anu-shop
Cloning into 'anu-shop'...
done.
$ git log --oneline
fdc5b60 Add samosa
70ce5e1 Add menu
```

Clone makes the folder, copies the whole history, sets `origin` to the address
you gave, and connects `main` with `origin/main`. The last word, `anu-shop`, is
the folder name; without it Git uses the name of the project. Go into the folder
with `cd anu-shop` before you type the next Git command.

You clone once per computer. After that you fetch or pull.

### 4. Fetch: look without touching

```
$ git fetch
From /home/ravi/remote/tea-shop
   fdc5b60..e7736ad  main       -> origin/main
$ git status
On branch main
Your branch is behind 'origin/main' by 1 commit, and can be fast-forwarded.
  (use "git pull" to update your local branch)

nothing to commit, working tree clean
```

`git fetch` downloads new commits and moves `origin/main`, Git's note of where
the server's branch is. Your own `main` and your files stay the same. So you can
fetch at any time.

- **behind by 1**: the server has a commit that you do not have.
- **ahead of 'origin/main' by 1 commit**: you have a commit to push.
- **diverged**: both are true.

`git log --oneline main..origin/main` lists what would come in.

### 5. Pull: fetch and then join

```
$ git pull
Updating fdc5b60..e7736ad
Fast-forward
 menu.txt | 1 +
 1 file changed, 1 insertion(+)
$ cat menu.txt
tea 10
coffee 20
samosa 15
juice 30
```

`git pull` does two things: `git fetch`, and then it joins `origin/main` into
your current branch. By default this is a merge, as in lesson 7. It can be set to
a rebase, which you meet in lesson 11.

Because of the second half, a pull can bring a conflict. You solve it like any
other merge conflict. When you want to see first what is coming, fetch, look, and
then merge or pull.

A good habit: pull `main` before you start a new branch.

### 6. When the push is rejected

Anu pushed first. Ravi has a commit of his own:

```
$ git push
To /home/ravi/remote/tea-shop.git
 ! [rejected]        main -> main (fetch first)
error: failed to push some refs to '/home/ravi/remote/tea-shop.git'
...
$ git pull --no-rebase --no-edit
Merge made by the 'ort' strategy.
 hours.txt | 1 +
 1 file changed, 1 insertion(+)
 create mode 100644 hours.txt
$ git push
To /home/ravi/remote/tea-shop.git
   5406599..2c86bbe  main -> main
```

The server refuses, because taking Ravi's version would drop Anu's commit. So he
brings her commit in, then pushes again. Here both sides have new commits, and a
plain `git pull` would ask how to join them. `--no-rebase` says "merge".

Do not answer a rejection with `git push --force`. That would remove Anu's commit
from the server.

### 7. Connect to GitHub, in words

1. Make a free account on github.com. Choose a name that you can put on a CV.
2. Click "New repository" and give it a name. Leave README, `.gitignore` and
   license switched off, or your first push is refused. Copy the address.
3. Prove who you are. GitHub does not accept your account password for Git
   commands. You have two ways:

**SSH key**, for addresses that start with `git@`. `ssh-keygen -t ed25519` makes
two files in `~/.ssh`: `id_ed25519` is the private key and stays on your computer.
`id_ed25519.pub` is the public one. Paste its text into GitHub under Settings,
"SSH and GPG keys". `ssh -T git@github.com` tests it.

**Token**, for addresses that start with `https://`. It is a long secret text
from the developer settings. Give it few rights and an
end date. Git for Windows can also open the browser and do the login for you.

4. `git remote add origin <address>`, then `git push -u origin main`.

Treat the private key and the token like the key of your house.

## Do it
Open the lab. A folder on the same machine plays the server. Push, look at a
teammate's work before you take it, survive a rejected push, and make a key pair.

## Check yourself
Take the quiz: fetch or pull, what `origin/main` is, and what a rejected push
wants from you.

## Interview angle
"What is the difference between git fetch and git pull?" Fetch downloads and
updates `origin/main`, my files stay. Pull is fetch plus a merge, or a rebase,
into my current branch. Then say when you fetch only: when I want to look before
I join.
