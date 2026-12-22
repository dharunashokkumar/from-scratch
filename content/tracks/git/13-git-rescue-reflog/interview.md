### Q: You ran `git reset --hard` and lost a commit. How do you get it back?
**Mode:** no-ai

The commit still exists, only no branch points to it. I run `git reflog` and find the entry
before the reset, for example `HEAD@{1}`. I check it with `git show`. Then I either reset
the branch to it, or, more carefully, I put a new branch on it with `git branch rescue
<hash>`. Edits that were never committed are a different case: Git cannot bring those back.

**Follow-ups:**
- How long do you have? (By default about 30 days for commits that no branch reaches, then the clean-up may remove them.)
- A teammate lost it, can you look in your reflog? (No, it is local. But I may have the commit in my clone.)

### Q: What is a detached HEAD?
**Mode:** no-ai

Normally HEAD points to a branch. In detached state it points directly to a commit, for
example after I check out a tag or a hash. I can look around, build and test. If I commit
there, no branch follows, and the commit is easy to lose after I switch away. If I want to
keep the work, I run `git switch -c new-name`.

**Follow-ups:**
- Where do you meet it in practice? (During `git bisect`, during a rebase, and in many CI jobs that check out one commit.)

### Q: You find a database password in a commit that was pushed last week. What do you do?
**Mode:** no-ai

1. Change the password now, because it must count as known.
2. Tell the lead or the security team.
3. Check the database logs for strange access.
4. Move the password to an environment variable or a secret store. If a whole file holds
   secrets, take it out of Git with `git rm --cached` and add it to `.gitignore`.
5. Decide with the team whether to rewrite the history with `git filter-repo`. It needs a
   forced push and new clones for everybody, and forks may keep the old commits.

**Follow-ups:**
- Is it fine if the repository is private? (No. Everybody with access, each clone and each connected tool has the password.)
- How do you prevent it? (A secret scan before each commit and in the pipeline, plus push protection on GitHub.)

### Q: You committed to `main` by mistake and have not pushed. Move the commit to a feature branch.
**Mode:** no-ai

I am on `main` with a clean folder. `git branch feat/juice` puts a label on the commit. `git
reset --hard HEAD~1` moves `main` one step back. `git switch feat/juice` takes me to the
commit. If the branch exists already, I switch to it, run `git cherry-pick` with the hash,
and then reset `main`.

**Follow-ups:**
- And if it was pushed? (On a shared `main` I revert it, and I bring the work back through a pull request.)

### Q: An AI answers "your commits are lost, please clone the repository again". What do you say?
**Mode:** ai-pair

I do not clone yet and I do not delete anything. A fresh clone starts with a new reflog and
has none of my unpushed commits, so this advice could turn a small accident into a real loss. First I look
at `git reflog` and at `git branch -a`. If I am unsure, I copy the complete folder with its
`.git` as a backup. Then I rescue the commits with a new branch. A clean clone is a last step,
for when all my work is safe.

**Follow-ups:**
- What would you give the AI to get better help? (The output of `git status`, `git reflog -10` and the commands I typed before.)
