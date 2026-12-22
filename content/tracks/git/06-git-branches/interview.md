### Q: What is a branch in Git, technically?
**Mode:** no-ai

A branch is a named pointer to one commit. Usually it is a small file in
`.git/refs/heads` with the hash of the newest commit. When I commit on the
branch, the pointer moves to the new commit. The older commits are found
through the parent links. That is why creating a branch is instant and copies
nothing.

**Follow-ups:**
- What is HEAD? (A pointer to the branch I am on. If it points straight to a commit, it is called detached.)
- Does deleting a branch delete its commits? (Not at once. Without a label they can be cleaned up later, but the reflog can still find them for some weeks.)

### Q: What is the difference between `git checkout` and `git switch`?
**Mode:** no-ai

`git checkout` is older and does two jobs: it changes branches and it restores
files. That was easy to mix up. Git 2.23 in 2019 split it into `git switch` for
branches and `git restore` for files. `git switch -c name` is the same as `git
checkout -b name`. I use the new ones and can read the old ones.

**Follow-ups:**
- How do you go to a single old commit? (`git switch --detach <hash>`, or `git checkout <hash>`.)

### Q: You are in the middle of a task and an urgent bug on main comes in. What do you do?
**Mode:** no-ai

1. I save my work: a commit on my branch, or `git stash` if it is not worth a
   commit yet.
2. I switch to `main` and update it.
3. I make a branch, for example `fix/total`, fix the bug, test, commit, and
   open a pull request.
4. After it is merged I go back to my branch, run `git stash pop` if I used a
   stash, and continue.

**Follow-ups:**
- Why not fix it on your feature branch? (Then the fix waits for the unfinished feature, or the feature ships with the fix.)

### Q: An AI agent works in your repository and made ten commits directly on `main`, not pushed. How do you clean up?
**Mode:** ai-pair

I first check that nothing is uncommitted, and that the commits are really not
pushed. Then I put a label on the work: `git branch feat/agent-work`. After that
I run `git fetch`, so that `origin/main` is fresh, and move `main` back to where
the server has it: `git reset --hard origin/main`, while I am on `main`. The commits are now only on the feature branch, and I
review them there like any other work. For next time I tell the agent to start
with its own branch.

**Follow-ups:**
- Why make the branch before the reset? (So the commits keep a name and are easy to find.)
- What if there were uncommitted edits? (`reset --hard` would erase them, so I commit or stash first.)
