---
id: cloud-ec2
title: "EC2: renting a virtual server, from launch to terminate"
track: cloud
level: 1
minutes: 50
prerequisites: [cloud-security-groups-nacls, cloud-iam-roles]
skills: [ec2-instances, ami, instance-types, key-pairs, user-data, imdsv2, instance-lifecycle, ec2-pricing]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Everything in the cloud runs on some computer, and the plainest way to get one
is **EC2** (Elastic Compute Cloud): you ask AWS for a virtual server of a
certain size, from a certain disk image, in a certain subnet, and a minute
later it is running and billing you by the second. Containers (ECS, EKS),
managed databases and even many "serverless" products run on EC2 underneath.
Interviews for backend, DevOps and SRE roles ask you to launch one, explain
what is lost when you stop it versus terminate it, choose an instance type,
pass a boot script, lock down the metadata service, and pick a pricing model
that does not burn money. This lesson does all of that on Ravi's `shop`
servers.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** EC2 is a **self-drive car rental** (think Zoomcar
or a Revv counter at the airport). You fill an **order form**: which **model**
of car with which things already fitted (music system, child seat), which
**size** (hatchback, sedan, SUV), you get a **key**, and you can leave a
**note for the attendant** ("fill the tank, set the GPS to the office") that
is done once, at handover. The car has a **glovebox booklet** that tells the
driver the car's number plate and holds a temporary FASTag pass. Your
**luggage in the boot** stays with the booking; the **seat-pocket** gets
emptied whenever the car goes back to the yard. You can **park** the car in
the company's yard for a while (you stop paying the hourly rent, but you
still pay for the boot space you keep), or **return it for good**.

- EC2 instance = the rented car (a virtual server on a physical host in one AZ)
- AMI (Amazon Machine Image) = the car model with its fittings (the disk image: OS + installed software)
- instance type (`t3.micro`) = the car size (how many vCPUs, how much memory)
- key pair = the car key (AWS keeps the public half and puts it on the server; you keep the private `.pem`)
- user data = the note for the attendant (a script cloud-init runs once, as root, at the first boot)
- instance metadata service (IMDS) = the glovebox booklet (at `169.254.169.254`, tells the server its own id, IP, and gives it temporary IAM credentials)
- IMDSv2 = the booklet now needs a token from the attendant first (stops thieves who can only shout requests through the window)
- EBS root volume = luggage in the boot (a network disk that stays across stop/start)
- instance store = the seat-pocket (fast local disk, emptied on stop)
- tags = the sticky label on the windscreen (`Name=web-1`, `app=shop`, `env=dev`)
- stop = park it in the yard (no compute bill, disks kept, may come back on another physical host)
- terminate = return the car for good (the root disk is thrown away by default)
- on-demand / savings plan / spot = hourly rate / monthly subscription with a commitment / standby car at a big discount that the company can take back with 2 minutes' notice

The states an instance moves through:

```
state           what is happening                     billed for compute?   EBS kept?
pending         AWS finds a host, boots the AMI        no                    yes
running         the OS is up, your app runs            YES (per second)      yes
stopping        clean shutdown in progress             no                    yes
stopped         parked: no CPU/RAM, no host            no                    yes (and billed)
shutting-down   terminate in progress                  no                    being deleted
terminated      gone; listed ~1 hour then vanishes     no                    root: deleted
                                                                             (DeleteOnTermination)

stop  keeps: instance id, private IP, EBS volumes, Elastic IP
stop  loses: RAM, instance-store data, the auto-assigned public IPv4, the physical host
terminate loses: everything above + the root volume (by default); cannot be undone
```

🎬 **What the lab does, step by step.** Ravi already has `shop-vpc`,
subnet `shop-app-a` and group `app-sg`. An old server `web-2` is running.

```
command                                   state after it
----------------------------------------  ------------------------------------------------
create-key-pair shop-key > shop-key.pem   AWS: key pair shop-key (public half stored)
chmod 600 shop-key.pem                    your disk: private key, -rw------- (ssh insists)
ssm get-parameter .../al2023...           AMI = ami-0717b6e82876e98bf (Amazon Linux 2023)
run-instances t3.micro ... user data      web-1: pending, 10.0.11.5, ap-south-1a,
                                          root vol-b48e... 8 GiB (DeleteOnTermination=true)
                                          real AWS: cloud-init runs user-data.sh once
(about 30 s later)                        web-1: running, t3.micro, billing starts
describe-instances --query PrivateIp      prints 10.0.11.5 -> answers/web1-ip.txt
stop-instances web-1                      web-1: stopping (OS shuts down, RAM wiped)
wait instance-stopped                     web-1: stopped, no host, no compute bill;
                                          root volume still there (still billed)
modify-instance-attribute t3.small        web-1: stopped, type t3.small (2 GiB RAM)
                                          (on a RUNNING instance real AWS says no)
start-instances web-1                     web-1: pending -> running on a NEW host,
                                          SAME private IP 10.0.11.5, SAME root volume,
                                          user data does NOT run again (first boot only)
modify-instance-metadata-options          web-1: HttpTokens=required (IMDSv2 only)
  --http-tokens required                  a token-less GET to 169.254.169.254 -> 401
terminate-instances web-2                 web-2: running -> shutting-down
(seconds later)                           web-2: terminated; vol-e093... (web-2-root)
                                          deleted because DeleteOnTermination=true
describe-volumes tag web-2-root           (nothing) -> answers/web2-root.txt = deleted
start-instances web-2                     real AWS: IncorrectInstanceState. Terminated
                                          is final. There is no undo.
```

What if Ravi had stored the shop's uploaded photos only on web-2's root disk?
Terminate deletes that disk with the server, and the photos are gone for
good. Data that must outlive a server goes on a separate EBS volume with
`DeleteOnTermination=false`, or better, in S3 (next lesson).

## Learn

### 1. What an instance is made of

When you run `aws ec2 run-instances`, you choose:

1. **AMI**: the disk image to boot (OS and software). Region-specific: the
   same Amazon Linux release has a different AMI id in every region.
2. **Instance type**: CPU, memory, network, and whether it has local disks.
3. **Network**: a subnet (and so one AZ), one or more security groups, and
   whether to give it a public IPv4.
4. **Key pair** (optional): for SSH.
5. **User data** (optional): a boot script.
6. **IAM instance profile** (optional, lesson 06): the role the server's code
   uses, served through the metadata service.
7. **Storage**: the root EBS volume from the AMI, plus extra volumes.
8. **Tags**: labels you search, bill and automate by.

| Thing | AWS | Azure | GCP |
|---|---|---|---|
| virtual server | EC2 instance | Virtual Machine | Compute Engine VM instance |
| disk image | AMI | Managed image / Marketplace image | Image (image family) |
| size | instance type `t3.micro` | VM size `Standard_B1s` | machine type `e2-micro` |
| boot script | user data (cloud-init) | Custom data (cloud-init) | startup-script metadata |
| metadata endpoint | IMDS `169.254.169.254` | IMDS `169.254.169.254` (needs `Metadata: true` header) | `metadata.google.internal` (needs `Metadata-Flavor: Google`) |
| discount for interruptible | Spot | Spot VMs | Spot VMs |
| discount for commitment | Savings Plans / Reserved Instances | Reservations / Savings plan | Committed use discounts |

### 2. Finding the right AMI

AMI ids change every time a new OS build comes out, so never hard-code one.
AWS publishes the latest ids as public **SSM parameters**:

```
$ AMI=$(aws ssm get-parameter --name /aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-x86_64 --query Parameter.Value --output text); echo $AMI
ami-0717b6e82876e98bf
$ aws ec2 describe-images --image-ids $AMI --query "Images[0].[Name,Architecture,RootDeviceType,RootDeviceName]" --output text
al2023-ami-2023.12.20261204.0-kernel-6.18-x86_64	x86_64	ebs	/dev/xvda
```

`RootDeviceType ebs` means the server boots from an EBS network disk.
Architecture matters: an `x86_64` AMI cannot boot on a Graviton (`arm64`)
type like `t4g.micro`, and the other way round.

### 3. Instance types: reading the name

`m7i.large` reads as: **family** `m` (general purpose), **generation** `7`,
**options** `i` (Intel; `g` = Graviton ARM, `a` = AMD, `d` = local NVMe disk,
`n` = more network), **size** `large`. Sizes double each step: `large` (2
vCPU) -> `xlarge` (4) -> `2xlarge` (8) ...

| Family | Meant for | Memory per vCPU |
|---|---|---|
| `t` (t3, t4g) | burstable: small web apps, dev boxes | varies |
| `m` | general purpose: most backends | 4 GiB |
| `c` | compute heavy: encoding, batch CPU | 2 GiB |
| `r` | memory heavy: caches, in-memory DBs | 8 GiB |
| `g`, `p` | GPUs: ML inference/training, graphics | varies |

Real output from the lab's fake AWS (it carries the real type catalogue):

```
$ aws ec2 describe-instance-types --instance-types t3.micro t3.small m7i.large c7i.large r7i.large --query "InstanceTypes[].[InstanceType,VCpuInfo.DefaultVCpus,MemoryInfo.SizeInMiB,BurstablePerformanceSupported]" --output table
--------------------------------------
|        DescribeInstanceTypes       |
+-----------+----+---------+---------+
|  c7i.large|  2 |  4096   |  False  |
|  m7i.large|  2 |  8192   |  False  |
|  r7i.large|  2 |  16384  |  False  |
|  t3.micro |  2 |  1024   |  True   |
|  t3.small |  2 |  2048   |  True   |
+-----------+----+---------+---------+
```

Same 2 vCPUs, memory 4 / 8 / 16 GiB: that is the c / m / r pattern.

A **vCPU** is one hardware thread, not a full core: on Intel and AMD types, 2
vCPUs are one physical core with hyper-threading. On Graviton, 1 vCPU is 1 core.

**Burstable (t) types and CPU credits.** A `t3.micro` may use only 10% of each
vCPU all the time (its **baseline**). It earns **12 CPU credits per hour**;
one credit = one vCPU at 100% for one minute. Quiet hours save credits (up to
a cap), busy minutes spend them. When credits run out, a t3 in `standard` mode
is slowed to the baseline; in `unlimited` mode (the t3 default) it keeps
bursting and you pay extra for the surplus. Great for a dev box or a small
site; a bad fit for a server that is busy all day: pick `m` or `c` for that.

### 4. Key pairs and SSH

1. `create-key-pair` makes a key pair, stores the **public** half in AWS and
   returns the **private** half once:
   ```
   $ aws ec2 create-key-pair --key-name shop-key --query KeyMaterial --output text > /lab/shop-key.pem
   $ chmod 600 /lab/shop-key.pem
   $ head -c 70 /lab/shop-key.pem; echo
   -----BEGIN RSA PRIVATE KEY-----
   MIIEpAIBAAKCAQEAwyW+S2rc+OD9p9ADvLGcrI
   ```
2. At launch AWS puts the public key into `~/.ssh/authorized_keys` of the
   default user (`ec2-user` on Amazon Linux, `ubuntu` on Ubuntu).
3. On a real server: `ssh -i shop-key.pem ec2-user@<ip>`. Without `chmod
   600`, ssh refuses: "UNPROTECTED PRIVATE KEY FILE!".
4. Modern practice: give servers **no** SSH port at all and use **Session
   Manager** (an agent on the server plus IAM) for a shell. Then no key file
   can leak and no port 22 is open.

### 5. Launch, worked example

```
$ aws ec2 run-instances --image-id $AMI --instance-type t3.micro --key-name shop-key --subnet-id $SUB --security-group-ids $SG --user-data file:///lab/user-data.sh --tag-specifications "ResourceType=instance,Tags=[{Key=Name,Value=web-1},{Key=app,Value=shop},{Key=env,Value=dev}]" --query "Instances[0].[InstanceId,State.Name,PrivateIpAddress,Placement.AvailabilityZone]" --output text
i-279bf82266db82bfe	pending	10.0.11.5	ap-south-1a
```

1. The AZ comes from the subnet: `shop-app-a` is in `ap-south-1a`.
2. The private IP is picked from the subnet's range (`10.0.11.0/24`; AWS
   keeps `.0`-`.3` and `.255` for itself).
3. `file://` makes the CLI read the script and base64-encode it for you.
4. `--tag-specifications` tags at launch. Tag at launch, not afterwards, so
   no untagged server ever exists (cost reports and IAM conditions use tags).

Find it later **by tag**, never by remembering the id:

```
$ aws ec2 describe-instances --filters Name=tag:Name,Values=web-1 --query "Reservations[].Instances[].[InstanceId,State.Name,InstanceType,PrivateIpAddress,PublicIpAddress]" --output table
---------------------------------------------------------------------
|                         DescribeInstances                         |
+----------------------+----------+-----------+------------+--------+
|  i-279bf82266db82bfe |  running |  t3.micro |  10.0.11.5 |  None  |
+----------------------+----------+-----------+------------+--------+
```

`PublicIpAddress None`: it is in a private subnet, as an app server should be.
Note `Reservations[].Instances[]`: one `run-instances` call is one
"reservation" that can hold several instances, so instances are nested one
level deep.

### 6. User data and cloud-init

User data is a script (or cloud-config YAML) that **cloud-init** runs **once,
as root, on the first boot**. Read it back (it is stored base64-encoded):

```
$ aws ec2 describe-instance-attribute --instance-id $ID --attribute userData --query UserData.Value --output text | base64 -d
#!/bin/bash
# cloud-init runs this ONCE, as root, on the instance's first boot.
mkdir -p /srv/shop
echo "shop web-1 OK" > /srv/shop/index.html
cd /srv/shop && nohup python3 -m http.server 8080 > /var/log/shop.log 2>&1 &
```

On a real server the output lands in `/var/log/cloud-init-output.log`, the
first place to look when "my user data did nothing". Limits: 16 KB, and it is
**not secret** (anyone allowed to describe the instance can read it, and so can
any process on the server via IMDS), so never put passwords in it.

**Honest note:** in the lab's fake AWS, instances never boot. The state says
`running` and you can read the user data back, but no script runs, no port
8080 opens and there is no SSH. Everything you do here is the API side,
which is exactly what Terraform and the console do too.

### 7. Stop, resize, start

```
$ aws ec2 stop-instances --instance-ids $ID
{
    "StoppingInstances": [
        {
            "InstanceId": "i-279bf82266db82bfe",
            "CurrentState": {
                "Code": 64,
                "Name": "stopping"
            },
            "PreviousState": {
                "Code": 16,
                "Name": "running"
            }
        }
    ]
}
$ aws ec2 wait instance-stopped --instance-ids $ID
$ aws ec2 modify-instance-attribute --instance-id $ID --instance-type "{\"Value\": \"t3.small\"}"
$ aws ec2 start-instances --instance-ids $ID --query "StartingInstances[0].[PreviousState.Name,CurrentState.Name]" --output text
stopped	pending
$ aws ec2 describe-instances --instance-ids $ID --query "Reservations[].Instances[].[State.Name,InstanceType,PrivateIpAddress]" --output text
running	t3.small	10.0.11.5
```

1. `aws ec2 wait instance-stopped` polls until the state is `stopped` (real
   AWS: 30-60 s). Scripts must wait; the next call fails otherwise.
2. Real AWS refuses `modify-instance-attribute --instance-type` while the
   instance is running (`IncorrectInstanceState`). The fake AWS lets it pass,
   so follow the real order: stop, change, start.
3. Same private IP, same id, same root volume. The auto-assigned public IP
   (if it had one) would be new: use an **Elastic IP** if the address must
   not change, or better, put the server behind a load balancer (lesson 12).
4. Reboot (`reboot-instances`) is different from stop/start: same host, RAM
   cleared, instance store kept, public IP kept.

### 8. The metadata service and IMDSv2

Every instance can call `http://169.254.169.254/latest/meta-data/` to learn
about itself (`instance-id`, `local-ipv4`, `placement/availability-zone`) and
to get the **temporary credentials** of its IAM role at
`.../iam/security-credentials/<role>`. That last part is why it matters.

- **IMDSv1**: a plain GET works. If an attacker finds an SSRF bug (a feature
  that fetches any URL the user gives, like "import image from URL"), they
  ask the server to fetch the credentials URL and steal the role's keys. This
  is how the 2019 Capital One breach worked.
- **IMDSv2**: first a **PUT** to get a session token, then a GET with that
  token in a header. SSRF bugs usually can only make GETs and cannot set
  headers, and the PUT response has a hop limit of 1, so it does not leave
  the instance (or, with the default, reach a container behind a bridge).

On a real instance with IMDSv2 required, the two calls are:

```
TOKEN=$(curl -s -X PUT http://169.254.169.254/latest/api/token -H "X-aws-ec2-metadata-token-ttl-seconds: 21600")
curl -s -H "X-aws-ec2-metadata-token: $TOKEN" http://169.254.169.254/latest/meta-data/instance-id
```

and a GET without the token gets `401 Unauthorized`. Require it:

```
$ aws ec2 modify-instance-metadata-options --instance-id $ID --http-tokens required --http-endpoint enabled
{
    "InstanceId": "i-279bf82266db82bfe",
    "InstanceMetadataOptions": {
        "State": "applied",
        "HttpTokens": "required",
        "HttpPutResponseHopLimit": 1,
        "HttpEndpoint": "enabled"
    }
}
```

New AWS accounts can set IMDSv2 as the account default, and Amazon Linux 2023
AMIs ask for it. Containers on the instance that need the role (Docker
bridge networking) need `HttpPutResponseHopLimit` 2.

### 9. Terminate and what happens to disks

```
$ aws ec2 describe-instances --instance-ids $ID2 --query "Reservations[].Instances[].BlockDeviceMappings[].[DeviceName,Ebs.VolumeId,Ebs.DeleteOnTermination]" --output text
/dev/sda1	vol-e0933c7415daa0e0d	True
$ aws ec2 terminate-instances --instance-ids $ID2 --query "TerminatingInstances[0].[PreviousState.Name,CurrentState.Name]" --output text
running	shutting-down
$ aws ec2 describe-volumes --filters Name=tag:Name,Values=web-2-root --query "Volumes[].VolumeId" --output text
$ aws ec2 describe-instances --instance-ids $ID2 --query "Reservations[].Instances[].State.Name" --output text
terminated
```

1. Root volumes from an AMI default to `DeleteOnTermination=true`: gone.
2. Extra volumes you attach later default to `false`: they stay (and keep
   billing) until you delete them. Orphaned volumes are a classic cost leak.
3. Protect important servers with `--disable-api-termination`
   (termination protection).
4. Fake-AWS quirk: it even lets `start-instances` run on a terminated
   instance. Real AWS answers `IncorrectInstanceState`: terminated is final.
   (The fake AWS also names the root device `/dev/sda1`; a real AL2023
   instance uses `/dev/xvda`.)

### 10. Paying for it

1. **On-demand**: per second (Linux, 60 s minimum), no commitment. About
   $0.0112/hour for `t3.micro` in `ap-south-1` (Dec 2026, read from a price
   tracker; always check the AWS EC2 pricing page and the Pricing Calculator).
   A month of 730 hours is about $8.
2. **Savings Plans / Reserved Instances**: you commit to spend (for example
   $5/hour of compute) or to an instance type for 1 or 3 years and get up to
   about 70% off. For servers that run 24x7.
3. **Spot**: spare capacity at up to about 90% off, but AWS can take it back
   with a **2-minute warning**. For batch jobs, CI runners, stateless workers
   in an Auto Scaling group. Never for the only copy of your database.
4. Also billed: EBS volumes (even while stopped), public IPv4 addresses
   (about $0.005/hour each since 2024), data transfer out to the internet.

## Do it
Open the lab: create `shop-key` and protect the private key, launch `web-1`
from the latest Amazon Linux 2023 AMI with user data and tags, read its IP
with a `--query`, resize it properly with stop/modify/start, require IMDSv2,
terminate the old `web-2` and see what happened to its disk, and answer three
pricing and lifecycle questions.

## Check yourself
Take the quiz: stop vs terminate, what survives a stop, reading instance type
names, burstable credits, user data timing, IMDSv2, and choosing a pricing
model.

## Interview angle
Expect "what is the difference between stopping and terminating an instance?",
"how would you run a setup script on boot?", "what is IMDSv2 and why
enforce it?" and "how do you cut the EC2 bill?". Strong answers name what is
kept and what is lost (EBS, private IP vs RAM, instance store, public IP),
mention cloud-init logs for debugging, connect IMDSv2 to SSRF and stolen role
credentials, and match pricing to workload (on-demand for unknown, Savings
Plans for steady, Spot for interruptible).
