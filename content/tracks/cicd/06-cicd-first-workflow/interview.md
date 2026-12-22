### Q: Explain a GitHub Actions workflow from top to bottom.
**Mode:** no-ai

It is a YAML file in `.github/workflows`. The key `on` says which events start it,
for example a push to main and pull requests. Under `jobs` there are one or more
jobs. Each job gets its own fresh runner, chosen with `runs-on`. A job has steps
that run in order. A step either runs shell commands with `run`, or takes a ready
action with `uses`. The first step is usually `actions/checkout`, because the
runner starts without my code. If a step returns a code that is not zero, the job
is red and its next steps are normally skipped.

**Follow-ups:**
- Do several jobs run one after the other? (No, by default at the same time. `needs` creates an order.)

### Q: How do you make sure that nobody merges a red pull request?
**Mode:** no-ai

The workflow must run on `pull_request`. Then I set a rule for the main branch in
the settings: pull request required, and the status check of my job required. After
that the merge button stays blocked until the check is green. I also decide whether
administrators may bypass the rule. If the job gets a new name, I must update the
rule, because it waits for the old name.

**Follow-ups:**
- Is a skipped job a problem? (Yes, it can be. A job that is skipped by a condition counts as success, so a required check should always really run.)

### Q: A workflow does not start at all after a push. What do you check?
**Mode:** no-ai

1. Is the file in `.github/workflows` and does it end in `.yml` or `.yaml`?
2. Is it on the branch that I pushed, and is it valid YAML? The Actions tab shows a note for a broken file.
3. Does `on` fit: the right event, the right branch filter, a `paths` filter?
4. For a pull request: is there a merge conflict? Then it does not run.
5. Are Actions enabled for this repository, and does the commit message contain something like `[skip ci]`?

**Follow-ups:**
- And for a manual start? (`workflow_dispatch` needs the file on the default branch, otherwise the button does not appear.)

### Q: An AI tool wrote a workflow for you. What do you check before you commit it?
**Mode:** ai-pair

I read each line and ask what it is for. I check on the release pages that the
actions exist, that the versions are current, and who publishes them. I look at the
triggers, because a wrong one runs too often or not at all. I look for rights and
secrets that the job does not need. I check that the commands are the same ones
that I run at home. Then I open a pull request and look at the run. I also break a
test once on purpose, to see that the workflow can turn red.

**Follow-ups:**
- Why break a test on purpose? (A line such as `make test || true` looks fine and is always green.)
