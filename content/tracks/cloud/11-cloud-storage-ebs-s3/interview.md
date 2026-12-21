### Q: Explain block, object and file storage with an AWS example of each. When would you pick each one?
**Mode:** no-ai

- **Block (EBS)**: a raw network disk attached to one server in one AZ. The
  OS formats and mounts it. Low latency, small random I/O. Pick it for a
  self-managed database, a boot disk, anything that needs a real filesystem
  on one machine.
- **Object (S3)**: whole objects stored by key in a regional bucket, reached
  over an HTTPS API. Practically unlimited, 11 nines durable, cheap tiers,
  lifecycle rules, versioning. Pick it for uploads, images, backups, logs,
  data lakes, static assets, Terraform state.
- **File (EFS)**: an NFS filesystem many servers mount at once, across AZs.
  Pick it when several servers need the same files through normal file
  operations (legacy app with a shared upload folder, CMS content).

Azure: Managed Disks / Blob Storage / Azure Files. GCP: Persistent Disk /
Cloud Storage / Filestore.

**Follow-ups:**
- Can you mount S3 as a filesystem? (Tools like Mountpoint for Amazon S3 exist for read-heavy workloads, but S3 has no in-place edits or locks; do not run a database on it.)
- Why not put everything on EFS? (Cost per GB is much higher than S3, and latency is higher than EBS.)

### Q: An AZ in ap-south-1 is down and your self-managed Postgres's EBS volume was in it. What are your options, and what should you have done before?
**Mode:** no-ai

During the outage the volume is unreachable (not lost; EBS is replicated
inside the AZ). Options: wait for the AZ, or restore the latest **snapshot**
into a volume in another AZ, attach it to a new server there and accept the
data since that snapshot as lost (the RPO). Before: automated snapshots with
AWS Backup or Data Lifecycle Manager on a short schedule, copies to a second
region for disaster recovery, and ideally a streaming replica in another AZ, or
just **RDS Multi-AZ** (lesson 13), which keeps a synchronous standby in a
second AZ and fails over in about a minute.

**Follow-ups:**
- Why is a restored volume slow at first? (Blocks are loaded lazily from the snapshot on first read; pre-warm with `fio`/`dd` or enable Fast Snapshot Restore.)
- Is a snapshot of a running database safe? (Crash-consistent only. Use the DB's backup tools, freeze the filesystem, or snapshot a replica.)

### Q: Someone overwrote config/prices.txt in S3 with an empty file, then deleted it. How do you recover, and how do you prevent it next time?
**Mode:** no-ai

If versioning was on: `aws s3api list-object-versions --prefix
config/prices.txt` shows a delete marker on top, the empty version, and the
good version below. Delete the marker (delete-object with its version id), then
copy the good version over the top (`aws s3api copy-object --copy-source
bucket/key?versionId=<good>`), or read it with `get-object --version-id`. If
versioning was off, the data is gone unless there is a backup (AWS Backup, a
replicated bucket).

Prevention: versioning on every important bucket, plus a lifecycle rule
expiring noncurrent versions after N days so cost stays sane; MFA Delete or
**Object Lock** for data that must never be removed; least-privilege IAM so
the app role cannot `s3:DeleteObjectVersion`; Cross-Region Replication for
critical data.

**Follow-ups:**
- Can you turn versioning off later? (No, only Suspend it; existing versions stay.)
- What does Object Lock compliance mode do? (Nobody, not even root, can delete a locked version until the retention date.)

### Q: How do you let a supplier download one private file for 15 minutes, and let customers upload profile photos straight to S3 without going through your servers?
**Mode:** no-ai

Both with **presigned URLs**. For the supplier: the app (or I, with the CLI)
signs a GET for `config/prices.txt` with `--expires-in 900` and sends the
link. For uploads: the backend checks the user, then signs a PUT (or a
presigned POST with conditions on size and content type) for a key like
`uploads/<user-id>/<uuid>.jpg`, valid for a few minutes; the browser uploads
directly to S3. The bucket stays private with Block Public Access on. The URL
grants only what the signer may do and only until expiry. Afterwards a Lambda
or worker can scan and resize the image, and CloudFront with Origin Access
Control serves reads.

**Follow-ups:**
- A presigned URL stopped working after 30 minutes though you set 1 hour. Why? (It was signed with temporary role credentials that expired first.)
- How do you stop a URL that leaked? (Wait for expiry, or remove the signer's permission / rotate its credentials; you cannot revoke one URL.)

### Q: An AI assistant wrote this Terraform for the shop's assets bucket. Review it.
**Mode:** ai-pair

```hcl
resource "aws_s3_bucket" "assets" {
  bucket = "shop-assets"
  acl    = "public-read"
}

resource "aws_s3_bucket_public_access_block" "assets" {
  bucket                  = aws_s3_bucket.assets.id
  block_public_acls       = false
  block_public_policy     = false
  ignore_public_acls      = false
  restrict_public_buckets = false
}

resource "aws_s3_bucket_lifecycle_configuration" "logs" {
  bucket = aws_s3_bucket.assets.id
  rule {
    id     = "logs"
    status = "Enabled"
    filter { prefix = "logs/" }
    transition {
      days          = 7
      storage_class = "STANDARD_IA"
    }
  }
}
```

Problems, most serious first:
1. **Public bucket**: `acl = "public-read"` plus all four Block Public Access
   switches off makes every object, including `logs/` and `config/`,
   readable by the internet. Keep the bucket private, all four switches
   `true`, and serve images through CloudFront with Origin Access Control.
2. `acl` on `aws_s3_bucket` is deprecated in provider v4+, and new buckets
   have ACLs disabled (Object Ownership = BucketOwnerEnforced), so this would
   fail or need extra resources anyway. Do not use ACLs.
3. **Lifecycle transition after 7 days to STANDARD_IA is invalid**: S3 requires
   at least 30 days in Standard before IA, so the apply fails. Use 30, and add
   `expiration { days = 365 }` so logs do not pile up forever.
4. **No versioning**: add `aws_s3_bucket_versioning` with `status = "Enabled"`
   and a `noncurrent_version_expiration` in the lifecycle.
5. **Bucket name `shop-assets`** is almost surely taken (global namespace).
   Use `shop-assets-123456789012` or a random suffix.
6. Logs and public assets in one bucket mixes access needs. Separate buckets
   (or at least prefixes with different policies) are easier to secure.
7. Encryption: S3 encrypts with SSE-S3 by default since 2023; say explicitly
   if compliance needs SSE-KMS with a customer-managed key.

How I verify: `terraform plan` shows no ACL and all four BPA flags true;
after apply, `aws s3api get-public-access-block`, `get-bucket-versioning`,
`get-bucket-lifecycle-configuration`; an anonymous `curl` of an object URL
returns 403; IAM Access Analyzer for S3 reports no public bucket.

**Follow-ups:**
- The AI says "make the bucket public so the website can load images". Your alternative? (CloudFront + OAC, bucket policy allowing only the distribution; or presigned GET URLs for private images.)

### Q: An AI pair suggests using a big gp3 volume on each web server to store customer uploads, "because S3 is slow". Your response?
**Mode:** ai-pair

I would push back. Uploads on a web server's EBS volume live in one AZ and on
one server: the next server behind the load balancer cannot see them, an
Auto Scaling scale-in or terminate can delete them, and backups become
per-server. S3 latency is tens of milliseconds per request, fine for uploads
and downloads, and CloudFront caches reads at the edge. The right design is S3
(private, presigned PUT for upload, CloudFront for reads). If the app truly
needs a shared filesystem, EFS, not per-server EBS. I would verify with a
quick load test of presigned uploads and CloudFront reads, not by assumption.

**Follow-ups:**
- When IS a local EBS or instance-store disk right for app servers? (Scratch space, caches, temp files that can be rebuilt; never the only copy of user data.)
