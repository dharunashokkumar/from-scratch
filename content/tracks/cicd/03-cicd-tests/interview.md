### Q: Which kinds of tests do you know, and how many of each do you write?
**Mode:** no-ai

Unit tests check one function alone and run in milliseconds, so I write many of
them. Integration tests check that a few real parts work together, for example my
code with a test database. I write fewer, because they are slower. End-to-end
tests use the whole app like a user does. I keep a handful for the most important
ways, such as login and payment. This picture is called the test pyramid. It is a
rule of thumb: an app that mostly connects other systems needs more integration
tests.

**Follow-ups:**
- Where do they run? (Fast ones on my laptop before the push and all of them in CI. Very slow ones may run at night or before a release.)

### Q: What do you do about a flaky test?
**Mode:** no-ai

I do not just run it again until it is green, because then people stop trusting
red. I run it many times to see how often it fails, and I read what differs. The
usual causes are a fixed waiting time, the real clock, random values, the network,
or data from another test. I wait for the event with a time limit, or I give the
test its own data. If it blocks everybody and I need more time, I take it out of
the required checks, with a ticket and an owner, so that it is not forgotten.

**Follow-ups:**
- Can a flaky test point to a real bug? (Yes. Two threads that sometimes collide can hit users too, so I check the code and not only the test.)

### Q: How do you know that your tests are good?
**Mode:** no-ai

I ask whether a test turns red when the code is wrong. For a bug I first write a
test that shows it, see it fail, and then repair the code. I test borders and
wrong input, not only the easy case. I look at coverage to find code that no test
touches, but I do not use it as a goal, because a line can run without its result
being checked.

**Follow-ups:**
- What is mutation testing? (A tool changes the code in small ways and checks whether some test turns red. If none does, there is a gap.)

### Q: What does a linter do that a test does not?
**Mode:** no-ai

A linter reads the code and does not run it. It finds unknown names, unused
variables or risky patterns in all files within seconds, also in code that no test
reaches. A test runs the code and checks the result. The linter cannot know that
a discount should be 10 percent, and the test does not see an unused variable. So I
run the linter first, because it is cheap, and then the tests.

**Follow-ups:**
- How do you add a linter to an old project with 2000 warnings? (Start with a few important rules, or only with changed files, and add rules step by step.)
