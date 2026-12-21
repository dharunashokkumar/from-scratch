# Cloud track: authoring and lab conventions

The shared format is in docs/CONTRACT.md and the explanation style in
docs/STYLE-EXPLAIN.md. This file adds the Cloud-track rules. Builder Claude
Code: follow these when you add or edit a Cloud lesson.

## Who it is for
A learner who finished Linux, Networking and Docker and knows nothing about the
cloud. Goal: backend / DevOps / cloud / SRE interviews, not frontend.

## Lessons
- Folder `NN-<id>`, id starts with `cloud-`, order in `track.yaml`.
- Levels: 0 = lessons 01-04, 1 = 05-11, 2 = 12-19, 3 = 20-21.
- AWS is the main example. Where it helps, add a short table with the Azure and
  GCP names for the same thing (EC2 = Azure Virtual Machines = Compute Engine).
- Plain English, short sentences, picture first. Explain every new word the
  first time. No videos. The owner wants a massive, detailed library: no short notes.
- Every lesson has `## 💡 Understand it simply` right after `## Picture`
  (docs/STYLE-EXPLAIN.md): `🏠 **Real-life picture.**` with a term-to-picture
  list (`term = thing in the picture (what it does)`), an options table in a
  code block, `🎬 **What ... does, step by step.**` with a full command -> state
  trace in a code block (every round, including the one that stops), and a
  closing "What if ..." line.
- `## Learn` is detailed and step by step (roughly 900-1500 words): numbered
  `###` subsections, numbered walkthroughs, worked examples. CLI output shown in
  a lesson is copied from a real run in the lab env (the fake AWS), not invented.
  Say so where the fake AWS differs from real AWS (for example: it stores a
  security group rule but sends no real packets).
- Every lesson has `diagram.d2` (compiles with d2 0.7) embedded as
  `![diagram](diagram.d2)` under `## Picture`.
- Use the same story everywhere: Ravi's `shop` app (web tier + Postgres), Anu's
  `notes` API, region `ap-south-1` (Mumbai), account `123456789012`, VPC
  `10.0.0.0/16`, bucket `shop-assets-123456789012`. Concrete numbers beat "some value".
- Prices: say "about", give the region and the month you looked (for example
  "about $0.0104/hour for t3.micro in ap-south-1, Dec 2026"), and teach the
  learner to check the pricing page. Never invent exact current prices.

## Lab env: `docker:cloud-sim`
Built from `content/tracks/cloud/.lab-env/` (image `fromscratch/lab-cloud`).

| Part | What it is |
|---|---|
| Base | Ubuntu 24.04, root shell, workdir `/lab`, `--init`, unprivileged, no internet |
| Fake AWS | moto server on `http://localhost:4566`, started by the entrypoint. Account `123456789012`, region `ap-south-1`. Has a default VPC `172.31.0.0/16` with 3 default subnets (ap-south-1a/b/c). Works: S3, IAM, STS, EC2/VPC, ELBv2, Auto Scaling, RDS, Route 53, Lambda (create/config, **no invoke**), ECS, EKS, CloudWatch, Logs, DynamoDB, SQS, SNS. |
| AWS CLI v2 | Preconfigured by env vars (`AWS_ENDPOINT_URL`, test keys, region). Plain `aws ...` talks to the fake AWS. |
| Terraform 1.17 | Providers aws 6.75, local, random, null from an offline mirror (`/etc/terraformrc`). `terraform init` works offline. |
| policy-eval | `policy-eval --help`. Evaluates an IAM request the way AWS does (explicit deny > SCP > boundary > identity/resource allow > implicit deny). Reads JSON files or, with `--user/--role/--bucket`, the live policies from the fake AWS. Prints `ALLOW`, `IMPLICIT_DENY` or `EXPLICIT_DENY` then the reason. |
| Also | python3 (+ PyYAML), jq, curl, unzip, dig, nano, vim-tiny |

The fake AWS keeps state **in memory**: it lives as long as the lab container.
Steps are cumulative. If the platform restarts the container, run `setup` again.

What the fake AWS does NOT do (say so honestly in lessons when it matters):
it does not enforce IAM permissions on API calls (every call is allowed; use
`policy-eval` to reason about permissions), it sends no real network packets
(security groups, NACLs and routes are stored and checked as configuration),
instances do not boot (no SSH, user data does not run), Lambda functions cannot
be invoked, and nothing is billed.

### Terraform in labs
Every Terraform lab's setup writes `/lab/<project>/provider.tf`:
```hcl
provider "aws" {
  region = "ap-south-1"
  # Lab only: the fake AWS has no real login. Real projects drop these 4 lines.
  skip_credentials_validation = true
  skip_requesting_account_id  = true
  skip_metadata_api_check     = true
  s3_use_path_style           = true
}
```
The `AWS_ENDPOINT_URL` env var points the provider at the fake AWS. Use local
state (no remote backend). Always pass `-input=false` in solutions.

## Lab rules (lab.yaml)
- `env: docker:cloud-sim`. `kind: terminal` (most), `design` (rare), `break-fix` (lesson 20).
- `setup:` runs once as root with `bash -e` in `/lab`. It may create AWS
  resources with the CLI or Terraform and write files.
- `check:` runs as root with `bash -c` in `/lab`, 90 s timeout. Exit 0 = pass.
  Checks are **read-only**: they query the fake AWS (`aws ... --query ...
  --output text`), read files, run `policy-eval`, `terraform validate` or
  `terraform state list` / `terraform show -json`. A check never creates,
  changes or deletes anything. Checks never look at shell history.
- Look resources up by **name or tag**, never by a generated id (ids are random
  each run): `aws ec2 describe-vpcs --filters Name=tag:Name,Values=shop-vpc`.
- Every step has `prompt`, `hint`, `check`, `solution`. `solution` is the
  reference fix: shown after failed attempts and used by the test runner. It
  must work from the state the earlier solutions left.
- The check must FAIL before the solution and PASS after it. If it can pass
  early, mark `may_pass_early: true` (rare).
- Every check must still pass in the FINAL state, after all steps (the
  platform's `fromscratch lab --check` runs all checks once at the end). If a
  later step changes what an earlier check looks at, accept both states.
- Reasoning steps ("is this allowed?", "which subnet is public?") write a short
  answer to `/lab/answers/<name>.txt` and the check compares it, trimmed and
  case-insensitive. Mix these with doing steps; do not make a lab only of answer files.
- Break-fix labs also have `goal`, `hints` (list, revealed one at a time),
  `time_limit_minutes`, `rubric`, top-level `check` and `solution`.
- quiz `order` questions: `answer` is the list of option indices in the right order.

## Test
Every lab passes this loop in the lab env: setup -> check fails -> solution ->
check passes, and all checks pass again in the final state (break-fix: top
check fails after setup, passes after the solution). The reference runner lives
outside the repo (/mnt/project-files/cloud-verify/run_lab.py).
