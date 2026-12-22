fail() { echo "not fixed yet: $1"; exit 1; }
B=shop-assets-123456789012
OBJ=arn:aws:s3:::$B/images/logo.png
VPC=$(aws ec2 describe-vpcs --filters Name=tag:Name,Values=shop-vpc --query 'Vpcs[0].VpcId' --output text)
SUB=$(aws ec2 describe-subnets --filters Name=tag:Name,Values=shop-public-1a --query 'Subnets[0].SubnetId' --output text)
case "$VPC$SUB" in *None*|"") fail "shop-vpc or subnet shop-public-1a is missing";; esac
IID=$(aws ec2 describe-instances --filters Name=tag:Name,Values=web-1 Name=instance-state-name,Values=pending,running --query 'Reservations[0].Instances[0].InstanceId' --output text)
[ -n "$IID" ] && [ "$IID" != None ] || fail "web-1 is not running"
EIP=$(aws ec2 describe-addresses --filters Name=instance-id,Values="$IID" --query 'Addresses[0].PublicIp' --output text)
[ -n "$EIP" ] && [ "$EIP" != None ] || fail "web-1 has no Elastic IP associated"
ZONE=$(aws route53 list-hosted-zones-by-name --dns-name ravishop.in --query 'HostedZones[?Name==`ravishop.in.`].Id | [0]' --output text)
A=$(aws route53 list-resource-record-sets --hosted-zone-id "$ZONE" --query 'ResourceRecordSets[?Name==`shop.ravishop.in.` && Type==`A`].ResourceRecords[0].Value | [0]' --output text 2>/dev/null)
[ "$A" = "$EIP" ] || fail "shop.ravishop.in must point at the Elastic IP of web-1 ($EIP), it says '$A'"
# routing: the subnet's route table (explicit association, else the VPC's main table)
RT=$(aws ec2 describe-route-tables --filters Name=association.subnet-id,Values="$SUB" --query 'RouteTables[0].RouteTableId' --output text)
[ -n "$RT" ] && [ "$RT" != None ] || RT=$(aws ec2 describe-route-tables --filters Name=vpc-id,Values="$VPC" Name=association.main,Values=true --query 'RouteTables[0].RouteTableId' --output text)
GW=$(aws ec2 describe-route-tables --route-table-ids "$RT" --query 'RouteTables[0].Routes[?DestinationCidrBlock==`0.0.0.0/0` && State!=`blackhole`].GatewayId | [0]' --output text)
case "$GW" in igw-*) ;; *) fail "internet traffic still cannot reach web-1 (routing layer)";; esac
ATT=$(aws ec2 describe-internet-gateways --internet-gateway-ids "$GW" --query 'InternetGateways[0].Attachments[?VpcId==`'"$VPC"'`].State | [0]' --output text)
case "$ATT" in available|attached) ;; *) fail "the internet gateway in the route is not attached to shop-vpc";; esac
# network ACL of the subnet, evaluated like AWS: lowest matching rule number wins
NACL=$(aws ec2 describe-network-acls --filters Name=association.subnet-id,Values="$SUB" --output json)
SGS=$(aws ec2 describe-instances --instance-ids "$IID" --query 'Reservations[0].Instances[0].SecurityGroups[].GroupId' --output text)
SGJ=$(aws ec2 describe-security-groups --group-ids $SGS --output json)
export NACL SGJ
python3 - <<'PY' || exit 1
import ipaddress, json, os, sys
client = ipaddress.ip_address("198.51.100.7")
entries = json.loads(os.environ["NACL"])["NetworkAcls"][0]["Entries"]
def nacl(egress, port):
    for e in sorted((e for e in entries if e["Egress"] == egress), key=lambda e: e["RuleNumber"]):
        if e["RuleNumber"] >= 32767:
            continue
        if e["Protocol"] not in ("-1", "6"):
            continue
        pr = e.get("PortRange")
        if e["Protocol"] == "6" and pr and not (pr["From"] <= port <= pr["To"]):
            continue
        if client not in ipaddress.ip_network(e.get("CidrBlock", "0.0.0.0/32")):
            continue
        return e["RuleAction"]
    return "deny"
if nacl(False, 443) != "allow":
    print("not fixed yet: HTTPS from the internet is stopped before it reaches web-1 (subnet layer, inbound)"); sys.exit(1)
for p in (1024, 32768, 50000, 60999, 65535):
    if nacl(True, p) != "allow":
        print("not fixed yet: the replies from web-1 never leave the subnet (subnet layer, outbound)"); sys.exit(1)
def covers(perm, port):
    if perm["IpProtocol"] == "-1":
        return True
    return perm["IpProtocol"] in ("tcp", "6") and perm.get("FromPort", 0) <= port <= perm.get("ToPort", 65535)
https_ok = False
for g in json.loads(os.environ["SGJ"])["SecurityGroups"]:
    for perm in g["IpPermissions"]:
        world = [r["CidrIp"] for r in perm.get("IpRanges", []) if r["CidrIp"] == "0.0.0.0/0"]
        world += [r["CidrIpv6"] for r in perm.get("Ipv6Ranges", []) if r["CidrIpv6"] == "::/0"]
        if world and covers(perm, 22):
            print(f"not fixed yet: security group {g['GroupName']} opens SSH (port 22) to the whole internet"); sys.exit(1)
        if "0.0.0.0/0" in world and covers(perm, 443):
            https_ok = True
if not https_ok:
    print("not fixed yet: the instance firewall of web-1 still drops HTTPS from the internet (instance layer)"); sys.exit(1)
PY
# who is the caller: web-1 must still run as shop-app-role through shop-app-profile
PROF=$(aws ec2 describe-iam-instance-profile-associations --filters Name=instance-id,Values="$IID" --query 'IamInstanceProfileAssociations[?State==`associated`].IamInstanceProfile.Arn | [0]' --output text)
case "$PROF" in */shop-app-profile) ;; *) fail "web-1 must keep the instance profile shop-app-profile";; esac
aws iam get-instance-profile --instance-profile-name shop-app-profile --query 'InstanceProfile.Roles[].RoleName' --output text | grep -qw shop-app-role || fail "shop-app-profile must contain the role shop-app-role"
# the app's S3 read
d=$(policy-eval --quiet --role shop-app-role --bucket $B --action s3:GetObject --resource $OBJ --context aws:SecureTransport=true)
[ "$d" = ALLOW ] || fail "the app still gets Access Denied on s3:GetObject (policy-eval says $d)"
d=$(policy-eval --quiet --role shop-app-role --bucket $B --action s3:GetObject --resource $OBJ)
[ "$d" = ALLOW ] || fail "the app still gets Access Denied on s3:GetObject (policy-eval says $d)"
# protections that must stay
d=$(policy-eval --quiet --role shop-app-role --bucket $B --action s3:DeleteObject --resource $OBJ --context aws:SecureTransport=true)
[ "$d" != ALLOW ] || fail "too wide: shop-app-role may now delete objects (least privilege: it only needs to read)"
d=$(policy-eval --quiet --role shop-app-role --action s3:GetObject --resource arn:aws:s3:::payroll-123456789012/salaries.csv)
[ "$d" != ALLOW ] || fail "too wide: shop-app-role may now read other buckets"
d=$(policy-eval --quiet --role shop-app-role --bucket $B --action s3:GetObject --resource $OBJ --context aws:SecureTransport=false)
[ "$d" = EXPLICIT_DENY ] || fail "the bucket policy must still deny requests without TLS (statement DenyInsecureTransport)"
for k in BlockPublicAcls IgnorePublicAcls BlockPublicPolicy RestrictPublicBuckets; do
  v=$(aws s3api get-public-access-block --bucket $B --query "PublicAccessBlockConfiguration.$k" --output text 2>/dev/null)
  [ "$v" = True ] || fail "Block Public Access must stay fully on for $B ($k is '$v')"
done
f=/lab/answers/incident.md
[ -s "$f" ] || fail "write your incident note in /lab/answers/incident.md"
for h in 'root cause' 'fix' 'prevention'; do
  grep -Eiq "^#+[[:space:]]*$h" "$f" || fail "incident.md needs a heading '## ${h^}'"
done
echo "all good: shop.ravishop.in -> $EIP reachable on 443, shop-app-role can read $B/images/logo.png, protections intact"
