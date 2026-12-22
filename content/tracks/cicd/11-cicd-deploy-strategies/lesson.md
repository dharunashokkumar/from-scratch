---
id: cicd-deploy-strategies
title: "Deploy strategies: how the new version reaches the users"
track: cicd
level: 2
minutes: 30
prerequisites: [cicd-docker-image-pipeline]
skills: [deployment-strategies, blue-green, canary, feature-flags]
interview_modes: [no-ai]
---

## Why it matters
Copying the new version over the old one is easy. Doing it while a thousand people
are paying is not. The way you replace the old version decides how many users notice
a mistake and how fast you can go back. "Explain blue-green and canary" is one of the
most common DevOps questions, and the good answers name the price of each way.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A **bridge** over a river must be replaced, and people want
to cross it all day.

- recreate = close the bridge, tear it down, build the new one (nobody can cross meanwhile)
- rolling = the bridge has four lanes, and you renew one lane after the other
- blue-green = build a second, complete bridge beside it, then turn the road signs
- canary = open the new bridge for 5 of 100 cars first, and look at the cracks
- feature flag = the new lane exists, but a barrier is down until you press a button
- load balancer = the policeman who sends each car to a lane (the program that spreads requests over servers)
- rollback = the signs point to the old bridge again

What each way costs and gives:

```
strategy      break?    old + new together?  way back               extra machines
------------  --------  -------------------  ---------------------  --------------
recreate      yes       no                   deploy the old again   none
rolling       no        yes                  roll back, some min.   none or few
blue-green    no        short, at the switch turn the signs back    double
canary        no        yes, on purpose      share back to 0        few
feature flag  no        yes, in the code     flag off, seconds      none
```

🎬 **What the system does, step by step.** A rolling deploy on three servers.

```
step                         server 1   server 2   server 3   users are served by
---------------------------  ---------  ---------  ---------  -------------------
start                        1.0        1.0        1.0        three old
take server 1 out, install   (2.0)      1.0        1.0        two old
server 1 healthy, back in    2.0        1.0        1.0        one new, two old
take server 2 out, install   2.0        (2.0)      1.0        one new, one old
server 2 healthy, back in    2.0        2.0        1.0        two new, one old
take server 3 out, install   2.0        2.0        (2.0)      two new
server 3 healthy, back in    2.0        2.0        2.0        three new
```

If server 1 is not healthy in the third line, the deploy stops there, and two old
servers still work. Without that check, the mistake would roll over all three.

## Learn

### 1. Recreate: stop the old, start the new

The simplest way: stop the old version, install the new one, start it. Between stop and
start there is a **downtime**: users get an error or a page "back soon".

That sounds bad, but it has a real advantage. Old and new never run at the same time.
Nothing has to fit together, neither the data nor the messages. So this way is fine:

- for an internal tool at night
- for a program that may run only once, for example a job that reads a queue
- when a change of the database does not allow both versions together

Two things make it safe. Tell the users the time before. And practise the way back,
because during the downtime everybody is waiting. If the new version does not start, you
install the old one again, and that is one more break of the same length.

For a web shop with visitors at any hour it is not enough.

### 2. Rolling: one server after the other

You have several servers behind a **load balancer**, the program that spreads the
requests. The deploy walks through them: take one out, install, check its health, put it
back, go to the next. Kubernetes does this by default for a Deployment.

The good side: no downtime, and nearly no extra machines. The price:

- **Fewer servers work during the deploy.** Three servers with a load of 80 percent cannot lose one. Then add a new one first, and remove an old one after that.
- **Two versions serve users at the same time.** One click may be answered by 2.0 and the next one by 1.0. So both must understand the same data and the same addresses.
- **The way back is a rolling deploy too.** It takes about as long as the way forward.

The health check is the brake. A deploy that puts a server back without asking "are you
fine?" replaces a working system by a broken one, step by step and very politely.

### 3. Blue-green: two complete sets

You have two sets of servers, called blue and green. One is **live**, the other one is
idle. The new version goes to the idle set. There you can test it in peace. Then you turn
the switch.

On one server the switch can be a **symbolic link**, a file that points to another place:

```
$ cat live/page.txt
shop 1.0
$ echo "shop 2.0" > green/page.txt
$ cat live/page.txt
shop 1.0
$ ln -sfn green live
$ cat live/page.txt
shop 2.0
$ ln -sfn blue live
$ cat live/page.txt
shop 1.0
```

The third command shows it: the new version lay there, and no user saw it. After the
switch all users have it, and the way back is the same switch in the other direction.

With many servers the load balancer is the switch. The price is a second set, at least
during the deploy. And one thing is usually not doubled: the database. Both colours use
the same one, so the data must fit both versions.

### 4. Canary: a few users first

Miners once took a canary bird into the mine. If the bird fell ill, the air was bad. In a
**canary deploy** a small part of the traffic, for example 5 percent, goes to the new
version. You compare its numbers with the old version: errors, waiting time, orders. If
they are as good, you raise the share: 5, 25, 50, 100. If not, the share goes back to 0.

The strength is that real users with real data find mistakes that no test has found, and
only a few of them are hit. The price is work:

- You need **numbers per version**, or you see nothing.
- You need **enough traffic**. With 40 visitors a day, 5 percent are two people, and they prove nothing.
- Somebody, or better a program, must decide **before the start** what "bad" means, for example "more than 1 percent errors".

A user should stay on one version during a visit, or the page changes under his hands.

### 5. Feature flags: installed is not released

A **feature flag** is a switch in the code. The new part is deployed, but switched off:

```
$ cat checkout.py
import hashlib, sys

PERCENT = int(sys.argv[1])

def new_checkout(user):
    number = int(hashlib.sha256(user.encode()).hexdigest(), 16) % 100
    return number < PERCENT

for user in ["ravi", "anu", "meera", "john"]:
    print(user, "new page" if new_checkout(user) else "old page")
$ python3 checkout.py 0
ravi old page
anu old page
meera old page
john old page
$ python3 checkout.py 50
ravi old page
anu new page
meera old page
john old page
```

The number is computed from the name, so the same user always gets the same page. With
50 percent about half of many users see the new one, and with four users it is a matter
of chance.

Now **deploy** (install the code) and **release** (show it) are two decisions. The
developers deploy on Tuesday, and the shop owner switches it on at Friday noon. The way
back takes seconds and needs no deploy.

The price: each flag makes two ways through the code, and both need tests. Remove the flag
when everybody has the new page. Old, forgotten flags have caused real failures.

### 6. How to choose

Ask four questions in this order:

1. May the system be away for some minutes? Then recreate is the simplest way.
2. Can old and new work with the same data at the same time? If not, solve this first (next lesson), or take recreate.
3. How fast must the way back be? For seconds, take blue-green or a flag.
4. How large is the damage of a mistake that no test finds? With many users, a canary is worth the work.

You can combine them. A usual mix is: rolling as the normal way, a canary step for risky
changes, and a flag for each big new feature.

Do not start with the most modern one. A student project with one server and a backup is
fine with recreate and a script. Blue-green with a symbolic link costs ten more lines. A
canary without numbers is only a slow deploy.

## Do it
Open the lab. A small model of a server farm counts what the users notice. You write a
rolling deploy, a blue-green switch with a way back, and a canary with a stop rule.

## Check yourself
Take the quiz: the price of each way, and which one fits.

## Interview angle
For each strategy give one sentence for the idea, one advantage and one price. Then choose
one for a concrete case. Mention the database: old and new must understand the same data.
