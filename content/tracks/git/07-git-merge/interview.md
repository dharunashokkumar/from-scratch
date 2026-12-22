### Q: Explain fast-forward and three-way merge.
**Mode:** no-ai

If the target branch has no new commits since the feature branch started, Git
only moves its pointer forward. That is a fast-forward, and no commit is
created. If both branches have new commits, Git takes the common ancestor and
both tips, combines the changes, and creates a merge commit with two parents.
When both sides changed the same lines in different ways, I solve a conflict.

**Follow-ups:**
- How do you force a merge commit? (`git merge --no-ff`.)
- How do you allow only a fast-forward? (`git merge --ff-only`. Git refuses otherwise.)

### Q: What is a squash merge, and when would you use it?
**Mode:** no-ai

A squash merge puts the whole change of a branch into one new commit on the
target. I use it when the branch has many small "wip" commits that help nobody
later. `main` then has one clean commit per pull request, and one revert
cancels it. The cost is that the single steps are not in `main`, and Git does
not know that the branch was merged, so I delete the branch after it.

**Follow-ups:**
- When would you not squash? (When the commits are clean and each one is useful alone, for example for `git bisect`.)

### Q: A bad merge is already on the shared main. How do you undo it?
**Mode:** no-ai

I revert it, because others have it: `git revert -m 1 <merge-hash>`. The `-m 1`
says that parent 1, the main side, is the line to keep. Then I tell the team.
One trap: Git still counts the branch as merged. If we want the work back later,
we revert the revert, or make a new branch with new commits.

**Follow-ups:**
- And if it is not pushed? (`git reset --hard ORIG_HEAD`, after I check that I have no uncommitted edits.)

### Q: The AI merged two branches for you and says "no conflicts, all good". Do you trust it?
**Mode:** ai-pair

"No conflicts" means only that the text could be joined. I look at the result:
`git log --oneline --graph` for the direction, `git diff ORIG_HEAD HEAD` for
what came in, then I run the tests and start the program. A classic hidden
problem: one branch renames a function and the other still calls the old name in
another file. Git sees no conflict, but the program fails.

**Follow-ups:**
- How do teams catch this automatically? (Checks run on each pull request, on the merged result.)
