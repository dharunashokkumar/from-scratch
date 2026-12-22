### Q: What is `git stash`, and when would you not use it?
**Mode:** no-ai

`git stash push` puts my uncommitted edits aside and gives me a clean folder. `git
stash pop` brings them back. I use it when I must switch branches for a few minutes. I
do not use it as storage: entries are local, they are not pushed, and after a week I do
not know what they are. For longer breaks I make a commit on my branch, even a "wip"
one, and tidy it before the review.

**Follow-ups:**
- What is the difference between pop and apply? (Pop removes the entry after it worked, apply keeps it.)
- Does stash take new files? (Only with `-u`.)

### Q: A file is in `.gitignore`, but Git still tracks it. Why, and what do you do?
**Mode:** no-ai

Ignore rules are only for files that are not tracked. This file was committed before the
rule existed. I run `git rm --cached file`, commit, and it stays on my disk but not in
the next commits. I warn the team, because their copy is removed when they pull. If the
file held a secret, I also change that secret, because the old commits still contain it.

**Follow-ups:**
- How do you find out which rule ignores a file? (`git check-ignore -v file`.)
- What do you put in a `.gitignore` for a Node project? (`node_modules/`, `.env`, build output such as `dist/`, logs.)

### Q: How do you mark a release in Git?
**Mode:** no-ai

With an annotated tag on the released commit: `git tag -a v1.2.0 -m "..."`, then `git
push origin v1.2.0`. It stores who made it and when, and it stays on that commit. The
number follows semantic versioning: major for breaking changes, minor for new features,
patch for fixes. In many pipelines the tag starts the build and the deployment.

**Follow-ups:**
- What if the tagged version has a bug? (Fix it and publish the next patch number. I do not move the old tag, because others may have it.)
- What is a lightweight tag? (Only a name for a commit, without author, date or message.)

### Q: An AI generated a project for you and ran `git add .`. What do you check before the first commit?
**Mode:** ai-pair

I look at `git status` for things that do not belong: `.env`, keys, `node_modules`,
build output, big files. If there is no `.gitignore`, I write one now and add
it. I take the wrong files off the list with `git rm --cached` (`-r` for a folder);
they stay on the disk. I read `git
diff --staged` for passwords inside the code. Only then I commit. It is much easier to
keep a secret out than to clean it from the history later.

**Follow-ups:**
- How do you share which settings are needed without the values? (A file such as `.env.example` with the names and empty values.)
