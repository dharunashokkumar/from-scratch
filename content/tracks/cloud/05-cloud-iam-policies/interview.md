### Q: Walk me through how AWS decides whether a request is allowed.
**Mode:** no-ai

1. AWS gathers every policy that applies: the caller's identity policies (user,
   its groups, or the role), the resource's policy (for example the bucket
   policy), plus organization SCPs, a permissions boundary and session policies
   if they exist.
2. It starts from **deny by default**.
3. If **any** matching statement says `Deny`, the result is an **explicit
   deny**. Final, nothing overrides it.
4. Guardrails (SCP, boundary, session policy) must also allow, or the result
   is an implicit deny.
5. If an identity policy or (in the same account) the resource policy has a
   matching `Allow`, the request is **allowed**.
6. Otherwise it is an **implicit deny**.

A statement "matches" when its Action (or NotAction), Resource, Principal (for
resource policies) and every Condition fit the request. Order of statements and
policies does not matter.

**Follow-ups:**
- How do you fix an explicit deny vs an implicit deny? (Implicit: add an Allow. Explicit: find and change the Deny; no Allow helps.)
- What changes for a cross-account request? (Both the caller's identity policy and the resource policy in the other account must allow it.)
- Where can a Deny hide that you did not write? (A group policy, an SCP from the organization, a permissions boundary, a bucket or KMS key policy.)

### Q: Read this policy aloud. What can the holder do, and what is risky?
**Mode:** no-ai

```json
{"Version": "2012-10-17", "Statement": [
  {"Effect": "Allow", "Action": "s3:*", "Resource": "arn:aws:s3:::shop-assets-123456789012*"},
  {"Effect": "Allow", "Action": "ec2:Describe*", "Resource": "*"}
]}
```

- Statement 1: every S3 action on any bucket whose name **starts with**
  `shop-assets-123456789012` (the missing `/` means `shop-assets-123456789012-backup`
  also matches) and on all their objects. That includes `DeleteBucket`,
  `PutBucketPolicy` (could make the bucket public) and `DeleteObject`.
- Statement 2: read-only EC2 listing everywhere. Low risk.
- Risks: wildcard actions on S3, a sloppy resource pattern, no conditions, no
  Sids. I would replace `s3:*` with the verbs the app uses, split the bucket ARN
  and `bucket/prefix/*`, and add a Deny for `s3:DeleteBucket` and
  `s3:PutBucketPolicy` if a broad policy must stay.

**Follow-ups:**
- Why does `ListBucket` need the bucket ARN and `GetObject` the object ARN? (ListBucket acts on the bucket, GetObject on an object.)
- How would you find out which S3 actions the app really calls? (CloudTrail data events or IAM Access Analyzer policy generation over a few weeks of usage.)

### Q: What is the difference between an identity-based and a resource-based policy? Give an example where you need the resource one.
**Mode:** no-ai

An **identity policy** is attached to a user, group or role and says what
**that identity** may do. It has no `Principal`. A **resource policy** is
attached to the resource (S3 bucket, SQS queue, SNS topic, KMS key, Lambda
function, a role's trust policy) and says **who** may use it, so it has a
`Principal`.

You need a resource policy when the caller is outside your account (another
account's role reading your bucket: both their identity policy and your bucket
policy must allow), when an AWS service must call you (S3 sending events to
SQS needs a queue policy allowing `s3.amazonaws.com`), or for a guardrail on
the resource that every caller hits, like "deny any request not over TLS"
(`aws:SecureTransport` false).

**Follow-ups:**
- In one account, does a bucket policy Allow work if the user has no identity policy? (Yes, either side allowing is enough; a Deny on either side wins.)
- Is a role's trust policy a resource policy? (Yes: it is the resource policy of the role, saying who may assume it. Lesson 06.)

### Q: Write a policy so each developer can read and write only s3://shop-assets-123456789012/home/<their user name>/, and list only their own folder.
**Mode:** no-ai

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {"Sid": "OwnObjects", "Effect": "Allow",
     "Action": ["s3:GetObject", "s3:PutObject", "s3:DeleteObject"],
     "Resource": "arn:aws:s3:::shop-assets-123456789012/home/${aws:username}/*"},
    {"Sid": "ListOwnFolder", "Effect": "Allow", "Action": "s3:ListBucket",
     "Resource": "arn:aws:s3:::shop-assets-123456789012",
     "Condition": {"StringLike": {"s3:prefix": ["home/${aws:username}/*", "home/${aws:username}/"]}}}
  ]
}
```

Attach it once to the `developers` group. `${aws:username}` is replaced with
the caller's IAM user name at request time; it needs `"Version": "2012-10-17"`.
I would prove it with the policy simulator (or `policy-eval` in the lab): ravi
writing `home/ravi/x` = allow, ravi reading `home/anu/x` = implicit deny.

**Follow-ups:**
- Does this work for people who log in through SSO with roles? (No user name there; use `${aws:PrincipalTag/...}` or the role session name via `aws:userid` instead.)
- Why not just `home/*`? (Everyone could read everyone's files.)

### Q: An AI assistant wrote this policy to "let the CI pipeline upload build artifacts". Review it.
**Mode:** ai-pair

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {"Effect": "Allow", "NotAction": "iam:*", "Resource": "*"},
    {"Effect": "Allow", "Action": "s3:PutObject",
     "Resource": "arn:aws:s3:::shop-assets-123456789012",
     "Condition": {"IpAddress": {"aws:SourceIp": "10.0.0.0/16"}}}
  ]
}
```

Problems, most serious first:
1. `Allow` + `NotAction: iam:*` on `*` grants **every action in AWS except
   IAM**: deleting RDS databases, terminating instances, reading every secret.
   That is near-admin for a CI job. Remove the statement.
2. `s3:PutObject` on the **bucket** ARN matches nothing: objects are
   `bucket/key`. The upload would fail with AccessDenied. Use
   `arn:aws:s3:::shop-assets-123456789012/builds/*`.
3. `aws:SourceIp` is the **public** source IP. A private range like
   `10.0.0.0/16` never matches calls that come through the internet, and calls
   through a VPC endpoint have no public IP at all (use `aws:SourceVpce` or
   `aws:SourceVpc` there). As written, the condition blocks everything.
4. No `Sid`s, so audits and error messages are harder to read.

Fixed:

```json
{"Version": "2012-10-17", "Statement": [
  {"Sid": "UploadBuilds", "Effect": "Allow", "Action": "s3:PutObject",
   "Resource": "arn:aws:s3:::shop-assets-123456789012/builds/*"}
]}
```

How I verify: policy simulator (or `policy-eval`) for `PutObject builds/app.tar`
= allow, `PutObject images/x` = implicit deny, `rds:DeleteDBInstance` = implicit
deny; then one real pipeline run and a look at CloudTrail for AccessDenied.
Better still, the CI job should use a **role** with this policy (lesson 06),
not long-lived keys.

**Follow-ups:**
- The AI says "NotAction is the same as Deny". Is it? (No. NotAction only flips which actions the statement covers; the Effect still decides allow or deny.)
- How would you stop anyone from ever attaching such a policy in the account? (An SCP or a permissions boundary that caps what roles can get, plus Access Analyzer policy checks in CI.)

### Q: A developer says "I added s3:GetObject to my policy and still get Access Denied." How do you debug it?
**Mode:** no-ai

1. Read the exact error: action, resource ARN and, in newer AWS messages, which
   policy type blocked it ("explicit deny in a service control policy", "no
   identity-based policy allows").
2. Check the ARN shape: object ARN `bucket/key`, not just `bucket`.
3. Look for a Deny anywhere: group policies, the bucket policy (for example a
   "deny unless TLS" or "deny unless from VPC endpoint" rule), SCPs, a
   permissions boundary.
4. Check conditions: wrong IP, MFA missing, prefix mismatch.
5. Check the identity actually used: `aws sts get-caller-identity` (maybe the
   CLI uses another profile or a role).
6. For encrypted objects, the KMS key policy must allow `kms:Decrypt` too.
7. Prove the fix with the policy simulator before trying again.

**Follow-ups:**
- Which log shows the denied call? (CloudTrail, with errorCode AccessDenied.)
- Why might the policy change not take effect for a minute? (IAM is eventually consistent; changes take a few seconds to spread.)
