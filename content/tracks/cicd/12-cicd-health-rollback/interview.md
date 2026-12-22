### Q: What is the difference between a health check and a smoke test?
**Mode:** no-ai

A health check is a small address in the app that says whether it can work now, for example
whether it reaches its database. The load balancer or the platform asks it all the time. A
smoke test runs once after a deploy, from outside, and tries a few important actions, such
as opening the start page and calculating a price. An app can be healthy and still give wrong
answers, so I use both.

**Follow-ups:**
- What is the difference between liveness and readiness? (Not ready means that it gets no traffic for the moment. Not alive means that it is restarted.)

### Q: How do you build an automatic rollback?
**Mode:** no-ai

The old version stays available, as a release folder or as an image in the registry. The
deploy script remembers which version is running, switches to the new one, and waits for the
health check with a time limit. Then it runs the smoke test. If one of them fails, it switches
back, checks the old version too, and ends with an error, so that the pipeline is red and
somebody looks at it. The database must fit both versions, or the way back does not work.

**Follow-ups:**
- What does a rollback not solve? (Data that the new version has already changed, and messages it has already sent.)
- When would you rather go forward? (When the data no longer fits the old version, and the repair is small and clear.)

### Q: You must rename a column in a big table without downtime. How?
**Mode:** no-ai

I do not rename it in one step. First I add the new column, which must be allowed to be
empty. Then I deploy code that writes both columns, and copy the old values in small portions.
When all rows are filled and compared, I deploy code that reads the new column. After some
days, when no running version uses the old one, I stop writing to it, make a backup, and
remove it. After each step the version before still works, so I can always go back.

**Follow-ups:**
- Why in small portions? (One huge update can lock many rows for a long time, and users wait.)

### Q: Where in the pipeline do database migrations run?
**Mode:** no-ai

As an own step before the code that needs them, and only once, not on each server at its
start. The files have numbers and are in Git, and a table in the database remembers which ones
have run. On the pull request they run on an empty test database, and best also on a copy
with realistic data. In production the expand step comes with or before the deploy. The
contract step comes in a later release.

**Follow-ups:**
- What if a migration fails in the middle? (Where the database supports it, each one runs in a transaction, so it is done completely or not at all. The deploy stops.)
