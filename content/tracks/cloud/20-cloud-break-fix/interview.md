### Q: "Our EC2 web server is not reachable from the internet." Walk me through how you debug it.
**Mode:** no-ai

I first pin down the symptom: which URL, from where, since when, and the exact
error. A timeout means packets are dropped (route, NACL, security group); a
"connection refused" means the packet arrived and nothing listened. Then I
check the last changes (CloudTrail, the change log), and walk the path in the
order the request travels, one command per layer:

1. **DNS**: `dig +short shop.ravishop.in` returns the instance's public IP or Elastic IP.
2. **Instance**: `describe-instances` shows `running`, and status checks pass.
3. **Public address**: it has a public IP or an associated Elastic IP.
4. **Routing**: the route table **associated with its subnet** (or the main
   table) has `0.0.0.0/0` to an `igw-` that is attached to the VPC, not blackholed.
5. **NACL**: inbound allows the port from the client, **outbound allows
   1024-65535** for the reply, reading rules lowest number first.
6. **Security group**: inbound allows the port from `0.0.0.0/0` (or the load
   balancer's SG).
7. **The box**: `ss -tlnp` shows the app on `0.0.0.0:443`, no host firewall
   drops it, `curl -k https://localhost` works. I get in with SSM Session Manager.

I change one thing at a time and re-test, because often two layers are broken.
Reachability Analyzer and VPC Flow Logs (REJECT records) can confirm the
blocking component.

**Follow-ups:**
- The instance is behind an ALB. What changes in the list? (DNS points to the ALB; check the ALB's SG and listener, the target group health, and that the instance SG allows the port from the ALB's SG; the instance needs no public IP.)
- Flow logs show ACCEPT inbound and REJECT outbound for the same connection. What does that tell you? (A stateless NACL is dropping the reply; security groups would not do that.)

### Q: What is the difference between a security group and a network ACL when debugging?
**Mode:** no-ai

| | Security group | Network ACL |
|---|---|---|
| Attached to | network interface (instance, ALB, RDS) | subnet |
| State | stateful: replies allowed automatically | stateless: request and reply judged separately |
| Rules | allow only | allow and deny, numbered, first match wins |
| Default | new SG: no inbound, all outbound | default NACL: allow all; custom NACL: deny all |

So when a request gets in but the response never arrives, suspect the NACL's
**outbound** rules (ephemeral ports 1024-65535) or an outbound deny placed
before an allow. An SG can never cause that, because replies follow the
connection.

**Follow-ups:**
- When would you use a NACL deny at all? (A quick block of a bad IP range for a whole subnet; SGs cannot deny.)
- Why 1024-65535 and not 32768-60999? (Clients use different ranges: Windows 49152-65535, NAT gateways and ELBs from 1024.)

### Q: An app on EC2 gets "AccessDenied" calling s3:GetObject. How do you find the cause?
**Mode:** no-ai

1. **Caller**: on the instance, `aws sts get-caller-identity`. It should be
   `assumed-role/<app-role>/i-...`. If it shows a user, someone left access
   keys in env vars or `~/.aws`, which take precedence over the instance profile.
2. **Identity policy**: does any statement allow `s3:GetObject` on
   `arn:aws:s3:::bucket/*` (objects), not only `arn:aws:s3:::bucket`?
3. **Bucket policy**: any explicit Deny that matches this role, for example a
   leftover quarantine, a `NotPrincipal`, a VPC-endpoint or TLS condition.
4. **Guardrails**: permissions boundary on the role, SCPs in the organization.
5. **KMS**: if the object is SSE-KMS, the role needs `kms:Decrypt` and the key
   policy must allow it.
6. **Exact target**: bucket name, key prefix and region from the error, not from memory.

Tools: the IAM policy simulator, CloudTrail (`errorCode: AccessDenied`, with
the principal and the resource), and the error text itself, which in newer
S3 errors says which kind of policy denied it. Then I fix the smallest thing
and re-test, because an explicit Deny can hide a missing Allow.

**Follow-ups:**
- Same account: does the role need both an identity Allow and a bucket-policy Allow? (No, either is enough. Cross-account: both sides must allow.)
- Why is turning off Block Public Access never the fix here? (It only stops public or anonymous access; it never blocks a role of your own account.)

### Q: Review this fix an AI assistant proposed for the S3 Access Denied.
**Mode:** ai-pair

The AI said: "The bucket policy is blocking you. Run
`aws s3api delete-bucket-policy --bucket shop-assets-123456789012`, then attach
this to the role:"

```json
{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:*","Resource":"*"}]}
```

What is wrong:
1. **Deleting the whole bucket policy** removes every statement, including
   protections such as `DenyInsecureTransport`. Only the one statement that
   denies this role (after checking why it was added) should go.
2. **`s3:*` on `*`** lets the app delete objects, change bucket policies and
   read every bucket in the account (payroll, backups). The app needs
   `s3:GetObject` on `arn:aws:s3:::shop-assets-123456789012/*`, plus
   `s3:ListBucket` on the bucket ARN if it lists.
3. It never asks **who the caller is** or whether KMS is involved, so it may
   not even fix the real cause.

How I verify my version: policy-eval (or the policy simulator) for
GetObject on `images/logo.png` gives ALLOW, `s3:DeleteObject` and GetObject
on another bucket give IMPLICIT_DENY, a request with
`aws:SecureTransport=false` still gives EXPLICIT_DENY, and IAM Access Analyzer
shows no new public or cross-account access.

**Follow-ups:**
- How do you stop people from making the AI's change in production? (Policies in Terraform with review; an SCP or permissions boundary that denies s3:PutBucketPolicy/DeleteBucketPolicy outside the pipeline; Access Analyzer policy checks in CI.)

### Q: Review this Terraform an AI wrote to "fix" an unreachable web server.
**Mode:** ai-pair

```hcl
resource "aws_security_group_rule" "fix" {
  type              = "ingress"
  security_group_id = aws_security_group.web.id
  protocol          = "-1"
  from_port         = 0
  to_port           = 0
  cidr_blocks       = ["0.0.0.0/0"]
}
```

It opens **every port and protocol** to the internet: SSH, databases, admin
ports. And it may not fix anything, because the security group is only one of
several layers; if the route to the IGW or the NACL's outbound ephemeral rule
is the problem, the site stays down and the server is now exposed. My answer:
first find the blocking layer (route table, NACL, SG) with evidence, then add
only `tcp 443` (and 80 if needed) from `0.0.0.0/0`, or better, put an ALB in
front and allow 443 on the instance only from the ALB's security group. Verify
with `describe-security-groups` (no `-1` rule from `0.0.0.0/0`, no 22 from the
world), Reachability Analyzer for 443, and a real `curl` from outside.

**Follow-ups:**
- How would you catch this automatically? (tfsec/checkov or Config rules such as restricted-ssh and restricted-common-ports in CI and in the account.)

### Q: You fixed it. What goes into the incident note, and what prevents a repeat?
**Mode:** no-ai

Root cause with evidence (the route list without `0.0.0.0/0`, NACL rule 90,
the SG source `10.0.0.0/16`, the policy-eval reason lines), the exact fixes and
what I deliberately kept (SSH office-only, DenyInsecureTransport, Block Public
Access, read-only role), and the timeline from the first alert. Prevention
changes the system: all network and IAM changes through Terraform with plan
review; temporary changes (quarantines, load-test rules) get a ticket and an
expiry; a synthetic check that loads the site and one S3 object every minute
and pages; Config rules and Access Analyzer on every change; and alerting on
CloudTrail events such as DeleteRoute on production route tables.

**Follow-ups:**
- Why "blameless"? (People make the changes the system allows; fixing the system stops the next person too.)
