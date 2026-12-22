### Q: What is the difference between merge and rebase? When do you use each?
**Mode:** no-ai

Both bring two lines of work together. Merge keeps all commits as they are. If both
sides have moved, it adds a merge commit with two parents, so the history shows what
really happened; if only one side has moved, the label just moves forward. Rebase takes
my commits, applies them again on top of the other branch, and gives them new hashes,
so the history is one line. I rebase my own feature branch to bring it up to date
before a review. I merge when the branch is shared, or when the team wants to see the
branches in the history.

**Follow-ups:**
- Which one gives more conflicts? (It depends. A merge asks once, a rebase may ask for each commit.)
- What does your team do with pull requests? (Name one: merge commit, squash or rebase, and a reason.)

### Q: What is the golden rule of rebase, and what happens if you break it?
**Mode:** no-ai

Do not rebase commits that others may have built on. A rebase makes new commits, and
my teammates still have the old ones. When they pull, Git sees two lines with the same
changes. They get double commits and conflicts that nobody understands. The repair is to
agree on one version: they fetch and move their own unpushed commits onto it, or I put
the old branch back from the reflog.

**Follow-ups:**
- Why is `--force-with-lease` safer than `--force`? (It refuses if the remote branch moved since my last fetch.)
- Is there a gap in it? (Yes. If a tool fetches in the background, my note is fresh and the check passes, although I have not looked at the new commits.)

### Q: Your branch has ten commits like "wip" and "fix again". The reviewer asks you to clean up. How?
**Mode:** no-ai

If only I use the branch, I run `git rebase -i main`. In the list I keep the
meaningful commits as `pick`, change the small ones to `fixup`, and use `reword` for
better messages. Then I compare the result with the old state, for example `git diff
ORIG_HEAD`, which should be empty, run the tests, and push with `--force-with-lease`.
If the team squashes on merge, I may not need this at all.

**Follow-ups:**
- What is the difference between `squash` and `fixup`? (Both melt a commit into the one above. `squash` keeps its message for editing, `fixup` drops it.)

### Q: An AI agent rebased your shared branch, then the push failed, and it suggests `git push --force`. What do you do?
**Mode:** ai-pair

I stop it. A failed push after a rebase of a shared branch is exactly the warning I
need. Nothing on the server has changed yet, so I go back: `git reflog` shows where the
branch was before the rebase, and `git reset --hard` with that entry restores it, after
I check that nothing is uncommitted. Then I run `git fetch`, bring the news in with `git
merge` and push normally. I also write a rule for the agent: no rebase and no forced push on shared
branches.

**Follow-ups:**
- How can the server protect you? (Branch protection on GitHub blocks forced pushes on chosen branches.)
