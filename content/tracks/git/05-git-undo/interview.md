### Q: What is the difference between `git reset` and `git revert`?
**Mode:** no-ai

`git reset` moves my branch back to an older commit, so the newer commits
disappear from the branch. It rewrites history, and I use it only for commits
I have not pushed. `git revert` makes a new commit that does the opposite of an
old one. History grows and nothing is rewritten, so it is the right tool for
shared branches.

**Follow-ups:**
- Can you revert a commit that is not the last one? (Yes, by hash. It may give a conflict if later commits touched the same lines.)
- What happens if you reset a pushed branch and push? (A normal push is rejected. A forced push would remove the commit for the whole team.)

### Q: Explain `--soft`, `--mixed` and `--hard`.
**Mode:** no-ai

All three move the branch to the commit I name. With `--soft` the staging area
and my files stay, so the change is staged and ready to commit again. With
`--mixed`, the default, the staging area is reset too, so the change is only in
my folder. With `--hard` the files go back as well, and uncommitted edits in
tracked files are erased. I check `git status` before I use `--hard`.

**Follow-ups:**
- A real use for `--soft`? (Join my last three local commits into one: `git reset --soft HEAD~3`, then commit.)
- Can you recover after `--hard`? (Commits yes, through the reflog. Edits I never staged or committed, no.)

### Q: You committed to your branch and forgot one file. What do you do?
**Mode:** no-ai

If I have not pushed, I stage the file and run `git commit --amend --no-edit`.
The last commit is replaced by one that includes the file. If I have pushed and
others may use the branch, I make a normal second commit. A small extra commit
is cheaper than a broken history for a teammate.

**Follow-ups:**
- Why does the hash change? (It is computed from the commit's content, so a new commit has a new hash.)

### Q: You ask an AI "how do I undo my last changes" and it answers `git reset --hard`. What do you do?
**Mode:** ai-pair

I do not run it yet. "Last changes" can mean three things: edits, staged files
or a commit, and this command erases uncommitted edits in tracked files. I run
`git status`, `git diff` and `git diff --staged` to see what I have. If I only
want to drop an edit in one file, `git restore file` is enough, and `git restore
--staged file` comes before it if the edit is staged. If I may need the work later, I commit it on a
branch or stash it first. Then I pick the smallest command that does the job.

**Follow-ups:**
- What would you put in the question to get a better answer? (The output of `git status`, and whether the commits are pushed.)
