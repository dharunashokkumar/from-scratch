### Q: What are the three areas in Git, and how does a change move through them?
**Mode:** no-ai

The working tree is my folder with the real files. The staging area, also
called the index, holds the version of each file that goes into the next
commit. The repository holds the commits. I edit in the working tree, `git
add` copies the current version to the staging area, and `git commit` saves
the staged version as a commit. `git status` compares the three.

**Follow-ups:**
- Which two areas does plain `git diff` compare? (Working tree and staging area. `git diff --staged` compares staging area and last commit.)
- What is HEAD? (The commit I am on now, usually through a branch name.)

### Q: Why does Git have a staging area? Give a real use.
**Mode:** no-ai

It lets me choose what goes into a commit. For example, while I fix a bug I
also correct a typo in another file. I stage and commit the fix first, then
the typo. The reviewer sees two clear commits, and if the fix is wrong we can
undo it without losing the typo correction. With `git add -p` I can even
stage one part of a file.

**Follow-ups:**
- How do you check what is staged? (`git diff --staged`, or `git status` for the file names.)
- When do you skip it? (For one small edit I may use `git commit -am`, which stages tracked files for me.)

### Q: You staged a file with a password in it, but you have not committed. What now?
**Mode:** no-ai

I take it out of the staging area with `git restore --staged .env`, or `git rm
--cached .env` when there is no commit in the repository yet. The file stays
on my disk. Then I add its name to `.gitignore`, so that `git add .` skips it
next time, and I check with `git status`. It never entered a commit and never
left my machine, so nobody else could read it from the repository.

**Follow-ups:**
- What if it was already committed and pushed? (Change the password first, because it must count as leaked. Cleaning the history comes second.)

### Q: An AI tool wrote changes in six files and suggests `git add . && git commit`. How do you handle it?
**Mode:** ai-pair

I read before I stage. `git status` lists the files, `git diff` shows each
change. I add the files that belong to one idea by name and look at `git diff
--staged`. If something else is staged already, I take it out with `git restore
--staged`. Then I commit. After that comes the next idea. Files I did not ask for stay
out, and I ask the tool why it touched them. My name is on the commit, so I
must be able to explain every line in it.

**Follow-ups:**
- One file mixes a good and a bad change. What do you do? (`git add -p` and accept only the good part, then restore the rest.)
