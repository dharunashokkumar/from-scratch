---
id: cicd-what-is-devops
title: "What is DevOps? The road from your laptop to the users"
track: cicd
level: 0
minutes: 20
prerequisites: [git-pull-requests]
skills: [devops-basics, ci-cd-basics]
interview_modes: [no-ai]
---

## Why it matters
Your code helps nobody while it sits on your laptop. It must travel to a computer
that users can reach, and it must arrive whole. Many teams did this trip by hand,
rarely and with fear. Teams that automate it can deliver small changes any day.
"What is CI/CD?" is also one of the most common first questions in a DevOps
interview, and many candidates mix up the two meanings of CD.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **bakery** with a kitchen and a shop.

- developer = the baker who tries a new cake in the kitchen
- laptop = the kitchen table, where everything is at hand
- production = the shop window, where customers buy (the computers that users reach)
- build = baking and packing the cake, so that it can be carried
- test = tasting a piece before anybody pays for it
- deploy = carrying the packed cake into the shop
- operations = the shop team that keeps the shelves full and the lights on
- pipeline = a conveyor belt from the kitchen to the shop, with a taster next to it

Three names for how far the belt runs by itself:

```
name                     what runs by itself                 who starts the last step
-----------------------  ----------------------------------  ------------------------
continuous integration   build and test of every change      (stops after the tests)
continuous delivery      the same + always ready to release  a person presses a button
continuous deployment    the same + release to the users     nobody, green is enough
```

🎬 **What happens, step by step.** Ravi changes the price of tea from 10 to 12.

```
event                           on the laptop   on main   what users see
------------------------------  --------------  --------  --------------
Ravi edits prices.py            12              10        10
Ravi pushes a branch            12              10        10
belt: build and tests, green    12              10        10
review and merge                12              12        10
belt: build and tests on main   12              12        10
delivery: Anu presses release   12              12        10
belt: copies it to the server   12              12        12
```

With continuous deployment the row "Anu presses release" disappears. If Ravi
copies files by hand instead, one forgotten file is enough to close the shop.

## Learn

### 1. The road has fixed stations

Every change passes the same stations, in a big company and in a student project:

1. **Code**: somebody edits files and commits them.
2. **Build**: the files become something that can run, for example a program or a packed folder.
3. **Test**: a computer or a person checks that it works.
4. **Release**: this exact version gets a name, for example 1.4.0, and is approved for users.
5. **Deploy**: the version is installed on a server. A **server** is a computer that answers requests of other computers.
6. **Run and watch**: somebody notices when it breaks.

A place where the program runs is an **environment**. Typical ones are your
laptop, **staging** (a copy for a last look) and **production** (the real one,
with real users). DevOps work is mostly about this road: making it short, safe
and boring.

### 2. What goes wrong by hand

Ravi's app has two files. On his laptop it works. Then he copies it to the server:

```
$ ls
app.py
prices.py
$ python3 app.py
3 teas cost 36
$ cp app.py ~/server/
$ cd ~/server
$ python3 app.py
Traceback (most recent call last):
  File "/home/ravi/server/app.py", line 1, in <module>
    from prices import PRICES
ModuleNotFoundError: No module named 'prices'
```

Read such an error from the last line: it names the problem. The lines above say
where it happened. He forgot `prices.py`. "It works on my machine" was true, and the users still have
a broken app. Typical reasons are:

- a forgotten file or a forgotten step
- another version of Python or of a library on the server
- a setting that exists only on the laptop
- two people who deploy at the same time

A person does the steps a little differently each time. A script does the same
steps each time, and it does not get tired on a Friday evening.

### 3. Dev and Ops wanted different things

In many companies there were two teams. **Dev** (developers) was paid for new
features, so it wanted many changes. **Ops** (operations) was paid for a calm
system, so it wanted few changes. Dev threw a big package "over the wall" twice a
year. Ops installed it at night, and when it failed, each side blamed the other.

**DevOps** is a way of working in which both share the whole road: the people who
build a change also care how it runs. It rests on three habits:

- **Small changes.** Ten changed lines are easy to check and easy to take back.
- **Automation.** Each step that repeats is written down as code.
- **Feedback.** Tests, monitoring and users tell you quickly what is wrong.

So DevOps is not one tool. You can own every tool and still throw packages over
the wall.

### 4. CI: join often, check each time

**Integration** means joining the work of several people. If five people work
alone for a month, joining hurts: many conflicts, and nobody knows which change
broke the app.

**Continuous integration (CI)** has two halves:

1. Everybody merges small pieces into the shared `main` often. Once a day is a good aim.
2. A server builds and tests every change automatically and reports **green** (all checks passed) or **red** (something failed).

An example: on Monday Ravi renames a function, and Anu still calls the old name.
With daily merges the server turns red on Monday, and both remember what they did.
With a merge after two months, somebody searches through hundreds of changes.

People often forget the first half. A test server that checks a branch which lives
for two months is useful, but the integration is still late. When `main` turns
red, repairing it comes before new work, because everybody builds on it.

### 5. The two meanings of CD

**Continuous delivery**: after the checks, every change on `main` is ready to go to
users. A person decides *when* and presses a button. The button is boring, because
the same automatic steps run each time.

**Continuous deployment**: there is no button. Every change that passes all checks
goes to the users by itself, perhaps twenty times a day.

Which one is better? It depends. A web shop with strong tests can deploy
automatically. A bank may need a written approval. A phone app also waits for the
review of the app store. Both need the same base: tests that you trust, and a
fast way back. If you say "CD" in an interview, add which one you mean.

### 6. How a team begins

Nobody builds the whole belt on the first day. A sensible order is:

1. Put everything into Git, also the scripts.
2. Make **one command** that builds the project (next lesson).
3. Write a few tests for the parts that hurt most.
4. Let a server run both on each push.
5. Automate the deploy, first to staging, then to production.
6. Add a health check and a quick way back.

The order matters. A server can only start what a command can do, so the script
comes before the server. An automatic deploy without tests only brings mistakes to
the users faster.

Each step is useful alone. You can stop after step 4 for a week, and the project
is already safer than before. This track follows the same order. Every lab runs in
a throwaway Ubuntu container on your computer, so you can break things freely.

## Do it
Open the lab. You release a small app by hand, find out why a colleague's copy is
broken, and then write the first script that does it the same way each time.

## Check yourself
Take the quiz: the stations, CI, and the two meanings of CD.

## Interview angle
Say what CI is in two halves (merge often, check automatically). Then explain
delivery and deployment with one difference: who starts the last step. Add one
example of a mistake by hand that automation prevents.
