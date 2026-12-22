set -e
mkdir -p /lab/answers /lab/incident
cd /lab/incident
tagspec() { echo "ResourceType=$1,Tags=[{Key=Name,Value=$2},{Key=app,Value=shop}]"; }

VPC=$(aws ec2 create-vpc --cidr-block 10.0.0.0/16 --tag-specifications "$(tagspec vpc shop-vpc)" --query Vpc.VpcId --output text)
aws ec2 modify-vpc-attribute --vpc-id "$VPC" --enable-dns-hostnames '{"Value":true}'
SUB=$(aws ec2 create-subnet --vpc-id "$VPC" --cidr-block 10.0.1.0/24 --availability-zone ap-south-1a --tag-specifications "$(tagspec subnet shop-public-1a)" --query Subnet.SubnetId --output text)
IGW=$(aws ec2 create-internet-gateway --tag-specifications "$(tagspec internet-gateway shop-igw)" --query InternetGateway.InternetGatewayId --output text)
aws ec2 attach-internet-gateway --internet-gateway-id "$IGW" --vpc-id "$VPC"
RT=$(aws ec2 create-route-table --vpc-id "$VPC" --tag-specifications "$(tagspec route-table shop-public-rt)" --query RouteTable.RouteTableId --output text)
aws ec2 associate-route-table --route-table-id "$RT" --subnet-id "$SUB" >/dev/null
# FAULT 1: no 0.0.0.0/0 -> igw route (it was deleted in a "route cleanup")

NACL=$(aws ec2 create-network-acl --vpc-id "$VPC" --tag-specifications "$(tagspec network-acl shop-public-nacl)" --query NetworkAcl.NetworkAclId --output text)
e() { aws ec2 create-network-acl-entry --network-acl-id "$NACL" "$@"; }
e --ingress --rule-number 100 --protocol tcp --port-range From=443,To=443 --cidr-block 0.0.0.0/0 --rule-action allow
e --ingress --rule-number 110 --protocol tcp --port-range From=22,To=22 --cidr-block 203.0.113.0/24 --rule-action allow
e --ingress --rule-number 120 --protocol tcp --port-range From=1024,To=65535 --cidr-block 0.0.0.0/0 --rule-action allow
e --egress --rule-number 100 --protocol tcp --port-range From=443,To=443 --cidr-block 0.0.0.0/0 --rule-action allow
# FAULT 2: "tighten egress" rule denies the ephemeral ports that replies go to
e --egress --rule-number 90 --protocol tcp --port-range From=1024,To=65535 --cidr-block 0.0.0.0/0 --rule-action deny
e --egress --rule-number 110 --protocol tcp --port-range From=1024,To=65535 --cidr-block 0.0.0.0/0 --rule-action allow
OLD=$(aws ec2 describe-network-acls --filters Name=association.subnet-id,Values="$SUB" --query 'NetworkAcls[0].Associations[?SubnetId==`'"$SUB"'`].NetworkAclAssociationId' --output text)
aws ec2 replace-network-acl-association --association-id "$OLD" --network-acl-id "$NACL" >/dev/null

SG=$(aws ec2 create-security-group --group-name shop-web-sg --description "shop web tier" --vpc-id "$VPC" --tag-specifications "$(tagspec security-group shop-web-sg)" --query GroupId --output text)
# FAULT 3: HTTPS allowed only from inside the VPC
aws ec2 authorize-security-group-ingress --group-id "$SG" --ip-permissions 'IpProtocol=tcp,FromPort=443,ToPort=443,IpRanges=[{CidrIp=10.0.0.0/16,Description=https}]' >/dev/null
aws ec2 authorize-security-group-ingress --group-id "$SG" --ip-permissions 'IpProtocol=tcp,FromPort=22,ToPort=22,IpRanges=[{CidrIp=203.0.113.0/24,Description=office-ssh}]' >/dev/null

aws iam create-role --role-name shop-app-role --assume-role-policy-document '{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"ec2.amazonaws.com"},"Action":"sts:AssumeRole"}]}' >/dev/null
# FAULT 4: GetObject granted on the bucket ARN, not on the objects in it
aws iam put-role-policy --role-name shop-app-role --policy-name shop-app-s3 --policy-document '{"Version":"2012-10-17","Statement":[{"Sid":"ListAssets","Effect":"Allow","Action":"s3:ListBucket","Resource":"arn:aws:s3:::shop-assets-123456789012"},{"Sid":"ReadAssets","Effect":"Allow","Action":"s3:GetObject","Resource":"arn:aws:s3:::shop-assets-123456789012"}]}'
aws iam create-instance-profile --instance-profile-name shop-app-profile >/dev/null
aws iam add-role-to-instance-profile --instance-profile-name shop-app-profile --role-name shop-app-role

AMI=$(aws ec2 describe-images --owners amazon --query 'Images[0].ImageId' --output text)
IID=$(aws ec2 run-instances --image-id "$AMI" --instance-type t3.micro --subnet-id "$SUB" --security-group-ids "$SG" --iam-instance-profile Name=shop-app-profile --tag-specifications "$(tagspec instance web-1)" --query 'Instances[0].InstanceId' --output text)
ALLOC=$(aws ec2 allocate-address --domain vpc --tag-specifications "$(tagspec elastic-ip shop-web-eip)" --query AllocationId --output text)
aws ec2 associate-address --allocation-id "$ALLOC" --instance-id "$IID" >/dev/null
EIP=$(aws ec2 describe-addresses --allocation-ids "$ALLOC" --query 'Addresses[0].PublicIp' --output text)
ZONE=$(aws route53 create-hosted-zone --name ravishop.in --caller-reference "shop-$(date +%s)" --query HostedZone.Id --output text)
aws route53 change-resource-record-sets --hosted-zone-id "$ZONE" --change-batch '{"Changes":[{"Action":"UPSERT","ResourceRecordSet":{"Name":"shop.ravishop.in","Type":"A","TTL":300,"ResourceRecords":[{"Value":"'"$EIP"'"}]}}]}' >/dev/null

aws s3api create-bucket --bucket shop-assets-123456789012 --create-bucket-configuration LocationConstraint=ap-south-1 >/dev/null
aws s3api put-public-access-block --bucket shop-assets-123456789012 --public-access-block-configuration BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=true,RestrictPublicBuckets=true
echo logo > /tmp/logo.png && aws s3 cp /tmp/logo.png s3://shop-assets-123456789012/images/logo.png >/dev/null && rm /tmp/logo.png
# FAULT 5: a quarantine Deny from an old incident was never removed
aws s3api put-bucket-policy --bucket shop-assets-123456789012 --policy '{"Version":"2012-10-17","Statement":[{"Sid":"DenyInsecureTransport","Effect":"Deny","Principal":"*","Action":"s3:*","Resource":["arn:aws:s3:::shop-assets-123456789012","arn:aws:s3:::shop-assets-123456789012/*"],"Condition":{"Bool":{"aws:SecureTransport":"false"}}},{"Sid":"QuarantineAppRole","Effect":"Deny","Principal":{"AWS":"arn:aws:iam::123456789012:role/shop-app-role"},"Action":["s3:GetObject","s3:PutObject"],"Resource":"arn:aws:s3:::shop-assets-123456789012/*"}]}'

cat > INCIDENT.txt <<'EOF'
INC-3107  SEV1  opened 09:04 IST by support
Two problems since last night's changes to Ravi's shop (account 123456789012, ap-south-1):

1. Customers: "https://shop.ravishop.in does not open, the browser just spins, then times out."
   Expected path: shop.ravishop.in -> Elastic IP of web-1 -> HTTPS (443) -> web-1 in subnet shop-public-1a of shop-vpc.
2. The shop app on web-1 cannot load product images from S3 (see app.log):
   it reads s3://shop-assets-123456789012/images/... with its instance role.

Fixed means: both work again, and nothing was "fixed" by opening things wider than needed.
Note for this lab: the fake AWS cannot send packets or run the app. Prove the network path
by reading the configuration, and prove the app's access with policy-eval
(policy-eval --role shop-app-role --bucket shop-assets-123456789012 ...).
Note 2: your own `aws s3 cp` of objects gets 403 in this lab because you talk to the fake AWS
over plain http and the bucket rightly denies non-TLS requests. That is not the app's problem.
EOF

cat > CHANGES.txt <<'EOF'
Recent changes to the shop account (from the team's change log)
2026-11-28 16:20  security  INC-1840: suspected leaked keys for shop-app-role. Added a quarantine
                            statement to the shop-assets bucket policy. TODO: lift after key rotation.
2026-11-29 11:05  security  INC-1840 closed: keys rotated.
2026-12-20 21:50  ravi      shop-app-s3 role policy rewritten to "least privilege" with an AI assistant.
2026-12-20 22:10  ops-bot   route cleanup: removed unused routes from shop-public-rt.
2026-12-20 22:40  security  tighten egress on shop-public-nacl: new outbound rule 90.
2026-12-20 23:05  anu       load test: shop-web-sg HTTPS limited to inside the VPC. TODO: revert.
EOF

cat > app.log <<'EOF'
2026-12-21T03:31:07Z INFO  shop starting, region=ap-south-1, bucket=shop-assets-123456789012
2026-12-21T03:31:07Z INFO  credentials: instance profile (role shop-app-role)
2026-12-21T03:31:09Z ERROR load images/logo.png: botocore.exceptions.ClientError: An error occurred (AccessDenied) when calling the GetObject operation: Access Denied
2026-12-21T03:31:09Z ERROR load images/banner.jpg: botocore.exceptions.ClientError: An error occurred (AccessDenied) when calling the GetObject operation: Access Denied
EOF
