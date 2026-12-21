### Q: What is the difference between stopping, rebooting and terminating an EC2 instance?
**Mode:** no-ai

| | Reboot | Stop then start | Terminate |
|---|---|---|---|
| RAM | cleared | cleared | gone |
| Physical host | same | usually a new one | released |
| EBS root volume | kept | kept (still billed while stopped) | deleted if DeleteOnTermination=true (root default) |
| Instance store | kept | **lost** | lost |
| Private IP | same | same | released |
| Auto-assigned public IPv4 | same | **new** | released |
| Elastic IP | stays | stays associated | disassociated (still billed until released) |
| Compute billing | continues | stops while stopped | stops |
| Undo | n/a | yes, start it | no |

I use stop/start to resize or to move off a degraded host, reboot for a kernel
update, and terminate for servers that are cattle (an Auto Scaling group
replaces them). Anything that must survive goes on a separate volume, in RDS
or in S3.

**Follow-ups:**
- How do you protect a server from accidental termination? (Termination protection, `--disable-api-termination`, plus IAM that denies `ec2:TerminateInstances` on tagged prod resources.)
- An instance is stuck in `stopping`. What do you do? (Wait a few minutes, then `stop-instances --force`; check the system log/screenshot.)

### Q: You launched an instance with a user data script, but the app is not running. How do you debug it?
**Mode:** no-ai

1. Confirm what was passed: `aws ec2 describe-instance-attribute --attribute
   userData` and base64-decode it. Common bugs: missing `#!/bin/bash` first line
   (cloud-init then does not treat it as a script), Windows line endings,
   wrong base64 when passed through Terraform or a launch template.
2. On the server: `/var/log/cloud-init-output.log` (the script's stdout and
   stderr) and `/var/log/cloud-init.log`; `cloud-init status --long`.
3. Remember it runs **once, on first boot, as root**, before you log in. Stop
   and start does not re-run it, so testing an edited script needs a new
   instance.
4. Typical failures: no internet to download packages (private subnet with
   no NAT gateway or VPC endpoint), package name differs between distros
   (`dnf` on AL2023, `apt` on Ubuntu), the app started in the foreground and
   blocked the script, or the security group lets nothing reach the port.
5. If I cannot SSH: EC2 serial console or `get-console-output`, or Session
   Manager if the SSM agent and an instance role are there.

**Follow-ups:**
- How would you make boot faster and more reliable than a long user data script? (Bake an AMI with Packer or EC2 Image Builder; keep user data for small per-instance config.)
- Is user data a safe place for a DB password? (No: readable by anyone with describe permissions and by any process via IMDS. Fetch secrets at runtime from Secrets Manager or SSM Parameter Store with the instance role.)

### Q: What is the instance metadata service, and why should IMDSv2 be required?
**Mode:** no-ai

IMDS is an HTTP endpoint at `169.254.169.254` that every instance can reach.
It returns facts about the instance (id, AZ, private IP, tags if enabled) and,
most importantly, the temporary credentials of the instance's IAM role. SDKs
read those credentials automatically.

With IMDSv1 a plain GET is enough. A server-side request forgery bug (the app
fetches a URL that the attacker controls) can be pointed at
`/latest/meta-data/iam/security-credentials/<role>` and leak working AWS keys:
the Capital One breach in 2019. IMDSv2 requires a PUT to `/latest/api/token`
first, then a header on every GET. SSRF bugs rarely allow a PUT with custom
headers, and the token response has an IP hop limit (default 1), so it does
not leave the instance. I enforce it with `--http-tokens required` per
instance, in launch templates, as the account default, and with an SCP or
Config rule that rejects launches without it.

**Follow-ups:**
- Containers on the instance cannot get credentials after you enforce IMDSv2. Why? (Docker bridge adds a hop; set the hop limit to 2, or better give each task its own role: ECS task roles, EKS Pod Identity / IRSA.)
- How do you find instances still on IMDSv1? (`describe-instances` filtering `metadata-options.http-tokens=optional`, and the CloudWatch metric `MetadataNoToken`.)

### Q: How would you choose an instance type and pricing model for (a) the shop's web servers, (b) a nightly report job, (c) a dev box?
**Mode:** no-ai

(a) Web servers run 24x7 behind a load balancer: a general-purpose type sized
from measured CPU and memory (for example `m7g.large` if the app runs on ARM,
`m7i.large` otherwise), at least two across AZs in an Auto Scaling group, paid
by a Compute **Savings Plan** for the steady baseline and on-demand for peaks.
(b) The nightly job is interruptible and retryable: **Spot**, several instance
types allowed so capacity is easy to find, checkpoints so a reclaimed worker
loses little. (c) The dev box is idle most of the day: a burstable `t3`/`t4g`,
**on-demand**, stopped at night by a schedule.

I would check the price in the AWS Pricing Calculator for `ap-south-1` and
watch CloudWatch CPU and memory for two weeks before committing to a plan.

**Follow-ups:**
- What is the difference between Savings Plans and Reserved Instances? (Savings Plans commit to a dollar amount per hour and apply across sizes, families (Compute SP) and even Fargate/Lambda; RIs commit to a specific instance type/region. Savings Plans are the usual choice today.)
- How do you handle the 2-minute Spot warning? (Watch the interruption notice in IMDS or EventBridge, stop taking work, checkpoint, drain.)

### Q: An AI assistant wrote this launch command for a production web server. Review it.
**Mode:** ai-pair

```bash
aws ec2 run-instances \
  --image-id ami-0abcdef1234567890 \
  --instance-type t2.micro \
  --key-name shop-key \
  --subnet-id subnet-public-a \
  --security-group-ids sg-allow-all \
  --associate-public-ip-address \
  --user-data '#!/bin/bash
export DB_PASSWORD=Sup3rS3cret
yum install -y nginx && systemctl start nginx'
```

Problems, most serious first:
1. **Secret in user data**: readable via `describe-instance-attribute` and from
   IMDS on the box. Fetch it at runtime from Secrets Manager using an instance
   role (add `--iam-instance-profile`).
2. **`sg-allow-all` + public subnet + public IP**: the server is open to the
   internet on every port. Production web servers sit in a private subnet
   behind an ALB, with `app-sg` allowing only the app port from `alb-sg`.
3. **Hard-coded AMI id**: stale and region-specific. Resolve it from the SSM
   parameter, or use a launch template with a baked, versioned AMI.
4. **No IMDSv2**: add `--metadata-options HttpTokens=required`.
5. **`t2.micro`**: older generation burstable, a poor fit for a production
   server under steady load. Pick a current type from measurements.
6. **No tags**: add `--tag-specifications` for instance and volume (Name, app,
   env, owner) at launch.
7. **One instance, no Auto Scaling group**: a single server is a single point
   of failure. Production uses a launch template + ASG across two AZs (lesson
   12).
8. `systemctl start` only: nginx will not come back after a reboot; use
   `systemctl enable --now`. And `yum` is `dnf` on Amazon Linux 2023.

How I verify the fix: `aws ec2 describe-instances` shows no public IP,
`MetadataOptions.HttpTokens=required` and the tags;
`describe-instance-attribute --attribute userData` contains no secret;
`describe-security-groups` shows only the app port from `alb-sg`; the ALB
target health is `healthy`.

**Follow-ups:**
- The AI says "use --user-data with base64 yourself". Needed with the CLI? (No, the CLI base64-encodes text and `file://` input for you; launch templates via the raw API need it encoded.)

### Q: An AI pair proposes a cron job that stops all instances tagged env=dev at 20:00 IST to save money. What do you check before agreeing?
**Mode:** ai-pair

It is a good idea, but I check: (1) the tag filter really selects only dev
(`describe-instances --filters Name=tag:env,Values=dev` dry run, print the list);
(2) nothing in dev depends on instance store or an auto-assigned public IP
that a stop would lose; (3) dev instances in an Auto Scaling group will be
replaced, not stopped: scale the ASG to 0 instead; (4) the role running it has
only `ec2:StopInstances` with a condition on `aws:ResourceTag/env = dev`; (5)
use EventBridge Scheduler or Instance Scheduler rather than a cron on one
server that itself can die; (6) EBS still bills while stopped, so the saving is
compute only. I would test with `--dry-run` first, which checks permissions
without stopping anything.

**Follow-ups:**
- How much does it save? (Compute for about 12 of 24 hours on weekdays plus weekends: roughly 60-65% of the dev compute bill.)
