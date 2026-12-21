### Q: Design log ingestion for 50,000 servers. Start with your plan for the hour and your first estimates.
**Mode:** no-ai

Plan: 10 minutes requirements, 15 estimates, 20 design and provisioning, 10
failure modes, 5 operations. I ask for lines per server, line size, the peak
factor, the freshness SLO, retention and durability, and the hardware facts:
what one ingest server handles, disk per storage node, zones and the capacity
rule. With 100 lines/s per server and 200 bytes per line: 5 million lines/s,
1 GB/s, 8 Gbps on average; at 3x peak, 3 GB/s or 24 Gbps. Per day 86.4 TB
raw; compressed 5:1 with 3 copies for 30 days, about 1.5 PB on disk. So
storage is the big cost, and a queue is needed to absorb the peak and to
acknowledge lines only once they are durable.

**Follow-ups:**
- Each ingest server safely does 100 MB/s. How many per zone with three zones, one down, N+2?
- What would change if retention were 1 year?
- Where would you compress: on the agent or on the ingest tier?

### Q: How do you provision a tier so it survives losing a whole zone at peak?
**Mode:** no-ai

Peak load divided by what one machine safely carries gives the machines for
peak with nothing broken. With three zones and one down, the other two must
carry everything, so each zone needs half of that number. Then N+2 per zone:
one machine in maintenance and one more failing during the peak. For 3 GB/s
and 100 MB/s per server: 30 servers; 15 per zone with one zone down; 17 per
zone with N+2; 51 in total. Then I check the other resources the same way:
network per machine (24 Gbps / 51 is under 0.5 Gbps each) and disk. Average
load ends up around 20% of safe capacity: that is the price of surviving a
zone at peak, and I say it out loud.

**Follow-ups:**
- Why plan against peak and not average?
- What if there were only two zones?

### Q: Your interviewer asks "what happens at 10x?". How do you answer in a NALSD round?
**Mode:** no-ai

With numbers first: 10x the average is 10 GB/s against 51 x 100 MB/s = 5.1 GB/s
of safe ingest capacity, so the system cannot take it all, and I say so.
Then graceful degradation: agents buffer on local disk with backoff and
jitter, the ingest tier sheds low-priority lines (DEBUG first) and keeps
ERROR lines, per-team quotas so one bad deploy cannot starve everyone,
acknowledged lines are never dropped, and freshness for that team breaks
first. Then operations: alert on shed lines and queue lag, page the team that
caused it, and scale out if the spike is real growth, not a bug.

**Follow-ups:**
- Where exactly do retries and timeouts go so a slow tier does not get a retry storm?
- How would you tell a real 10x growth from a bad deploy?

### Q: How is a NALSD round scored differently from a product design round?
**Mode:** no-ai

Both score requirements, design and trade-offs. NALSD adds two dimensions that
decide the round: estimation (QPS, bytes, Gbps, storage, machines, with the
maths shown and used to decide) and provisioning (machines, disks and network
per zone with headroom). Reliability is also tested with numbers: "zone b is
down at peak, what is your capacity now?". "Add more servers" is a 1 there.
A product round lets you stay at the level of boxes and APIs; a NALSD round
wants the count for every box.

**Follow-ups:**
- What would you cut first if you were running out of time?
- Which numbers would you memorise before the round?

### Q: An AI assistant wrote this design for the log pipeline. Review it out loud.
**Mode:** ai-pair

I read it against the requirements first: does it meet the 60 s freshness
SLO and "never lose an acknowledged line"? Then I check its numbers myself
rather than trusting them: if it says "10 ingest servers", I divide peak by
per-server capacity and apply the zone rule; assistants often size for
average load and forget a whole zone failing. I look for the usual gaps:
acknowledging before the data is durable, retries on every layer (a retry
storm), no queue between ingest and storage, one copy of data per zone
missing, no shedding plan for a spike. Each finding gets the number that
shows it ("10 servers carry 1 GB/s; peak is 3 GB/s"). The fixes are my own,
and I can explain every one without the assistant.

**Follow-ups:**
- The assistant's estimate is off by 8x. What is the usual cause?
- Which parts of a NALSD round would you never delegate to the assistant?
