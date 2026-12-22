### Q: What is the difference between `git diff`, `git diff --staged` and `git diff HEAD`?
**Mode:** no-ai

`git diff` compares my folder with the staging area, so it shows edits I have
not staged. `git diff --staged` compares the staging area with the last
commit, so it shows what the next commit will contain. `git diff HEAD`
compares my folder with the last commit, so it shows both together. None of
them shows a new file before `git add`; for that I look at `git status`. Before
a commit I read the staged one.

**Follow-ups:**
- Why might `git diff` be empty although you changed something? (The change is staged already, or the file is new and untracked.)
- How do you compare two branches? (`git diff main feat/juice`.)

### Q: A price on the site is wrong. How do you find out when and why it changed?
**Mode:** no-ai

1. `git blame` on the file gives me the last commit for that line.
2. `git show` with the hash gives me the message and the full change.
3. If that commit only moved or formatted the line, I look further back with
   `git log -p -- file`.
4. If the line is gone from the file, I search with `git log -S "the text"`.

Then I ask the author, with the hash in my message.

**Follow-ups:**
- What does `-S` search? (Commits that changed how many times the text occurs, so additions and removals.)
- Why is "blame" a bad name? (It shows the last change, and that person may have done nothing wrong.)

### Q: Read this hunk header: `@@ -10,4 +10,6 @@`.
**Mode:** no-ai

In the old file the piece starts at line 10 and is 4 lines long. In the new
file it starts at line 10 and is 6 lines long. So this piece grew by two lines.
Below it, lines with a minus are only in the old version, lines with a plus
are only in the new one, and lines with a space are in both.

**Follow-ups:**
- How is a changed line shown? (As one minus line and one plus line.)

### Q: An AI assistant reviewed a diff and said "this commit lowers the tax from 18 to 5". The diff shows `-tax = 5` and `+tax = 18`. What do you say?
**Mode:** ai-pair

The assistant read it the wrong way round. Minus is the old value and plus is
the new one, so the tax goes up from 5 to 18. I check it against the files:
`git show HEAD~1:config.txt` prints the old one and `git show HEAD:config.txt`
the new one. I do not repeat a claim about a change until I have read the diff
myself.

**Follow-ups:**
- What else can make a diff look reversed? (Somebody typed the two commits in the wrong order.)
