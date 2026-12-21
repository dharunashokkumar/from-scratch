### Q: Walk me through what happens when you run terraform plan and terraform apply.
**Mode:** no-ai

1. Terraform reads every `.tf` file in the folder: the **desired** state.
2. It loads the **state file**: what it built last time, address -> real id.
3. **Refresh**: for every object in state it calls the cloud API (for a VPC,
   `DescribeVpcs` by id) to read what exists **now**.
4. It **diffs** code vs refreshed reality and prints a plan with `+`, `~`, `-`
   and `-/+`, ending with "Plan: X to add, Y to change, Z to destroy."
   Nothing has changed yet.
5. On `apply` (of a saved plan, ideally) it walks the **dependency graph**
   built from references: the VPC first, then subnets and security group in
   parallel because they only need the VPC id.
6. After each API call succeeds it writes the new id and attributes to state.
   If something fails half way, state still records what was created, and the
   next plan continues from there.

In CI I save the plan with `-out`, post it on the pull request, and apply that
exact file after approval, so what was reviewed is what runs.

**Follow-ups:**
- What does `(known after apply)` mean? (The cloud assigns that value, usually the id, during creation.)
- What if two people apply at once? (Without a lock both write state and one overwrites the other; remote state with locking prevents it.)
- What exit codes does `plan -detailed-exitcode` give? (0 no changes, 1 error, 2 changes present.)

### Q: What is the Terraform state file, and how do you handle it in a team?
**Mode:** no-ai

State is a JSON file that maps every resource address (`aws_vpc.shop`) to the
real object id and its attributes. Terraform needs it to know which real
objects it owns and to compute diffs.

In a team:
1. **Remote backend**: an S3 bucket with versioning and encryption, one state
   key per environment (`shop/prod/terraform.tfstate`).
2. **Locking**: an S3 lock file (`use_lockfile = true`, Terraform 1.10+) or a
   DynamoDB table, so two applies cannot run at once.
3. **Access control**: state can contain secrets in plain text, so only the CI
   role and a few admins can read the bucket.
4. **Never edit by hand**: use `terraform state mv`, `state rm`, `import`.
5. **Small states**: split by environment and by layer (network, data, app),
   so one mistake cannot destroy everything and plans stay fast.

**Follow-ups:**
- The state file got deleted. What now? (Restore the previous version from S3 versioning. If none, re-import every resource.)
- What do `serial` and `lineage` do? (serial increments on every write; lineage identifies one state's history, so Terraform refuses to overwrite a different state.)

### Q: A teammate opened port 22 to 0.0.0.0/0 on a Terraform-managed security group from the console. What happens and what do you do?
**Mode:** no-ai

That is **drift**. The next `terraform plan` refreshes the group, sees a rule
the code does not have, and proposes to remove it (`~ update in-place` or a
`-` on the rule). If I apply, the code wins and the port closes again.

What I would do:
1. Check whether it was an emergency fix. If the change is right, put it in
   code through a pull request so plan shows "No changes".
2. If it is wrong (here it is: SSH open to the world), apply to remove it,
   and use SSM Session Manager instead of SSH.
3. Prevent repeats: a scheduled `plan -detailed-exitcode` that alerts on exit
   code 2, read-only console access for humans, and changes only through CI.
4. CloudTrail shows who made the API call (`AuthorizeSecurityGroupIngress`).

**Follow-ups:**
- What if the teammate added the rule as a separate `aws_vpc_security_group_ingress_rule` resource Terraform does not know? (Terraform only manages what is in state; inline vs separate rule resources matter. Mixing both styles on one group causes endless diffs.)
- How do you stop console changes entirely? (SCPs or IAM policies that deny write actions to humans, tag-based conditions.)

### Q: count or for_each? Give an example where the choice matters.
**Mode:** no-ai

`count = length(var.subnet_cidrs)` with `["10.0.1.0/24", "10.0.2.0/24",
"10.0.3.0/24"]` gives `aws_subnet.x[0]`, `[1]`, `[2]`. If I remove the first
CIDR, the old `[1]` becomes `[0]`, `[2]` becomes `[1]`, and Terraform plans to
**replace two subnets and destroy one**, which takes down servers.

With `for_each = { "shop-public-a" = {...}, "shop-public-b" = {...} }` the
addresses are `aws_subnet.public["shop-public-a"]`. Removing one key removes
only that subnet. I use `count` only for "0 or 1 copies" switches
(`count = var.enable_bastion ? 1 : 0`).

**Follow-ups:**
- How do you move from count to for_each without recreating? (`moved` blocks or `terraform state mv 'aws_subnet.x[0]' 'aws_subnet.public["shop-public-a"]'`.)
- Can for_each take a list? (Only after `toset()`, and the values become the keys.)

### Q: An AI assistant wrote this Terraform for Ravi's database. Review it.
**Mode:** ai-pair

```hcl
variable "db_password" {
  default = "Shop@2026!"
}

resource "aws_security_group" "db" {
  name   = "shop-db-sg"
  vpc_id = aws_vpc.shop.id
  ingress {
    from_port   = 5432
    to_port     = 5432
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "aws_db_instance" "shop" {
  count               = 2
  engine              = "postgres"
  instance_class      = "db.t3.micro"
  allocated_storage   = 20
  username            = "shop"
  password            = var.db_password
  publicly_accessible = true
  skip_final_snapshot = true
  vpc_security_group_ids = [aws_security_group.db.id]
}
```

Problems, most serious first:
1. **Password hard-coded as a default**: it is in git and in state. Use
   `manage_master_user_password = true` (AWS keeps it in Secrets Manager) or a
   variable with no default, marked `sensitive`, fed from a secret store.
2. **Postgres open to the internet**: `0.0.0.0/0` on 5432 plus
   `publicly_accessible = true`. Allow 5432 only from the app's security group
   (`security_groups = [aws_security_group.web.id]`) and keep the DB in
   private subnets (`db_subnet_group_name`).
3. **`count = 2` makes two separate databases**, not a primary and a standby.
   For high availability use `multi_az = true` on one instance.
4. **`skip_final_snapshot = true`**: a `destroy` deletes the data with no
   backup. Set it to false with a `final_snapshot_identifier`, add
   `deletion_protection = true` and `backup_retention_period = 7`.
5. Missing: `storage_encrypted = true`, tags, a pinned `engine_version`, and
   the `fmt` layout (`vpc_security_group_ids` is not aligned).

How I verify: `terraform fmt -check`, `terraform validate`, then read the
`plan` for the security group rules and `publicly_accessible`, run a scanner
like `checkov` or `tfsec`/`trivy config` in CI, and after apply confirm with
`aws rds describe-db-instances` that `PubliclyAccessible` is false and
`MultiAZ` is true.

**Follow-ups:**
- The AI says "just mark the variable sensitive, then it is safe". Is it? (No, sensitive hides output only; state still has it.)
- How would you stop this reaching prod next time? (Policy checks in CI: OPA/Conftest or Checkov rules that fail on 0.0.0.0/0 to 5432 or publicly_accessible = true.)

### Q: Terraform, OpenTofu, CloudFormation, Pulumi: how would you choose?
**Mode:** no-ai

- **Terraform**: one tool and language for AWS, Azure, GCP, Cloudflare,
  GitHub, Datadog... The biggest module ecosystem and the most job ads. State
  is yours to manage. Licence changed to BSL in 2023.
- **OpenTofu**: the open-source fork, same HCL and commands, adds things like
  state encryption. Choose it if the licence matters to the company.
- **CloudFormation**: AWS-only, AWS keeps the state (stacks), has rollback
  and drift detection built in, new AWS features sometimes arrive here first.
- **Bicep**: the same idea for Azure only.
- **Pulumi**: real languages (Go, Python, TypeScript) with loops, tests and
  IDE support; good for teams of developers, harder to review for ops people.

For a multi-cloud or mixed-SaaS team I pick Terraform/OpenTofu. For an
AWS-only team that wants no state to manage, CloudFormation or CDK is fine.

**Follow-ups:**
- What is the AWS CDK? (Write code in TypeScript/Python that generates CloudFormation.)
- Can Terraform and CloudFormation manage the same resource? (They should not: two owners means endless drift.)
