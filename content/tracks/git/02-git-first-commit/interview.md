### Q: Explain what happens between editing a file and having it in the Git history.
**Mode:** no-ai

I edit the file in my folder. At this point Git sees the change but saves
nothing. With `git add` I choose the current version of the file for the next
commit. With `git commit` Git saves a snapshot of everything that is staged,
plus my name, the time, the message and a link to the previous commit. The
result has a hash, for example `cf743ca`, and I can go back to it later.

**Follow-ups:**
- Is the commit on GitHub now? (No. It is on my computer until I push it.)
- What does `git status` do to my files? (Nothing. It only reports.)

### Q: What makes a good commit message, and a good commit?
**Mode:** no-ai

A good commit holds one idea, and the project still works after it. The
message starts with a short line written like an order, about 50 letters: "Fix
crash when the cart is empty". If the reason is not obvious I leave an empty
line and explain why, because the change itself already shows what. This helps
the reviewer today, and it helps whoever searches the history in a year.

**Follow-ups:**
- Why not one big commit per day? (It mixes ideas, so it is hard to review and I cannot undo one part alone.)
- What goes into the body? (The reason, side effects, and a link to the issue.)

### Q: You run `git commit` and Git says "nothing to commit, working tree clean", but you are sure you edited a file. What do you check?
**Mode:** no-ai

1. Did I save the file in my editor? This is the most common cause.
2. Am I in the right folder? `pwd` and `git status` tell me.
3. Did I commit it already? `git log --oneline` shows the last commits.
4. Is the file ignored? `git check-ignore -v file` prints the rule that hides it.

**Follow-ups:**
- What if Git says "no changes added to commit" instead? (Then it sees the edit, but I have not staged it. I run `git add`.)

### Q: An AI assistant tells you to run `git add . && git commit -m "update"` after every change. What do you think of it?
**Mode:** ai-pair

It works, but I would change two things. `git add .` takes everything below
the current folder, so a password file or a debug file can slip in. I look at
`git status` first and add files by name when something is odd. And "update"
says nothing, so I write what the commit does. The loop itself is right: small
changes, committed often.

**Follow-ups:**
- How do you see exactly what will be committed? (`git diff --staged`.)
- How do you keep secret files out for good? (A `.gitignore` file that lists them.)
