---
id: cicd-infrastructure-as-code
title: "Infrastructure as code: servers from a file"
track: cicd
level: 2
minutes: 30
prerequisites: [cicd-health-rollback]
skills: [infrastructure-as-code, idempotence, terraform, gitops]
interview_modes: [no-ai]
---

## Why it matters
Your code is in Git, but who set up the server? Often it was one person, by hand, two
years ago. Nobody knows which settings he clicked. If that server dies, the team needs
days. **Infrastructure as code** puts servers, networks and settings into files, so that a
machine can build them again in minutes. Terraform and Ansible stand in most DevOps job
offers, and the ideas behind them are few.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of the **seating plan** of a classroom.

- infrastructure as code = the plan is drawn on paper, not only in the teacher's head
- desired state = what the paper shows: 20 chairs, 10 tables
- real state = what really stands in the room
- drift = somebody has moved a table without changing the paper
- plan = you compare paper and room, and write a list: "add 2 chairs, move 1 table"
- apply = you do exactly what stands on the list
- idempotent = if the room already fits the paper, you do nothing, however often you look
- state file = your notebook: which chair in the room belongs to which mark on the paper
- GitOps = the caretaker compares paper and room every few minutes and repairs differences

Two ways to give the order:

```
way           you write                         run it twice            examples
------------  --------------------------------  ----------------------  -----------------
imperative    the steps: "add 2 chairs"         22 chairs, then 24 (!)  a simple script
declarative   the goal: "there are 22 chairs"   22, and still 22        Terraform, Kubernetes
```

🎬 **What the system does, step by step.** The file says: two servers, size small.

```
event                         file says        really there             plan says
----------------------------  ---------------  -----------------------  -------------------
start                         web-1, web-2     nothing                  2 to add
apply                         web-1, web-2     web-1, web-2             no changes
Ravi writes size medium       web-1 medium     web-1 small              1 to change
apply                         web-1 medium     web-1 medium             no changes
somebody clicks: small        web-1 medium     web-1 small (drift)      1 to change
apply                         web-1 medium     web-1 medium             no changes
Ravi deletes web-2 in file    only web-1       web-1, web-2             1 to destroy
```

If you change a server by hand and not in the file, the next apply takes your change away
again.

## Learn

### 1. Why by hand does not scale

Clicking a server together is fine for a first look. It becomes a problem when:

- the test server and the production server should be the same, but nobody knows how they differ
- a server must be built again after a failure
- somebody asks "who opened this port, and why?"

When reality moves away from the description, we speak of **drift**. A server that was
changed by hand a hundred times is called a **snowflake**: there is no second one like it.

With the description in Git you get what you know from code: a history, a review before
the change, a way back, and the same result in test and production.

There are two families of tools. **Provisioning** creates things: servers, networks,
databases. Terraform is the best known. **Configuration management** sets up what is
inside a server: packages, users, files. Ansible is an example. Many teams use both, one
after the other. With containers, the second part becomes smaller.

### 2. Idempotent: twice is the same as once

An operation is **idempotent** if running it again changes nothing more. Look at this line
of a setup script:

```
$ echo "port=8080" >> app.conf
$ echo "port=8080" >> app.conf
$ cat app.conf
port=8080
port=8080
```

Two runs, two lines. The script describes an *action*. Better: describe the *result*, and
act only if it is not there yet:

```
$ cat setup.sh
#!/bin/bash
set -euo pipefail
mkdir -p data
if ! grep -qx "port=8080" app.conf 2>/dev/null; then
  echo "port=8080" >> app.conf
  echo "changed: port"
fi
$ bash setup.sh
changed: port
$ bash setup.sh
$ cat app.conf
port=8080
```

The second run says nothing, because nothing had to be done. `mkdir -p` is idempotent by
itself, while plain `mkdir` fails on the second run.

Why is this so useful? A run can break in the middle. With idempotent steps you just start
it again. You can also run it every night and see from the word "changed" that somebody has
touched the server.

### 3. Terraform: plan, apply, state

In **Terraform** you describe the goal in files that end in `.tf`:

```
resource "aws_instance" "shop" {
  ami           = var.image_id
  instance_type = "t3.small"
  tags          = { Name = "shop" }
}
```

You do not write "create" or "change". Terraform finds out itself, in three steps:

1. `terraform init` fetches the **provider**, the part that can talk to this cloud.
2. `terraform plan` compares files, state and reality, and shows a list. It changes nothing in the cloud.
3. `terraform apply` shows the list again, asks, and does it.

The signs in the plan are worth learning: `+` create, `~` change in place, `-` destroy, and
`-/+` destroy and create again. The last one is dangerous for a database: a small change in
the file can mean a new, empty machine. So read the last line first: "Plan: 1 to add, 0 to
change, 1 to destroy."

**OpenTofu** is an open-source version that split off from Terraform. The files and commands
are mostly the same.

### 4. The state file

Terraform must know that `shop` in the file is the server `i-0abc...` in the cloud. It writes
this down in the **state**. By default this is the local file `terraform.tfstate`.

For a team, a local file is a problem in three ways:

- **Two people, two states.** The second one does not know the server of the first and creates it again. So the state belongs in a shared place, called a remote backend, for example a storage bucket.
- **Two applies at once** can damage it. Good backends have a **lock**: the second person has to wait.
- **It can contain secrets** in readable form, for example the password of a database. So it does not belong in Git, and few people may read it.

Do not edit the state by hand. If something was created by clicking and should now be managed,
there is `terraform import`: it connects the existing thing with your file.

### 5. Ansible: the inside of the server

**Ansible** needs no program of its own on the server. It normally connects with SSH and works
through a list, the **playbook**:

```
- hosts: web
  become: true
  tasks:
    - name: The web server is installed
      ansible.builtin.apt:
        name: nginx
        state: present
    - name: The web server is running
      ansible.builtin.service:
        name: nginx
        state: started
        enabled: true
```

Read the words: *present*, *started*. These are results, not actions. Most modules check first
and act only if needed. At the end Ansible prints how many tasks were `ok` and how many
`changed`. On a second run `changed` should be 0.

Be careful with the modules `shell` and `command`. They run any command, and Ansible cannot
know whether it was needed. So they report `changed` each time, unless you add a condition.

Tasks run from top to bottom. So Ansible mixes both ways: the order is imperative, each step
is declarative.

### 6. In the pipeline, and GitOps

Infrastructure files deserve the same road as code:

1. **Pull request**: check the format, run `plan`, and show the list in the request.
2. **Review**: a colleague reads the *plan*, not only the files. Does it destroy something?
3. **Merge**: the pipeline applies exactly this reviewed plan. `terraform plan -out=FILE` saves it, and `terraform apply FILE` uses it.
4. **Each night**: run `plan` again. If it is not empty, there is drift. With `-detailed-exitcode` the exit code is 2 when there are changes.

**GitOps** goes one step further. A program inside the system watches the repository, compares it
with reality again and again, and repairs each difference by itself. Argo CD and Flux do this for
Kubernetes. The pipeline then needs no key to the production system, because the system *pulls*
the change.

The price: a change by hand in an emergency is taken back within minutes. So the quick repair must
go through Git as well, or you pause the program first.

## Do it
Open the lab. A small model of Terraform manages servers that are only files. You make a script
idempotent, read plans, find drift, stop a dangerous plan, and write one round of GitOps.

## Check yourself
Take the quiz: idempotence, plan and state, and what happens to changes by hand.

## Interview angle
Explain declarative with one picture: you describe the goal, the tool finds the steps. Then plan,
apply, state. Finish with the danger: a plan that says destroy, and how the review stops it.
