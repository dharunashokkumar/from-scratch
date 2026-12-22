### Q: Describe your Git workflow in a team project.
**Mode:** no-ai

I update `main` and make a branch for one task, for example `fix/closing-time`. I
commit in small steps with clear messages and push the branch. Then I open a pull
request that says what changed, why, and how to test it. Automatic checks run and
a colleague reviews. I answer comments with new commits on the same branch. When
it is approved and the checks are green, it is merged, I update `main` and delete the branch.

**Follow-ups:**
- How big should a pull request be? (Small enough to read with care in one sitting. One topic.)
- What do you do while you wait for a review? (Start the next task on a new branch from `main`, and review the work of others.)

### Q: What do you look for when you review someone's code?
**Mode:** no-ai

1. Does it solve the problem in the description, and do I understand why?
2. Is it correct: empty input, wrong input, errors?
3. Is there a test, and does it fail without the change?
4. Is something unsafe, such as a password in the code?
5. Can the next person read it?

I ask questions and do not give orders, I mark small wishes as optional, and I say
what I liked.

**Follow-ups:**
- What do you leave to tools? (Formatting and simple style rules.)

### Q: What is a fork, and how does it differ from a branch and a clone?
**Mode:** no-ai

A branch is a line of work inside one repository. A clone is a full copy on my
computer. A fork is my own copy of someone's repository on the hosting site. I
need a fork when I have no write access: I push to the fork and open a pull request
to the original. I add the original as a second remote, usually called
`upstream`, and fetch from it to stay up to date.

**Follow-ups:**
- Do colleagues in one company need forks? (Often not. They push branches to the same repository. Some companies still use forks.)

### Q: Tell me about an open-source contribution, or how you would start one.
**Mode:** no-ai

I would pick a tool that I use, read its `CONTRIBUTING.md`, build it and run its
tests. Then I look for a small issue, comment that I want to try it, and reproduce
the problem. I fix it on a branch in my fork, with a test, and open a short pull
request that links the issue. If the maintainer asks for changes, I answer politely
and fast. If you have a real example, tell it with the link: the problem, your
change, and what you learned in the review.

**Follow-ups:**
- What if nobody answers? (One friendly reminder after a week or two. Maintainers are often volunteers.)

### Q: Half of your pull request was written by an AI tool. What do you do before you ask for a review?
**Mode:** ai-pair

I read each line until I can explain it, and I remove what I do not need. I run the
tests, and I add one for the case that matters. I check that nothing secret is in
the diff and that new packages are real and allowed. If the team or the project has
a rule about AI help, I follow it and say so in the description. The reviewer
should not be the first human who reads the code.

**Follow-ups:**
- The reviewer asks why a line is there and you do not know. What now? (I say so, find out, and simplify it if it has no reason.)
