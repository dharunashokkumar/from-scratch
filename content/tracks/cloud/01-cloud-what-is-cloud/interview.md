### Q: What is the cloud? Explain it as if to someone who has only used their own laptop.
**Mode:** no-ai

The cloud is renting pieces of someone else's data centre, by the minute or
second, through an API. A company like AWS owns huge buildings full of servers,
disks and network gear. Instead of buying a server, waiting weeks and racking
it, I make an API call (from the website, the `aws` CLI, code or Terraform) and
get a virtual machine, a database or storage in about a minute. I pay only
while it exists, and I delete it when I am done.

Three things make it different from "a server on the internet":
1. **Self-service through an API**: no tickets, so everything can be scripted
   and repeated.
2. **Elasticity**: I can go from 2 servers to 10 for the Diwali sale and back.
3. **Pay-as-you-go**: monthly OpEx instead of a big CapEx purchase.

The trade-offs are less control over the hardware, a bill that keeps growing if
you forget resources, and some lock-in to one provider's services.

**Follow-ups:**
- When would a company stay on-prem? (Steady, very large, predictable load where owning is cheaper; strict data or latency rules; special hardware; an existing paid-for data centre.)
- What does "through an API" buy you in practice? (Infrastructure as code, CI/CD that builds environments, repeatable disaster recovery, audit logs of every change.)

### Q: Explain IaaS, PaaS and SaaS with one example each. Where does serverless fit?
**Mode:** no-ai

The question is where my work stops and the provider's work starts.
- **IaaS**: I rent virtual machines, disks and networks; I install and patch
  the OS, runtime and app. Example: AWS EC2 (Azure VMs, GCP Compute Engine).
- **PaaS**: I give the platform my code or my schema; the provider runs and
  patches the OS and the runtime. Example: AWS RDS for Postgres, Elastic
  Beanstalk, Heroku.
- **SaaS**: I use a finished application. Example: Gmail, Slack.
- **Serverless (FaaS)** is a form of PaaS where I upload a single function and
  pay per request and per millisecond, with zero cost while idle. Example: AWS
  Lambda.

My quick test is "who installs the OS security patch?": me = IaaS, provider =
PaaS/serverless, nobody asks me anything = SaaS. The further right you go, the
less you manage and the less you can customise.

**Follow-ups:**
- Is Kubernetes on EKS IaaS or PaaS? (In between: AWS runs the control plane, but you may still manage worker nodes. With Fargate it is closer to PaaS.)
- In which model is the customer still responsible for data? (All of them. Even in SaaS you decide who gets access and what you store.)

### Q: CapEx vs OpEx. Why does a start-up care?
**Mode:** no-ai

CapEx (capital expenditure) is buying assets up front: servers, a server room,
a generator. OpEx (operating expenditure) is paying for use as you go, like
rent or a cloud bill. A start-up has little cash and no idea how fast it will
grow. With OpEx it keeps its cash, starts small and pays more only when users
arrive. If the product fails it simply deletes everything. With CapEx it would
have to guess capacity months ahead: guess low and the site falls over, guess
high and money sits in idle machines.

**Follow-ups:**
- Can the cloud be more expensive than on-prem? (Yes: steady, very large workloads, big data transfer out, or resources left running. That is why cost reviews and reserved/savings plans exist.)
- What turns cloud spend partly back into a commitment? (Reserved instances and savings plans: you promise one or three years of use for a discount.)

### Q: Your teammate says "I will just click it together in the console, it is faster." What do you say?
**Mode:** no-ai

For learning and for a one-off look, the console is fine. For anything that
must live on, I would rather use the CLI for checks and IaC (Terraform) for
building, because:
1. The console is not repeatable: nobody can rebuild staging the same way.
2. Nothing is reviewed: a click cannot go through a pull request.
3. Drift: three weeks later nobody knows why a setting is what it is.

All four (console, CLI, SDK, IaC) call the same API, so nothing is lost by
using code, and CloudTrail still logs every call either way.

**Follow-ups:**
- How do you see the API call behind a CLI command? (`--debug`, or the CloudTrail event.)
- What is the first command you run in a new terminal and why? (`aws sts get-caller-identity`, to be sure which account and identity you are about to change.)

### Q: An AI assistant wrote this script to "back up the shop's images to the cloud". Review it.
**Mode:** ai-pair

```bash
#!/bin/bash
export AWS_ACCESS_KEY_ID=AKIA2EXAMPLEKEY12345
export AWS_SECRET_ACCESS_KEY=wJalr...EXAMPLE
aws s3 mb s3://shop-assets
aws s3 cp ./images s3://shop-assets --recursive
aws s3 ls s3://shop-assets | wc -l
```

Problems, most serious first:
1. **Hard-coded keys** in the script. They end up in git and in shell history.
   Use a named profile, SSO, or an IAM role (on a server or in CI) so no
   long-lived key is in a file.
2. **No identity check.** Add `aws sts get-caller-identity` at the start (and
   fail if the account is not the expected `123456789012`), so the script never
   writes into the wrong account.
3. **Bucket name `shop-assets` is global** and almost certainly taken by someone
   else; `mb` will fail with `BucketAlreadyExists`. Use a unique name such as
   `shop-assets-123456789012`, and create it once, not in every backup run.
4. **No error handling**: add `set -euo pipefail` so a failed upload stops the
   script instead of printing a count.
5. `aws s3 ls | wc -l` without `--recursive` counts only top-level prefixes,
   not files. Prefer `aws s3 sync` for backups (it only copies changed files).
6. No region given: it silently uses whatever the default is. Be explicit
   (`--region ap-south-1`) or check the profile.

Fixed version:

```bash
#!/bin/bash
set -euo pipefail
test "$(aws sts get-caller-identity --query Account --output text)" = 123456789012
aws s3 sync ./images s3://shop-assets-123456789012/images --region ap-south-1
aws s3 ls s3://shop-assets-123456789012/images/ --recursive | wc -l
```

How I would verify: run it against the lab's fake AWS (or a sandbox account),
compare the object count with `find ./images -type f | wc -l`, then run it a
second time and see that `sync` copies nothing new.

**Follow-ups:**
- The keys were already pushed to GitHub. What now? (Deactivate and delete the key at once, check CloudTrail for its use, then rotate; lesson 3 and 4.)
- Why is `--output text` used in the identity check? (No quotes or JSON, so the string compare works.)
