---
id: cicd-tests
title: "Tests that a pipeline can trust"
track: cicd
level: 1
minutes: 30
prerequisites: [cicd-build-script]
skills: [automated-testing, test-pyramid, linting]
interview_modes: [no-ai]
---

## Why it matters
A pipeline is only as good as its tests. Without tests, green means "the files
were copied". With good tests, green means "the prices are right and people can
order". Tests that fail for no reason are as bad as no tests: after some false
alarms nobody looks at red any more. In interviews you hear "Which tests do you
write, and where do they run?" very often.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You run a **bicycle factory**.

- unit test = you check one part on the table, for example the brake lever (one function, alone)
- integration test = you check that lever, cable and brake work together (several parts that are connected)
- end-to-end test = somebody rides the finished bicycle around the block (the whole app, used like a user does)
- linter = a look at the drawing before you build: a missing screw is visible on paper (reads the code, does not run it)
- fail fast = check the lever before you build the whole bicycle
- flaky test = a scale that shows another weight each time (sometimes green, sometimes red, same code)

What you get for your time:

```
kind          what it runs             speed            when it is red, you know
------------  -----------------------  ---------------  ------------------------
linter        nothing, it only reads   under a second   the exact line
unit          one function             milliseconds     the function
integration   a few connected parts    seconds          the connection
end-to-end    the whole app            seconds to min.  that something is broken
```

🎬 **What the pipeline does, step by step.** Ravi has swapped two signs in the
discount function. The fast checks come first.

```
step                 time so far   result   what happens next
-------------------  ------------  -------  --------------------------------
1 linter             1 s           green    go on
2 unit tests         3 s           red      test_discount: 110 is not 90
3 integration tests  -             skipped  the pipeline has stopped
4 end-to-end tests   -             skipped  the pipeline has stopped
report to Ravi       3 s           red      he looks at discount() only
```

If the slow end-to-end tests came first, Ravi would wait ten minutes to hear
"something is wrong with an order".

## Learn

### 1. A unit test checks one function

A test is a small program that calls your code and compares the answer with the
right one. Python brings the module `unittest` with it, so nothing must be
installed:

```
$ cat price.py
def total(price, count):
    """10 percent off from 10 pieces on."""
    if count > 10:
        return price * count * 0.9
    return price * count
$ cat test_price.py
import unittest
from price import total


class TestTotal(unittest.TestCase):
    def test_small_order(self):
        self.assertEqual(total(12, 2), 24)

    def test_discount_starts_at_ten(self):
        self.assertEqual(total(10, 10), 90)
```

Each function whose name starts with `test` is one test. `assertEqual` compares
two values and reports a failure if they differ. A good test has three parts:
prepare the input, call the code, compare the result.

The second test asks for exactly ten pieces. The rule says "from 10 pieces on",
and mistakes like to live at such borders. So test the border itself, one value
below it, and one above.

### 2. Red tells you where

```
$ python3 -m unittest 2> report.txt
$ echo $?
1
$ grep -E 'FAIL|Error' report.txt
FAIL: test_discount_starts_at_ten (test_price.TestTotal.test_discount_starts_at_ten)
AssertionError: 100 != 90
FAILED (failures=1)
```

The full report is longer, `grep` keeps only the lines that matter here.
Read the report from the name: `test_discount_starts_at_ten`. The comparison says
that the program gave 100 and 90 was expected. So `count > 10` is wrong, it must be
`count >= 10`.

```
$ sed -i 's/count > 10/count >= 10/' price.py
$ python3 -m unittest 2> report.txt
$ echo $?
0
$ tail -n 1 report.txt
OK
```

Exit code 0, so a pipeline would go on. Before the repair it was 1. That is the
whole connection between tests and CI: the test program returns a number, and
the server reads it. A clear test name is worth a lot here, because often you see
only the name in a list of 500 tests.

### 3. Integration and end-to-end tests

Every unit can be right, and the app can still fail. Perhaps the function wants a
number, and the web page sends the text "10". An **integration test** connects a
few real parts, for example your code and a real database that is started only for
the test. It finds wrong table names, wrong formats and wrong passwords.

An **end-to-end test** (short: E2E) uses the finished system from outside: start
the app, open the page, order a tea, check the bill. It is the closest thing to a
user, but it is slow and breaks for many reasons, such as a slow network.

So most teams keep many unit tests, fewer integration tests, and a handful of E2E
tests for the ways that earn money, such as login and payment. This is called the
**test pyramid**. It is a rule of thumb: an app that mostly connects other systems
needs more integration tests.

### 4. What makes a test useful

Ask one question: **would it turn red if the code were wrong?** This test never
does:

```
$ tail -n 3 test_bad.py
class TestBad(unittest.TestCase):
    def test_total(self):
        total(10, 10)
```

It calls the function and compares nothing, so it is red only if the function
crashes. The quickest way to check a test is to break the code on purpose, see red,
and repair it again.

A useful test also:

- checks *what* comes out, not *how* the code works inside, so you can tidy the code without touching tests
- does not depend on other tests or on their order
- has a name that says which rule is broken

**Coverage** is the share of lines that ran during the tests. 90 percent coverage
does not prove much: the bad test above covers the function too. Low coverage,
however, shows you where nobody looked.

### 5. A linter reads the code without running it

A **linter** is a program that looks for typical mistakes in the text of your code:
unknown names, unused parts, a missing bracket. Python can check the grammar by
itself, and so can bash:

```
$ cat deploy.sh
#!/bin/bash
if [ -d dist ]; then
  cp dist/* /srv/shop/
$ bash -n deploy.sh
deploy.sh: line 4: syntax error: unexpected end of file
$ echo $?
2
```

`bash -n` reads the script and runs nothing. The `fi` is missing, and you know it
before the script touches a server. Real linters find much more: **ShellCheck** for
shell scripts, **Ruff** for Python, **ESLint** for JavaScript.

A **formatter** is a cousin. It only cares about spaces and line breaks. When a
tool decides about these, nobody has to discuss them in a review. Linter and
formatter are cheap, so they usually run first.

### 6. Fail fast, and no flaky tests

**Fail fast** means: put the quick checks first and stop at the first red station.
You hear about a typing mistake after seconds, and the slow tests do not waste a
machine.

A **flaky test** is green and red on the same code. Typical causes:

- it waits a fixed time ("sleep 2") for something that sometimes takes three seconds
- it uses the real clock, a random number, or a service on the internet
- it needs data that another test has left behind

Pressing "run again" until it is green is the wrong cure, because one day the red
is real. Better: find the cause. Wait for the event and not for a time, give the
test a fixed date, let each test make its own data. If there is no time today,
take the test out of the required set, write a ticket with a name on it, and
repair it soon.

## Do it
Open the lab. You find a bug with a border test, write an end-to-end test for a
small shop server, cure a flaky test, and order the checks so that they fail fast.

## Check yourself
Take the quiz: kinds of tests, useful tests, and flaky tests.

## Interview angle
Describe the pyramid with one example per level from your own project. Then say
how you know that a test is good: you broke the code and saw it turn red.
