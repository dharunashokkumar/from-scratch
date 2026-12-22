### Q: What happens between git push and the green tick?
**Mode:** no-ai

The push is an event, and the CI server looks for a pipeline file that reacts to
it. It puts a run into the queue, and a free runner takes it. The runner starts
clean, fetches exactly this commit and runs the steps in order: check, test,
build. After each step it looks at the exit code. At the first one that is not
zero, the following steps are normally skipped and the run is red. At the end the
result is attached to the commit, and the pull request shows it.

**Follow-ups:**
- Where do you look when it is red? (In the log of the first failed step, and there at the first error, not the last line.)
- Can steps run after a failure? (Yes, if the pipeline says so, for example to upload a test report or to clean up.)

### Q: Why should the pipeline file be in the same repository as the code?
**Mode:** no-ai

Because plan and code belong together. If a branch needs a new test step, the
change is in the same pull request and is reviewed with it. An old version of the
code still has the plan that fits it. And I can see in the history who changed the
pipeline and why. A plan that somebody clicked together on a website has none of
that.

**Follow-ups:**
- What is the danger? (Who can change the file can change what runs. So changes to it need a review, especially when it can deploy.)

### Q: Tests pass on your laptop and fail in CI. How do you find the cause?
**Mode:** no-ai

I read the first error in the log. Then I repeat it at home with a fresh clone in
another folder and the same command. If that is red too, something is not committed
or it depends on my folder. If it is green, I compare the environments: language
version, library versions, operating system, time zone, environment variables. A
container with the same image as the runner makes this easier. When I know the
difference, I write it down in the project, for example as a fixed version.

**Follow-ups:**
- It fails only sometimes. What now? (Then it is probably a flaky test: time, order, network or shared data.)

### Q: Why are small, frequent merges better than one big merge?
**Mode:** no-ai

With a small merge a red run points to a few lines, the review is careful, and
conflicts are rare. If it was a mistake, I can revert it without losing other
work. With a big merge many changes are mixed, so I cannot tell which one broke the
build. For small merges the pipeline must be fast, and unfinished features must be
split or switched off.

**Follow-ups:**
- How fast should a pipeline be? (There is no fixed number. About ten minutes for pull request checks is a common goal.)
