### Q: What is the difference between a cache and an artifact?
**Mode:** no-ai

A cache keeps things that I can make again, for example downloaded packages. It makes
later runs faster, and it is found by a key. If it is gone, the run is slower but still
green. An artifact is a result of this run, for example the built program or a test
report. A later job or a person needs exactly this file, so if it is missing, the job
must fail. So I never use a cache to hand a build to the next job.

**Follow-ups:**
- What belongs into the cache key? (Everything that changes the content: system, language version, hash of the lock file.)
- Where do you keep a version for users? (In a release or a registry. Artifacts are deleted after some time.)

### Q: Our pipeline takes twenty minutes. What do you do?
**Mode:** no-ai

1. I look at some runs and note which job and which step take the time.
2. Cheap checks such as lint come first, so a small mistake is found in one minute.
3. Long independent parts run side by side as jobs. A big test suite can be split.
4. I cache the downloads and the image layers, with a correct key.
5. I cancel old runs of the same branch and set a timeout.
6. I look for tests that wait with a fixed sleep or test the same thing twice.

After each change I measure again. I do not remove tests only to be fast.

**Follow-ups:**
- Why not twenty jobs? (Each one starts a runner, does a checkout and is paid as at least a minute in private repositories.)

### Q: What does needs do, and what happens when a needed job fails?
**Mode:** no-ai

Jobs start at the same time by default. `needs` lists the jobs that must be finished
with success before this job starts. If one of them fails, this job is skipped, and so
are the jobs that need it. With `if: always()` a job runs anyway, for example to clean
up or to send a report. `needs` also gives access to the outputs of the earlier job.

**Follow-ups:**
- Is it enough to require only the last job for a merge? (No. When it is skipped, it does not block. I require the checks themselves, or a last job with `if: always()` that looks at the results.)

### Q: An AI tool added a cache to your workflow, and now a test fails only in CI. How do you check it?
**Mode:** ai-pair

I suspect old content in the cache. First I look at the key: does it contain the hash
of the lock file and the version of the language? Then I look at the log, whether it
was a hit. I run the job once with a new key, for example with `v2` in front, or I
delete the cache on the Actions page. If the test is green then, the key was wrong. I
also check that the install command still runs on a miss, that the path is really the
folder of the packages, and that no secret is inside it.

**Follow-ups:**
- Why not simply delete the cache and go on? (It comes back with the same mistake at the next change of the list.)
