### Q: The pipeline is red. What do you do?
**Mode:** no-ai

I open the run and look at which job and which step failed first. In that step I go to the first error, not to the
last line. Then I compare with the last green run: what has changed, our code, a version, or the workflow? I form one
guess and test it, if possible at home in a fresh clone. I repair it in a small commit and explain the cause in the
message. If main is red and others are blocked, I take the change back first.

**Follow-ups:**
- When do you simply re-run? (When the cause is clearly outside, such as a broken download. If it comes back, I treat it as a fault of its own.)

### Q: It works on your machine but not in CI. What can be the reasons?
**Mode:** no-ai

The runner has a fresh machine with only the committed files. So first I look for a file that was not added or is
ignored, and for upper and lower case in names. Then the execute right of scripts. Then versions: another language
version or packages without a fixed version. Then variables and services that exist only on my laptop. A fresh clone, or
better the same container image as in CI, shows me most of these at home.

**Follow-ups:**
- How do you avoid it for the future? (Fixed versions with a lock file, the same commands at home and in CI, and if possible the same container image.)

### Q: How do you deal with a flaky test?
**Mode:** no-ai

First I prove that it is flaky: I run it many times on the same commit. Then I look for what changes between the runs: order,
time, random values, shared files, the network. I repair the cause, for example I wait for a condition instead of a fixed
time. If this takes longer, the test leaves the required checks, with a ticket and an owner, so that people keep trusting a red
run. A loop that repeats the test until it is green only hides the fault.

**Follow-ups:**
- Why is a flaky test dangerous if a re-run helps? (People learn to ignore red. Then they ignore a real failure as well. And the fault can be in the app, not in the test.)

### Q: The pipeline was green, but production is broken. How can that be?
**Mode:** no-ai

First I roll back, so that users can work again. Then I search. Either the pipeline did not check this case, or it did check and
hid the result. For the second one I look for `|| true`, `continue-on-error`, a chain without `pipefail`, a skipped job, or a test
command that found no tests. It can also be that production differs: another setting, other data, or not the same build as the
tested one. At the end I add a test for this case and see it fail once without the repair.

**Follow-ups:**
- How do you check that a pipeline protects you? (On a branch I break something on purpose. The run must become red.)
