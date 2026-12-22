### Q: Explain blue-green and canary. What is the difference?
**Mode:** no-ai

In blue-green I have two complete environments. The new version is installed and tested
on the idle one, then all users are switched at once. The way back is the same switch, so
it takes seconds. In a canary only a small share of the users gets the new version first.
I compare errors and waiting time with the old one, and raise the share step by step, or
go back to zero. Blue-green protects me with a fast way back. A canary also limits how
many users see a mistake at all.

**Follow-ups:**
- What does each cost? (Blue-green needs double capacity for a while. A canary needs numbers per version, enough traffic, and a rule for stopping.)

### Q: How does a rolling update work, and what must be true for it?
**Mode:** no-ai

The servers are replaced one after the other, or in small groups. Each one is taken out of
the load balancer, updated, checked, and put back. For some time old and new versions serve
users together. So the database and the interfaces must work with both. There must be enough
capacity while one is missing. And a good health check is needed, because it stops the
rollout when the new version does not work.

**Follow-ups:**
- What if there is no spare capacity? (Start a new server first and remove an old one after that.)
- How do you go back? (Roll out the previous version in the same way. It takes about the same time.)

### Q: Which strategy would you choose for our web shop?
**Mode:** no-ai

I would first ask: how many servers and visitors are there, is a short break allowed, and
do we have numbers per version? For a normal shop with several servers I start with rolling
updates and a strict health check, because it costs little. For risky changes, such as a new
payment, I put the feature behind a flag and switch it on for a few percent first. If a way
back within seconds is required, I choose blue-green. In all cases I plan the database change
so that the old version still works.

**Follow-ups:**
- And for an internal tool that is used only by day? (Recreate at night. The simplest way that fulfils the need.)

### Q: What is the difference between deploy and release?
**Mode:** no-ai

Deploy means that the new code is installed and running in an environment. Release means that
users can see and use it. Without flags both happen at the same moment. With a feature flag I
can deploy a finished part on Tuesday, switched off, and release it on Friday, first for the
team, then for everybody. If it makes trouble, I switch it off, without a new deploy.

**Follow-ups:**
- What is the danger of flags? (Each one doubles the ways through the code. Old flags must be removed, and the settings of flags need the same care as code.)
