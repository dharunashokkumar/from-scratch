---
id: cloud-iam-roles
title: IAM roles, STS and temporary credentials
track: cloud
level: 1
minutes: 45
prerequisites: [cloud-iam-policies]
skills: [iam-roles, trust-policy, sts-assume-role, temporary-credentials, instance-profile, permissions-boundary]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Ravi's `shop` app on an EC2 server must read and write product images in S3.
The quick, wrong way: make an IAM user, create an access key, paste it into
`config.env`. That key never expires. One `git push` of that file, one leaked
backup, and someone mines crypto on your account until you notice the bill.
The right way is a **role**: an identity that has permissions but **no
password and no permanent key**. Whoever is allowed to "wear" it gets
**temporary** keys that die on their own in minutes or hours. Every serious
AWS setup uses roles for servers, Lambda functions, containers, CI pipelines,
people moving between accounts and third-party tools. "Why use a role instead
of an access key?" and "what is a trust policy?" are standard cloud interview
questions.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a big **railway station**. In the station
master's office there is a cupboard of **duty jackets with badges**: "Platform
Supervisor", "Signal Room Operator", "Parcel Office Clerk". Nobody owns a
jacket. You walk to the **counter**, show who you are, and if your name (or
your job type) is on the jacket's **"who may wear this" list**, the clerk hands
it to you with a **paper slip stamped "valid till 16:15"**. While you wear it,
gates open for **what the jacket allows**, not for what you personally could
do. At 16:15 the slip is dead; the gates stop opening. Some jackets hang
permanently on a hook **inside a train engine cabin**, so whichever engine runs
today is automatically wearing it.

- role = a duty jacket (an identity with permissions, owned by nobody, no password, no permanent key)
- trust policy = the "who may wear this jacket" list sewn inside it (which users, accounts or AWS services may assume the role)
- permissions policy = the list of gates the jacket opens (what the role may do once worn)
- STS (Security Token Service) = the counter clerk who checks the list and hands out slips
- AssumeRole = asking the clerk for the jacket ("I want to be deploy-role now")
- temporary credentials = the stamped slip: AccessKeyId (starts with `ASIA`) + SecretAccessKey + SessionToken + Expiration
- session name = the name the clerk writes on the slip (`ravi-deploy`), so the logbook (CloudTrail) shows who wore it
- service principal = a job type on the list instead of a person ("any EC2 engine", `ec2.amazonaws.com`; "any Lambda", `lambda.amazonaws.com`)
- instance profile = the hook in the engine cabin that holds exactly one jacket (how an EC2 server wears a role)
- permissions boundary = a "maximum zone: platforms 1 to 3" stamp on the jacket: even if its gate list says "all platforms", it never works outside 1 to 3
- long-lived access key = a copied master key someone took home: works forever, from anywhere, until someone notices

The kinds of identity and their keys:

```
IAM user + password        a person at the console        long-lived    (MFA please)
IAM user + access key      AKIA... key pair                 long-lived    (avoid for apps)
role, assumed by a user    ASIA... + session token         15 min - 12 h (MaxSessionDuration)
role on EC2 (profile)      ASIA... from 169.254.169.254    hours, auto-refreshed by SDK
role for Lambda / ECS      ASIA... injected as env vars     life of the function / task
role for CI (OIDC)         ASIA... via AssumeRoleWithWebIdentity, no stored secret at all

Trust policy says WHO may assume.   Permissions policy says WHAT the role can do.
Both are needed. A role with no trust entry for you is useless to you.
```

🎬 **What the station (IAM + STS) does, step by step.** Account
`123456789012`, users `ravi` and `anu`. The clock starts at 15:29 UTC.

```
event                                           state after it
----------------------------------------------  ------------------------------------------------
create-role shop-app-role (trust: ec2 service)  role exists. trust list: [ec2.amazonaws.com]
                                                gate list: empty -> can do nothing yet
attach-role-policy shop-app-s3                  gate list: Get/PutObject on shop-assets/images/*
create-instance-profile shop-app-profile        empty hook
add-role-to-instance-profile                    hook holds shop-app-role
(real AWS) launch EC2 with shop-app-profile     EC2 asks STS for the jacket: trust says ec2 -> ok
                                                server gets ASIA... keys via 169.254.169.254
app calls s3 PutObject images/new.png           caller = assumed-role/shop-app-role/i-0abc...
                                                gate list allows -> ALLOW
app calls s3 DeleteObject images/logo.png       not on the gate list -> IMPLICIT_DENY

create-role deploy-role (trust: user/ravi)      trust list: [user/ravi]
put-role-policy deploy-perms (s3:*, ec2:*)      gate list: all of S3 and EC2 (too wide, see below)
anu: sts assume-role deploy-role                anu is not on the trust list -> AccessDenied
                                                (real AWS; the lab's fake AWS would let her in)
ravi: sts assume-role deploy-role, 900 s        STS checks trust: user/ravi listed -> ok
                                                slip: ASIA..., SessionToken, Expiration 15:44:28
ravi (with the slip) get-caller-identity        arn:aws:sts::...:assumed-role/deploy-role/ravi-deploy
ravi (with the slip) s3 PutObject releases/...  role's gate list allows -> ALLOW
                                                (ravi's own user policies do NOT count now)
put-role-permissions-boundary deploy-boundary   max zone: s3 on shop-assets only + ec2:Describe*
ravi (slip) ec2 TerminateInstances              gate list says yes, max zone says no
                                                -> IMPLICIT_DENY (boundary caps it)
ravi (slip) ec2 DescribeInstances               gate list yes AND max zone yes -> ALLOW
15:44:29  ravi (old slip) any call              Expiration passed -> ExpiredToken error
                                                slip is dead; nothing to revoke, nothing to rotate
ravi: sts assume-role again                     new slip, new keys, new Expiration
(no more calls)                                 no keys left anywhere that work forever (stops)
```

Without roles, the shop app would carry an `AKIA...` user key in a file; if it
leaked, it would keep working from anywhere in the world until a human found
and deleted it.

## Learn

### 1. Users vs roles, in one table

| | IAM user | IAM role |
|---|---|---|
| Who is it for | one person (or, wrongly, one app) | anyone or anything you trust: apps, services, people, other accounts |
| Credentials | password and/or access key, **long-lived** | none stored; STS issues **temporary** keys on demand |
| How you "become" it | log in / use the key | `sts:AssumeRole` (or a service does it for you) |
| Who may use it | whoever has the key | whoever the **trust policy** names |
| Key prefix | `AKIA...` | `ASIA...` + session token |

A role has **two policies**: the **trust policy** (also called the assume-role
policy: who may become the role) and one or more **permissions policies**
(what the role may do). This is the most common interview trap: "I attached
S3 permissions to the role, but my Lambda still can't use it" usually means
the trust policy names the wrong principal.

### 2. Anatomy of a trust policy

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "EC2CanAssume",
      "Effect": "Allow",
      "Principal": {"Service": "ec2.amazonaws.com"},
      "Action": "sts:AssumeRole"
    }
  ]
}
```

1. It is a **resource policy** on the role, so it has a `Principal` and no
   `Resource` (the resource is the role itself).
2. `Action` is `sts:AssumeRole` (for people, services, other accounts),
   `sts:AssumeRoleWithWebIdentity` (GitHub Actions, Kubernetes service
   accounts through OIDC) or `sts:AssumeRoleWithSAML` (company SSO).
3. Principal types:
   - `{"Service": "lambda.amazonaws.com"}`: an AWS service may assume it (a **service role**).
   - `{"AWS": "arn:aws:iam::123456789012:user/ravi"}`: one user (or role).
   - `{"AWS": "arn:aws:iam::111122223333:root"}`: **another account** as a whole; that account then decides which of its people may do it.
   - `{"Federated": "token.actions.githubusercontent.com"}`: an outside identity provider.
4. Conditions work here too: require MFA (`aws:MultiFactorAuthPresent`), an
   `sts:ExternalId` for third-party tools, or, for GitHub, the repo and branch
   in `token.actions.githubusercontent.com:sub`.

Same-account detail: when the trust policy names Ravi's user ARN directly, that
is enough on its own. When it names the whole account (`:root`), Ravi also
needs an identity policy that allows `sts:AssumeRole` on the role.

### 3. Walkthrough: a service role for the shop app on EC2

1. Write the trust policy above to `/lab/roles/ec2-trust.json`.
2. Create the role:

   ```
   $ aws iam create-role --role-name shop-app-role --assume-role-policy-document file:///lab/roles/ec2-trust.json --description "Ravi shop app on EC2"
   $ aws iam get-role --role-name shop-app-role
   {
       "Role": {
           "Path": "/",
           "RoleName": "shop-app-role",
           "RoleId": "AROARZPUZDIKNQDRQMK5T",
           "Arn": "arn:aws:iam::123456789012:role/shop-app-role",
           "CreateDate": "2026-12-21T15:29:18.626219+00:00",
           "AssumeRolePolicyDocument": {
               "Version": "2012-10-17",
               "Statement": [
                   {
                       "Sid": "EC2CanAssume",
                       "Effect": "Allow",
                       "Principal": {
                           "Service": "ec2.amazonaws.com"
                       },
                       "Action": "sts:AssumeRole"
                   }
               ]
           },
           "Description": "Ravi shop app on EC2",
           "MaxSessionDuration": 3600,
           "RoleLastUsed": {}
       }
   }
   ```

   `RoleId` starts with `AROA` (role), `MaxSessionDuration` 3600 s is the
   default longest slip (you may raise it to 12 hours).
3. Give it least privilege: a managed policy `shop-app-s3` with
   `s3:GetObject` and `s3:PutObject` on `shop-assets-123456789012/images/*`,
   then `aws iam attach-role-policy`. Prove it:

   ```
   $ policy-eval --role shop-app-role --action s3:PutObject --resource arn:aws:s3:::shop-assets-123456789012/images/new.png
   ALLOW
     request : arn:aws:iam::123456789012:role/shop-app-role -> s3:PutObject on arn:aws:s3:::shop-assets-123456789012/images/new.png
     reason  : allowed by identity policy shop-app-s3, statement AppReadsWritesImages
   $ policy-eval --role shop-app-role --action s3:DeleteObject --resource arn:aws:s3:::shop-assets-123456789012/images/logo.png
   IMPLICIT_DENY
     request : arn:aws:iam::123456789012:role/shop-app-role -> s3:DeleteObject on arn:aws:s3:::shop-assets-123456789012/images/logo.png
     reason  : no statement allows this action on this resource (default is deny)
   ```

### 4. Instance profiles: how a server wears a role

An EC2 instance cannot point at a role directly. It points at an **instance
profile**, a small container that holds exactly one role.

```
$ aws iam create-instance-profile --instance-profile-name shop-app-profile
$ aws iam add-role-to-instance-profile --instance-profile-name shop-app-profile --role-name shop-app-role
$ aws iam get-instance-profile --instance-profile-name shop-app-profile --query "InstanceProfile.[InstanceProfileName,Arn,Roles[0].RoleName]" --output text
shop-app-profile	arn:aws:iam::123456789012:instance-profile/shop-app-profile	shop-app-role
```

In real AWS you then launch the instance with
`--iam-instance-profile Name=shop-app-profile` (lesson 10). What happens on the
server:

1. EC2 assumes `shop-app-role` for the instance (the trust policy allowed
   `ec2.amazonaws.com`).
2. The temporary keys appear at the **instance metadata service**,
   `http://169.254.169.254/latest/meta-data/iam/security-credentials/shop-app-role`
   (with IMDSv2 you first fetch a session token with a `PUT`).
3. The AWS SDK or CLI on the server finds them automatically. No config file,
   no key in the code. They are refreshed before they expire.

(The console creates the instance profile for you, with the same name as the
role, which is why many people never notice it exists.) The lab's fake AWS
stores the profile but cannot boot a server, so you cannot curl 169.254.169.254
here.

### 5. A role for a person: assume-role step by step

Ravi deploys releases. Instead of giving his user wide rights, he gets a
`deploy-role` he steps into only when deploying.

1. Trust policy names only him:

   ```
   $ aws iam get-role --role-name deploy-role --query Role.AssumeRolePolicyDocument
   {
       "Version": "2012-10-17",
       "Statement": [
           {
               "Sid": "RaviCanAssume",
               "Effect": "Allow",
               "Principal": {
                   "AWS": "arn:aws:iam::123456789012:user/ravi"
               },
               "Action": "sts:AssumeRole"
           }
       ]
   }
   ```

2. Who may assume it? Check the trust policy like any resource policy:

   ```
   $ policy-eval --resource-policy deploy-trust.json --principal arn:aws:iam::123456789012:user/anu --action sts:AssumeRole --resource arn:aws:iam::123456789012:role/deploy-role
   IMPLICIT_DENY
     request : arn:aws:iam::123456789012:user/anu -> sts:AssumeRole on arn:aws:iam::123456789012:role/deploy-role
     reason  : no statement allows this action on this resource (default is deny)
   $ policy-eval --resource-policy deploy-trust.json --principal arn:aws:iam::123456789012:user/ravi --action sts:AssumeRole --resource arn:aws:iam::123456789012:role/deploy-role
   ALLOW
     request : arn:aws:iam::123456789012:user/ravi -> sts:AssumeRole on arn:aws:iam::123456789012:role/deploy-role
     reason  : allowed by resource policy deploy-trust.json, statement RaviCanAssume
   ```

3. Assume it for 15 minutes (900 s is the minimum):

   ```
   $ aws sts assume-role --role-arn arn:aws:iam::123456789012:role/deploy-role --role-session-name ravi-deploy --duration-seconds 900
   {
       "Credentials": {
           "AccessKeyId": "ASIARZPUZDIKK7MGFPKI",
           "SecretAccessKey": "YIJtmDUo7Oz3eqFWWd/h9tUCtBJX18sXNfrsmP72",
           "SessionToken": "FQoGZXIvYXdzEBYaDp8+bZSepb10cIX30xODkUBJbQ0j405l...(long, cut here)",
           "Expiration": "2026-12-21T15:44:28.997680+00:00"
       },
       "AssumedRoleUser": {
           "AssumedRoleId": "AROARZPUZDIKISZ6RPVQD:ravi-deploy",
           "Arn": "arn:aws:sts::123456789012:assumed-role/deploy-role/ravi-deploy"
       },
       "PackedPolicySize": 6
   }
   ```

   The call ran at 15:29:29 UTC; `Expiration` is exactly 15 minutes later.
   All **three** values are needed: a temporary key without its session token
   is rejected.
4. Use the slip. Export the three values and ask "who am I?":

   ```
   $ export AWS_ACCESS_KEY_ID=$(jq -r .Credentials.AccessKeyId deploy-session.json)
   $ export AWS_SECRET_ACCESS_KEY=$(jq -r .Credentials.SecretAccessKey deploy-session.json)
   $ export AWS_SESSION_TOKEN=$(jq -r .Credentials.SessionToken deploy-session.json)
   $ aws sts get-caller-identity
   {
       "UserId": "AROARZPUZDIKISZ6RPVQD:ravi-deploy",
       "Account": "123456789012",
       "Arn": "arn:aws:sts::123456789012:assumed-role/deploy-role/ravi-deploy"
   }
   ```

   From now on only the **role's** policies count, not Ravi's user policies.
   CloudTrail records the session name `ravi-deploy`, so you still know which
   human did what.
5. In daily life nobody exports keys by hand. A CLI profile does it:

   ```ini
   # ~/.aws/config
   [profile shop-deploy]
   role_arn = arn:aws:iam::123456789012:role/deploy-role
   source_profile = ravi
   duration_seconds = 900
   ```

   `aws s3 ls --profile shop-deploy` assumes the role and caches the slip.

### 6. Cross-account access in one paragraph

Companies split work into many accounts (dev, staging, prod). In the prod
account you create `deploy-role` with trust principal
`{"AWS": "arn:aws:iam::<dev-account-id>:root"}`. In the dev account, an admin
gives Ravi an identity policy allowing `sts:AssumeRole` on that role ARN. Both
sides agree, so Ravi can step into prod for a deploy, with no prod user at all.
For a **third-party** tool (a monitoring SaaS), add a condition on
`sts:ExternalId` with a secret value the vendor gives you; that stops the
"confused deputy" problem, where another customer tricks the vendor into
using your role.

### 7. Permissions boundaries: a ceiling, not a grant

A **permissions boundary** is a managed policy you set on a user or role as
the **maximum** it can ever have. Effective permissions = what the identity
policies allow **AND** what the boundary allows. The boundary grants nothing
by itself. Big companies use it so team leads can create roles for their apps
without being able to create a role more powerful than themselves.

```
$ aws iam put-role-permissions-boundary --role-name deploy-role --permissions-boundary arn:aws:iam::123456789012:policy/deploy-boundary
$ aws iam get-role --role-name deploy-role --query "Role.[RoleName,MaxSessionDuration,PermissionsBoundary]"
[
    "deploy-role",
    3600,
    {
        "PermissionsBoundaryType": "PermissionsBoundaryPolicy",
        "PermissionsBoundaryArn": "arn:aws:iam::123456789012:policy/deploy-boundary"
    }
]
$ policy-eval --role deploy-role --action ec2:TerminateInstances --resource '*'
IMPLICIT_DENY
  request : arn:aws:iam::123456789012:role/deploy-role -> ec2:TerminateInstances on *
  reason  : the permissions boundary does not allow this action (it caps what identity policies can grant)
$ policy-eval --role deploy-role --action ec2:DescribeInstances --resource '*'
ALLOW
  request : arn:aws:iam::123456789012:role/deploy-role -> ec2:DescribeInstances on *
  reason  : allowed by identity policy deploy-role/deploy-perms (inline), statement DeployEverything
```

The role's own policy still says `ec2:*`, but the boundary (`s3` on the shop
bucket and `ec2:Describe*` only) cuts `TerminateInstances` to an implicit deny.

### 8. Why apps must never hold long-lived keys

1. **They leak.** Keys in Git history, Docker image layers, CI logs, laptop
   backups. Bots scan public GitHub for `AKIA` within minutes.
2. **They never expire.** A leaked key works until a human deletes it.
3. **Rotation is manual and painful**, so it does not happen.
4. **No context.** A user key says "ravi", not "the shop app on server 3".

The fix for each runtime: EC2 = instance profile, Lambda = execution role,
ECS task = task role, EKS pod = IRSA or EKS Pod Identity, GitHub Actions =
OIDC + `AssumeRoleWithWebIdentity`, laptop = IAM Identity Center (SSO) or
`assume-role` profiles. If a key leaks anyway: deactivate it, check CloudTrail
for what it did, then delete it.

### 9. The same idea in other clouds

| Idea | AWS | Azure | GCP |
|---|---|---|---|
| identity for a workload | IAM role | managed identity | service account |
| attach to a VM | instance profile | system/user-assigned managed identity on the VM | service account attached to the VM |
| CI without secrets | OIDC + AssumeRoleWithWebIdentity | workload identity federation | workload identity federation |
| temporary keys from | STS | Entra ID tokens | short-lived service account tokens |

### 10. Honest notes about the lab

The fake AWS stores roles, trust policies, profiles and boundaries exactly,
and `sts assume-role` returns real-looking temporary keys. But it does **not
enforce** anything: in a test, Anu (not on the trust list) called
`assume-role` on `deploy-role` with her own keys and got a session back. Real
AWS answers `AccessDenied ... is not authorized to perform: sts:AssumeRole`.
Expired slips are not refused either. Use `policy-eval` to see the real
decision.

## Do it
Open the lab. You will create `shop-app-role` that only EC2 may assume, give
it a least-privilege S3 policy, put it in an instance profile, create
`deploy-role` that only Ravi may assume, assume it and save the temporary
credentials, and finally cap it with a permissions boundary and prove the cap
with `policy-eval`.

## Check yourself
Take the quiz: trust vs permissions policy, what STS returns, instance
profiles, service principals, boundaries, and why keys must be short-lived.

## Interview angle
Expect "how does an app on EC2 get AWS credentials without a key in the
code?" (instance profile, metadata service, SDK picks them up), "what is the
difference between a trust policy and a permissions policy?", "how would you
give a CI pipeline access to AWS?" (OIDC role, no stored secret) and "how do
you let another account deploy into prod?". Strong answers name the two
policies, temporary credentials with an expiry, and how CloudTrail still shows
who assumed the role.
