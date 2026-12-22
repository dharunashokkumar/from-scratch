---
id: cicd-secrets
title: "Secrets and rights in a pipeline"
track: cicd
level: 2
minutes: 35
prerequisites: [cicd-jobs-cache-artifacts]
skills: [secrets, least-privilege, oidc, supply-chain]
interview_modes: [no-ai]
---

## Why it matters
A pipeline that deploys holds the keys to your servers. Attackers know that. They
search public repositories for passwords, and a leaked cloud key can be misused
within minutes. The rules are not hard: keep secrets out of the code, give each job
only the rights it needs, and know what to do when something leaks. Interviewers
like the last point: "You pushed a password. What now?"

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **hotel** with a key cabinet.

- secret = a room key in the locked cabinet (a password or token that opens something)
- variable = the notice board in the hall: breakfast at eight (a setting that everybody may read)
- masking = a guard who paints over a key number when he sees it on paper
- permissions = which doors a key card opens
- pull request from a fork = a stranger with a parcel: you look at it, but he gets no key
- OIDC = the reception makes a card that works only for today, after a look at the passport
- pinned action = you let in the plumber whose face you know, not anyone with the right jacket
- rotate = change the lock, so that a lost key opens nothing

Where a value belongs:

```
value                       where it belongs              who can read it
--------------------------  ----------------------------  ----------------------
address of the test server  variable (vars.NAME)          everybody with access
password, API token         secret (secrets.NAME)         only the job, at run time
production password         secret of an environment      only jobs of that env.
cloud login                 no stored value, use OIDC     a token for a short time
```

🎬 **What happens, step by step.** Ravi commits a token by mistake at 10:00.

```
time    event                              old token     new token
------  ---------------------------------  ------------  ----------------------
10:00   pushed inside deploy.sh            works         does not exist
10:02   a stranger's program finds it      works, bad    does not exist
10:05   Ravi deletes the line and pushes   still works   does not exist
10:10   Ravi makes a new token             still works   works
10:12   he stores it as a secret           still works   works, in the cabinet
10:13   he revokes the old one             useless       works
10:30   he reads the access logs           useless       works
```

If Ravi stops at 10:05, the stranger still has a working key: the line is gone, but
the token stays in the Git history and in the stranger's file.

## Learn

### 1. Secrets and variables

A **secret** is a value that opens something. In GitHub you store it under
Settings, "Secrets and variables", Actions. After that nobody can read it on the
page, you can only replace it. A job gets it when you ask for it by name:

```
      - name: Deploy
        env:
          DEPLOY_TOKEN: ${{ secrets.DEPLOY_TOKEN }}
        run: ./deploy.sh
```

The value goes into an **environment variable** of this one step. The script reads
`$DEPLOY_TOKEN`. Two habits:

- Give it to the step that needs it, not to the whole workflow.
- Do not put it on the command line as an argument. Other programs on the same machine can often see arguments.

Settings that are not secret, such as an address, belong into **variables**
(`vars.NAME`). You can read them in the log, which helps when you search a mistake.

An **environment** such as `production` can hold own secrets and can ask a person
for approval before a job gets them.

### 2. Masking helps, but has limits

GitHub replaces the text of a secret in the log by `***`. We can play this with
`sed`:

```
$ cat ~/mask
#!/bin/bash
sed 's/example-only-7f3k/***/g'
$ echo "token is $TOKEN" | mask
token is ***
$ echo "$TOKEN" | base64 | mask
ZXhhbXBsZS1vbmx5LTdmM2sK
$ echo "$TOKEN" | cut -c1-15 | mask
example-only-7f
```

The first line is safe. The others are not: **base64** is only another way to write
the same text, and anybody can turn it back. A part of the secret is not found
either. The mask knows only the exact text.

So masking is a safety net for accidents, no protection against somebody who wants
the value. The real protection is: do not print secrets, and control who can change
the workflow. Do not store a whole JSON file as one secret, because then a single
field of it is not masked. A value that your job creates itself can be masked with
`echo "::add-mask::$VALUE"`.

### 3. Least permissions

For each job GitHub makes a key by itself, the `GITHUB_TOKEN`. It works only for
this repository and ends with the job. What it may do is set with `permissions`:

```
permissions:
  contents: read

jobs:
  release:
    permissions:
      contents: write
```

At the top stands the small right for all jobs: read the code. Only the job
`release` may write, for example to create a release. As soon as you name one
permission, all others that you do not name are set to `none`.

This idea is called **least privilege**: every job, person and program gets only
the rights for its task. If a foreign action in the test job is evil, it can then
read your code, but it cannot push a new commit.

The same holds outside GitHub. The token for the deploy may restart one app. It
does not need to be the administrator of the whole server.

### 4. Pull requests from strangers

In a public project anybody can open a pull request from a fork, and its code runs
in your pipeline. Such code could print your secrets. So for the event
`pull_request` from a fork, GitHub passes on **no secrets**, and the `GITHUB_TOKEN`
can normally only read.

Two doors must stay closed:

- **`pull_request_target`** runs with your secrets, in the context of your main branch. Never combine it with a checkout of the stranger's code.
- **Foreign text inside a script.** The title of a pull request is written by a stranger:

```
$ cat title.sh
echo "Title: "; ls; echo ""
$ bash title.sh
Title:
title.sh
```

This is what remains of `echo "Title: ${{ github.event.pull_request.title }}"` when
somebody calls the request `"; ls; echo "`. GitHub fills in the text **before** the
shell starts, so the shell sees a command. The cure: put the title into `env`, and
write `echo "Title: $TITLE"`. Then it stays text.

### 5. A cloud login without a stored key

A key for the cloud that lies in a secret for two years is a risk. **OIDC** (OpenID
Connect) replaces it by a short talk:

1. The job asks GitHub for a signed note: "I am a job of the repository ravi/tea-app, branch main".
2. The job shows this note to the cloud.
3. The cloud checks the signature and its own rule: "only this repository, only main".
4. The cloud gives a token that ends after a short time, for example one hour.

```
    permissions:
      id-token: write
      contents: read
    steps:
      - uses: aws-actions/configure-aws-credentials@v6
        with:
          role-to-assume: arn:aws:iam::123456789012:role/deploy-tea-app
          aws-region: ap-south-1
```

`id-token: write` only allows the job to ask for the note. It gives no right to
write anything else. The names of the role are not secret. The rule on the side of
the cloud is the important part: if it accepts every repository, anybody can log in.

### 6. Pin the actions of others

`uses: some-team/deploy@v2` runs whatever the tag `v2` points to **today**. A tag
can be moved. This has happened: attackers took over popular actions, moved the tags
to evil code, and many pipelines ran it.

A commit hash cannot be moved. So for foreign actions you write the full hash and
keep the version as a comment:

```
$ git ls-remote ~/deploy-action 'v2.1.0*'
de43f25c593f2e54e4f2405e9bf2792d0a3a63fc	refs/tags/v2.1.0
b9935e666fe87973fd39fbed0afd5bb7ae39698f	refs/tags/v2.1.0^{}
```

An annotated tag shows two lines. The one with `^{}` is the commit, and this hash
belongs into the workflow: `uses: some-team/deploy@<hash> # v2.1.0`.

Tools such as **Dependabot** can propose updates of such lines as pull requests.
Pinning does not make an action good. Look at who publishes it, and use few of them.

### 7. A secret has leaked

The order matters more than the speed of typing:

1. **Rotate**: make a new value, store it, check that the app works with it, and revoke the old one. If strangers may be using it already, revoke at once and accept a short outage.
2. **Look at the logs**: was the old value used, from where, for what?
3. **Clean up**: remove it from the code. Rewriting the history is optional, because copies exist in clones, forks and search engines.
4. **Prevent**: turn on secret scanning, and tell the team what happened, without blame.

```
$ cat deploy.sh
TOKEN=$DEPLOY_TOKEN
$ git log -p --format=%s -- deploy.sh | grep example-only
-TOKEN=example-only-7f3k
+TOKEN=example-only-7f3k
```

The file looks clean, and the history still tells everything.

## Do it
Open the lab. You move a token out of the code, reduce rights, stop an injected
command, pin an action, and rotate a leaked token.

## Check yourself
Take the quiz: masking, forks, and the right order after a leak.

## Interview angle
"You pushed a password. What do you do?" Start with **rotate**, not with deleting
the commit. Then logs, clean-up, prevention. Say that deleting the line does not
help, because the history and foreign copies still have it.
