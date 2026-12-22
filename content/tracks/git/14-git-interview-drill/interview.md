### Q: Walk me through what happens from `git add` to a merged pull request.
**Mode:** no-ai

`git add` copies the current version of a file to the staging area. `git commit` saves the
staged versions as a snapshot with author, message and parent. `git push` sends the branch
to the server. There I open a pull request with what, why and how to test. Checks run, a
colleague reviews, and I answer with new commits on the same branch. After approval the
branch is merged into `main`. Then I switch to `main`, pull, and delete my branch.

**Follow-ups:**
- Where is the commit between commit and push? (Only in my local repository.)

### Q: A feature worked last week and is broken now, 200 commits later. How do you find the cause?
**Mode:** no-ai

I look for a clear test first, a command that says good or bad. Then I use `git bisect`: I mark
the current commit as bad and last week's as good, and Git takes me to the middle. With `git
bisect run` and the test command it goes alone and needs about eight steps for 200 commits. At
the end I have the first bad commit. I read it with `git show` and go back to my branch with
`git bisect reset`. There I fix or revert it and add the test to the project.

**Follow-ups:**
- What if one commit cannot be built? (`git bisect skip`, or exit code 125 in the script.)
- Why do small commits help here? (The guilty commit is short, so the cause is easy to see.)

### Q: Merge or rebase, reset or revert, fetch or pull: one sentence each.
**Mode:** no-ai

- Merge joins two lines and keeps all commits; rebase writes my commits again on a new base, so I
  use it only on commits that are not shared.
- Reset moves my branch back and is for local work; revert adds a commit that cancels an old one
  and is safe for shared branches.
- Fetch downloads and leaves my branch alone; pull is fetch plus joining.

**Follow-ups:**
- Which of the six can lose uncommitted edits? (`git reset --hard`.)

### Q: Tell me about a mistake you made with Git.
**Mode:** no-ai

Use a true story of your own in this form. Situation: "Before a college demo I committed on `main`,
and my teammate's work and mine collided." Action: "I stopped, ran `git status`, read both changes,
asked my teammate which version was right, and solved the conflict by hand." Result: "The demo ran.
Since then I work on short branches, and we protect `main`." Keep it under a minute, and end with
what you changed.

**Follow-ups:**
- What would you do differently? (Name one concrete habit, for example to pull `main` before I start.)

### Q: Show me your GitHub. Which project are you proud of, and why?
**Mode:** no-ai

Open one pinned project, not the list. Say in one sentence what it does and for whom. Show the
README, then one part of the code that you find good, then one decision with its reason: "I chose
SQLite, because there is only one user." Name one weakness and how you would improve it. If you
worked in a team or followed a course, say which part is yours.

**Follow-ups:**
- Show me a commit you are happy with. (Have one ready: small, clear message, with a reason.)

### Q: You may use an AI tool in this task: "the build is red since today, fix it". How do you work?
**Mode:** ai-pair

I look first: `git status`, `git log --oneline -10`, and the error text. I give the tool the exact
error and the diff of the suspicious commit, not the whole project. It suggests a cause, and I check
it by running the test before and after. I work on a branch, keep the fix small, and read `git diff`
before I commit. I do not let it run commands that delete or force without my yes. At the end I
explain the cause in my own words.

**Follow-ups:**
- The tool suggests `git push --force` to main. (No. I explain why and use a normal pull request.)
