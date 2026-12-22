---
id: git-conflicts
title: "Solve a merge conflict by hand"
track: git
level: 1
minutes: 30
prerequisites: [git-merge]
skills: [merge-conflicts, conflict-markers, git-merge-abort]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
The word CONFLICT frightens beginners more than anything else in Git. It should
not. Git is asking you one question: "two people changed the same place, which
version do you want?" You read, you decide, you save. After this lesson you can
do it in a plain text editor, and that is also what interviewers want to see.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A **printer** prepares a wedding card. The bride's
family writes "dinner at 7", the groom's family writes "dinner at 8". The
printer does not guess. He puts both lines on the test print, marks them, and
calls you.

- the first draft = the merge base (what both families started from)
- the two notes = the two branches
- conflict = both notes change the same line in different ways
- `<<<<<<< HEAD` = "from here: the text of the branch you stand on"
- `=======` = the line between the two texts
- `>>>>>>> feat/new-prices` = "up to here: the text of the branch you bring in"
- editing the file = you write the line that should be printed
- `git add` = you sign the test print: "this file is decided"
- `git commit` = the card is printed
- `git merge --abort` = "stop, forget both notes for now"

Your choices at each marked place:

```
choice              what you leave in the file                    when it fits
------------------  --------------------------------------------  -----------------------------
keep yours          only the text above =======                   the other change is outdated
keep theirs         only the text below =======                   your change is outdated
keep both           both texts, without the markers               two new lines that both belong
write a new text    something that is true for both sides         the two changes must be joined
stop                nothing, use git merge --abort                you need to ask somebody first
```

🎬 **What Git does, step by step.** The base says tea 10. Anu wrote tea 15 on
`main`, Ravi wrote tea 12 on `feat/new-prices`. The team decides on 12.

```
event                        tea line in menu.txt         state of the merge
---------------------------  ---------------------------  -------------------------------------
before                       tea 15                       none
git merge feat/new-prices    both, between markers        started, menu.txt "both modified"
Ravi edits the file          tea 12                       still "both modified" for Git
git add menu.txt             tea 12                       "All conflicts fixed", still merging
git commit --no-edit         tea 12                       done: e6f79f9 with two parents
```

If Ravi runs `git add` without removing the markers, Git believes him, and the
line `<<<<<<< HEAD` goes into the project and breaks the program.

## Learn

### 1. When a conflict happens, and when not

A conflict needs all three of these:

1. Both branches changed a file since they split.
2. They changed the same lines, or lines right next to each other.
3. The changes are different.

If Anu edits line 2 and Ravi edits line 40 of the same file, Git joins both
without a question. If both made exactly the same change, that is fine too.

So a conflict is not an error, and nobody did anything wrong. It is a decision
that needs a person, because Git cannot know the right price of tea. In a busy
team it is a normal part of the week.

### 2. Stay calm and read the message

```
$ git merge feat/new-prices
Auto-merging menu.txt
CONFLICT (content): Merge conflict in menu.txt
Automatic merge failed; fix conflicts and then commit the result.
$ git status
On branch main
You have unmerged paths.
  (fix conflicts and run "git commit")
  (use "git merge --abort" to abort the merge)

Unmerged paths:
  (use "git add <file>..." to mark resolution)
	both modified:   menu.txt

no changes added to commit (use "git add" and/or "git commit -a")
```

The merge is now paused in the middle. **Unmerged paths** is your to-do list:
the files that need a decision. Files without a problem are already joined and
staged. `git status` also names both exits: finish with `git add` and `git
commit`, or go back with `git merge --abort`. You cannot lose your way here,
because you can ask `git status` again after each step.

### 3. Read the markers

```
$ cat menu.txt
<<<<<<< HEAD
tea 15
=======
tea 12
>>>>>>> feat/new-prices
coffee 20
samosa 15
```

- Between `<<<<<<<` and `=======`: the version of the branch you stand on. Here
  that is `main`, with Anu's 15.
- Between `=======` and `>>>>>>>`: the version of the branch you bring in. Here
  that is Ravi's 12.
- Outside the markers: lines that are already fine. Leave them alone.

A file can have several marked places. Search for `<<<<<<<` until none is left.

It helps to see the old text too. With `git config --global merge.conflictStyle
zdiff3` (Git 2.35 or newer) later conflicts show a middle part, the base:

```
$ cat menu.txt
<<<<<<< HEAD
tea 15
||||||| 474fd32
tea 10
=======
tea 12
>>>>>>> feat/new-prices
coffee 20
samosa 15
```

Now you see that both raised the price from 10.

### 4. Decide and edit

First find out **why** each side made its change. `git log --oneline main` and
`git log --oneline feat/new-prices` show the messages. If you cannot tell, ask
the author. A two-minute chat is cheaper than a wrong price in the shop.

Then open the file in your editor. Delete the three marker lines and leave the
text you want. The team said 12, so the file becomes:

```
tea 12
coffee 20
samosa 15
```

Editors such as VS Code show buttons like "Accept Current Change" and "Accept
Incoming Change". Current means the branch you are on, incoming means the branch
you bring in. The buttons do the same as your keyboard: they remove the markers
and keep one side. If the right answer is a mix of both sides, type it yourself.

### 5. Mark it as solved and finish

```
$ git add menu.txt
$ git status
On branch main
All conflicts fixed but you are still merging.
  (use "git commit" to conclude merge)

Changes to be committed:
	modified:   menu.txt
$ git commit --no-edit
[main e6f79f9] Merge branch 'feat/new-prices'
$ git log --oneline --graph
*   e6f79f9 Merge branch 'feat/new-prices'
|\
| * 471cef1 Raise tea to 12
* | 74bd56e Raise tea to 15
|/
* 474fd32 Add menu
```

In a merge, `git add` has a second meaning: "this file is decided". Git does not
check what you wrote. So look for forgotten markers before you commit (`git
diff --staged --check` lists them) and test the program.

### 6. Two shortcuts, one way out

If you see that you are not ready, go back:

```
$ git merge --abort
$ git status -s
$ cat menu.txt
tea 15
coffee 20
samosa 15
```

Everything is as it was before the merge. Try again later.

If one side should win for a whole file, you need no editor:

```
$ git checkout --theirs menu.txt
Updated 1 path from the index
$ cat menu.txt
tea 12
coffee 20
samosa 15
```

`--theirs` is the branch you bring in, `--ours` the branch you stand on. The
newer spelling is `git restore --theirs menu.txt`. After it you still need `git
add`. Take care: this takes the complete file from one side, also the places
that had no conflict.

### 7. The other kind, and how to get fewer

```
$ git merge feat/drop
CONFLICT (modify/delete): menu.txt deleted in feat/drop and modified in HEAD.  Version HEAD of menu.txt left in tree.
Automatic merge failed; fix conflicts and then commit the result.
```

One side deleted the file, the other changed it. There are no markers. You
decide: `git add menu.txt` keeps it, `git rm menu.txt` deletes it. Then commit.

To meet fewer conflicts:

- Keep branches short, a few days at most.
- Bring `main` into your branch often, so problems stay small.
- Do not reformat a whole file inside a small fix.
- Tell the team when you start on a file that many people edit.

## Do it
Open the lab. A railway timetable was changed on two branches. Solve one
conflict by mixing both sides, abort a second merge, and keep both lines in a
third.

## Check yourself
Take the quiz: what the markers mean, what `git add` says during a merge, and
how to get out.

## Interview angle
"How do you resolve a merge conflict?" Tell it as steps: `git status` for the
list, open each file, understand both changes, write the right version, remove
the markers, `git add`, test, commit. Add that you ask the author when the
reason is not clear. That last point is what they remember.
