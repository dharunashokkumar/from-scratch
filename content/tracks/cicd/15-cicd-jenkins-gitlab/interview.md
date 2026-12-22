### Q: We use Jenkins. You have only worked with GitHub Actions. Is that a problem?
**Mode:** no-ai

No, the idea is the same: an event starts a pipeline, machines run commands, and an exit
code decides between green and red. The words change: a runner is an agent, a workflow
file is a Jenkinsfile, `run` is `sh`, and secrets are credentials. Two things are really
different. We run the server ourselves, with its updates, plugins and backups. And the
workspace of an agent often stays between builds, so I must clean it. I would start by
reading your Jenkinsfile and following one build in the log.

**Follow-ups:**
- What would you check first on an old Jenkins? (Open updates and unused plugins, who has admin rights, whether builds run on the controller, and whether there is a backup.)

### Q: What is the difference between a declarative and a scripted Jenkins pipeline?
**Mode:** no-ai

Declarative begins with `pipeline { }` and has fixed blocks: agent, stages, steps, post.
Jenkins checks the structure before it runs, and everybody finds their way in it.
Scripted begins with `node { }` and is normal Groovy code with loops and conditions. It
can do more, but it is harder to read. I take declarative. For a small special part it
has a `script { }` block, and code for many projects belongs into a shared library.

**Follow-ups:**
- Where does the Jenkinsfile stand? (In the repository, so that a change of the pipeline is reviewed together with the code.)

### Q: How do stages and needs work together in GitLab CI?
**Mode:** no-ai

Jobs in one stage run at the same time, and the next stage waits until the whole stage is
green. That is simple, but one slow job stops everything behind it. With `needs` a job
names exactly the jobs it waits for, so it can start earlier. Then it also gets only the
artifacts of those jobs. I begin with stages and add `needs` when I see that jobs wait
without a reason.

**Follow-ups:**
- What does `needs: []` mean? (The job waits for nobody and starts at once.)
- How do you run a job only on main? (`rules` with `if: $CI_COMMIT_BRANCH == "main"`.)

### Q: An AI tool translated your Jenkinsfile into a GitLab file. What do you check?
**Mode:** ai-pair

I first write down what the old pipeline does: jobs, order, conditions, results. Then I
compare. Does every stage exist, and is the order the same? Do the conditions for the
deploy still hold, for example only from main? What happened to the `post` block, which
often gets lost? Are there keys that GitLab does not know? The CI Lint page tells me
that. No secret may stand in the file, and the variables must be masked and protected.
Then I run it on a branch where a deploy is impossible, and I break a test on purpose to
see it turn red. Both pipelines run side by side for some days.

**Follow-ups:**
- Which part is most dangerous? (The deploy. A wrong condition there can deliver a feature branch to the users.)
