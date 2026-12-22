### Q: What is the difference between `git fetch` and `git pull`?
**Mode:** no-ai

`git fetch` downloads new commits from the remote and updates my remote-tracking
branches, for example `origin/main`. My own branch and my files do not change.
`git pull` is a fetch followed by a merge, or a rebase if that is configured,
into my current branch. I fetch when I want to look first with `git log
main..origin/main`, and I pull when I want the work in my branch.

**Follow-ups:**
- Can a fetch cause a conflict? (No. The joining step can.)
- How do you make pull accept only a fast-forward? (`git pull --ff-only`, or set `pull.ff` to `only`.)

### Q: Your `git push` was rejected as "non-fast-forward". What does it mean and what do you do?
**Mode:** no-ai

The branch on the server has commits that I do not have. If the server took my
version, those commits would drop out. I run `git fetch`, look at what is new,
join it with a merge or a rebase, test, and push again. I do not force-push a
shared branch.

**Follow-ups:**
- When is a forced push acceptable? (On my own feature branch after a rebase, with `--force-with-lease`.)

### Q: What are `origin` and `origin/main`?
**Mode:** no-ai

`origin` is a name for the address of a remote repository. `git clone` sets it.
`origin/main` is a remote-tracking branch: my local record of where `main` was on
that remote when I last talked to it. It moves on fetch, pull and push. That is
why `git status` can say "up to date" while somebody pushed a minute ago.

**Follow-ups:**
- What is `upstream`? (Two uses: the branch that my branch tracks, and, by custom, the name of the original project when I work on a fork.)

### Q: How do you log in to GitHub from the command line, and how do you keep it safe?
**Mode:** no-ai

With an SSH key pair or a token. For SSH I create an ed25519 key, protect it with
a passphrase, and upload only the public file. For HTTPS I use a personal access
token with few rights and an end date, or the credential manager that logs in
through the browser. The private key and the token do not go into the
repository, into chat or into a screenshot. If a token leaks, I revoke it on
GitHub first and then make a new one. If a private key leaks, I remove its public
half from my GitHub account, so the leaked key opens nothing, and make a new pair.

**Follow-ups:**
- Why is a key better than a password? (The private part is not sent to the server, and I can remove one key without changing the rest.)

### Q: An AI tells you: "push rejected? Just run git push --force." Your answer?
**Mode:** ai-pair

Not on a shared branch. Force replaces the server's branch with mine, and the
commits I do not have drop out of it. I fetch, look at the new commits, and join
them. If it is my own branch after a rebase, I use `--force-with-lease`. It
refuses if the server's branch is not where my `origin/` note says. So I look at
the branch after my last fetch: a fetch updates the note, and then the lease no
longer protects a teammate's new commit. I also check that `main` is
protected against forced pushes in the GitHub settings.

**Follow-ups:**
- Somebody forced main and commits are missing. What now? (Look for them in a teammate's clone or in the reflog, and save them under a new branch. Tell the team, then bring that branch back into main with a pull request, so that nobody forces a second time.)
