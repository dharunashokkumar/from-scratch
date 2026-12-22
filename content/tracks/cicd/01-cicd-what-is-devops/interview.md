### Q: What is DevOps?
**Mode:** no-ai

DevOps is a way of working in which the people who build software and the people
who run it share one goal: changes reach the users quickly and safely. In
practice I see three habits. Changes are small. Repeated steps such as build,
test and deploy are automated. And there is fast feedback from tests and from
monitoring. Tools such as Git, CI servers or Docker help, but they are not
DevOps by themselves.

**Follow-ups:**
- Which problem did it answer? (Two teams with opposite goals: one paid for change, one paid for calm. Releases were rare, big and risky.)
- Is DevOps a job title? (Companies use it as one. The person usually builds pipelines, infrastructure and monitoring. The idea itself concerns the whole team.)

### Q: Explain CI, continuous delivery and continuous deployment.
**Mode:** no-ai

Continuous integration means that everybody merges small changes into the shared
main branch often, and a server builds and tests each change. Continuous delivery
goes further: every change that passes is ready for production, and a person
decides when to release it. Continuous deployment removes that decision: every
change that passes goes to the users automatically. So each step builds on the
one before.

**Follow-ups:**
- When would you not use continuous deployment? (When an approval is required, when the tests are not trusted yet, or when somebody else controls the release, such as an app store.)
- What must be there before you remove the button? (Tests you trust, monitoring, and a fast way back.)

### Q: "It works on my machine." What do you do?
**Mode:** no-ai

I believe it, and I look for the difference between the two machines. First I
read the exact error on the server. Then I compare: are all files there, is it the
same commit, the same version of the language and the libraries, the same
settings? I repair the cause in the project, not only on that server. For example,
I add the missing file to the build or I write down the library version. Then the
next deploy cannot fail for the same reason.

**Follow-ups:**
- How do you prevent it for good? (Build and test on a clean machine, and deploy with a script. A container image makes the environments more alike.)

### Q: Why are small releases safer than big ones?
**Mode:** no-ai

A small release has few changes, so a review is careful, a failure is easy to
locate, and going back removes little. A release with three months of work has
hundreds of changes, and any of them may be the cause. Small releases also force
the team to practise. A step that you do each day becomes routine, and usually
somebody automates it.

**Follow-ups:**
- What if a feature takes a month? (Merge it in small parts that are switched off for users, for example with a feature flag, and switch it on at the end.)
