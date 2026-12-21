### Q: What is the difference between a security group and a network ACL?
**Mode:** no-ai

| | Security group | Network ACL |
|---|---|---|
| Attached to | a network card (ENI): instance, ALB, RDS, Lambda in a VPC | a subnet |
| Rules | allow only | allow and deny |
| Evaluation | all rules, any match allows | numbered, lowest first, first match wins |
| State | stateful: replies allowed automatically | stateless: replies checked against the other list |
| Source | CIDR, prefix list or another SG | CIDR only |
| New one | IN nothing, OUT everything | custom: deny all both ways; the VPC default NACL allows all |

How I use them: security groups are the main firewall. I chain them by
reference: `alb-sg` takes 443 from the internet, `app-sg` takes 8080 only from
`alb-sg`, `db-sg` takes 5432 only from `app-sg`. NACLs I keep simple, for what
SGs cannot do: an explicit deny of a bad IP range, or a subnet-wide guard rail
like "the DB subnets never talk to the internet".

**Follow-ups:**
- Can a security group deny one IP? (No, only allow rules. Use a NACL deny, or AWS WAF on the ALB for HTTP-level blocking.)
- Do both apply to traffic between two servers in the same subnet? (Only the security groups. The NACL is at the subnet edge.)
- How many SGs can one network card have? (5 by default, adjustable. Their rules are combined, all allow.)

### Q: The app's security group allows outbound everything and the database's security group allows 5432 from the app's group, but connections time out. Walk me through debugging it.
**Mode:** no-ai

I walk the four checkpoints a packet passes, in order, and the reply path too:

1. **App SG outbound**: allows all, fine.
2. **App subnet NACL outbound**: does it allow tcp 5432 to the DB subnet?
3. **DB subnet NACL inbound**: does a rule allow tcp 5432 from the app subnet,
   and is there a lower-numbered deny that matches first?
4. **DB SG inbound**: is the source really `app-sg`, and is the app's card
   actually wearing `app-sg` (a new launch template may use another group)?
5. **Reply path**: DB subnet NACL **outbound** must allow tcp 1024-65535 to the
   app subnet, and the app subnet NACL **inbound** must allow 1024-65535 from
   the DB subnet. This is the usual culprit when "the port is open but it
   times out".

Beyond firewalls: route tables (both subnets in the same VPC use the `local`
route, so usually fine), Postgres listening on `0.0.0.0` not `127.0.0.1`,
`pg_hba.conf`. Tools: `nc -vz host 5432` from the app server, VPC Flow Logs
(a `REJECT` on the reply direction points at the NACL), and the VPC Reachability
Analyzer, which evaluates SGs, NACLs and routes for a source and destination.

**Follow-ups:**
- Timeout vs "connection refused": what does each tell you? (Timeout: something dropped the packet, a firewall. Refused: the packet arrived and nothing listens on that port, or the OS rejected it.)
- Where would you see the dropped packet? (VPC Flow Logs on the ENI or subnet, action REJECT.)

### Q: What are ephemeral ports and why do they matter for NACLs but not for security groups?
**Mode:** no-ai

The client side of a TCP connection uses a temporary high port picked by its
OS (Linux 32768-60999, Windows 49152-65535, NAT gateways and ELBs 1024-65535).
The server replies to that port. A security group is stateful: it remembers the
connection and lets the reply through. A NACL is stateless: the reply is a new
packet to it, so the outbound list of the server's subnet must allow tcp
1024-65535 to the client range, and the client subnet's inbound list must allow
the same port range back in. AWS recommends 1024-65535 to cover every client.

**Follow-ups:**
- If servers in a private subnet download updates through a NAT gateway, which NACL rule do you need for the replies? (Inbound tcp 1024-65535 from 0.0.0.0/0 on the private subnet's NACL.)
- Why not just allow all ports? (You can, and many teams do on the default NACL. The point of a custom NACL is to be narrow, so be narrow on purpose and remember the reply rules.)

### Q: Design the network security for a three-tier app: public load balancer, app servers, Postgres.
**Mode:** no-ai

1. Subnets: public (ALB, NAT gateway), private app, private DB, each in two AZs.
2. Security groups, chained by reference:
   - `alb-sg`: IN 443 (and 80 for a redirect) from `0.0.0.0/0`.
   - `app-sg`: IN 8080 from `alb-sg` only. No SSH from the internet; use
     Session Manager for shell access.
   - `db-sg`: IN 5432 from `app-sg` only; outbound none (replies are stateful).
3. NACLs: keep the default allow-all on public and app subnets, or a simple
   one. On DB subnets a custom NACL: IN 5432 from the app subnets, OUT
   1024-65535 to the app subnets, plus deny rules for anything quarantined.
4. No public IP on app or DB servers; only the ALB is internet-facing.
5. Verify: Reachability Analyzer from an internet source to the DB (must fail),
   from the ALB to the app on 8080 (must pass), Flow Logs for rejects.

**Follow-ups:**
- Where does TLS end? (At the ALB with an ACM certificate; ALB to app on 8080 inside the VPC, or re-encrypt if compliance requires it.)
- How do you give developers database access? (A bastion or Session Manager port forwarding from a host that wears a group `db-sg` allows, never 0.0.0.0/0 on 5432.)

### Q: An AI assistant wrote this Terraform for the database tier. Review it.
**Mode:** ai-pair

```hcl
resource "aws_security_group" "db" {
  name   = "db-sg"
  vpc_id = aws_vpc.shop.id

  ingress {
    from_port   = 0
    to_port     = 5432
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "aws_network_acl_rule" "db_in" {
  network_acl_id = aws_network_acl.db.id
  rule_number    = 100
  egress         = false
  protocol       = "tcp"
  rule_action    = "allow"
  cidr_block     = "10.0.11.0/24"
  from_port      = 5432
  to_port        = 5432
}
```

Problems, most serious first:
1. `cidr_blocks = ["0.0.0.0/0"]` on a database: the whole internet (anything
   with a route) may connect. Use `security_groups = [aws_security_group.app.id]`
   instead of a CIDR, so only app servers get in.
2. `from_port = 0` to `5432` opens 5433 ports (0-5432), including 22. It should
   be exactly 5432 to 5432.
3. The NACL has an inbound allow but **no outbound rule** for the replies. With
   a custom NACL the implicit deny drops Postgres's replies. Add an egress rule
   100: tcp 1024-65535 to `10.0.11.0/24`.
4. No `description` on the group or rule, so the next person cannot tell why it
   exists. Minor, but reviewers notice.
5. Terraform note (checked in the lab env): when Terraform creates an
   `aws_security_group`, it **removes** AWS's default "all traffic out" rule.
   This group ends up with no outbound rules at all. For a database that is
   what we want (replies are stateful), but the same habit on an app server
   silently blocks its calls to the database and to APIs. Declare the egress
   you want explicitly.

Fixed:

```hcl
resource "aws_security_group" "db" {
  name        = "db-sg"
  description = "shop postgres"
  vpc_id      = aws_vpc.shop.id
}

resource "aws_vpc_security_group_ingress_rule" "db_from_app" {
  security_group_id            = aws_security_group.db.id
  referenced_security_group_id = aws_security_group.app.id
  ip_protocol                  = "tcp"
  from_port                    = 5432
  to_port                      = 5432
  description                  = "postgres from app tier"
}

resource "aws_network_acl_rule" "db_out_replies" {
  network_acl_id = aws_network_acl.db.id
  rule_number    = 100
  egress         = true
  protocol       = "tcp"
  rule_action    = "allow"
  cidr_block     = "10.0.11.0/24"
  from_port      = 1024
  to_port        = 65535
}
```

How I verify: `terraform plan` shows exactly one ingress rule with a referenced
group and no CIDR; after apply, `aws ec2 describe-security-group-rules` for
`db-sg`; from an app server `nc -vz <db> 5432` succeeds, from a public-subnet
host it times out; Flow Logs show no REJECT on the reply direction.

**Follow-ups:**
- The AI suggests "add an outbound rule to db-sg for 1024-65535". Needed? (No. SGs are stateful; that rule would only let the database START connections to those ports, which it should not.)
- Why prefer `aws_vpc_security_group_ingress_rule` over inline `ingress` blocks? (One resource per rule, so adding a rule does not rewrite the whole group, and it does not fight with rules added elsewhere.)

### Q: An AI pair suggests fixing "can't reach the app" by adding inbound "all traffic from 0.0.0.0/0" to app-sg "just to test". What do you say?
**Mode:** ai-pair

No, even "just to test". It turns a narrow problem into an exposed server, and
"temporary" rules are forgotten. Instead I narrow the problem: check the ALB's
target health (`aws elbv2 describe-target-health`): if targets are unhealthy
with a timeout, the ALB cannot reach 8080, so I check that `app-sg` allows 8080
from `alb-sg` and that the ALB actually wears `alb-sg`; the app listens on
`0.0.0.0:8080`; the health check path returns 200. If I truly need a quick
experiment, I add the smallest rule (8080 from my own `/32`), with a
description and a ticket to remove it, and remove it in the same session.

**Follow-ups:**
- How would you catch overly open rules automatically? (AWS Config rule `restricted-common-ports` / `vpc-sg-open-only-to-authorized-ports`, Security Hub, or a policy check like checkov or tfsec in CI.)
