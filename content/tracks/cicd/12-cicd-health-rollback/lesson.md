---
id: cicd-health-rollback
title: "Health checks, automatic rollback and database changes"
track: cicd
level: 2
minutes: 35
prerequisites: [cicd-deploy-strategies]
skills: [health-checks, rollback, smoke-tests, database-migrations]
interview_modes: [no-ai]
---

## Why it matters
Every team deploys a broken version one day. The difference lies in the next five
minutes. In one team a customer calls, somebody searches for the old files, and the
evening is over. In the other team the pipeline sees the problem by itself and puts the
old version back. The hard part is the database, because old code does not bring old data
back. This lesson covers both.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A **theatre** changes an actor during the season.

- deploy = the new actor goes on stage tonight
- health check = "are you awake, and do you have your voice?" (a quick question to the running app)
- smoke test = he plays two key scenes before the doors open (a few important actions, tried for real)
- rollback = the old actor, who still waits in his costume, takes over again
- timeout = the director waits five minutes for an answer, not for ever
- database = the props on the stage that both actors use
- expand = put the new chair on the stage, and leave the old one there
- contract = take the old chair away, when nobody sits on it any more

Which check asks what:

```
check          question                       example                     when
-------------  -----------------------------  --------------------------  ------------
liveness       is the process stuck?          /live answers 200           all the time
readiness      can it serve users now?        /health, with the database  all the time
smoke test     do the key actions work?       order 3 teas, bill is 36    after a deploy
monitoring     are real users fine?           errors in the last 5 min.   all the time
```

🎬 **What the system does, step by step.** Version 1.3 starts, but its bill is wrong.

```
step                             current points to   users get
-------------------------------  ------------------  ----------------
start                            1.1                 1.1, bill 36
deploy.sh 1.3: remember 1.1      1.1                 1.1, bill 36
switch and restart               1.3                 1.3, bill 30 (!)
health check: 200                1.3                 1.3, bill 30 (!)
smoke test: 30 is not 36, red    1.3                 1.3, bill 30 (!)
rollback: switch and restart     1.1                 1.1, bill 36
health check: 200, exit code 1   1.1                 1.1, pipeline is red
```

With only the health check, the wrong bill would have stayed until a customer noticed
it: the app was awake, but it was wrong.

## Learn

### 1. The health check

A **health check** is a small address of the app, often `/health`, that answers "I can
work". The status code of the answer is the message: 200 means fine, 503 means "not
available now". Our app needs a file with prices, which plays the database:

```
$ curl -s -w '%{http_code}\n' http://127.0.0.1:8096/health
ok
200
$ mv prices.db away.db
$ curl -s -w '%{http_code}\n' http://127.0.0.1:8096/health
no database
503
$ curl -sf http://127.0.0.1:8096/health; echo $?
22
```

`-w` prints the status code. `-f` makes curl itself fail for codes from 400 on, so a
script can use it.

Two questions should have two addresses. **Readiness**: "can you serve users now?" If not,
the load balancer sends nobody. **Liveness**: "are you stuck?" If yes, the app is restarted.
Do not ask the database in the liveness check. When the database is away for a minute,
a restart of all apps does not help and makes it worse.

### 2. The smoke test

The name comes from electronics: switch it on, and see if smoke comes out. After a deploy
a **smoke test** tries a few important actions on the real system, from outside:

- the start page loads
- three teas cost 36
- the login page answers

It is not a full test. That was done before, in the pipeline. The smoke test finds what is
only wrong *here*: a missing setting, a wrong address of the database, a blocked network.
So keep it short, under a minute.

In production it must not hurt anybody. Use reading actions, or a marked test customer
whose orders are never sent.

The difference in one sentence: the health check asks the app "are you well?", and the
smoke test looks whether the work is done right. An app can say "ok" and still calculate
nonsense, as in the trace above.

### 3. Wait, but not for ever

An app needs time to start. A script that asks once, directly after the start, is often
too early. A fixed `sleep 30` wastes time on good days and is too short on bad ones. So ask
again and again, with an end:

```
$ cat wait.sh
#!/bin/bash
url=$1
for i in 1 2 3 4 5; do
  if curl -sf --max-time 2 "$url" > /dev/null; then
    echo "healthy after try $i"
    exit 0
  fi
  sleep 1
done
echo "not healthy after 5 tries"
exit 1
$ bash wait.sh http://127.0.0.1:8096/health
healthy after try 1
$ bash wait.sh http://127.0.0.1:8097/health
not healthy after 5 tries
$ echo $?
1
```

On port 8097 nobody answers, so the script gives up with exit code 1. `--max-time` is
important as well: without it one single request that hangs can block the script for
minutes.

How long should you wait in total? Measure a normal start, and give it two or three times
as much. One good answer can be luck. Careful teams ask for several good answers in a row.

### 4. The automatic rollback

Keep the old versions on the server and let a link decide which one runs. Then the way back
is short:

```
$ cat deploy.sh
#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
old=$(readlink current)
ln -sfn "releases/$1" current
./restart.sh
if ./check.sh; then
  echo "version $1 is live"
else
  ln -sfn "$old" current
  ./restart.sh
  echo "rolled back to $old" >&2
  exit 1
fi
$ ./deploy.sh 1.1
health: 503
rolled back to releases/1.0
$ echo $?
1
$ readlink current
releases/1.0
```

(Here `check.sh` plays a failed check.) Three points matter:

1. The old version is remembered **before** the switch.
2. The script ends with 1, although the rollback worked. The new version is not live, so the pipeline must be red.
3. After the rollback somebody looks for the cause. Trying the same version again helps nobody.

If the check of the old version fails too, the cause lies elsewhere, for example in the
database. Then a person must decide.

### 5. Why the database is different

Code can be replaced in a second. Data cannot. Suppose the new version renames a column
from `name` to `full_name`:

```
$ sql "select name from customers"
Ravi Kumar
Anu Das
$ sql "alter table customers rename column name to full_name"
$ sql "select name from customers"
ERROR: no such column: name
```

(`sql` is a small helper that sends one command to a test database.) The last line is what
the **old** version asks. So after this change the old version is broken. That hits you
twice: during a rolling deploy, when old servers are still working, and in a rollback, when
you need the old version most.

Undoing the change is not simple either. If new customers have been stored meanwhile, a
backup from this morning would lose them.

### 6. Expand, then contract

The way out is to change the database in small steps. After each step the version before and
the version after must both work. This is called **expand and contract**:

```
$ sql "alter table customers add column full_name text"
$ sql "update customers set full_name = name"
$ sql "select name from customers where id = 1"
Ravi Kumar
$ sql "select full_name from customers where id = 1"
Ravi Kumar
```

1. **Expand**: add the new column. The old code does not notice it.
2. Deploy code that writes **both** columns and still reads the old one. Copy the old data.
3. Deploy code that reads the new column. A rollback is still possible, because both columns are filled.
4. **Contract**: some days later, when no running version uses the old column, remove it.

That is more deploys than one rename, but no break and always a way back. Run the change as
its own step **before** the code that needs it, and make a backup before you delete anything.

Sometimes going **forward** is better: when the data has already changed, a quick repair as
version 1.4 can be safer than the way back.

## Do it
Open the lab. A small real web server runs there. You write the waiting check, a smoke test
and a deploy script that goes back by itself, and then a database change in two steps.

## Check yourself
Take the quiz: health or smoke, the rollback script, and the order of a database change.

## Interview angle
"A deploy goes wrong. What happens?" Answer with the automatic part first: check, limit,
rollback, red pipeline. Then say what it cannot do: bring back data. That leads you to
expand and contract.
