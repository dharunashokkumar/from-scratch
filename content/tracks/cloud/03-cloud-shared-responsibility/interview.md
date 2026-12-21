### Q: Explain the shared responsibility model.
**Mode:** no-ai

AWS is responsible for security **of** the cloud: data centres, hardware, the
global network, the hypervisor and the managed layers of its services. The
customer is responsible for security **in** the cloud: data, identity and
access (IAM), network rules, encryption choices, the guest OS on EC2 and the
application code.

The line moves with the service. On EC2 I patch the OS. On RDS AWS patches the
OS and the database engine, but I still own the database users, the security
group, encryption and backups settings. On Lambda AWS runs the servers and the
runtime; I own the code, its libraries and its role. On every service, my data
and who can access it remain mine.

**Follow-ups:**
- Who is responsible for encrypting data at rest in S3? (AWS provides encryption, on by default since 2023 with SSE-S3; the customer chooses the key type, KMS key policies and who can decrypt.)
- Who is responsible for a DDoS against your API? (Shared: AWS Shield Standard protects its infrastructure for everyone; you design for it with CloudFront, WAF, rate limits, and Shield Advanced if needed.)

### Q: A developer just told you they pushed an AWS access key to a public GitHub repo. Walk me through the first hour.
**Mode:** no-ai

1. **Contain (minutes)**: `aws iam update-access-key --status Inactive` on that
   key. Inactive is instant and reversible.
2. Confirm what used the key (other services, CI) and that they still work or
   move them to another credential.
3. **Delete** the key, and remove it from the repo history (but assume it is
   already copied; deletion in AWS is what matters).
4. **Investigate**: CloudTrail filtered on that access key id for the time it
   was exposed: new users, new keys, new instances (crypto miners), S3 reads,
   changes to policies. GuardDuty findings. The billing console for spikes.
5. **Clean up** anything the attacker created, rotate any other secret that
   key could read.
6. **Root cause**: why was a long-lived key in code? Move CI and apps to roles
   (OIDC for GitHub Actions, instance roles), enable secret scanning and a
   pre-commit hook.

**Follow-ups:**
- Why deactivate before delete? (Instant and reversible if you picked the wrong key; delete is permanent.)
- What CloudTrail field do you filter on? (userIdentity.accessKeyId.)

### Q: How would you find every public S3 bucket and every security group with SSH open to the world in an account?
**Mode:** no-ai

Buckets: list them and for each read `get-bucket-acl` (look for AllUsers or
AuthenticatedUsers), `get-bucket-policy-status` (IsPublic), and
`get-public-access-block`. Better, check the account-level Block Public Access
and use IAM Access Analyzer, which reports buckets shared publicly or with
other accounts.

Security groups:
`aws ec2 describe-security-groups --filters Name=ip-permission.cidr,Values=0.0.0.0/0 Name=ip-permission.from-port,Values=22`
(and the same for 3389, 5432, 3306, and `::/0` for IPv6). Then decide per
rule: a public web port is fine, a management or database port is not.

For ongoing control: AWS Config rules (restricted SSH, S3 public read
prohibited) and Security Hub, so it is checked every day, not once.

**Follow-ups:**
- The bucket has no public ACL but is still public. How? (A bucket policy with Principal "*", or an access point policy.)
- Why is a port range rule like 0-65535 dangerous even if 22 is not listed? (It includes 22.)

### Q: Is a security group open on 443 to 0.0.0.0/0 a finding?
**Mode:** no-ai

Not by itself. For a public HTTPS API or website, 443 from everywhere is the
product. Better architecture puts a load balancer or CloudFront in front and
lets the instances accept 443 only from the load balancer's security group,
so instances have no public exposure. The real findings are management ports
(22, 3389), database ports (5432, 3306) and wide ranges open to the world.

**Follow-ups:**
- How do you allow traffic only from the load balancer? (Source = the LB's security group id instead of a CIDR; lesson 9.)

### Q: An AI assistant suggests this bucket policy "so the frontend can load the images". Review it.
**Mode:** ai-pair

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": "*",
    "Action": "s3:*",
    "Resource": ["arn:aws:s3:::notes-backups-123456789012",
                 "arn:aws:s3:::notes-backups-123456789012/*"]
  }]
}
```

Problems:
1. **`Principal: "*"` with `s3:*`**: anyone on the internet can read, write,
   delete objects and even change the bucket policy. That is the worst
   possible S3 policy.
2. **Wrong bucket**: this is the database **backups** bucket. Images should
   never share a bucket with backups.
3. The suggestion also needs Block Public Access switched off to apply,
   which removes the safety lock for the whole bucket.

Better: keep the bucket private, put the images in `shop-assets-...` and serve
them through CloudFront with Origin Access Control, so only CloudFront can
read and only `s3:GetObject` on the images prefix:

```json
{
  "Effect": "Allow",
  "Principal": {"Service": "cloudfront.amazonaws.com"},
  "Action": "s3:GetObject",
  "Resource": "arn:aws:s3:::shop-assets-123456789012/images/*",
  "Condition": {"StringEquals": {"AWS:SourceArn": "arn:aws:cloudfront::123456789012:distribution/EXAMPLE"}}
}
```

How I would verify: `policy-eval --resource-policy policy.json --principal
'*' --action s3:DeleteObject --resource arn:aws:s3:::...` must not say ALLOW;
`aws s3api get-bucket-policy-status` shows `IsPublic: false`; an anonymous
`curl` to the S3 URL returns 403, while the CloudFront URL returns the image.

**Follow-ups:**
- What if the AI says "just turn off Block Public Access for this bucket, it is only images"? (Push back: CloudFront + OAC keeps the bucket private and is faster and cheaper for users.)

### Q: What is different about shared responsibility in a managed Kubernetes service like EKS?
**Mode:** no-ai

AWS runs and patches the Kubernetes control plane (API server, etcd) across
AZs. The customer owns the worker nodes (unless using Fargate or EKS Auto
Mode, where AWS manages more), node OS patching and upgrades, the cluster
version upgrade decision, Kubernetes RBAC, network policies, the container
images and their vulnerabilities, secrets, and the IAM roles pods use. It is
the same rule: the more managed, the more AWS does, but identity, data and
your code stay yours.

**Follow-ups:**
- Who upgrades the Kubernetes version? (The customer triggers it; AWS performs the control plane upgrade. Unsupported versions eventually cost extra or are force-upgraded.)
