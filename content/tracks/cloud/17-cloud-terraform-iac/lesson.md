---
id: cloud-terraform-iac
title: Terraform and infrastructure as code
track: cloud
level: 2
minutes: 60
prerequisites: [cloud-vpc-subnets, cloud-security-groups-nacls]
skills: [terraform, infrastructure-as-code, terraform-state, terraform-plan, terraform-modules, drift-detection]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Until now you built Ravi's network by typing `aws ec2 create-vpc`,
`create-subnet`, `authorize-security-group-ingress` one command at a time.
That works once. It fails the moment you need the same network again for a
`staging` copy, the moment a teammate asks "what exactly did you change last
Tuesday?", or the moment someone clicks a setting in the console and nobody
remembers. **Infrastructure as code (IaC)** fixes this: you describe the
infrastructure in text files, keep them in git, review them in pull requests
like any code, and a tool makes the cloud match the files. **Terraform** is the
most common IaC tool in job descriptions for DevOps, cloud and SRE roles, and
"walk me through `terraform plan`", "what is the state file?" and "what is
drift?" are standard interview questions.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi is building a house through a **contractor**.
He does not lay bricks himself. He hands the contractor an **architect's
drawing** (the `.tf` files): "two bedrooms, one kitchen, a gate facing the
road". The contractor keeps a **site register** (the state file): a notebook
that lists every room he has built for Ravi, with the room's real door number.
Before doing any work, the contractor walks the site, compares **drawing vs
register vs the real house**, and writes a **work order** (the plan): "+ build
bedroom 2, ~ repaint the gate, - demolish the old shed". Ravi reads the work
order and signs it (apply). Only then do the workers move. If a neighbour
secretly paints Ravi's gate red (drift), the next site walk notices and the
work order says "~ repaint gate back to the colour in the drawing".

- `.tf` files = the architect's drawing (what you WANT, written in HCL)
- Terraform = the contractor (reads the drawing, compares, does the work)
- provider = the contractor's specialist team for one company (the `aws` team knows the AWS API)
- resource = one room in the drawing (`aws_vpc.shop`, `aws_subnet.public["shop-public-a"]`)
- data source = a fact the contractor looks up but does not build ("which plots are free in this area?")
- variable = a blank in the drawing filled per customer ("CIDR = ____")
- local = a note the architect reuses on many pages ("all rooms get the label Project=shop")
- output = the summary card handed to Ravi at the end ("your VPC id is vpc-cc40...")
- state file (`terraform.tfstate`) = the site register (which real object belongs to which room)
- `terraform init` = hire the specialist teams (download/install providers)
- `terraform plan` = site walk + written work order (changes nothing)
- `terraform apply` = Ravi signs, workers build
- drift = the neighbour painted the gate (real world changed outside Terraform)
- module = a ready-made room design you reuse ("standard 2BHK" drawing used in many houses)
- remote state + lock = the register kept in the society office, with a "currently in use" token so two contractors never write in it at once

The symbols you will see in every plan:

```
symbol  word in plan                       meaning                                      risk
------  ---------------------------------  -------------------------------------------  ----------------
  +     will be created                    new real object                              low
  ~     will be updated in-place           same object, some settings change            low-medium
  -     will be destroyed                  real object deleted                          HIGH (data loss)
 -/+    must be replaced                   delete then create a new one (new id!)       HIGH (downtime)
 +/-    create replacement then destroy    new one first, old one after                 medium
 <=     will be read                       data source read during apply                none
(none)  No changes.                        drawing, register and real world all match   none
```

🎬 **What `terraform plan` / `apply` do, step by step.** Folder
`/lab/shop-infra` holds provider.tf, variables.tf (`vpc_cidr`, a map of two
subnets), main.tf (VPC `shop-vpc`, `aws_subnet.public` with `for_each`,
security group `shop-web-sg`) and outputs.tf. Ids are from one real run in the
lab.

```
event                                  state after it (terraform.tfstate | real AWS)
-------------------------------------  ------------------------------------------------------
terraform init                         .terraform/ has the aws provider; .terraform.lock.hcl
                                       written. tfstate: does not exist. AWS: no shop VPC.
terraform plan -out=shop.tfplan        refresh: nothing in state to refresh
                                       compare: 4 things in code, 0 in state
                                       plan: + aws_vpc.shop, + aws_subnet.public["shop-public-a"],
                                             + aws_subnet.public["shop-public-b"],
                                             + aws_security_group.web
                                       "Plan: 4 to add, 0 to change, 0 to destroy."
                                       tfstate: still does not exist. AWS: unchanged.
terraform apply shop.tfplan
   round 1: aws_vpc.shop               graph says subnets and SG need the VPC id first
            Creation complete          AWS: vpc-cc4004371be7fe7ee 10.0.0.0/16
                                       tfstate: resources = [aws_vpc.shop -> vpc-cc40...]
   round 2: subnets + SG in parallel   AWS: subnet-e8ac... 10.0.1.0/24 (1a),
            (all three only need          subnet-e760... 10.0.2.0/24 (1b), sg-5e83...
            the VPC id)                tfstate: 4 resources, serial 5, outputs vpc_id +
                                       subnet_ids saved
   round 3: nothing left to create     "Apply complete! Resources: 4 added, 0 changed,
                                       0 destroyed." apply stops.
terraform plan                         refresh: reads 4 real objects by id, all match
                                       "No changes. Your infrastructure matches the
                                       configuration."  tfstate unchanged.
Kumar: aws ec2 create-tags             AWS: VPC tags Project=shop-old, Owner=kumar
       (outside Terraform)             tfstate: still says Project=shop (it is a register,
                                       it did not see the neighbour)
terraform plan                         refresh: VPC now has Project=shop-old, Owner=kumar
                                       compare with code: code wants Project=shop, no Owner
                                       ~ aws_vpc.shop  "Project" = "shop-old" -> "shop"
                                                       "Owner"   = "kumar"    -> null
                                       "Plan: 0 to add, 1 to change, 0 to destroy."
terraform apply -auto-approve          AWS: tags back to Project=shop, Owner gone
                                       tfstate: serial goes up, tags match code again
terraform plan                         "No changes."  -> loop of work is finished
```

What if you delete `terraform.tfstate` "to clean up"? Terraform forgets that
it built the VPC, the next plan says `+ 4 to add`, and apply either fails
("already exists") or builds a second, duplicate network that you now pay for
and nobody manages.

## Learn

### 1. Why infrastructure as code

Doing it by hand (console clicks or one-off CLI commands) has four problems:

1. **Not repeatable.** Building `staging` the same as `prod` means
   re-typing 40 commands without one typo.
2. **Not reviewed.** Nobody sees the change before it happens. A
   `0.0.0.0/0` on port 5432 goes live with no second pair of eyes.
3. **Not versioned.** "What did the network look like last month?" has no
   answer. With IaC it is `git log main.tf`.
4. **Drift.** Hand changes pile up until nobody knows the real setup.

With IaC the files are the truth. A change is a pull request: a teammate
reviews the diff and the `terraform plan` output, CI runs `fmt` and
`validate`, and only then someone applies it. Terraform is **declarative**:
you write the end state ("a VPC with this CIDR"), not the steps ("call
CreateVpc, then wait, then..."). Terraform works out the steps and the order.

Tools that do the same job:

| Tool | Who makes it | Language | Clouds | Note |
|---|---|---|---|---|
| Terraform | HashiCorp (IBM) | HCL | all (providers) | most common in job ads; BSL licence since 2023 |
| OpenTofu | Linux Foundation | HCL | all | open-source fork of Terraform 1.5, same commands (`tofu plan`) |
| CloudFormation | AWS | YAML/JSON | AWS only | state is kept by AWS (a "stack"), no state file to manage |
| Bicep / ARM | Microsoft | Bicep | Azure only | Azure's native IaC |
| Pulumi | Pulumi | Python, Go, TS... | all | real programming languages instead of HCL |
| Deployment Manager / Infra Manager | Google | YAML / Terraform | GCP | GCP's Infra Manager runs Terraform for you |

### 2. The building blocks of a Terraform project

A project is a folder of `.tf` files. Terraform reads ALL of them together;
the file names are only for humans. The usual layout:

1. **provider.tf**: which cloud and region. In this lab:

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

   Real projects also pin the provider version in a `terraform {
   required_providers { aws = { source = "hashicorp/aws", version = "~> 6.0" } } }`
   block, so an upgrade never surprises you.
2. **variables.tf**: inputs. `variable "vpc_cidr" { type = string, default
   = "10.0.0.0/16" }`. Use it as `var.vpc_cidr`. Override per environment
   with a `prod.tfvars` file or `-var vpc_cidr=10.1.0.0/16`.
3. **main.tf**: **resources**, the things to build. `resource "aws_vpc"
   "shop" { ... }` has a **type** (`aws_vpc`, defined by the provider) and a
   **name** (`shop`, yours). Together they are the **address**
   `aws_vpc.shop`. Other resources refer to its attributes:
   `aws_vpc.shop.id`.
4. **locals**: named values computed once and reused:
   `locals { common_tags = { Project = "shop", ManagedBy = "terraform" } }`,
   used as `local.common_tags`.
5. **data sources**: read something that already exists, build nothing.
   `data "aws_availability_zones" "here" { state = "available" }` gave
   `["ap-south-1a", "ap-south-1b", "ap-south-1c"]` in the lab.
6. **outputs.tf**: values printed after apply and readable by scripts:
   `output "vpc_id" { value = aws_vpc.shop.id }`.

### 3. count and for_each: many copies from one block

Ravi wants two subnets. Copy-pasting two `resource` blocks works but does not
scale. Two ways to loop:

1. `count = 2` makes `aws_subnet.x[0]` and `aws_subnet.x[1]`. Danger: the
   address is a **number**. Remove the first item of a list and every later
   item shifts down, so Terraform wants to replace them all.
2. `for_each = var.subnets` (a map or set) makes `aws_subnet.public["shop-public-a"]`
   and `aws_subnet.public["shop-public-b"]`. The address is the **key**, so
   adding or removing one subnet touches only that one. Prefer `for_each`.

Inside the block, `each.key` is the map key and `each.value` the value:

```hcl
resource "aws_subnet" "public" {
  for_each          = var.subnets
  vpc_id            = aws_vpc.shop.id
  cidr_block        = each.value.cidr
  availability_zone = each.value.az
  tags              = merge(local.common_tags, { Name = each.key })
}
```

### 4. The workflow: init, fmt, validate, plan, apply, destroy

1. `terraform init`: downloads providers into `.terraform/` and writes
   `.terraform.lock.hcl` (commit the lock file, not `.terraform/`). Run it once
   per folder and again after adding a provider or module. In the lab it
   installs from an offline mirror, so it prints a warning that the lock file
   only has `linux_amd64` checksums; that is expected here.
2. `terraform fmt`: rewrites files into the standard layout (aligned `=`,
   two-space indent). `terraform fmt -check` changes nothing and exits 3 if a
   file needs formatting, which is what CI runs:

   ```
   $ terraform fmt -check; echo "fmt rc=$?"
   main.tf
   fmt rc=3
   ```
3. `terraform validate`: checks the code is internally correct without
   calling AWS. A typo in a reference:

   ```
   Error: Reference to undeclared resource

     on main.tf line 10, in resource "aws_subnet" "this":
     10:   vpc_id            = aws_vpc.shopp.id

   A managed resource "aws_vpc" "shopp" has not been declared in the root
   module.
   ```
4. `terraform plan -out=shop.tfplan`: refresh, compare, print the work order,
   save it. Nothing in AWS changes.
5. `terraform apply shop.tfplan`: does exactly the saved plan, no new
   question. Plain `terraform apply` makes a fresh plan and asks `yes`.
   In CI, always plan to a file, have a human review it, then apply that file,
   so what was reviewed is what runs.
6. `terraform destroy`: plan with every resource marked `-`, then delete.
   `terraform plan -destroy` shows it without doing it:

   ```
     # aws_vpc.shop will be destroyed
     - resource "aws_vpc" "shop" {
   Plan: 0 to add, 0 to change, 4 to destroy.
   ```

### 5. Reading a real plan

The first plan in the lab ended like this (long attribute lists cut):

```
  # aws_vpc.shop will be created
  + resource "aws_vpc" "shop" {
      + cidr_block                           = "10.0.0.0/16"
      + id                                   = (known after apply)
      + tags                                 = {
          + "ManagedBy" = "terraform"
          + "Name"      = "shop-vpc"
          + "Project"   = "shop"
        }
    }

Plan: 4 to add, 0 to change, 0 to destroy.

Changes to Outputs:
  + subnet_ids = {
      + shop-public-a = (known after apply)
      + shop-public-b = (known after apply)
    }
  + vpc_id     = (known after apply)
```

`(known after apply)` means AWS picks that value (the id) during creation.
Then the apply, in dependency order:

```
aws_vpc.shop: Creating...
aws_vpc.shop: Creation complete after 1s [id=vpc-cc4004371be7fe7ee]
aws_subnet.this["shop-public-b"]: Creating...
aws_subnet.this["shop-public-a"]: Creating...
aws_security_group.web: Creating...
aws_subnet.this["shop-public-a"]: Creation complete after 0s [id=subnet-e8ac8361d833b2db7]
aws_subnet.this["shop-public-b"]: Creation complete after 0s [id=subnet-e760f27e6486078cf]
aws_security_group.web: Creation complete after 0s [id=sg-5e838e62f03704cb4]

Apply complete! Resources: 4 added, 0 changed, 0 destroyed.
```

(In this trial run the subnet resource was called `this`; in the lab you call
it `public`.) Now the dangerous kind. Changing the CIDR of `shop-public-b` to
`10.0.3.0/24` gave:

```
  # aws_subnet.this["shop-public-b"] must be replaced
-/+ resource "aws_subnet" "this" {
      ~ cidr_block    = "10.0.2.0/24" -> "10.0.3.0/24" # forces replacement
      ~ id            = "subnet-e760f27e6486078cf" -> (known after apply)
    }

Plan: 1 to add, 0 to change, 1 to destroy.
```

`# forces replacement` names the setting that cannot change in place. A real
subnet with servers in it cannot be deleted, so this apply would fail or
cause an outage. Always search a plan for `destroy` and `forces replacement`
before you approve it.

### 6. The state file

After apply, `terraform.tfstate` is a JSON file. The top of it from the lab:

```
{
  "version": 4,
  "terraform_version": "1.17.3",
  "serial": 5,
  "lineage": "f8788f43-8b25-6197-80e8-49f9eeca1b0a",
  "outputs": { "vpc_id": { "value": "vpc-cc4004371be7fe7ee", ... } },
  "resources": [ { "mode": "managed", "type": "aws_vpc", "name": "shop", ... } ]
```

It maps each address to a real id plus every attribute. Read it with
commands, never by opening the file:

```
$ terraform state list
aws_security_group.web
aws_subnet.this["shop-public-a"]
aws_subnet.this["shop-public-b"]
aws_vpc.shop
$ terraform state show aws_vpc.shop
# aws_vpc.shop:
resource "aws_vpc" "shop" {
    arn        = "arn:aws:ec2:ap-south-1:123456789012:vpc/vpc-cc4004371be7fe7ee"
    cidr_block = "10.0.0.0/16"
    id         = "vpc-cc4004371be7fe7ee"
    ...
```

Rules about state:

1. **Never edit it by hand.** `serial` and `lineage` protect it; a broken file
   means Terraform loses track of real objects. Use `terraform state mv`
   (rename an address), `state rm` (forget an object without deleting it) and
   `import` (adopt an object) instead.
2. **It contains secrets in plain text.** A database password passed to
   `aws_db_instance` is stored in state. Marking a variable `sensitive = true`
   hides it from the screen, NOT from the file. So: never commit state to
   git, encrypt the state bucket, restrict who can read it, and prefer
   letting AWS generate and keep secrets (RDS `manage_master_user_password =
   true` puts the password in Secrets Manager, not in state).
3. **In a team, state is remote and locked.** On AWS the classic setup is a
   `backend "s3"` block: the state lives in a versioned, encrypted S3 bucket,
   and a lock stops two people applying at once. Older setups lock with a
   DynamoDB table (`dynamodb_table = "tf-locks"`); Terraform 1.10+ can lock
   with a lock file in the bucket itself (`use_lockfile = true`). The lab uses
   local state because it has one user.

### 7. Drift

**Drift** = the real world differs from the state and code because someone
changed it outside Terraform. Every `plan` refreshes first (reads each real
object by id), so drift shows up as a change that puts things back. In the lab,
after a hand-made tag change:

```
  # aws_vpc.shop will be updated in-place
  ~ resource "aws_vpc" "shop" {
        id                                   = "vpc-cc4004371be7fe7ee"
      ~ tags                                 = {
            "ManagedBy" = "terraform"
            "Name"      = "shop-vpc"
          - "Owner"     = "someone" -> null
          ~ "Project"   = "shop-old" -> "shop"
        }
    }

Plan: 0 to add, 1 to change, 0 to destroy.
```

Two choices: apply (code wins, the hand change is undone) or, if the hand
change was right, copy it into the code so the next plan shows "No changes".
`terraform plan -detailed-exitcode` exits 0 for no changes and 2 for changes,
so a nightly CI job can alert on drift (it exited 2 here).

### 8. The dependency graph and depends_on

Terraform builds a graph from references. `aws_subnet.public` uses
`aws_vpc.shop.id`, so the subnet waits for the VPC; things with no link run in
parallel. `terraform graph` prints it:

```
  "aws_security_group.web" -> "aws_vpc.shop";
  "aws_subnet.this" -> "aws_vpc.shop";
```

Destroy runs the graph backwards (subnets and SG first, VPC last). Use
`depends_on = [aws_iam_role_policy.x]` only for a hidden dependency that no
attribute shows, for example "this instance needs that IAM policy attached
before it boots".

### 9. Modules

A **module** is a folder of `.tf` files used as one block. The folder you run
Terraform in is the root module. You call others:

```hcl
module "network" {
  source   = "./modules/network"     # or "terraform-aws-modules/vpc/aws" from the registry
  vpc_cidr = "10.1.0.0/16"
}
```

The module's variables are its inputs, its outputs are read as
`module.network.vpc_id`. One module, called once for `staging` and once for
`prod` with different inputs, is how teams avoid copy-paste. Run `terraform
init` again after adding a module.

### 10. Adopting existing things: import

Ravi created `shop-assets-123456789012` by hand in lesson 11. To manage it
with Terraform without deleting it, write the resource and an `import` block,
then plan:

```hcl
import {
  to = aws_s3_bucket.assets
  id = "shop-assets-123456789012"
}
resource "aws_s3_bucket" "assets" {
  bucket = "shop-assets-123456789012"
}
```

```
  # aws_s3_bucket.assets will be imported
Plan: 1 to import, 0 to add, 0 to change, 0 to destroy.
```

After apply the bucket is in state and nothing in AWS changed. (The older
command form is `terraform import aws_s3_bucket.assets shop-assets-123456789012`.)

### 11. Honest notes about the lab

The fake AWS stores what Terraform creates and returns realistic ids, so
`plan`, `apply`, drift and `state` behave like real AWS for these resources.
It does not check permissions, so a real plan can also fail with
`AccessDenied`, which the lab never shows. Real applies are also slower: a NAT
gateway or an RDS database takes minutes, not one second.

## Do it
Open the lab: you will write variables.tf, main.tf and outputs.tf for Ravi's
network (VPC, two subnets with `for_each`, a security group), pass `fmt` and
`validate`, save a plan and apply exactly that plan, cause drift by hand and
read what Terraform wants to do about it, see a `forces replacement` without
applying it, and add an output that scripts read as JSON.

## Check yourself
Take the quiz: plan symbols, what the state file is for, `count` vs
`for_each`, drift, remote state locking and the order of the workflow.

## Interview angle
Expect "walk me through what happens on `terraform apply`", "what is in the
state file and where do you keep it in a team?", "someone changed a security
group in the console, what happens next?" and "how do you keep secrets out of
Terraform?". Interviewers listen for: plan saved and reviewed before apply,
remote state with locking, never editing state by hand, `for_each` over
`count`, reading `-/+` as "downtime risk", and drift handled by changing code,
not by clicking. In AI-pair rounds you will be asked to review Terraform an AI
wrote: look for open security groups, secrets in variables, `count` on a list
that will change, and missing tags.
