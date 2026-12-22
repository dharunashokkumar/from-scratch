---
id: git-stash-tags-ignore
title: "Stash, .gitignore and tags"
track: git
level: 1
minutes: 25
prerequisites: [git-remotes-github]
skills: [git-stash, gitignore, git-tag, semantic-versioning]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Three small tools make daily work smooth. Stash puts half-done work aside when
somebody calls. A `.gitignore` file keeps passwords and rubbish out of the history. A
tag marks the exact version that you gave to customers. A missing `.gitignore` is one
of the first things a reviewer notices in a student project.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of the **kitchen** of the tea shop. Somebody orders
while you are in the middle of a new dish. You put the half-cooked dish in the fridge,
serve the guest, and take it out again. On the kitchen door hangs a list of things that
do not go into the menu photo. And each printed menu has an edition number.

- half-done edit = the dish on the table
- `git stash push` = put the dish into the fridge, the table is clean
- `git stash list` = open the fridge door and look
- `git stash pop` = take the newest dish out and continue
- `.gitignore` = the list on the door: "not for the photo"
- untracked file = something new on the table that nobody has listed yet
- tag = the edition printed on a menu: "v1.0.0"
- branch = a label that moves on; a tag stays where you put it

The commands:

```
command                       plain meaning                              watch out
----------------------------  -----------------------------------------  ------------------------------
git stash push -m "text"      put edits of tracked files aside           new files stay on the table
git stash push -u             the same, new files too                    ignored files still stay
git stash pop                 bring the newest back, remove it           on a conflict it is kept
git stash apply               bring it back, also keep it in the stash   old entries pile up
git tag v1.0.0                a plain name for a commit                  no author, date or message
git tag -a v1.0.0 -m "text"   a name with author, date and message       use this for releases
git push origin v1.0.0        send the tag                               git push alone sends no tags
```

🎬 **What Git does, step by step.** Ravi is on `feat/juice`, writes a cake line, and
Anu asks for a quick look at `main`.

```
Ravi types                            menu.txt on the table     stash list
------------------------------------  ------------------------  -------------------------
echo "cake 35" >> menu.txt            tea, coffee, juice, cake  empty
git switch main                       refused, edit would go    empty
git stash push -m "half done cake"    tea, coffee, juice        stash@{0} half done cake
git switch main                       tea, coffee               stash@{0} half done cake
git switch feat/juice                 tea, coffee, juice        stash@{0} half done cake
git stash pop                         tea, coffee, juice, cake  empty
```

If Ravi uses the fridge for weeks, he finds five boxes without names and does not know
which is which. For work that waits longer than a day, a commit on a branch is better.

## Learn

### 1. Put work aside with stash

```
$ git stash push -m "half done cake"
Saved working directory and index state On feat/juice: half done cake
$ git status -s
$ git stash list
stash@{0}: On feat/juice: half done cake
```

The folder is clean again, as after the last commit, and the edit is stored in the
**stash**, a small pile next to your branches. `-m` gives it a name. Without it you see
only the branch and the last commit, and that tells you little a day later.

`stash@{0}` is the newest entry, `stash@{1}` the one before. The stash is local: a push
does not send it, and a new clone does not have it.

### 2. Bring it back

```
$ git switch feat/juice
Switched to branch 'feat/juice'
$ git stash pop
On branch feat/juice
Changes not staged for commit:
  (use "git add <file>..." to update what will be committed)
  (use "git restore <file>..." to discard changes in working directory)
	modified:   menu.txt

no changes added to commit (use "git add" and/or "git commit -a")
Dropped refs/stash@{0} (b3900b7198c9fc27360843da4279de99dd6db8ec)
```

**pop** brings the edit back and removes the entry. You can also pop on a different
branch, which helps when you started to edit on the wrong one. If the lines changed
there, you get a normal conflict, and the entry stays in the list until you remove it
with `git stash drop`.

A new file is not stashed by default, because Git does not track it yet:

```
$ git stash push -m "with new file"
Saved working directory and index state On feat/juice: with new file
$ git status -s
?? notes.txt
```

Use `git stash push -u` to take untracked files along.

### 3. Keep files out with .gitignore

Some files do not belong in a repository: passwords, downloaded packages, build
results, logs. You list them in a text file called `.gitignore`:

```
$ git status -s
?? .env
?? debug.log
?? logs/
?? node_modules/
$ printf '.env\nnode_modules/\n*.log\n' > .gitignore
$ git status -s
?? .gitignore
$ git add .
$ git commit -m "Ignore secrets, packages and logs"
[main a4ce4fc] Ignore secrets, packages and logs
 1 file changed, 3 insertions(+)
 create mode 100644 .gitignore
```

Commit the `.gitignore` itself, so that the whole team has the same list. Now `git add
.` skips these files. The best moment to write it is before your first commit. GitHub
offers ready lists for many languages when you create a repository.

### 4. Patterns

| Line | Ignores |
|---|---|
| `.env` | files or folders with this name, at any level |
| `*.log` | names that end in .log, at any level |
| `node_modules/` | folders with this name, and what is inside |
| `/build` | `build` only next to the `.gitignore` file |
| `!keep.log` | an exception: do not ignore this one |
| `# note` | nothing, it is a comment |

If a file is missing from `git status` and you do not know why, ask Git which line is
responsible:

```
$ git check-ignore -v debug.log .env node_modules/x
.gitignore:3:*.log	debug.log
.gitignore:1:.env	.env
.gitignore:2:node_modules/	node_modules/x
```

You read: file, line number, pattern, and the name that matched. An exception does not
work inside an ignored folder, because Git does not look into it at all.

### 5. The file is already tracked

`.gitignore` works for files that Git does not track yet. If a file is already in the
history, Git continues to watch it:

```
$ echo "config.local" >> .gitignore
$ echo "k=2" > config.local
$ git status -s
 M .gitignore
 M config.local
$ git rm --cached config.local
rm 'config.local'
$ git commit -am "Stop tracking config.local"
[main 8a7be69] Stop tracking config.local
 2 files changed, 1 insertion(+), 1 deletion(-)
 delete mode 100644 config.local
```

`--cached` removes the file from Git's list and leaves it on your disk. Tell your team:
when they pull this commit, the file disappears from their folders.

The old versions stay in the history. If the file held a password, this is not enough.
Lesson 13 shows what to do.

### 6. Mark a version with a tag

```
$ git tag -a v1.0.0 -m "First public menu"
$ git tag
v1.0.0
$ git show --no-patch v1.0.0
tag v1.0.0
Tagger: Ravi Kumar <ravi@example.com>
Date:   Tue Dec 1 13:15:00 2026 +0530

First public menu

commit 8a7be69bf5b8eabd5ac3c34ca067e738a08b793e
...
```

A **tag** is a name for one commit, and it does not move when you commit. `-a` makes an
annotated tag, with author, date and message. If a customer reports a bug in v1.0.0, you
can look at exactly that version with `git switch --detach v1.0.0`.

You can use the name wherever Git expects a commit, for example `git diff --stat v1.0.0
HEAD` for everything that changed since the release.

### 7. Send tags, and choose the number

```
$ git push
Everything up-to-date
$ git push origin v1.0.0
To /home/ravi/r.git
 * [new tag]         v1.0.0 -> v1.0.0
```

A plain push did not send the tag, so name it. Do not move a tag that others have
already fetched. If the release was wrong, publish a new number.

Many projects use **semantic versioning**, MAJOR.MINOR.PATCH:

- `v1.0.1`: a bug fix, users can update without care.
- `v1.1.0`: something new, old things still work.
- `v2.0.0`: something changed that may break the programs of users.

On GitHub you can make a **release** from a tag: a page with notes and files to
download. In many companies a new tag also starts the deployment.

## Do it
Open the lab. A small shop app needs a quick fix while you are in the middle of a
search page. Stash, fix, come back, write a `.gitignore`, and publish version 1.0.0.

## Check yourself
Take the quiz: what a stash takes along, why an ignored file still shows up, and how a
tag differs from a branch.

## Interview angle
"You are in the middle of a change and must switch branches. What do you do?" Name both
ways: `git stash push -m`, or a small commit on your branch. Add that a stash is local
and easy to forget, so you use it for minutes or hours, not for weeks.
