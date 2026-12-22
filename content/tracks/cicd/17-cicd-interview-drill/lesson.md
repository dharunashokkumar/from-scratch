---
id: cicd-interview-drill
title: "Your own pipeline and the interview about it"
track: cicd
level: 2
minutes: 45
prerequisites: [cicd-break-fix]
skills: [interview, github-actions, project-presentation, continuous-delivery]
interview_modes: [no-ai]
---

## Why it matters
Many students write "CI/CD, Docker, Jenkins" in their CV. Then the interviewer says: "Tell me
about a pipeline that you have built", and it becomes quiet. You can do better with one small
project that is really tested, built and deployed by a pipeline. You know each line of it, and
you can explain it in one minute. In this last lesson you put the parts of the track together
and practise the talk.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You want a job as a **cook**, and you bring one dish.

- your project = the dish; it may be small, but you have cooked it yourself
- the pipeline = your clean way of working in the kitchen
- README = the card beside the plate: what it is, how it is made
- status badge = the small lamp on the card: green or red
- 60 second talk = what you say while they taste
- follow-up question = "And if the milk is sour?"
- a red run that you can explain = the burnt pan from which you learned something
- "I have not done this yet, I would try it like this" = better than an invented story

What the answers sound like:

```
question               weak answer                    strong answer
---------------------  -----------------------------  -----------------------------------------
your pipeline?         "I used GitHub Actions"        "On each pull request it runs 14 tests..."
why this way?          "The tutorial did it"          "Deploy takes the artifact, so we ship
                                                       exactly what was tested"
what went wrong?       "Nothing"                      "The run was green with failing tests,
                                                       a pipe hid the exit code"
what is missing?       "It is perfect"                "No canary. For one server it is not
                                                       worth it"
```

🎬 **The first minute, step by step.**

```
seconds  you say                                    the interviewer thinks
-------  -----------------------------------------  ------------------------------------
0-10     what the app does, who uses it             ok, I know the topic
10-25    what happens on a pull request             knows why tests come first
25-40    build once, deploy from main               knows artifact and trigger
40-50    smoke test, and rollback if it fails       has thought about failures
50-60    one problem and what you changed           has really done it
after    you stop talking                           now I can ask something
```

If you talk for four minutes without a stop, the interviewer cannot ask, and nobody finds out
what you know.

## Learn

### 1. What a small project should show

The app itself can be tiny: a price list, a to-do list, a library. What counts is the way from
the commit to the running app. A good minimum:

1. **Tests** that start with one command, for example `make test`
2. A workflow that runs them on **each pull request**, and a protected `main`
3. A **build** that is made once, with the commit in its version
4. A **deploy** only from `main`, with the secret in the settings and not in the code
5. A **smoke test** after the deploy, and a way back
6. A **README** that explains this in one picture

On GitHub, the standard runners are free for public repositories, so this costs you nothing there. A free
place to run a small app changes often, so look for a current offer. Your own old laptop also counts, if you
can explain it.

Leave things out on purpose. Kubernetes for a page with ten visitors raises the question "Why?", and then you
need a good answer.

### 2. The skeleton of the workflow

This is a frame, not a finished file. The three dots are your work in the lab:

```
name: pipeline
on:
  pull_request:
  push:
    branches: [main]
permissions:
  contents: read
jobs:
  test:      # on each pull request and on main
    ...
  build:     # needs test, stores the artifact
    ...
  deploy:    # needs build, only for a push to main
    ...
```

You should be able to give a reason for each line:

- **Two triggers**: the pull request checks *before* the merge. The push to `main` checks the merged state and deploys it.
- **`permissions`**: the token of the run may only read. Tests do not need more.
- **Three jobs**: a failure shows at once which part is broken, and deploy cannot start without green tests.
- **An artifact between build and deploy**: what was built is what goes live.

"Why did you write this line?" is the question that shows whether somebody has copied a file.

### 3. A README that helps you

The interviewer often opens your repository for one minute. Make this minute count:

```
# Library

![pipeline](https://github.com/OWNER/REPOSITORY/actions/workflows/FILE/badge.svg)

Finds books in our college library. Live: https://library.example.com

## From commit to live
pull request -> tests -> merge -> build -> deploy -> smoke test

## Run it at home
make test
```

The **badge** is a small picture that GitHub makes itself. It shows the state of the workflow, by default on the
default branch. `FILE` is the name of the workflow file, for example `checks.yml`.

Add what others forget: how to go **back** to the old version, and one sentence about what is still missing. A
red badge on the day of the interview is not nice. So look at your repository the evening before.

### 4. The talk of 60 seconds

Write it down first, then say it aloud, then throw the paper away. An example for the library:

```
$ cat talk.txt
I built a small app that finds books in our college library.
Every pull request starts the tests, about twenty of them, in one minute.
Only green changes can be merged to main.
After the merge, the pipeline builds one image and gives it the commit as its tag.
The deploy step starts exactly this image on a small server.
Then a smoke test searches for one book.
If that fails, the old image is started again.
My biggest mistake was a test that passed only on my laptop,
because a file was not in Git. Since then I test in a fresh clone.
The next thing that I would add is an alert for failed searches.
$ wc -w < talk.txt
117
```

People speak about 130 words in a minute, so this fits. It has a beginning (what), a way (how), a failure (honest), and
a next step. It names results before tools.

Keep the way from commit to live in your head as a line. If the interviewer stops you at "image", you answer the
question and go on at the same point. Somebody who has learned the sentences by heart gets lost there.

### 5. Three kinds of questions

**"What is ...?"** Answer with one sentence, then one example from your project. "An artifact is a file that a run keeps.
In my project it is the folder `dist`, and deploy takes it from there."

**"What would you do if ...?"** Think aloud and in order. For "The deploy is broken, users complain": first stop the damage
(roll back), then find the cause, then prevent it. Many candidates start with the cause, and the users keep waiting.

**"Why not ...?"** Name the price of both ways. "Jenkins would also work. For one public repository I would have to run a
server for it, so I took GitHub Actions. With code that must stay in the company, I would decide differently."

There is often no single right answer. The interviewer wants to hear that you see both sides.

### 6. Be honest, and practise

Do not invent experience. The second question finds it out. These sentences are allowed:

- "I have not used that yet. I know it is for ..., and I would start by ..."
- "I am not sure. My guess is ..., and I would check it with ..."
- "Can I ask one question first? Is it one server or many?"

Practise like this:

1. Break your own pipeline on a branch, and explain the red run aloud.
2. Let a friend ask the questions from the interview part of each lesson. Answer in 30 seconds.
3. Record your talk once. You will hear at once where you get stuck.
4. Do a rollback for real, before somebody asks about it.

Numbers make a story believable: how many tests, how long a run takes, how often you have deployed. Take real ones from the
page of your runs.

## Do it
Open the lab. You build the pipeline for a small shop: tests on each pull request, one build, deploy from `main`, smoke test
and rollback. Then you write the README and your talk. Afterwards do the same for your own project.

## Check yourself
Take the quiz: the reasons behind the lines, and good answers to typical questions.

## Interview angle
This whole lesson is the interview. Learn the way from commit to live by heart, not the words. Then you can start at any
point when somebody interrupts you.
