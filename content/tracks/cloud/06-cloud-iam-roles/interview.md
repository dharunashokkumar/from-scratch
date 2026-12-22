### Q: How does an application on EC2 get AWS credentials without an access key in its code or config?
**Mode:** no-ai

1. Create an IAM role whose **trust policy** allows `ec2.amazonaws.com` to
   `sts:AssumeRole`, and attach a least-privilege **permissions policy**.
2. Put the role in an **instance profile** and launch (or associate) the
   instance with it.
3. EC2 assumes the role for the instance. The **temporary credentials** are
   served by the instance metadata service at
   `169.254.169.254/latest/meta-data/iam/security-credentials/<role>` (IMDSv2:
   first `PUT` for a session token, then `GET` with it).
4. The AWS SDK and CLI look there automatically in their credential chain and
   refresh the keys before they expire.

Nothing secret is on disk, nothing needs rotating, and CloudTrail shows calls
as `assumed-role/shop-app-role/i-0abc...`.

**Follow-ups:**
- Why insist on IMDSv2? (The session-token step blocks SSRF attacks that trick an app into fetching the metadata URL and leaking the keys.)
- What is the SDK's credential lookup order? (Explicit code/env vars, shared config/profile files, then container or instance metadata. An old key in env vars silently wins over the role.)
- Same question for ECS and Lambda? (Task role and execution role; credentials injected by the platform.)

### Q: What is the difference between a role's trust policy and its permissions policy? Show both for a Lambda function.
**Mode:** no-ai

The **trust policy** says **who may become** the role (it is the role's
resource policy, with a `Principal`). The **permissions policy** says **what
the role may do** once assumed. Both are needed.

```json
{"Version": "2012-10-17", "Statement": [
  {"Effect": "Allow", "Principal": {"Service": "lambda.amazonaws.com"}, "Action": "sts:AssumeRole"}
]}
```

```json
{"Version": "2012-10-17", "Statement": [
  {"Effect": "Allow", "Action": ["logs:CreateLogStream", "logs:PutLogEvents"],
   "Resource": "arn:aws:logs:ap-south-1:123456789012:log-group:/aws/lambda/notes-api:*"},
  {"Effect": "Allow", "Action": ["dynamodb:GetItem", "dynamodb:PutItem"],
   "Resource": "arn:aws:dynamodb:ap-south-1:123456789012:table/notes"}
]}
```

**Follow-ups:**
- The function errors "cannot assume role". Which policy do you check first? (The trust policy: wrong or missing service principal.)
- The function runs but gets AccessDenied on DynamoDB. Which one now? (The permissions policy, or a Deny somewhere, or a boundary.)

### Q: Walk me through sts:AssumeRole. What comes back, and what happens when it expires?
**Mode:** no-ai

1. The caller (say user `ravi`) signs a request: `AssumeRole` with the role
   ARN, a session name (`ravi-deploy`) and a duration (900 s to the role's
   `MaxSessionDuration`, default 1 h, max 12 h; role chaining is capped at 1 h).
2. STS checks the role's trust policy (and, cross-account or when the trust
   names `:root`, the caller's own `sts:AssumeRole` permission), plus any
   conditions such as MFA or ExternalId.
3. STS returns `AccessKeyId` (`ASIA...`), `SecretAccessKey`, `SessionToken`,
   `Expiration`, and `AssumedRoleUser.Arn`
   (`arn:aws:sts::123456789012:assumed-role/deploy-role/ravi-deploy`).
4. All calls signed with those three values act as the role. Only the role's
   policies apply.
5. After `Expiration`, every call fails with `ExpiredToken`; you assume the
   role again. There is nothing to revoke or rotate. To kill live sessions
   early, attach a Deny on `aws:TokenIssueTime` older than now (the console's
   "Revoke active sessions" button does that).

**Follow-ups:**
- Why does the session name matter? (CloudTrail shows it, so you know which person or job used a shared role.)
- What is role chaining? (Using role A's session to assume role B. The result is limited to 1 hour.)

### Q: How would you let engineers in the dev account deploy to the prod account without creating users in prod?
**Mode:** no-ai

1. In **prod**, create `deploy-role` with a trust policy whose principal is
   the dev account (`arn:aws:iam::<dev>:root`), ideally with a condition
   requiring MFA, and a permissions policy limited to deployment actions.
2. In **dev**, give the deployers' group (or SSO permission set) an identity
   policy that allows `sts:AssumeRole` on exactly that prod role ARN. Both
   sides must allow, because it crosses accounts.
3. Engineers use a CLI profile with `role_arn` and `source_profile`, or IAM
   Identity Center does the switching for them.
4. Add a permissions boundary or SCP in prod so the role can never grant
   itself more, and alert on `AssumeRole` events in CloudTrail.

**Follow-ups:**
- What is an ExternalId and when do you need it? (A unique id, not a secret, for third-party vendors that assume roles in many customers' accounts. The trust policy asks for it, and that prevents the confused-deputy problem.)
- Why `:root` and not each dev user ARN? (Prod does not need to know dev's people; dev controls who gets the AssumeRole permission. Naming users also breaks when they are recreated.)

### Q: An AI assistant wrote this to "let the CI pipeline deploy". Review it.
**Mode:** ai-pair

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {"Effect": "Allow",
     "Principal": {"Federated": "arn:aws:iam::123456789012:oidc-provider/token.actions.githubusercontent.com"},
     "Action": "sts:AssumeRoleWithWebIdentity",
     "Condition": {"StringLike": {"token.actions.githubusercontent.com:sub": "repo:*"}}}
  ]
}
```

with `AdministratorAccess` attached as the permissions policy.

Problems:
1. The condition `repo:*` trusts **every GitHub repository in the world**
   that can get a token from GitHub's OIDC provider. Anyone could write a
   workflow in their own repo and assume this role. It must pin the exact repo
   and branch or environment:
   `"repo:ravi-shop/shop:ref:refs/heads/main"` with `StringEquals`.
2. The audience is not checked. Add
   `"StringEquals": {"token.actions.githubusercontent.com:aud": "sts.amazonaws.com"}`.
3. `AdministratorAccess` for a deploy job breaks least privilege. Give it only
   what the deploy does (push to ECR, update the ECS service, write to the
   release bucket), and consider a permissions boundary.

Fixed trust condition:

```json
"Condition": {
  "StringEquals": {
    "token.actions.githubusercontent.com:aud": "sts.amazonaws.com",
    "token.actions.githubusercontent.com:sub": "repo:ravi-shop/shop:ref:refs/heads/main"
  }
}
```

How I verify: run the workflow from `main` (works), from another branch and
from a fork (must fail with AccessDenied on AssumeRoleWithWebIdentity), and use
the policy simulator / Access Analyzer on the permissions policy.

**Follow-ups:**
- Why is OIDC better than storing an access key in GitHub secrets? (No long-lived secret exists; each job gets keys for about an hour.)
- What would you put in CloudTrail alerts for this role? (AssumeRoleWithWebIdentity from unexpected subjects, and any IAM changes made by the role.)

### Q: What is a permissions boundary, and when would you use one instead of just writing a smaller policy?
**Mode:** no-ai

A permissions boundary is a managed policy attached to a user or role as its
**maximum** permissions. The effective permissions are the overlap of the
identity policies and the boundary; the boundary grants nothing alone.

Use it for **delegation**: you want team leads to create roles for their own
Lambdas and EC2 servers (`iam:CreateRole`, `iam:AttachRolePolicy`) without
letting them create an admin role and escalate. You allow `iam:CreateRole`
only with the condition `iam:PermissionsBoundary` equal to your boundary ARN.
Whatever they attach, the role can never exceed the boundary.

**Follow-ups:**
- How does a boundary differ from an SCP? (An SCP caps every identity in an account or OU from the organization level; a boundary caps one user or role.)
- If the boundary allows s3:* and the role policy allows nothing, what can the role do? (Nothing; a boundary does not grant.)
