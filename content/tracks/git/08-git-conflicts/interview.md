### Q: How do you resolve a merge conflict? Walk me through it.
**Mode:** no-ai

1. `git status` lists the files under "Unmerged paths".
2. I open each file and find the markers. Above `=======` is my current branch,
   below it is the incoming one.
3. I find out why both sides changed it, from the commit messages or by asking
   the author.
4. I write the correct text and delete the markers. It may be one side, both,
   or something new.
5. `git add` each file, run the tests, then `git commit`.

If I see that I am not ready, I run `git merge --abort`.

**Follow-ups:**
- How do you see the original text as well? (Set `merge.conflictStyle` to `zdiff3` or `diff3`.)
- What does "ours" mean in a merge? (The branch I am on. In a rebase the two words are swapped.)

### Q: Why do conflicts happen, and how does your team reduce them?
**Mode:** no-ai

They happen when two branches change the same lines, or neighbouring lines, in
different ways. Git cannot know which one is right. We reduce them with short
branches, small pull requests, and by bringing `main` into a branch often. We
also keep formatting changes in separate commits, and we split very big files
that everybody edits.

**Follow-ups:**
- Can a merge without conflicts still break the program? (Yes. Git compares text, not meaning, so tests must run on the merged result.)

### Q: A teammate solved a conflict and your change disappeared. What do you do?
**Mode:** no-ai

I stay friendly and look at the facts. My commit is still in the history, so
nothing is lost. `git show <merge>` shows how the conflict was solved. I talk to
the teammate, because perhaps it was on purpose. If not, I bring the change back
in a new branch, with `git cherry-pick` or by hand, and open a pull request. If
the change matters, I add a test that fails without it.

**Follow-ups:**
- How do you find your old commit? (`git log --author` with my name, or `git log -S` with a piece of the text.)

### Q: An AI tool offers to resolve all 12 conflicts at once. How do you use it?
**Mode:** ai-pair

I let it suggest, but I check every place. The tool sees the two texts and maybe
not the reason behind them. I go file by file with `git diff`, compare with the
messages of both sides, and ask the author where a business rule is involved,
for example a price. Then I run the tests, and I search for forgotten markers
with `git diff --staged --check` before I commit.

**Follow-ups:**
- Which conflicts would you leave to the tool? (Simple ones, such as two new lines in a list where both stay. I still read the result.)
