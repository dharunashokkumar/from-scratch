# Generates the made-up November 2026 cost-and-usage file for lesson 19 and prints totals.
rows = [
 # service, usage_type, resource_id, amount, unit price, project tag
 ("AmazonEC2","APS3-BoxUsage:m5.2xlarge","i-0f3e9a7c51d2b8e40",720,0.404,""),
 ("AmazonEC2","APS3-BoxUsage:t3.micro","i-0a1b2c3d4e5f60718",720,0.0112,"shop"),
 ("AmazonEC2","APS3-NatGateway-Hours","nat-0c4d5e6f7a8b9c0d1",720,0.056,"shop"),
 ("AmazonEC2","APS3-NatGateway-Bytes","nat-0c4d5e6f7a8b9c0d1",900,0.056,"shop"),
 ("AmazonEC2","APS3-EBS:VolumeUsage.gp3","vol-0aa1bb2cc3dd4ee5f",30,0.0912,"shop"),
 ("AmazonEC2","APS3-EBS:VolumeUsage.gp3","vol-0123456789abcdef0",100,0.0912,"shop"),
 ("AmazonEC2","APS3-EBS:VolumeUsage.gp2","vol-0fedcba9876543210",50,0.114,""),
 ("AmazonEC2","APS3-EBS:SnapshotUsage","snap-0a0b0c0d0e0f01020",16,0.05,"shop"),
 ("AWSDataTransfer","APS3-DataTransfer-Out-Bytes","",400,0.1093,""),
 ("AWSDataTransfer","APS3-DataTransfer-Regional-Bytes","",300,0.02,""),
 ("AmazonVPC","APS3-PublicIPv4:InUseAddress","eipalloc-0b1c2d3e4f5a6b7c8",720,0.005,"shop"),
 ("AmazonVPC","APS3-PublicIPv4:IdleAddress","eipalloc-0d9e8f7a6b5c4d3e2",720,0.005,""),
 ("AmazonRDS","APS3-InstanceUsage:db.t3.micro","shop-db",720,0.036,"shop"),
 ("AmazonRDS","APS3-RDS:GP3-Storage","shop-db",20,0.131,"shop"),
 ("AmazonCloudWatch","APS3-DataProcessing-Bytes","/notes/api-debug",52,0.50,""),
 ("AmazonCloudWatch","APS3-DataProcessing-Bytes","/shop/app",8,0.50,"shop"),
 ("AmazonCloudWatch","APS3-TimedStorage-ByteHrs","/notes/api-debug",410,0.03,""),
 ("AmazonCloudWatch","APS3-CW:MetricMonitorUsage","",12,0.30,"shop"),
 ("AmazonS3","APS3-TimedStorage-ByteHrs","shop-logs-123456789012",180,0.025,"shop"),
 ("AmazonS3","APS3-TimedStorage-ByteHrs","shop-assets-123456789012",20,0.025,"shop"),
 ("AmazonS3","APS3-Requests-Tier2","shop-assets-123456789012",2000000,0.0000004,"shop"),
]
print("line_item_usage_start_date,product_servicecode,line_item_usage_type,line_item_resource_id,line_item_usage_amount,line_item_unblended_cost,resource_tags_user_project")
tot = {}
for s,u,r,a,p,t in rows:
    c = round(a*p, 2)
    tot[s] = round(tot.get(s,0)+c, 2)
    print(f"2026-11-01T00:00:00Z,{s},{u},{r},{a},{c:.2f},{t}")
import sys
print(tot, round(sum(tot.values()),2), file=sys.stderr)
