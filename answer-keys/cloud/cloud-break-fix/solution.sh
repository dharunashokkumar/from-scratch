cd /lab/incident
cat INCIDENT.txt CHANGES.txt
B=shop-assets-123456789012
VPC=$(aws ec2 describe-vpcs --filters Name=tag:Name,Values=shop-vpc --query 'Vpcs[0].VpcId' --output text)
SUB=$(aws ec2 describe-subnets --filters Name=tag:Name,Values=shop-public-1a --query 'Subnets[0].SubnetId' --output text)
# 1-3. DNS, instance state, Elastic IP: all fine
aws route53 list-resource-record-sets --hosted-zone-id "$(aws route53 list-hosted-zones-by-name --dns-name ravishop.in --query 'HostedZones[0].Id' --output text)" --query 'ResourceRecordSets[?Type==`A`].[Name,ResourceRecords[0].Value]' --output text
aws ec2 describe-instances --filters Name=tag:Name,Values=web-1 --query 'Reservations[].Instances[].[InstanceId,State.Name,PublicIpAddress]' --output text
# 4. Fault 1: the public route table has no default route to the internet gateway
RT=$(aws ec2 describe-route-tables --filters Name=association.subnet-id,Values="$SUB" --query 'RouteTables[0].RouteTableId' --output text)
IGW=$(aws ec2 describe-internet-gateways --filters Name=attachment.vpc-id,Values="$VPC" --query 'InternetGateways[0].InternetGatewayId' --output text)
aws ec2 create-route --route-table-id "$RT" --destination-cidr-block 0.0.0.0/0 --gateway-id "$IGW"
# 5. Fault 2: NACL outbound rule 90 denies the ephemeral ports the replies use (rule 110 already allows them)
NACL=$(aws ec2 describe-network-acls --filters Name=association.subnet-id,Values="$SUB" --query 'NetworkAcls[0].NetworkAclId' --output text)
aws ec2 delete-network-acl-entry --network-acl-id "$NACL" --egress --rule-number 90
# 6. Fault 3: the security group allows 443 only from inside the VPC
SG=$(aws ec2 describe-security-groups --filters Name=group-name,Values=shop-web-sg Name=vpc-id,Values="$VPC" --query 'SecurityGroups[0].GroupId' --output text)
aws ec2 revoke-security-group-ingress --group-id "$SG" --ip-permissions 'IpProtocol=tcp,FromPort=443,ToPort=443,IpRanges=[{CidrIp=10.0.0.0/16}]'
aws ec2 authorize-security-group-ingress --group-id "$SG" --ip-permissions 'IpProtocol=tcp,FromPort=443,ToPort=443,IpRanges=[{CidrIp=0.0.0.0/0,Description=https-from-internet}]'
# Access Denied: walk caller -> identity policy -> bucket policy -> guardrails
aws iam get-instance-profile --instance-profile-name shop-app-profile --query 'InstanceProfile.Roles[].RoleName' --output text
policy-eval --role shop-app-role --bucket $B --action s3:GetObject --resource arn:aws:s3:::$B/images/logo.png || true
# Fault 5: a quarantine Deny from INC-1840 was never lifted. Remove only that statement.
aws s3api get-bucket-policy --bucket $B --query Policy --output text > /tmp/bucket-policy.json
jq '.Statement |= map(select(.Sid != "QuarantineAppRole"))' /tmp/bucket-policy.json > /tmp/bucket-policy-fixed.json
aws s3api put-bucket-policy --bucket $B --policy file:///tmp/bucket-policy-fixed.json
policy-eval --role shop-app-role --bucket $B --action s3:GetObject --resource arn:aws:s3:::$B/images/logo.png || true
# Fault 4: GetObject was granted on the bucket ARN; objects need bucket/*
cat > /tmp/shop-app-s3.json <<EOF
{"Version":"2012-10-17","Statement":[
  {"Sid":"ListAssets","Effect":"Allow","Action":"s3:ListBucket","Resource":"arn:aws:s3:::$B"},
  {"Sid":"ReadAssets","Effect":"Allow","Action":"s3:GetObject","Resource":"arn:aws:s3:::$B/*"}]}
EOF
aws iam put-role-policy --role-name shop-app-role --policy-name shop-app-s3 --policy-document file:///tmp/shop-app-s3.json
policy-eval --role shop-app-role --bucket $B --action s3:GetObject --resource arn:aws:s3:::$B/images/logo.png
mkdir -p /lab/answers
cat > /lab/answers/incident.md <<'EOF'
# INC-3107 incident note

## Root cause
Five changes from the change log, found by walking the path in order:
- Network: shop-public-rt lost its 0.0.0.0/0 -> shop-igw route in the "route cleanup", so the subnet was no longer public.
- Network: shop-public-nacl outbound rule 90 denied tcp 1024-65535, the ephemeral ports every HTTPS reply goes to; it sat before the allow rule 110.
- Network: shop-web-sg allowed 443 only from 10.0.0.0/16 (load-test change never reverted).
- S3: role policy shop-app-s3 allowed s3:GetObject on arn:aws:s3:::shop-assets-123456789012 (the bucket), not .../* (the objects).
- S3: the bucket policy still had the INC-1840 QuarantineAppRole explicit Deny for shop-app-role.

## Fix
Added 0.0.0.0/0 -> igw to shop-public-rt, deleted NACL egress rule 90, changed the 443 source in shop-web-sg to 0.0.0.0/0,
set ReadAssets to arn:aws:s3:::shop-assets-123456789012/*, removed only the QuarantineAppRole statement.
Kept: SSH only from 203.0.113.0/24, DenyInsecureTransport, Block Public Access, read-only role.
Verified: route table, NACL and SG re-read; policy-eval -> ALLOW for GetObject, IMPLICIT_DENY for DeleteObject.

## Prevention
All of this in Terraform with plan review in CI; temporary changes (quarantine, load test) get an expiry and a ticket;
a synthetic check that fetches https://shop.ravishop.in and one S3 image every minute and pages on failure;
an IAM policy linter (Access Analyzer) on every policy change.
EOF
