---
id: cicd-monitoring-dora
title: "Monitoring, error budgets and the DORA metrics"
track: cicd
level: 2
minutes: 30
prerequisites: [cicd-infrastructure-as-code]
skills: [monitoring, slo, dora-metrics, incident-review]
interview_modes: [no-ai]
---

## Why it matters
The pipeline is green and the deploy is done. Is everything fine? Only the running system
can tell you. If you learn about a failure from an angry customer, your monitoring has a
gap. And how good is your way of delivering? The DORA metrics answer that with a few
numbers that managers and interviewers know. This lesson closes the circle: the feedback
that lesson 1 promised.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You drive a **delivery van**.

- metric = the numbers on the dashboard: speed, fuel, temperature (cheap, always there)
- log = the trip diary: "10:42, road closed, took a side street" (one line per event)
- trace = the route of one single parcel with the time at each stop
- alert = the red lamp that says: stop and do something now
- SLI = the measured value: 98.7 percent of the parcels came in time
- SLO = your goal: 99 percent in time
- error budget = the late parcels that the goal allows: 1 of 100
- DORA metrics = how well the whole company delivers, not how fast one driver drives
- incident review = after an accident you ask why the road was slippery, not who is stupid

The three kinds of signals:

```
signal    question that it answers         example                          cost
--------  -------------------------------  -------------------------------  ------------
metrics   is something wrong, how much?    errors per minute: 40            low
logs      what exactly happened?           "payment failed: card expired"   grows with traffic
traces    where in the chain is it slow?   shop 20 ms, bank 2900 ms         medium, often a sample
```

🎬 **What happens, step by step.** A bad deploy at 14:00, with good signals.

```
time    event                                 errors   budget of this month
------  ------------------------------------  -------  --------------------
13:59   normal day                            0.1 %    80 % is left
14:00   version 1.7 is live                   0.1 %    80 %
14:03   orders with a coupon fail             9 %      79 %
14:06   alert: too many errors for 3 minutes  9 %      77 %
14:08   dashboard: starts with version 1.7    9 %      76 %
14:10   rollback to 1.6                       0.1 %    75 %
next    review: the coupon had no test        0.1 %    75 %
```

Without the alert, the first news would have been a phone call at 15:30, and the budget of
the month would be nearly gone.

## Learn

### 1. Logs, metrics, traces

A **log** is a text line for one event. Write it so that a program can read it too:

```
$ cat access.log
14:01 200 35 /menu
14:01 200 48 /order
14:02 200 31 /menu
14:03 500 12 /order
14:03 200 40 /menu
14:04 500 11 /order
14:04 200 2900 /order
14:05 200 33 /menu
$ awk '$2 >= 500' access.log
14:03 500 12 /order
14:04 500 11 /order
$ awk '$2 >= 500 {bad++} END {print bad " of " NR " failed, " 100*bad/NR " percent"}' access.log
2 of 8 failed, 25 percent
```

The columns are time, status, duration in milliseconds, and address. The last command turns
a log into a **metric**: a number over time. Metrics are small, so you can keep them for a
year and draw them.

A **trace** follows one request through several services and shows how long each part took. For
a single app you rarely need it. With ten services it is hard to work without.

Be careful with averages. Here seven requests take about 30 ms and one takes 2900. The average is
389 ms, and no user has seen that. So people use the **95th percentile** (p95): 95 of 100 requests
are at least this fast.

### 2. A useful alert

An alert wakes somebody up. So each one must pass three questions:

1. **Does a user notice it?** "9 percent of the orders fail" is an alert. "The processor is at 80 percent" is mostly a line on a dashboard.
2. **Must somebody act now?** If tomorrow is early enough, send a ticket, not a phone call.
3. **Can the person act?** The text says what is wrong, how much, since when, and where the instructions are.

```
bad:   CRITICAL: server3 cpu
good:  Orders: 9 % errors for 3 minutes (limit 2 %). Started 14:03, deploy 1.7 at 14:00.
       First steps: wiki/orders-errors
```

The rule needs a **duration**. A single failed request at night should wake nobody, so you write
"more than 2 percent for 3 minutes". It also needs enough requests, because one failure out of two
is 50 percent.

If people ignore alerts because most of them mean nothing, we call it **alert fatigue**. The cure is
to delete or repair each alert that nobody had to act on.

### 3. SLI, SLO and the error budget

Three short names, one idea:

- **SLI** (indicator): what you measure. "The share of orders without an error."
- **SLO** (objective): your goal for it. "99.9 percent within 30 days."
- **SLA** (agreement): a contract with the customer, often with money if you miss it. It is usually less strict than your own goal.

100 percent is no sensible goal. It would be endlessly expensive, and the phone network of the user
fails more often anyway. What is left between the goal and 100 is the **error budget**:

```
$ python3 -c 'print(round(30 * 24 * 60 * (100 - 99.9) / 100, 1), "minutes in 30 days")'
43.2 minutes in 30 days
$ python3 -c 'print(round(30 * 24 * 60 * (100 - 99) / 100, 1), "minutes in 30 days")'
432.0 minutes in 30 days
```

The budget ends an old quarrel. If much of it is left, the team may deploy often and take some risk.
If it is used up, the team works on stability first, for example on the missing test. Nobody has to
argue from feelings: both sides have agreed on the number before.

### 4. The DORA metrics

**DORA** is a research programme that has studied for years how teams deliver software. Its
current model has five numbers, in two groups:

```
throughput: how fast do changes flow?
  change lead time                  from the commit until it runs in production
  deployment frequency              how often you deploy
  failed deployment recovery time   how long until a failed deploy is repaired

instability: how well do the deploys go?
  change fail rate                  share of deploys that need a quick repair
  deployment rework rate            share of unplanned deploys because of an incident
```

For a long time there were four, and you will still hear "the four DORA metrics". The recovery time was
called MTTR before 2023, and the rework rate came in 2024. Names move on, so look at dora.dev.

The most interesting result of the research: fast and stable are no opposites. Teams that deploy small
changes often tend to have fewer failures *and* a shorter lead time. Small changes are the reason for
both.

### 5. Use the numbers with care

You can collect them from things that you have already: Git knows the time of the commit, and the pipeline
knows the time and the result of each deploy.

```
$ cat deploys.csv
commit,deploy,hours,result
a1,mon,5,ok
b2,tue,3,ok
c3,tue,30,failed
d4,wed,4,ok
e5,thu,6,ok
$ tail -n +2 deploys.csv | cut -d, -f3 | sort -n | sed -n 3p
5
$ grep -c failed deploys.csv
1
```

The middle value of the sorted hours, the **median**, is 5. The one slow change with 30 hours does not
spoil it, as it would spoil an average. One of five deploys failed: 20 percent.

Three warnings, and DORA itself gives them too:

- **A number as a target is gamed.** If people are paid for deploys, they deploy empty changes.
- **Do not compare teams.** A bank system and a small web page live in different worlds. Compare a team with itself three months ago.
- **Look at several numbers together.** Speed alone hides failures.

### 6. The blameless incident review

After a bigger failure the team writes a short document:

1. **What happened**, and what did users notice?
2. **Timeline**: with times, from the first sign to the end.
3. **Causes**: usually several. Ask "why was this possible?" again and again.
4. **What went well**, for example the rollback.
5. **Actions**: each one has an owner and a date.

**Blameless** means: you assume that everybody acted sensibly with what they knew at that moment. Not
because of politeness, but because it works. If Ravi is punished for a mistake, the next person hides
the next one, and the team learns nothing.

"Ravi must be more careful" is no action. Tomorrow another person makes the same mistake. "The pipeline
tests an order with a coupon, Anu, by Friday" is one: it makes the mistake impossible or visible,
whoever comes next.

## Do it
Open the lab. You compute an SLI from a log, write an alert rule with sense, calculate a budget and the
DORA numbers, and pick the good actions from a review.

## Check yourself
Take the quiz: signals, budget, the five metrics, and blameless.

## Interview angle
For "How do you know that production is fine?" go from the user to the machine: SLO, alert on errors that
users notice, then dashboards, logs and traces for the search. For DORA name the two groups, and say that
small changes help both.
