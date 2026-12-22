---
id: cloud-iam-basics
title: "IAM basics: root, users, groups, keys and MFA"
track: cloud
level: 0
minutes: 40
prerequisites: [cloud-shared-responsibility]
skills: [iam-root-user, iam-users-groups, access-keys, key-rotation, mfa, managed-vs-inline-policies, least-privilege]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every single AWS API call answers one question first: **who is asking, and
are they allowed?** That is IAM (Identity and Access Management). Get it
wrong and you either lock your team out or, much worse, hand an attacker the
keys to everything (lesson 3 showed what one leaked admin key does). In
interviews, "how do you give a new developer access?", "what do you do with
the root user?" and "how do you rotate an access key?" are asked so often
that a fumbled answer is a red flag. This lesson builds the basics you will
use in every lesson after it: users, groups, keys, MFA, and the first look at
policies.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's company rents a floor in a big office
building.

The person who **signed the lease** holds the **master key** and the
**company cheque book**. That key opens every door, can cancel the lease and
can never be limited by any office rule. A sensible owner puts the master key
and cheque book in a **bank locker** that needs a second check (an OTP on the
phone) to open, and almost never takes them out.

For daily work, the office gives each employee an **ID card**. Cards are
handed out **per department**: the "developers" department card opens the
server room for looking, not for unplugging. A new joiner just gets added to
the right department and inherits its doors. A card that is not on any list
**opens nothing**.

Some employees also get a **machine pass**, a card that robots and scripts
use to badge in automatically. Each person may hold at most **two** machine
passes, so they can switch to a new one before cutting the old one up.

Finally, to enter with your ID card you also need an **OTP from your phone**,
so a stolen card alone is useless.

Now map each word:

- AWS account = the rented floor (one bill, one boundary)
- root user = the leaseholder's master key + cheque book (can do everything, cannot be limited by IAM)
- IAM = the office's security desk (who are you, what may you open)
- IAM user = one employee's ID card (a named identity: ravi, anu)
- IAM group = a department (developers); its permissions apply to every member
- policy = the list of doors a card or department may open (a JSON document)
- AWS managed policy = a ready-made list printed by AWS (ReadOnlyAccess, AdministratorAccess)
- customer managed policy = your own list, kept in a file cabinet and reused by many departments
- inline policy = a note glued onto one single card (dies with that card)
- console password = the card used at the front desk website (humans)
- access key (AKIA... id + secret) = the machine pass (CLI, scripts, SDKs)
- MFA = the OTP on your phone on top of the card
- implicit deny = a door not on any list stays locked
- least privilege = give each card only the doors its job needs

Kinds of identity and credential, side by side:

```
thing                    used by          lives               limit / rule                      risk if leaked
-----------------------  ---------------  ------------------  --------------------------------  ----------------------
root user                account owner    1 per account       cannot be restricted by IAM;      EVERYTHING, incl.
(email + password)                                            MFA on, NO access keys, locked    closing the account
IAM user + password      a human          up to 5000/account  needs MFA; better: SSO (Identity  what the user may do
                                                              Center) with temporary creds
IAM user + access key    CLI, scripts     max 2 keys/user     rotate (2 slots for no-downtime   what the user may do,
                                                              swap); never in git               until someone notices
IAM group                many users       users only          not nestable; cannot log in;      n/a (holds policies)
                                                              not a Principal in policies
IAM role (lesson 6)      apps, services,  any number          temporary credentials, expire     short window only
                         other accounts                       by themselves
```

🎬 **What happens when Ravi joins, step by step.**

```
command                                         state after it
----------------------------------------------  ------------------------------------------------------
create-group developers                         group developers: 0 users, 0 policies
attach-group-policy ... ReadOnlyAccess          NoSuchEntity in the lab (no AWS managed policies here)
create-policy developers-read-only              customer managed policy v1 exists, attached to nothing
attach-group-policy developers-read-only        developers: policies [developers-read-only]
create-user ravi --tags team=shop               ravi: no group, no policy -> can do NOTHING (implicit deny)
add-user-to-group developers ravi               ravi inherits developers-read-only
create-user anu --tags team=notes + add        developers: users [ravi, anu], both read-only
policy-eval ravi ec2:DescribeInstances          ALLOW  (via group developers, statement LookButDoNotTouch)
policy-eval ravi s3:PutObject shop-assets/...   IMPLICIT_DENY (no statement allows writing)
create-access-key ravi                          ravi: key1 Active  (secret shown ONCE)
  ... 90 days later: rotation ...
create-access-key ravi                          ravi: key1 Active, key2 Active (laptop moves to key2)
create-access-key ravi (a third)                LimitExceeded: AccessKeysPerUser: 2. Nothing changes.
update-access-key key1 --status Inactive        key1 Inactive (calls with it fail; can still undo)
delete-access-key key1                          ravi: key2 Active only. Rotation done, loop stops.
enable-mfa-device ravi-phone                    ravi: MFA device arn:...:mfa/ravi-phone
tag-user anu team=shop                          anu's team tag overwritten: notes -> shop
```

What if Ravi had used the root user's access key "because it always works"?
Every script, laptop and CI log that holds that key now holds a key that no
IAM policy can limit, and the only fix after a leak is to scramble for the
account owner's MFA device.

## Learn

### 1. IAM in one picture: principal, action, resource

Every request to AWS is a sentence: **who** (principal) wants to do **what**
(action, like `s3:PutObject`) to **which thing** (resource, like
`arn:aws:s3:::shop-assets-123456789012/index.html`). IAM looks at the
policies attached to the principal and answers allow or deny. Three rules
from day one:

1. **Default deny.** A new user can do nothing. Something must allow it.
2. **An explicit Deny always wins** over any Allow (lesson 5).
3. **IAM is global.** Users, groups and policies are not in a region; the
   same `ravi` works in Mumbai and Frankfurt.

### 2. The root user: lock it away

The **root user** is the email address that created the account. It can do
everything, including things no IAM policy can grant (closing the account,
changing the root email address and some billing settings), and **IAM
policies cannot restrict it** (only an organization's service control
policies can, lesson 5).

Do this once, on day one:

1. Turn on **MFA** for root (a hardware key or an authenticator app). AWS now
   requires root MFA on most accounts.
2. Make sure root has **no access keys**. If any exist, delete them.
3. Create your own admin identity (an IAM Identity Center user, or at least an
   IAM user with MFA) and use that for daily work.
4. Use root only for the handful of tasks that need it, then log out.

You can check the two root flags from the CLI. In the lab (real output):

```
$ aws iam get-account-summary --query "SummaryMap.{AccountMFAEnabled:AccountMFAEnabled,AccountAccessKeysPresent:AccountAccessKeysPresent}" --output table
|  AccountAccessKeysPresent  |  0 |      <- root has no access keys: good
|  AccountMFAEnabled         |  0 |      <- root has NO MFA: a finding (1 = on)
```

### 3. Users, groups and the "add to a group" habit

An **IAM user** is a long-lived identity for one person or one program. It can
have a console password, access keys, MFA devices, tags and policies.

An **IAM group** is a set of users. Attach permissions to the group, never to
each user:

1. New joiner: create the user, add to the group. Done.
2. Someone changes team: move them between groups.
3. Someone leaves: remove them, delete keys, delete the user.
4. One place to read "what can developers do?".

Groups have limits worth knowing: a group cannot contain another group, a
group cannot log in, and a group cannot be the `Principal` in a resource
policy.

Walkthrough (real lab output):

```
$ aws iam create-group --group-name developers
$ aws iam create-user --user-name ravi --tags Key=team,Value=shop --query "User.[UserName,Arn]" --output text
ravi	arn:aws:iam::123456789012:user/ravi
$ aws iam add-user-to-group --group-name developers --user-name ravi
$ aws iam get-group --group-name developers --query "Users[].UserName" --output text
ravi	anu
```

**Naming.** Users are named after the person (`ravi`) or the job of a
program (`ci-backups`), never `test1` or `admin2`. Tags (`team=shop`,
`role=backend`) record who owns what and are used for cost reports and even
in policies (tag-based access, later lessons). Tagging an existing key again
overwrites its value.

**Modern note:** for humans, AWS recommends **IAM Identity Center** (single
sign-on with short-lived credentials) over IAM users. IAM users with
long-lived keys are still common, and interviewers still ask about them, so
learn both.

### 4. Policies: managed vs inline (the first look)

A policy is a JSON document of statements: `Effect`, `Action`, `Resource`.
The lab's group policy:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Sid": "LookButDoNotTouch",
    "Effect": "Allow",
    "Action": ["ec2:Describe*", "s3:Get*", "s3:List*", "iam:Get*", "iam:List*", "rds:Describe*"],
    "Resource": "*"
  }]
}
```

Three places a policy can live:

| Kind | Who writes it | Reusable | Versioned | Example |
|---|---|---|---|---|
| AWS managed | AWS | yes, any account | AWS updates it | `arn:aws:iam::aws:policy/ReadOnlyAccess` |
| Customer managed | you | yes, attach to many | up to 5 versions, roll back | `arn:aws:iam::123456789012:policy/developers-read-only` |
| Inline | you | no, part of one identity | no, deleted with it | `upload-backups` on old-deployer (lesson 3) |

Rule of thumb: **customer managed** for your own permissions, **AWS
managed** to start quickly (but read what they grant: `ReadOnlyAccess` can
read every object in every S3 bucket, which may include sensitive data),
**inline** only for a strict one-to-one link.

In the lab, the AWS managed policy is missing (real output):

```
$ aws iam attach-group-policy --group-name developers --policy-arn arn:aws:iam::aws:policy/ReadOnlyAccess
aws: [ERROR]: An error occurred (NoSuchEntity) when calling the AttachGroupPolicy operation:
Policy arn:aws:iam::aws:policy/ReadOnlyAccess was not found.
$ aws iam create-policy --policy-name developers-read-only --description "Look but do not touch" \
    --policy-document file:///lab/policies/read-only.json \
    --query "Policy.[PolicyName,Arn,DefaultVersionId,AttachmentCount]" --output text
developers-read-only	arn:aws:iam::123456789012:policy/developers-read-only	v1	0
```

On a real account the first command works. Lesson 5 takes policies apart
line by line.

### 5. Checking what someone can do

The fake AWS does not enforce IAM (every call succeeds), so the lab gives you
`policy-eval`, which reads ravi's user, group and attached policies from the
fake AWS and decides the way AWS does:

```
$ policy-eval --user ravi --action ec2:DescribeInstances --resource '*'
ALLOW
  request : arn:aws:iam::123456789012:user/ravi -> ec2:DescribeInstances on *
  reason  : allowed by identity policy developers-read-only via group developers, statement LookButDoNotTouch
$ policy-eval --user ravi --action s3:PutObject --resource arn:aws:s3:::shop-assets-123456789012/index.html
IMPLICIT_DENY
  reason  : no statement allows this action on this resource (default is deny)
```

On real AWS you would use the IAM policy simulator or simply try the call and
read the `AccessDenied` error.

### 6. Console passwords vs access keys

1. **Console password**: a human logging in to the website. Should always be
   paired with MFA.
2. **Access key**: an **access key ID** (starts with `AKIA`, safe to show in
   logs) plus a **secret access key** (shown **once**, when created; treat it
   like a password). Used by the CLI and SDKs to sign API requests.

```
$ aws iam create-access-key --user-name ravi
{
    "AccessKey": {
        "UserName": "ravi",
        "AccessKeyId": "AKIARZPUZDIKFRO5HBCG",
        "Status": "Active",
        "SecretAccessKey": "ZdmK...(shown once)...",
        "CreateDate": "2026-12-21T15:35:24.338370+00:00"
    }
}
```

(The lab's fake key; the secret is shortened here on purpose.) Where the secret
goes: `aws configure` on Ravi's own laptop, or a password manager. Never git,
a Dockerfile, a chat or a ticket. Better still, use short-lived credentials
(Identity Center for humans, roles for programs, lesson 6) and have no
long-lived key at all.

### 7. Rotating an access key with zero downtime

A user may have **at most two** access keys. That second slot exists for
rotation:

1. Create key 2 (`create-access-key`).
2. Put key 2 everywhere key 1 was used, test.
3. Set key 1 **Inactive** (calls with it now fail, but you can undo).
4. Wait (an hour, a day) and watch for failures; `get-access-key-last-used`
   tells you whether key 1 is still being used.
5. **Delete** key 1.

Real lab output during step 3, and the limit if you try a third key:

```
+-----------------------+-----------+------------------------------------+
|  AKIARZPUZDIKFRO5HBCG |  Inactive |  2026-12-21T15:35:24.338370+00:00  |
|  AKIARZPUZDIKMI2JKHOL |  Active   |  2026-12-21T15:35:33.020309+00:00  |
+-----------------------+-----------+------------------------------------+
aws: [ERROR]: An error occurred (LimitExceeded) when calling the CreateAccessKey operation:
Cannot exceed quota for AccessKeysPerUser: 2
```

A common policy is "rotate every 90 days"; the credential report
(`aws iam generate-credential-report`) lists every user's key ages and MFA
status in one CSV.

### 8. MFA

MFA adds "something you have" (a phone app, a hardware key) to "something you
know". For a virtual device:

1. `create-virtual-mfa-device` gives a serial number and a QR code.
2. The person scans the QR code with an authenticator app.
3. `enable-mfa-device` with **two consecutive codes** from the app proves the
   app and AWS share the same secret.

The fake AWS accepts any two 6-digit numbers; real AWS checks them. Policies
can then require MFA (`aws:MultiFactorAuthPresent`) for sensitive actions.

### 9. Least privilege as an idea

Give each identity **only the actions and resources its job needs**, start
small, and add when someone hits a real `AccessDenied`. It is easier to add a
permission than to discover, after a breach, what a too-wide one allowed. The
`developers` group can look at everything but change nothing; a deployer
would get a separate, narrow policy.

### 10. Same ideas in Azure and GCP

| Idea | AWS | Azure | GCP |
|---|---|---|---|
| Top owner | root user | account owner / Global Administrator | Super Admin of the organization |
| Human identity | IAM user / Identity Center user | Entra ID user | Google account / Cloud Identity user |
| Group | IAM group | Entra ID group | Google group |
| Permission list | policy (JSON) | role definition + role assignment (RBAC) | role + IAM allow policy binding |
| Program credential | access key | service principal secret / certificate | service account key |

### 11. Where the fake AWS differs

No AWS managed policies (hence the customer managed copy), no enforcement of
permissions (use `policy-eval`), any MFA codes are accepted, and it lets you
`delete-user` while the user still has keys, groups and MFA. Real AWS refuses
with `DeleteConflict` until you remove those first, which is a good habit
anyway: delete keys, remove MFA and group memberships, detach policies, then
delete the user.

## Do it
Open the lab: create the `developers` group with `ravi` and `anu`, try the
AWS managed policy and fall back to a customer managed one, give Ravi a key
and rotate it with zero downtime, turn on his MFA, move Anu to the shop team
with tags, and ask `policy-eval` what the group really allows.

## Check yourself
Take the quiz: what root is for, groups vs users, managed vs inline, the
two-key limit, the order of a rotation, and default deny.

## Interview angle
Expect "what do you do with the root user on day one?" (MFA, no keys, daily
work through another identity), "how do you give ten developers read access?"
(a group with a policy, not ten user policies), and "walk me through rotating
an access key without downtime" (second key, switch, Inactive, watch, delete).
The best answers add the modern view: humans through Identity Center with
temporary credentials, programs through roles, and as few long-lived access
keys as possible.
