### Q: What is the AWS root user and how do you protect it?
**Mode:** no-ai

The root user is the identity (email and password) that created the account.
It has complete access, including actions no IAM policy can grant, such as
closing the account or changing account contact settings, and IAM policies
cannot restrict it (only an organization's SCPs affect member accounts).

On day one I:
1. enable MFA on root (ideally a hardware key, with a documented backup),
2. make sure root has no access keys,
3. create a separate admin identity (Identity Center or an IAM user with MFA)
   for daily work,
4. store root credentials where only the account owners can reach them,
5. set alerts (CloudTrail + EventBridge) for any root login.

Then root is used only for the few tasks that require it.

**Follow-ups:**
- How can you check root MFA and root keys from the CLI? (`aws iam get-account-summary`: AccountMFAEnabled and AccountAccessKeysPresent.)
- Name a task only root can do. (Close the account, change the root email or password, some billing and support plan settings, restore a bucket policy that locked everyone out.)

### Q: A new backend developer joins. How do you give them AWS access?
**Mode:** no-ai

Best today: create them in IAM Identity Center (or the company identity
provider), add them to a group like `developers`, and assign that group a
permission set for the right accounts. They log in through SSO and get
temporary credentials for the CLI with `aws sso login`, so no long-lived keys.

With plain IAM: create the user, require MFA, add them to the `developers`
group, which has a customer managed policy; give a console password only if
needed and an access key only if they truly need the CLI, and rotate it.
Never attach policies directly to the user, never share users, and tag the
user with team and owner.

When they leave: disable SSO / remove from the group, delete keys and the
login profile, deactivate MFA, then delete the user.

**Follow-ups:**
- Why groups and not user policies? (One change for many people, easy audit, no forgotten one-off grants.)
- What if they need write access to one bucket only? (A separate, narrow policy on a separate group or a role they can assume, not widening developers.)

### Q: Walk me through rotating an access key without downtime.
**Mode:** no-ai

1. `aws iam create-access-key --user-name ravi` (a user can have two keys, the
   second slot exists for this).
2. Deploy the new key everywhere the old one is used (laptop profile, CI
   secret store), test.
3. `aws iam update-access-key --access-key-id OLD --status Inactive`.
4. Watch errors and `aws iam get-access-key-last-used --access-key-id OLD`
   for a while; if something breaks, set it Active again and find the
   forgotten consumer.
5. `aws iam delete-access-key --access-key-id OLD`.

I would also ask why there is a long-lived key at all: a CI system should
assume a role through OIDC, and an app on EC2 or ECS should use its instance
or task role.

**Follow-ups:**
- What happens if you try to create a third key? (LimitExceeded: AccessKeysPerUser 2.)
- How do you find all keys older than 90 days? (The IAM credential report, `access_key_1_last_rotated` columns, or AWS Config rule access-keys-rotated.)

### Q: Managed vs inline policies: when would you use each?
**Mode:** no-ai

- **AWS managed**: written and updated by AWS, quick to start
  (`ReadOnlyAccess`, `AdministratorAccess`). Downsides: often broader than
  needed and they change when AWS updates them.
- **Customer managed**: my own standalone policy, reusable across groups and
  roles, versioned (five versions, can roll back). The default for real
  permissions.
- **Inline**: embedded in one identity, deleted with it. Use when the
  permission must never be reused by accident, a strict one-to-one link.

**Follow-ups:**
- Does attaching a policy to a group affect a role? (No. Groups contain users only.)
- How many managed policies can you attach to a user or group? (A default quota of 10 per identity, raisable; check Service Quotas.)

### Q: An AI assistant generated this setup for "Ravi needs to deploy the shop". Review it.
**Mode:** ai-pair

```bash
aws iam create-user --user-name ravi
aws iam attach-user-policy --user-name ravi \
  --policy-arn arn:aws:iam::aws:policy/AdministratorAccess
aws iam create-access-key --user-name ravi > ravi-keys.json
git add ravi-keys.json && git commit -m "ravi creds for CI"
```

Problems, most serious first:
1. **The secret access key is written to a file and committed to git.**
   Anyone with repo access (and every clone, forever) has it. Never store the
   secret in a file in a repo; CI should use a role via OIDC.
2. **AdministratorAccess** for a deploy job is far beyond least privilege. A
   leak means full control of the account.
3. **Policy attached to the user**, not to a group or role.
4. **No MFA, no tags, no owner** recorded.
5. One identity used for both a human (Ravi) and CI: when Ravi leaves, CI
   breaks, and CloudTrail cannot tell who did what.

Better:
- Ravi: SSO / IAM user with MFA in the `developers` group (read-only), plus a
  `shop-deployer` role he can assume when he deploys.
- CI: an IAM role trusted by GitHub's OIDC provider for the shop repo only,
  with a customer managed policy limited to what the deploy touches.

How I would verify: `policy-eval` (or the IAM policy simulator) for the deploy
actions = ALLOW and for `iam:CreateUser` = IMPLICIT_DENY; `git log -p` and a
secret scanner show no keys; `aws iam list-access-keys --user-name ravi`
shows no key used by CI.

**Follow-ups:**
- The file was already pushed. What now? (Treat it as leaked: deactivate, delete, check CloudTrail, then fix the design. Rewriting git history alone is not enough.)
- How do you limit a CI role to one repo? (Trust policy condition on the OIDC `sub` claim, for example `repo:org/shop:ref:refs/heads/main`.)

### Q: What does "least privilege" mean in practice, and how do you get there without blocking people?
**Mode:** no-ai

Least privilege means each identity has only the actions on only the
resources its job needs. In practice:
1. start from a small, known set (a read-only group, a narrow deploy policy),
2. add permissions when someone hits a real `AccessDenied` and can say why,
3. use IAM Access Analyzer's last-accessed data and policy generation to see
   which permissions are actually used and remove the rest,
4. use separate identities or roles for risky jobs instead of widening a
   daily one,
5. review regularly (quarterly) with the credential report.

**Follow-ups:**
- Why is "start with admin and remove later" a bad plan? (Nobody removes it later, and a leak in the meantime is total.)
