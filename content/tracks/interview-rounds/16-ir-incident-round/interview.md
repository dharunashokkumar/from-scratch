### Q: You are paged at 20:04: "checkout 5xx above 5%". Talk me through the first ten minutes.
**Mode:** no-ai

Confirm first: I ask for the error graph and the support queue, two
independent signals, and decide in under two minutes whether customers are
really hurt. Then scope: which region or zone, what percentage of requests,
which path (paying, not browsing), since when, and roughly how many orders a
minute we are losing. From that I name the severity and say I am incident
commander. Then I ask what changed (deploys, flags, config pushes), only to
choose a lever: if one release went only to the region that is hurting and
lines up with the start, I roll it back, because that is fast and
pre-approved. I post in the incident channel at once and send the first
customer update within the policy time, with the next-update time. Root cause
comes after users are safe.

**Follow-ups:**
- What if nothing changed in the last day?
- The rollback did not help. What next?
- Who do you wake up, and when?

### Q: Rollback, traffic shift, or feature flag: how do you choose the lever?
**Mode:** no-ai

Match the lever to the scope of the damage and the scope of the change. A
release that only one region got, starting right before the errors: roll it
back in that region. A whole zone or region bad, others fine, no single
change to blame: shift traffic away, after checking the healthy ones can take
the load (two zones at 45% each take about 68% each). A new code path behind
a flag, in every region, failing everywhere: flag it off, usually in about a
minute. I also check who may pull which lever: rollbacks of recent releases
are often pre-approved; a flag may need its owner. The slow choice, "debug
first", is only for minor issues with no lever.

**Follow-ups:**
- What can go wrong with a traffic shift?
- Why is a flag that is on in all regions a poor suspect for a one-region outage?

### Q: Write the first status page update for this incident, out loud.
**Mode:** no-ai

"Payments failing for some customers in South India (20:12 IST). Since about
19:53, some customers in Chennai, Bengaluru, Hyderabad, Kochi and nearby
cities see an error when they pay. We have found the cause and are rolling
back a recent change now. If money was deducted for an order that failed, it
will be refunded automatically. Ordering elsewhere works normally. Next update
by 20:45 IST." Customer words, which places and which action, what to do,
honest about what we know, no release numbers or service names, and a time
for the next update.

**Follow-ups:**
- What do you never put in a public status update?
- How often do you update if nothing changes?

### Q: What makes a postmortem action item good?
**Mode:** no-ai

It fixes the class of problem in the system, not the one mistake of one
person, and it is checkable. "Validate a release's required config keys per
region in CI and at startup" instead of "add the missing key"; "canary rolls
itself back when its 5xx ratio is above 2%" instead of "be careful with
canaries". Each item has one owner (a team or role), a due date, and a
measure that shows it worked: a test that fails on a replay of this incident,
an alert that would have fired. And the write-up is blameless: it describes
what the system allowed, never "X forgot".

**Follow-ups:**
- How many action items is too many?
- Who checks that they actually get done?

### Q: Your team lets the on-call use an AI assistant during incidents. How would you use it, and what would you never let it do?
**Mode:** ai-pair

As a fast teammate I delegate to and review: summarising a long deploy log
into "what changed in the last hour", drafting the status page update from
facts I give it, turning my timeline notes into a first postmortem draft. I
read every word before it goes anywhere, because a wrong time or a guessed
cause in a public update is worse than a slow one. I would never let it pick
or pull the mitigation lever, declare severity, or post to customers
directly: those are IC decisions. In interviews, incident rounds are No-AI, so
I practise the order and the judgement alone.

**Follow-ups:**
- The assistant's summary says the flag change is the likely cause. How do you check?
- What data would you not paste into an assistant during an incident?
