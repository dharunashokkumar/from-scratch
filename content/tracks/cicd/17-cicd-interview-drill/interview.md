### Q: Describe a pipeline that you have built.
**Mode:** no-ai

My project is a small shop app. Each pull request starts the tests, and main is protected, so a red change cannot be merged. After
the merge, the pipeline runs the tests again, builds once, and marks the build with the commit. The deploy job takes exactly this
artifact and puts it on the server. Then a smoke test asks the running app for one price. If it fails, the job goes back to the
version before, and the run stays red. The secret for the server is in the settings and is available only for the deploy step.

**Follow-ups:**
- What was the hardest problem? (Tell a real one with three parts: what you saw, what the cause was, what you changed.)
- What would you improve? (For example an alert on errors that users see, or a scan of the packages. Say why it is not there yet.)

### Q: What is the difference between continuous integration, delivery and deployment?
**Mode:** no-ai

Continuous integration means that everybody brings small changes to the main branch often, and that each one is built and tested
automatically. Continuous delivery goes on: after that, each good version is ready to be released, and a person decides when.
With continuous deployment there is no such decision. Each change that passes all checks goes to production by itself. My project does the
last one, because it is small and has a rollback.

**Follow-ups:**
- When would you not use continuous deployment? (If a law or a customer asks for an approval, if the tests are weak, or if there is no quick way back.)

### Q: You join a team without a pipeline. They deploy by hand on Fridays. What do you do first?
**Mode:** no-ai

First I watch a deploy and write down each step. Then I put these steps into a script in the repository, so that everybody does the same.
Next I let a pipeline run the existing tests on each pull request, even if there are only a few. When this is stable, the pipeline builds
one artifact and deploys it to a test system, later to production with an approval. I also make sure that we can go back. I take small
steps, because the team must trust each one.

**Follow-ups:**
- The team says that it has no time for tests. (I start with one smoke test and with a test for each bug that we repair. That costs little and helps at once.)

### Q: Which security points have you thought about in your pipeline?
**Mode:** no-ai

Secrets are in the settings and never in the code or in the log. The token of the workflow may only read. The deploy secret goes only to the
step that needs it, and pull requests do not deploy. I pin actions of other people to a full commit, because a tag can be moved. If the cloud
supports it, I prefer OIDC, so that there is no key that lives for a long time. If a secret gets out, I first make it invalid and create a
new one. Deleting it from Git is not enough.

**Follow-ups:**
- Why is a pull request from a stranger a risk? (It can change the code that the pipeline runs. So such runs get no secrets and few rights.)
