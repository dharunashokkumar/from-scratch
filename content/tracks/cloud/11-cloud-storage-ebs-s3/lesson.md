---
id: cloud-storage-ebs-s3
title: "Storage: EBS disks, S3 buckets (and where EFS fits)"
track: cloud
level: 1
minutes: 50
prerequisites: [cloud-ec2, cloud-regions-azs]
skills: [ebs-volumes, ebs-snapshots, s3-buckets, s3-versioning, s3-lifecycle, s3-block-public-access, s3-presigned-urls, storage-types]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A server you can throw away (last lesson) is only safe if the data lives
somewhere else. In AWS that "somewhere" is mostly two services: **EBS**, a
network disk you attach to one server (Postgres's data directory), and **S3**,
a huge key-value store for files reached over HTTPS (product photos, price
lists, logs, backups, Terraform state). Picking the wrong one is a classic
design mistake, a public S3 bucket is a classic security headline, and a
missing lifecycle rule is a classic surprise on the bill. Interviews ask
"block vs object vs file storage?", "how do you move an EBS volume to another
AZ?", "how do you share a private file for 15 minutes?" and "how do you keep
log storage cheap?". You will answer all four by doing them.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of how a family in Pune keeps its things.

- The **bank locker** at the Aundh branch: a private box inside **one
  branch**. Only one key-holder uses it at a time. You can keep anything
  inside and arrange it how you like. If you move to Kothrud, the locker does
  not move with you: you take a **photocopy of everything to the head office**
  and open a new locker in the Kothrud branch filled from that copy.
- A **courier company's warehouse** for the whole city: you hand over a parcel
  with a label ("config/prices.txt"), they store it, and anyone with the
  right permission asks for it by label. You never see shelves; the label is
  everything. You cannot open the parcel and edit one page: you send a whole
  new parcel with the same label.
- The **shared almirah in the staff room**: many people open it at the same
  time and see the same folders.

The words, mapped to the picture:

- block storage = the bank locker (a raw disk: the OS puts a filesystem on it, one server uses it)
- EBS volume = one locker in one branch (lives in ONE availability zone)
- attach = handing the locker key to one server (it shows up as `/dev/nvme1n1`)
- snapshot = the photocopy at the head office (a point-in-time copy, stored regionally, used to make new volumes anywhere in the region)
- volume type (gp3, io2, st1) = the size and speed class of the locker
- object storage = the courier warehouse (store whole objects by key over HTTPS)
- S3 bucket = one warehouse account with a globally unique name (`shop-assets-123456789012`)
- key = the label on the parcel (`config/prices.txt`; the `/` is just part of the label, there are no real folders)
- object = the parcel: bytes + metadata (size, content type, version id)
- versioning = keep every old parcel that had the same label (overwrite and delete become undoable)
- delete marker = a "returned to sender" sticker on top: the label looks empty, old parcels are still inside
- storage class = front shelf, back godown, cold store (price per GB vs how fast and how cheap to get back)
- lifecycle rule = the warehouse's standing order ("after 30 days move to the back godown, after 365 days throw it away")
- Block Public Access = the warehouse rule "never hand parcels to strangers, whatever the owner's note says"
- bucket policy = the owner's written note on who may collect what (lesson 05 style JSON)
- presigned URL = a signed gate pass for one parcel with an expiry time (anyone holding it can collect until it expires)
- file storage (EFS) = the shared almirah (an NFS share many servers mount at once)
- durability = how unlikely the warehouse is to LOSE your parcel; availability = how often the counter is OPEN

The storage you will meet:

```
kind      AWS / Azure / GCP                       how you reach it          lives in       shared?
block     EBS / Managed Disk / Persistent Disk    attach, then mount a fs   ONE AZ         1 server (mostly)
object    S3 / Blob Storage / Cloud Storage (GCS) HTTPS API (PUT/GET)       a REGION       anyone allowed
file      EFS / Azure Files / Filestore           NFS (SMB on Azure) mount  region / AZ    many servers

EBS type  what it is                    good for                          note
gp3       general SSD                   boot disks, most databases        3000 IOPS + 125 MiB/s base, buy more
io2       provisioned-IOPS SSD          big busy databases                pay per IOPS, 99.999% durable
st1       throughput HDD                big sequential reads: logs, Kafka cannot be a boot disk
sc1       cold HDD                      rarely read bulk data             cheapest, slowest
gp2       old general SSD               (legacy)                          IOPS tied to size: 3 per GiB

S3 class              retrieve           min days billed   use for
STANDARD              ms                 none              hot files, website assets
INTELLIGENT_TIERING   ms (auto moves)    none              unknown access patterns
STANDARD_IA           ms + per-GB fee    30                read monthly: older logs, backups
ONEZONE_IA            ms + per-GB fee    30                re-creatable copies (one AZ only)
GLACIER_IR            ms + bigger fee    90                archives read a few times a year
GLACIER (Flexible)    minutes-hours      90                archives
DEEP_ARCHIVE          up to 12-48 hours  180               compliance, "keep 7 years"
```

🎬 **What the lab does, step by step.**

```
command                                     state after it
------------------------------------------  ----------------------------------------------
create-volume gp3 20 GiB ap-south-1a        vol-2706... "shop-data": available, 1a, gp3,
                                            3000 IOPS, empty (no filesystem yet)
create-snapshot shop-data                   snap-64bc... "shop-data-snap-1": completed,
                                            20 GiB, copy of vol-2706... at this moment
(question) attach shop-data to a 1b server  NO: volume and server must be in the same AZ
create-volume --snapshot-id ... 1b          (how you WOULD move it) vol-b968... in 1b,
                                            same 20 GiB of data
create-bucket shop-assets-123456789012      bucket in ap-south-1, empty, versioning off
put-bucket-versioning Enabled               versioning: Enabled (can never go back to
                                            "off", only to Suspended)
cp prices-v1.txt -> config/prices.txt       key config/prices.txt: v ca73... (latest, 37 B)
cp prices-v2.txt -> config/prices.txt       key config/prices.txt: v 1760... (latest, 52 B)
                                                                   v ca73... (old, 37 B)
list-object-versions                        2 versions -> answers/versions.txt = 2
put-public-access-block (all 4 true)        public ACLs blocked+ignored, public policies
                                            refused, public access restricted
put-bucket-lifecycle-configuration          rule logs-ia-then-expire on prefix logs/:
                                            day 30 -> STANDARD_IA, day 365 -> deleted
cp app-2026-12-21.log -> logs/...           logs/app-2026-12-21.log, STANDARD today
   day 30 (in real AWS)                     same object, now STANDARD_IA (cheaper/GB)
   day 365 (in real AWS)                    expired: becomes a noncurrent version
                                            (bucket is versioned), current view empty
presign config/prices.txt --expires-in 900  URL with X-Amz-Expires=900, signed with
                                            your keys; works for anyone for 15 min
   minute 16                                same URL -> 403 AccessDenied "Request has
                                            expired" (real AWS)
presign (no --expires-in)                   X-Amz-Expires=3600 -> default is 1 hour
```

What if versioning were off when the app overwrote `config/prices.txt` with an
empty file by mistake? The old prices would be gone for good: with versioning
on, Ravi just reads or restores version `ca73...`.

## Learn

### 1. Block, object, file: pick by how the data is used

1. **Block (EBS)**: the server sees a raw disk. It formats it (`mkfs.ext4`)
   and mounts it. Fast, low latency, random reads and writes of small blocks:
   exactly what a database needs. One server at a time (io2 Multi-Attach is a
   rare exception), and only in its own AZ.
2. **Object (S3)**: you `PUT` a whole object and `GET` it back over HTTPS.
   No mounting, no partial edits, practically unlimited size, reachable from
   anywhere you allow. Great for files, backups, logs, static website assets,
   data lakes.
3. **File (EFS)**: a shared filesystem (NFS) many servers mount at once,
   across AZs. Used for shared uploads in legacy apps or content that many
   servers must see as files. More expensive per GB than S3.

Rule of thumb for Ravi's shop: Postgres data on EBS (or let RDS manage it,
lesson 13), product images and price lists in S3, nothing on EFS until an
app truly needs a shared POSIX filesystem.

### 2. EBS volumes, worked example

```
$ aws ec2 create-volume --availability-zone ap-south-1a --size 20 --volume-type gp3 --tag-specifications "ResourceType=volume,Tags=[{Key=Name,Value=shop-data}]" --query "[VolumeId,Size,VolumeType,Iops,Throughput,AvailabilityZone,State]" --output text
vol-27068388bd6deb3f4	20	gp3	3000	None	ap-south-1a	available
```

1. `--availability-zone` is required: a volume exists in one AZ only. It is
   replicated inside that AZ (so one failed hard disk does not lose data), but
   if the whole AZ goes down, the volume is unreachable until it comes back.
2. `gp3` gives a baseline of 3000 IOPS and 125 MiB/s whatever the size, and
   you can pay for more of each separately. (The fake AWS prints `Throughput
   None` when you do not pass `--throughput`; real AWS shows 125.)
3. `available` = not attached. Attach it to a server in the same AZ with
   `aws ec2 attach-volume --volume-id ... --instance-id ... --device /dev/sdf`,
   then on the server: `lsblk`, `sudo mkfs -t ext4 /dev/nvme1n1`,
   `sudo mount /dev/nvme1n1 /data`, and an `/etc/fstab` line with `nofail`.
4. You can grow a volume or change its type live (`modify-volume`), then grow
   the filesystem (`growpart`, `resize2fs`). You can never shrink one.
5. Encryption: tick it at creation (or turn on "encrypt by default" for the
   account). An unencrypted volume cannot be encrypted in place; you go via a
   snapshot copy.

**Honest note:** the fake AWS lets you attach a 1b volume to a 1a instance
without complaint. Real AWS refuses: volume and instance must share an AZ.

### 3. Snapshots: backups and moving between AZs

```
$ aws ec2 create-snapshot --volume-id $VOL --description "shop-data before upgrade" --tag-specifications "ResourceType=snapshot,Tags=[{Key=Name,Value=shop-data-snap-1}]" --query "[SnapshotId,VolumeId,VolumeSize,State]" --output text
snap-64bc1e44aaa9f68ba	vol-27068388bd6deb3f4	20	completed
$ aws ec2 create-volume --availability-zone ap-south-1b --snapshot-id $SNAP --volume-type gp3 --tag-specifications "ResourceType=volume,Tags=[{Key=Name,Value=shop-data-1b}]" --query "[VolumeId,Size,AvailabilityZone,SnapshotId]" --output text
vol-b96884033dac54c20	20	ap-south-1b	snap-64bc1e44aaa9f68ba
```

1. A snapshot is **point-in-time**: what was on the disk when you started it.
   For a database, flush or freeze first (or snapshot a replica), otherwise
   you get a "crash-consistent" copy, like pulling the power plug.
2. Snapshots are **incremental**: the first copies all used blocks, the next
   only blocks that changed. Deleting an old one never breaks a newer one.
3. They are stored regionally (on S3 behind the scenes, not in your buckets),
   so they survive an AZ failure and can create volumes in **any AZ** of the
   region, or be copied to another region (`copy-snapshot`) for disaster
   recovery.
4. Real AWS shows `pending` for minutes before `completed`; the fake AWS is
   done instantly.
5. Automate it: **Amazon Data Lifecycle Manager** or **AWS Backup** with a
   schedule and retention, instead of a hand-made cron.

### 4. S3 buckets and keys

```
$ aws s3api create-bucket --bucket $B --create-bucket-configuration LocationConstraint=ap-south-1
{
    "Location": "/shop-assets-123456789012"
}
```

1. Bucket names are **globally unique** across all AWS accounts, 3-63
   characters, lowercase. Adding the account id (`-123456789012`) is a common
   trick to avoid clashes. Outside `us-east-1` you must pass
   `LocationConstraint` for the region.
2. A bucket lives in one region and stores data across at least three AZs
   (except One Zone classes).
3. An object is addressed by **bucket + key**. Keys can contain `/`, and the
   console and `aws s3 ls` show them like folders, but S3 is flat:

   ```
   $ aws s3 ls s3://$B/
                              PRE config/
   $ aws s3 ls s3://$B/config/
   2026-12-21 15:36:38         52 prices.txt
   ```

   `PRE` means "common prefix", not a directory. "Renaming a folder" means
   copying every object to a new key and deleting the old ones.
4. `aws s3 ...` are friendly high-level commands (`cp`, `ls`, `sync`, `rm`,
   `presign`). `aws s3api ...` are the raw API calls, one per S3 operation,
   with every option.
5. Durability: S3 Standard is designed for 99.999999999% (11 nines) durability
   (store 10 million objects, expect to lose one every 10,000 years) and
   99.99% availability (the counter may be closed a few minutes a month).
   Durability = not lost; availability = reachable right now.

### 5. Versioning

```
$ aws s3api list-object-versions --bucket $B --prefix config/prices.txt --query "Versions[].[Key,VersionId,IsLatest,Size]" --output table
------------------------------------------------------------------------------
|                             ListObjectVersions                             |
+--------------------+----------------------------------------+--------+-----+
|  config/prices.txt |  176093db-6a4f-4572-be51-bbceadf5e815  |  True  |  52 |
|  config/prices.txt |  ca739283-a54c-407f-8f37-b409e00001ca  |  False |  37 |
+--------------------+----------------------------------------+--------+-----+
$ aws s3api get-object --bucket $B --key config/prices.txt --version-id $OLD /tmp/old.txt --query VersionId --output text; cat /tmp/old.txt
ca739283-a54c-407f-8f37-b409e00001ca
masala-chai-mug 499
steel-tiffin 349
```

A plain delete in a versioned bucket only adds a **delete marker**:

```
$ aws s3 rm s3://$B/config/prices.txt
delete: s3://shop-assets-123456789012/config/prices.txt
$ aws s3 ls s3://$B/config/
$ aws s3api list-object-versions --bucket $B --prefix config/prices.txt --query "{Versions: Versions[].[VersionId,IsLatest], DeleteMarkers: DeleteMarkers[].[VersionId,IsLatest]}" --output json
{
    "Versions": [
        [
            "176093db-6a4f-4572-be51-bbceadf5e815",
            false
        ],
        [
            "ca739283-a54c-407f-8f37-b409e00001ca",
            false
        ]
    ],
    "DeleteMarkers": [
        [
            "07879f68-3159-4a64-82ed-b63e80410aa3",
            true
        ]
    ]
}
```

Undo the delete by deleting the marker (`aws s3api delete-object --key
config/prices.txt --version-id <marker id>`), and the file is back. Every
version is billed as a full object, so pair versioning with a lifecycle rule
that removes old versions (`NoncurrentVersionExpiration`).

### 6. Lifecycle rules

```
$ aws s3api get-bucket-lifecycle-configuration --bucket $B --query "Rules[0]"
{
    "Expiration": {
        "Days": 365
    },
    "ID": "logs-ia-then-expire",
    "Filter": {
        "Prefix": "logs/"
    },
    "Status": "Enabled",
    "Transitions": [
        {
            "Days": 30,
            "StorageClass": "STANDARD_IA"
        }
    ]
}
```

1. The filter picks objects (by prefix and/or tags).
2. Transitions move them to cheaper classes after N days since creation.
   STANDARD_IA needs at least 30 days in Standard first.
3. Expiration deletes them (in a versioned bucket it adds a delete marker; add
   `NoncurrentVersionExpiration` to really remove old versions).
4. S3 runs lifecycle once a day, in the background. The fake AWS stores the
   rule but never moves or deletes anything, so `list-objects-v2` still shows
   `STANDARD` for your log.

### 7. Block Public Access and bucket policies

1. Four switches: `BlockPublicAcls` and `IgnorePublicAcls` (stop and ignore
   ACLs that grant access to everyone), `BlockPublicPolicy` (refuse a bucket
   policy that would make the bucket public), `RestrictPublicBuckets` (even
   if such a policy exists, only AWS principals in the account can use it).
2. New buckets have all four on, and so should yours. Turn them on at the
   account level too.
3. A **bucket policy** is a resource policy (lesson 05): JSON with
   `Principal`, `Action` (`s3:GetObject`), `Resource`
   (`arn:aws:s3:::shop-assets-123456789012/*`). It is how you let a role in
   another account read the bucket, or let CloudFront read it.
4. To serve public images, do not open the bucket: put **CloudFront** in front
   with Origin Access Control and keep the bucket private.

**Honest note:** the fake AWS stores the Block Public Access settings but does
not enforce them or check signatures. A public bucket policy is accepted, and
an expired presigned URL still downloads. Real S3 rejects the first with
`AccessDenied` and the second with `Request has expired`.

### 8. Presigned URLs

```
$ aws s3 presign s3://$B/config/prices.txt --expires-in 900
http://localhost:4566/shop-assets-123456789012/config/prices.txt?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Credential=test%2F20261221%2Fap-south-1%2Fs3%2Faws4_request&X-Amz-Date=20261221T153646Z&X-Amz-Expires=900&X-Amz-SignedHeaders=host&X-Amz-Signature=0e107efca64eb0a6238a2a5b248d335072cffba5b62f77911d75002b307349ed
$ aws s3 presign s3://$B/config/prices.txt | grep -o "X-Amz-Expires=[0-9]*"
X-Amz-Expires=3600
```

1. The URL carries who signed it (`X-Amz-Credential`), when
   (`X-Amz-Date`), for how long (`X-Amz-Expires`, seconds) and a signature.
   S3 checks the signature with the signer's key and refuses after the expiry.
2. Default is 3600 s (1 hour); maximum is 7 days with IAM user keys, and
   never longer than the session if signed with temporary role credentials.
3. It grants exactly what the signer may do, nothing more. If the signer loses
   `s3:GetObject`, the URL stops working too.
4. Anyone who has the URL can use it until it expires: treat it like a
   password, keep the expiry short.
5. Real AWS prints a virtual-hosted URL
   (`https://shop-assets-123456789012.s3.ap-south-1.amazonaws.com/config/prices.txt?...`);
   the lab's fake AWS prints a path-style `localhost:4566` URL.
6. Apps generate them with the SDK (for example to let a browser upload a
   photo straight to S3 with a presigned PUT).

### 9. Costs to keep in mind

EBS bills per provisioned GiB per month whether you use it or not, even while
the server is stopped. S3 bills per GB stored per month (by class), per
request, and for data transfer **out** to the internet. Snapshots bill for
the changed blocks they hold. Check the S3 and EBS pricing pages for
`ap-south-1`; lesson 19 builds a cost estimate.

## Do it
Open the lab: create a gp3 volume and snapshot it, reason about moving it to
another AZ, create `shop-assets-123456789012` with versioning, upload two
versions of a price list and count them, block public access, add a
30-day/365-day lifecycle rule for logs, and hand a supplier a 15-minute
presigned URL.

## Check yourself
Take the quiz: block vs object vs file, EBS AZ scope and snapshots, S3 keys
and prefixes, versioning and delete markers, storage classes, Block Public
Access, presigned URL expiry, and durability vs availability.

## Interview angle
Expect a design question ("where do you store user uploads?" answer: S3,
private, presigned upload, CloudFront for reads) and a recovery question
("someone deleted a file in S3" answer: versioning plus delete marker; "the
AZ with our EBS volume is down" answer: restore from a snapshot in another
AZ). Security interviews love "how do you make sure no bucket is ever
public?" (Block Public Access at the account level, SCPs, AWS Config rules).
Mention cost: lifecycle to IA and Glacier, expire old versions, delete
unattached volumes.
