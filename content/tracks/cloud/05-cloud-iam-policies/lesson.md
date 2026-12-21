---
id: cloud-iam-policies
title: IAM policies - reading and writing permission JSON
track: cloud
level: 1
minutes: 45
prerequisites: [cloud-iam-basics]
skills: [iam-policy-json, arn-format, iam-policy-evaluation, iam-conditions, iam-policy-variables, least-privilege]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In the last lesson you made users and groups. A user with no policy can do
nothing at all: every request is refused. A **policy** is the JSON document
that says what someone may do. Almost every "Access Denied" you will ever debug
in AWS, every security review, and every "this intern deleted the production
bucket" story comes down to one policy that was too loose or too tight. Cloud
and DevOps interviews nearly always include "read this policy, what can this
person do?" and "write the smallest policy that lets the app read only its own
folder". After this lesson you can read any IAM policy line by line and predict
AWS's answer before you run anything.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi lives in a big **apartment society**. At the
gate sits a **security guard** with a folder of **laminated rule cards**. Every
time someone wants to do something ("open locker B-12", "take a parcel from the
parcel room", "demolish the clubhouse"), the guard reads the cards. Some cards
are green (**"you MAY..."**), a few are red (**"NEVER..."**). The guard is
strict: if no card says yes, the answer is no.

- policy = one laminated rule card (a JSON document)
- statement = one line on the card ("Ravi may open lockers in Block B")
- Effect = the colour of the line: green `Allow` or red `Deny`
- Action = the thing someone wants to do (`s3:GetObject` = take a parcel out)
- Resource = which exact door or locker, written as a full address (the ARN)
- ARN = the full postal address of a thing ("society/block-B/locker-12"), so there is no confusion
- wildcard `*` = "any": "any locker in Block B" = `block-B/*`
- Condition = a "but only if" on the line ("only between 9 AM and 9 PM", "only if you came through the main gate")
- identity policy = a card the guard keeps in **Ravi's own file** (what Ravi may do, anywhere)
- resource policy = a card **stuck on the locker door itself** (who may open this locker)
- explicit deny = a red "NEVER" line that matches: it beats every green line, no discussion
- implicit deny = no line matched at all: the default answer is no
- policy variable `${aws:username}` = a card that says "each resident may open the letterbox with **their own** flat number"
- Sid = a short name written next to a line, so people can talk about it ("line ReadImages")

How the guard decides, every single time, in this order:

```
1. Read EVERY card (Ravi's file + the card on the door).
2. Any red "Deny" line that matches?      yes -> EXPLICIT_DENY. Stop. (red always wins)
3. Any green "Allow" line that matches?   yes -> ALLOW. Stop.
4. Nothing matched                           -> IMPLICIT_DENY (the default is NO)
```

The parts of one line (statement) and what they do:

```
Effect     Allow | Deny               green or red line           (required)
Action     "s3:GetObject", "s3:*"     which verbs it covers       (Action OR NotAction)
NotAction  ["iam:ChangePassword"]     every verb EXCEPT these     (careful: very wide)
Resource   ARN, ARN with *, or "*"    which things it covers      (identity policies)
Principal  {"AWS": "arn...user/anu"}  WHO the line is about       (resource policies only)
Condition  {"IpAddress": {...}}       "but only if ..."           (optional, all must be true)
Sid        "ReadImages"               a name for humans           (optional)

Decisions:  ALLOW          some Allow matched and no Deny matched
            EXPLICIT_DENY  a Deny matched (no Allow can rescue it)
            IMPLICIT_DENY  nothing matched (fix: add an Allow)
```

🎬 **What the guard (IAM) does, step by step.** At the start Ravi's file holds
one card, `shop-images-read`: line `ReadImages` = Allow `s3:GetObject` on
`shop-assets-123456789012/images/*`; line `ListImagesPrefix` = Allow
`s3:ListBucket` on the bucket, only if `s3:prefix` is like `images/*`. Later
an admin adds a second card, `s3-admin-guard`: line `AllS3` = Allow `s3:*` on
`*`; line `NeverDeleteBuckets` = Deny `s3:DeleteBucket` on `*`.

```
event (every request is by ravi)            guard's reading                          decision / state
------------------------------------------  ---------------------------------------  -------------------
start                                        Ravi's file: [shop-images-read]
1  GetObject images/logo.png                 Deny lines? none on the cards.           ALLOW
                                             Allow: ReadImages -> action GetObject
                                             yes, images/logo.png fits images/* yes
2  GetObject invoices/inv-001.pdf            Deny: none. Allow: ReadImages? path      IMPLICIT_DENY
                                             invoices/... does not fit images/*.
                                             ListImagesPrefix is ListBucket, no.
3  DeleteObject images/logo.png              Deny: none. Allow: ReadImages covers     IMPLICIT_DENY
                                             only GetObject. nothing matched
4  ListBucket, prefix "images/"              Allow: ListImagesPrefix. condition       ALLOW
                                             s3:prefix "images/" like images/* -> yes
5  ListBucket, prefix "invoices/"            condition "invoices/" like images/*      IMPLICIT_DENY
                                             -> no, so the line does not apply
6  admin attaches s3-admin-guard             Ravi's file: [shop-images-read,
                                             s3-admin-guard]
7  GetObject invoices/inv-001.pdf            Deny: NeverDeleteBuckets is for          ALLOW
                                             DeleteBucket, no. Allow: AllS3 (s3:*,
                                             *) matches. the wide card undid
                                             least privilege
8  DeleteBucket shop-assets-123456789012     Deny: NeverDeleteBuckets matches.        EXPLICIT_DENY
                                             STOP reading. AllS3 would allow it,
                                             but red always wins
9  admin detaches s3-admin-guard             Ravi's file: [shop-images-read]
10 DeleteBucket shop-assets-123456789012     Deny: none. Allow: none matches.         IMPLICIT_DENY
                                             still refused, now only because
                                             nothing allows it
11 no more requests                          the guard keeps no memory between        (stops)
                                             requests: each one starts again at
                                             "read every card"
```

Without the red `NeverDeleteBuckets` line, request 8 is allowed by `s3:*`, and
one wrong command from Ravi deletes the whole shop's image bucket.

## Learn

### 1. The shape of a policy document

A policy is a JSON object with a version and a list of statements. This is
Ravi's least-privilege policy from the lab, line by line:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ReadImages",
      "Effect": "Allow",
      "Action": ["s3:GetObject"],
      "Resource": "arn:aws:s3:::shop-assets-123456789012/images/*"
    },
    {
      "Sid": "ListImagesPrefix",
      "Effect": "Allow",
      "Action": "s3:ListBucket",
      "Resource": "arn:aws:s3:::shop-assets-123456789012",
      "Condition": {"StringLike": {"s3:prefix": ["images/*"]}}
    }
  ]
}
```

1. `"Version": "2012-10-17"` is the version of the **policy language**, not a
   date you choose. Always write exactly this. The older `2008-10-17` does not
   understand policy variables like `${aws:username}`.
2. `Statement` is a list. Each item is one rule. Order inside the list does
   **not** matter: AWS reads all of them.
3. `Effect` is `Allow` or `Deny`. Nothing else.
4. `Action` is one string or a list of strings, each `service:Verb`.
5. `Resource` says which things. A single string or a list.
6. `Condition` is optional (section 6).
7. `Sid` is an optional label. It shows up in error messages and tools.

Where a value can be one string or a list, both mean the same: `"s3:GetObject"`
equals `["s3:GetObject"]`.

### 2. ARNs: the full address of everything

An **ARN** (Amazon Resource Name) names exactly one thing in AWS:

```
arn:partition:service:region:account-id:resource
arn:aws      :s3     :      :            :shop-assets-123456789012/images/logo.png
arn:aws      :iam    :      :123456789012:user/ravi
arn:aws      :ec2    :ap-south-1:123456789012:instance/i-0abc12345def67890
```

1. `partition` is `aws` almost always (`aws-cn` in China, `aws-us-gov` for US government).
2. `region` is empty for global services (IAM, S3 bucket names).
3. `account-id` is empty for S3, because bucket names are already unique worldwide.
4. The last part is service-specific.

The classic S3 trap: a **bucket** and the **objects in it** have different ARNs.

```
arn:aws:s3:::shop-assets-123456789012          the bucket   (ListBucket, DeleteBucket)
arn:aws:s3:::shop-assets-123456789012/*        every object (GetObject, PutObject, DeleteObject)
arn:aws:s3:::shop-assets-123456789012/images/* objects whose key starts with images/
```

`s3:ListBucket` is an action on the bucket, so it needs the bucket ARN without
`/*`. `s3:GetObject` acts on an object, so it needs the `/...` form. Putting
`ListBucket` on `bucket/*` is a very common reason for "Access Denied" on
`aws s3 ls`.

### 3. Actions and wildcards

1. Actions are `service:Verb`: `s3:GetObject`, `ec2:StartInstances`,
   `iam:CreateUser`. Action names are not case-sensitive.
2. `*` matches any characters: `s3:Get*` covers `GetObject`,
   `GetBucketPolicy` and 50 more. `s3:*` is every S3 action. `"*"` alone is
   every action in AWS: that is the AdministratorAccess policy.
3. `?` matches one character.
4. In `Resource`, `*` also crosses `/`: `images/*` matches
   `images/2026/dec/banner.png` too.

Wildcards are convenient and dangerous. `s3:*` includes `DeleteBucket` and
`PutBucketPolicy` (which can make the bucket public). Prefer listing the exact
verbs the app calls.

### 4. The evaluation logic, proven with policy-eval

AWS evaluates **every** policy that applies to the request and then decides:

1. Start at "deny" (nothing is allowed by default).
2. If any statement with `"Effect": "Deny"` matches: **explicit deny**, final.
3. Else, if any statement with `"Effect": "Allow"` matches: **allow**.
4. Else: **implicit deny**.

(Real AWS adds organization SCPs, permissions boundaries and session policies
between steps 2 and 3. Lesson 06 shows boundaries.)

The lab has `policy-eval`, a small tool that applies these rules to your JSON
files. Output from the lab, with Ravi's policy saved as `ravi-images.json`:

```
$ policy-eval --policy ravi-images.json --principal arn:aws:iam::123456789012:user/ravi --action s3:GetObject --resource arn:aws:s3:::shop-assets-123456789012/images/logo.png
ALLOW
  request : arn:aws:iam::123456789012:user/ravi -> s3:GetObject on arn:aws:s3:::shop-assets-123456789012/images/logo.png
  reason  : allowed by identity policy ravi-images.json, statement ReadImages

$ policy-eval --policy ravi-images.json --principal arn:aws:iam::123456789012:user/ravi --action s3:DeleteObject --resource arn:aws:s3:::shop-assets-123456789012/images/logo.png
IMPLICIT_DENY
  request : arn:aws:iam::123456789012:user/ravi -> s3:DeleteObject on arn:aws:s3:::shop-assets-123456789012/images/logo.png
  reason  : no statement allows this action on this resource (default is deny)
```

Now a policy that allows all of S3 but has one red line (`s3-admin-guard.json`):

```json
{"Version": "2012-10-17", "Statement": [
  {"Sid": "AllS3", "Effect": "Allow", "Action": "s3:*", "Resource": "*"},
  {"Sid": "NeverDeleteBuckets", "Effect": "Deny", "Action": "s3:DeleteBucket", "Resource": "*"}
]}
```

```
$ policy-eval --policy s3-admin-guard.json --action s3:DeleteBucket --resource arn:aws:s3:::shop-assets-123456789012
EXPLICIT_DENY
  request : arn:aws:iam::123456789012:user/learner -> s3:DeleteBucket on arn:aws:s3:::shop-assets-123456789012
  reason  : a Deny matched: identity policy s3-admin-guard.json, statement NeverDeleteBuckets (Deny always wins)

$ policy-eval --policy s3-admin-guard.json --action s3:PutObject --resource arn:aws:s3:::shop-assets-123456789012/a.txt
ALLOW
  request : arn:aws:iam::123456789012:user/learner -> s3:PutObject on arn:aws:s3:::shop-assets-123456789012/a.txt
  reason  : allowed by identity policy s3-admin-guard.json, statement AllS3
```

Why the two kinds of deny matter when debugging: **implicit** deny is fixed by
adding an Allow. **Explicit** deny cannot be fixed by any Allow: you must find
and change the Deny (which may sit in a group policy, a bucket policy or an
organization rule you did not write).

### 5. Identity policies vs resource policies

| | Identity policy | Resource policy |
|---|---|---|
| Attached to | a user, group or role | the resource (S3 bucket, SQS queue, KMS key, a role's trust policy) |
| Has `Principal`? | no (the principal is whoever holds it) | yes, says who the line is about |
| Example | "Ravi may read images/*" | "on this bucket: Anu may read images/*" |

Inside one account, **either** one allowing is enough (and a Deny in either
wins). Across accounts, both sides must allow. A bucket policy that lets Anu
read, while Anu herself has no policies at all, from the lab:

```json
{"Version": "2012-10-17", "Statement": [
  {"Sid": "AnuReadsImages", "Effect": "Allow",
   "Principal": {"AWS": "arn:aws:iam::123456789012:user/anu"},
   "Action": "s3:GetObject", "Resource": "arn:aws:s3:::shop-assets-123456789012/images/*"}
]}
```

```
$ aws s3api put-bucket-policy --bucket shop-assets-123456789012 --policy file:///lab/policies/bucket-policy.json
$ policy-eval --user anu --bucket shop-assets-123456789012 --action s3:GetObject --resource arn:aws:s3:::shop-assets-123456789012/images/logo.png
ALLOW
  request : arn:aws:iam::123456789012:user/anu -> s3:GetObject on arn:aws:s3:::shop-assets-123456789012/images/logo.png
  reason  : allowed by resource policy bucket shop-assets-123456789012, statement AnuReadsImages
```

### 6. Conditions: "but only if"

A condition block is `{ operator: { key: value(s) } }`.

1. **Several keys or several operators** in one block: all must be true (AND).
2. **Several values** for one key: any one is enough (OR).
3. If the key is not in the request at all, a normal operator is false (the
   line does not apply). `...IfExists` operators treat a missing key as true.

Common operators: `StringEquals`, `StringLike` (with `*`), `IpAddress` /
`NotIpAddress` (CIDR), `Bool`, `NumericLessThan`, `DateGreaterThan`, `ArnLike`.
Common keys: `aws:SourceIp` (caller's public IP), `aws:MultiFactorAuthPresent`
(did the caller log in with MFA), `aws:username`, `aws:PrincipalTag/team`,
`s3:prefix` (the folder asked for in a ListBucket).

Upload allowed only from the office network `203.0.113.0/24`:

```json
{"Sid": "OfficeOnly", "Effect": "Allow", "Action": "s3:PutObject",
 "Resource": "arn:aws:s3:::shop-assets-123456789012/images/*",
 "Condition": {"IpAddress": {"aws:SourceIp": "203.0.113.0/24"}}}
```

```
$ policy-eval --policy office-upload.json --action s3:PutObject --resource arn:aws:s3:::shop-assets-123456789012/images/new.png --context aws:SourceIp=203.0.113.25
ALLOW
  request : arn:aws:iam::123456789012:user/learner -> s3:PutObject on arn:aws:s3:::shop-assets-123456789012/images/new.png
  reason  : allowed by identity policy office-upload.json, statement OfficeOnly
$ policy-eval --policy office-upload.json --action s3:PutObject --resource arn:aws:s3:::shop-assets-123456789012/images/new.png --context aws:SourceIp=49.37.10.8
IMPLICIT_DENY
  request : arn:aws:iam::123456789012:user/learner -> s3:PutObject on arn:aws:s3:::shop-assets-123456789012/images/new.png
  reason  : no statement allows this action on this resource (default is deny)
```

(`--context` plays the part of the request details AWS fills in for you.
`user/learner` is policy-eval's default caller when you give no `--principal`.) Real-world catch: `aws:SourceIp` is the
caller's **public** IP. A request that comes from inside a VPC through an
endpoint has no public source IP, so such a policy can lock out your own servers.

### 7. Policy variables: one policy for many users

Instead of one policy per person, write `${aws:username}` and AWS fills in the
caller's user name at request time:

```json
{"Sid": "OwnHomeFolder", "Effect": "Allow", "Action": ["s3:GetObject","s3:PutObject"],
 "Resource": "arn:aws:s3:::shop-assets-123456789012/home/${aws:username}/*"}
```

```
$ policy-eval --policy home-folders.json --principal arn:aws:iam::123456789012:user/ravi --action s3:PutObject --resource arn:aws:s3:::shop-assets-123456789012/home/ravi/notes.txt
ALLOW
  request : arn:aws:iam::123456789012:user/ravi -> s3:PutObject on arn:aws:s3:::shop-assets-123456789012/home/ravi/notes.txt
  reason  : allowed by identity policy home-folders.json, statement OwnHomeFolder
$ policy-eval --policy home-folders.json --principal arn:aws:iam::123456789012:user/ravi --action s3:GetObject --resource arn:aws:s3:::shop-assets-123456789012/home/anu/notes.txt
IMPLICIT_DENY
  request : arn:aws:iam::123456789012:user/ravi -> s3:GetObject on arn:aws:s3:::shop-assets-123456789012/home/anu/notes.txt
  reason  : no statement allows this action on this resource (default is deny)
```

Attach this one policy to a group, and every member gets a private folder.

### 8. NotAction: the "everything except" pattern

`NotAction` matches every action **not** in the list. With `Deny` it is a
standard safety net: "deny everything except changing your password, unless you
logged in with MFA":

```json
{"Sid": "DenyAllWithoutMFA", "Effect": "Deny",
 "NotAction": ["iam:ChangePassword", "iam:GetUser", "sts:GetSessionToken"],
 "Resource": "*",
 "Condition": {"BoolIfExists": {"aws:MultiFactorAuthPresent": "false"}}}
```

With `--context aws:MultiFactorAuthPresent=false`, `ec2:StopInstances` comes
back `EXPLICIT_DENY`; with `=true` the Deny does not apply and an
`Allow ec2:*` line wins. Never pair `NotAction` with `Allow` casually:
`Allow` + `NotAction: iam:*` grants every other action in AWS, including
deleting databases.

### 9. Least privilege, worked: from need to policy to user

1. Write down the need in plain words: "Ravi's image tool reads product images.
   It must list and read `images/`, nothing else."
2. Turn verbs into actions: list = `s3:ListBucket`, read = `s3:GetObject`.
3. Pick the narrowest resources: the bucket ARN (with a `s3:prefix`
   condition) and `.../images/*`.
4. Test **allowed** and **refused** cases with `policy-eval` before going live.
5. Create it as a customer managed policy and attach it. `create-policy`
   prints the same `Policy` JSON you see from `get-policy` below (with
   `AttachmentCount` 0, because nothing used it yet):

```
$ aws iam create-policy --policy-name shop-images-read --policy-document file:///lab/policies/ravi-images.json --description "Ravi reads shop images only"
$ aws iam attach-user-policy --user-name ravi --policy-arn arn:aws:iam::123456789012:policy/shop-images-read
$ aws iam get-policy --policy-arn arn:aws:iam::123456789012:policy/shop-images-read
{
    "Policy": {
        "PolicyName": "shop-images-read",
        "PolicyId": "A7U0PO31U1I1K6I0NG6HO",
        "Arn": "arn:aws:iam::123456789012:policy/shop-images-read",
        "Path": "/",
        "DefaultVersionId": "v1",
        "AttachmentCount": 1,
        "IsAttachable": true,
        "Description": "Ravi reads shop images only",
        "CreateDate": "2026-12-21T15:25:50.202899+00:00",
        "UpdateDate": "2026-12-21T15:25:50.202902+00:00",
        "Tags": []
    }
}
$ aws iam list-attached-user-policies --user-name ravi
{
    "AttachedPolicies": [
        {
            "PolicyName": "shop-images-read",
            "PolicyArn": "arn:aws:iam::123456789012:policy/shop-images-read"
        }
    ]
}
$ policy-eval --user ravi --action s3:GetObject --resource arn:aws:s3:::shop-assets-123456789012/images/logo.png
ALLOW
  request : arn:aws:iam::123456789012:user/ravi -> s3:GetObject on arn:aws:s3:::shop-assets-123456789012/images/logo.png
  reason  : allowed by identity policy shop-images-read, statement ReadImages
```

Three kinds of policy home:

1. **AWS managed** (`arn:aws:iam::aws:policy/ReadOnlyAccess`): written by AWS,
   broad, updated by AWS.
2. **Customer managed** (`create-policy`): yours, reusable, versioned (up to 5
   versions; `create-policy-version --set-as-default` to change it).
3. **Inline** (`put-user-policy`): lives inside one user, group or role, deleted
   with it. Good for a one-off Deny guard.

Size limits to remember: a managed policy is at most 6,144 characters; an
inline user policy 2,048. The fake AWS checks the basics too: a statement
without `Resource` is refused, exactly like real AWS:

```
$ aws iam create-policy --policy-name bad --policy-document file://bad.json
aws: [ERROR]: An error occurred (MalformedPolicyDocument) when calling the CreatePolicy operation: Policy statement must contain resources.
```

### 10. Honest notes about the lab, and the other clouds

1. The fake AWS **stores** policies but does **not enforce** them: every CLI
   call in the lab succeeds. `policy-eval` is how you see the decision. In real
   AWS you would use the IAM Policy Simulator, `aws iam simulate-principal-policy`,
   and IAM Access Analyzer (which also generates a least-privilege policy from
   real usage in CloudTrail).
2. `policy-eval` skips session policies and cross-account rules.

| Idea | AWS | Azure | GCP |
|---|---|---|---|
| permission document | IAM policy (JSON) | role definition (JSON list of actions) | IAM role (list of permissions) |
| giving it to someone | attach policy to user/group/role | role assignment at a scope | allow policy binding on a resource |
| explicit deny | `"Effect": "Deny"` | deny assignment | IAM deny policy |
| resource-side rule | bucket / queue / key policy | (mostly scope-based) | policy on the bucket / project |

## Do it
Open the lab. You will write Ravi's read-only images policy and prove it with
`policy-eval`, predict decisions before you check them (delete, a Deny on
DeleteBucket against `s3:*`, an upload from a home IP), give every user a home
folder with `${aws:username}`, create and attach the policy to Ravi in the fake
AWS, and let Anu in through a bucket policy instead.

## Check yourself
Take the quiz: the order of evaluation, explicit vs implicit deny, bucket vs
object ARNs, AND/OR in conditions, policy variables, and the order of building
a least-privilege policy.

## Interview angle
You will be handed a policy and asked "what can this identity do, and what is
risky here?". Read it aloud statement by statement: Effect, Action, Resource,
Condition. Interviewers listen for: Deny beats Allow, default is deny, bucket
vs object ARN, the danger of `*` and `NotAction` with Allow, and how you would
**prove** a policy (simulator, Access Analyzer, CloudTrail) instead of guessing.
In AI-pair rounds you will review a policy an assistant wrote: look for
wildcards, missing conditions and a wrong ARN shape first.
