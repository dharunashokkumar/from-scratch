---
id: ir-incident-round
title: The incident round - an on-call scenario, talked through, mitigation first
track: interview-rounds
level: 2
minutes: 70
prerequisites: [ir-break-fix-round, linux-incident-drill, sd-observability]
skills: [round-incident-confirm-scope, round-incident-mitigate-first, round-incident-comms, round-postmortem-actions]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every SRE and most DevOps jobs include on-call: your phone goes off at night
and customers are losing money while you think. The incident round tests that
moment without a real box. The interviewer reads you an alert and answers
only what you ask: "show me the dashboard", "what changed?", "which regions?".
They are not testing whether you find the bug. They are testing whether you
do things in the right order: confirm the alert is real, measure the damage,
stop the bleeding with the fastest safe lever, and only then dig for the
cause, while keeping everyone informed. Most students go straight to "let me
look at the logs". That one habit costs the round.

## Picture
![diagram](diagram.d2)

Left to right: the page fires, you confirm it, scope the impact, mitigate with
the fastest lever, investigate after users are safe, and finish with
follow-ups. Underneath, communication runs the whole time. The red note is
the cap that most candidates hit.

## 💡 Understand it simply

🏠 **Real-life picture.** An incident is the **fire alarm going off in a
hostel at 2 AM**. The warden does not start by asking who left the stove on.
First: is it a real fire or a burnt toast (confirm)? Which floors, how many
students, since when (scope)? Then get people out and shut the gas main
(mitigate), even before anyone knows the cause. Only when everyone is safe
does she look at the kitchen (investigate). The whole time she is on the
loudspeaker: "Fire on floor 3, use stairs B, next update in 10 minutes"
(communicate). Next week she fits a stove timer, without shouting at the
student who forgot (blameless follow-ups).

- alert / page = the fire alarm (a signal, not yet proof)
- confirm = checking it is real: a second signal (dashboard, customer reports)
- impact = which floors and how many people: region, % of requests failing, which user path, since when
- severity (SEV1/SEV2/SEV3) = how loud the alarm: decides who gets woken up and how often you update
- incident commander (IC) = the warden: decides and coordinates, does not have to type the fix
- mitigation = getting people out and shutting the gas: rollback, traffic shift, feature flag off
- investigation = looking at the kitchen afterwards: logs, diffs, the root cause
- status update = the loudspeaker: what is broken, for whom, what you are doing, when the next update is
- blameless postmortem = the stove timer: fix the system, never "Ravi forgot"

The fast levers, and when each one fits:

```
lever                 plain meaning                                  fits when                                 speed
--------------------  ---------------------------------------------  ----------------------------------------  ------------
rollback              go back to the last release that worked        a deploy lines up with the start          minutes
traffic shift         send users to the healthy region or zone       one region / zone is bad, others fine     1-5 minutes
feature flag off      turn off the new code path, keep the release   the bad path is behind a flag             about 1 minute
scale up / restart    more servers, or a fresh process               overload, a leak, a stuck worker          minutes
wait and debug        find the root cause first                      ONLY if no lever exists and it is minor   unknown

the cap: investigating while users hurt and a rollback exists  -> mitigation max 2
```

🎬 **What happens in the round, step by step.** Kaveri Cloud, Kumar
interviewing Ravi, talked through, No-AI, 30 minutes. Kaveri runs a managed
Postgres API in one region with three zones (a, b, c). Kumar reveals a fact
only when Ravi asks for it. The right column is the state after each exchange.

```
[mm:ss] what was said or done                                   state after it
--------------------------------------------------------------  --------------------------------------------------
[00:00] I: 03:12, you are paged: "db-api p99 latency > 2 s      sheet: empty | 30:00 left | users hurting: ?
        for 5 min". Go.
[00:15] C: First, is it real? Can I see the latency graph and   confirm: asked for 2 signals (+)
        the error rate, and are customers complaining?
[00:30] I: p99 is 4.1 s, normal 0.3 s. Errors 9%. Two support   confirm: 4 (real, 2 signals, 00:30)
        tickets: "queries time out".
[00:45] C: Real. Now scope: all zones or one? Which calls?      scope started at 00:45
[01:00] I: Zone b: 27% errors. Zones a and c: under 0.2%.       open: since when, what changed
[01:15] C: Since when, and what changed around then?
[01:25] I: Since 03:05. At 03:02 a network config push went to  open: lever
        zone b only.
[01:40] C: Scope: zone b, about a third of traffic, 27% of      scope: 4 (zone, %, path, since when)
        its calls fail, since 03:05, right after the zone b     severity named
        push. That is a SEV2 by most policies. I'm IC.
[02:10] C: Fastest lever: a traffic shift. Can a and c carry    mitigation: lever picked at 02:10 (+)
        zone b's share?                                         checks capacity before shifting
[02:25] I: They run at 45% CPU each.
[02:35] C: Moving b's third onto two zones adds half: about     capacity math said out loud
        68% each. Safe. Shift traffic away from zone b now,
        then think about the push.
[03:00] I: Done. Errors fall to 0.3% by 03:16.                  mitigation: 4 | users safe at 03:16
[03:10] C: Communicate: incident channel "SEV2, zone b db-api   comms: 4 (internal + status page +
        latency, traffic drained from b at 03:15, errors back   next update time)
        to normal, IC Ravi". Status page: "some database API
        calls were slow 03:05-03:16; resolved for now; next
        update 03:45".
[04:30] C: Now investigate. Can I see the 03:02 diff?           investigation only after mitigation (+)
[04:45] I: MTU changed from 9000 to 1500 on b's storage links.  open: why does MTU hurt?
[05:00] C: Big packets now need fragmenting or get dropped,     investigation: 4 (correlated with
        so large query results stall. Hypothesis, to confirm    change, narrowed to the layer)
        with a packet capture on one b host. Next step: roll
        back the push on b, then shift traffic back slowly.
[07:00] I: And the follow-ups?
[07:10] C: Blameless postmortem. Items: canary network pushes   follow-up: 4 (owners + measures)
        on one host first with an automatic latency check
        (owner: network team, measure: a canary that fails
        on this replay); an MTU check in the push pipeline
        (owner: network team); a per-zone latency alert
        (owner: SRE). No names in the cause, only systems.
[09:30] I: Good. That's the round.                              ROUND ENDS | 20:30 left

Kumar's sheet: confirm alert 4 (two signals in 30 s), scope impact 4 (zone,
27%, since 03:05, at 01:40), mitigation 4 (traffic shift with capacity check,
02:10-02:35), investigation 4 (after mitigation, the diff, the layer),
communication 4 (IC, channel, status page, next update), follow-up 4
(three owned items with measures). Overall 24 / 6 = 4.0 -> score 100 -> pass.
```

What if Ravi had asked for the 03:02 diff at 01:30 and started explaining
MTU before draining zone b? Users would have kept failing for another ten
minutes while a safe lever existed: mitigation capped at 2, and the
interviewer writes "debugs while customers burn".

## Learn

### 1. Where you meet this round

- **Inside SRE troubleshooting loops.** The incident scenario usually sits
  inside or next to the live troubleshooting round, and what is scored is the
  order: confirm the alert, scope the impact, mitigate the fastest way
  (rollback, traffic shift, feature flag), then investigate, with incident
  command (techinterview.org, 2026-07-18).
- **How much it weighs.** SLOs, alerting and incidents are rated high weight
  for SRE roles and medium for DevOps, platform and production engineering
  (Design Gurus, 2026-11-19, candidate-report based, no public data).
- **Before and after it.** Recruiter screens for SRE roles check incident
  words: SLI, SLO, toil, postmortem (techinterview.org, 2026-07-18). And the
  behavioural round often asks for an incident retrospective, scored on
  ownership and blameless, multi-factor framing with a concrete follow-up.
- **India and elsewhere.** Razorpay's DevOps loop lists alerting and
  high-latency troubleshooting among its topics (Dataford, 2026-08-01, 4-5
  reports, small sample). GitLab's Infrastructure/SRE interviews look for
  on-call and incident experience and use behavioural and scenario questions
  (GitLab handbook, read 2026-12).
- **The format.** Talked through, with no box: the interviewer feeds you
  dashboards and log lines as you ask for them (the kit's incident pack). It
  is always a conversation, so how you ask matters as much as what you know.

### 2. What it tests and how it is scored

The kit's `incident` rubric (from `round-rubrics/rubrics.md`):

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| confirm alert | trusts it blindly or ignores it | checks it is real (dashboards, user reports) in < 2 min |
| scope impact | never asks | users, regions, % errors, since when, revenue path |
| mitigation | debugs root cause while users hurt | picks fastest safe lever (rollback/shift/flag) early |
| investigation | random | correlates with recent change, narrows by layer |
| communication | none | status update at start + intervals, roles (IC, comms), ETA honesty |
| follow-up | none | blameless postmortem items with owners and metrics |

Scale 1 not shown, 2 partial or prompted, 3 solid (hire bar), 4 strong.
Overall is the mean; pass needs at least 3.0 and no dimension at 1.

**The enforced order.** Confirm alert, scope impact, mitigate fastest,
investigate, communicate (communication starts early and continues).

**The cap.** Investigating while a known rollback exists and users are still
hurting caps **mitigation** at 2. You can still pass with a 2, but you will
not get a 4 anywhere near it, and interviewers remember it.

### 3. How the round runs, minute by minute

```
00-02   Confirm: ask for a second signal (dashboard, error rate, support tickets). Real or noise?
02-06   Scope: which region / zone / endpoint, % failing, since when, which user path, money lost.
        Name the severity and say "I am incident commander"
06-10   Mitigate: ask "what changed?" only to pick the LEVER (deploys, flags, config pushes);
        pick the fastest safe one, check capacity if you shift traffic, do it
10-12   Communicate: incident channel (SEV, IC, what is known), first status page update, next time
12-25   Investigate: now the logs and diffs; narrow by layer; confirm the cause
25-30   Verify recovery, stop any automatic promotion of the bad change, hand over
30-40   Follow-ups: blameless postmortem items, each with one owner and a measure
```

Ask for facts as an on-call engineer would: one question, one fact. "Errors
by region?" gets a table; "what is wrong?" gets "what would you look at?".

### 4. In No-AI mode

The real round. You have no tools at all, only questions, so:
- **Say the order before you start**: "I'll confirm, scope, mitigate, then
  investigate; I'll post updates as I go." It shows you have a method.
- **Write a running timeline** (the interviewer may give you a whiteboard):
  20:04 page, 20:06 confirmed, 20:08 SEV2, 20:11 rollback. You will need it
  for the status update and the postmortem.
- **Do the arithmetic out loud**: "4,147 of 18,720 is about 22%", "two zones
  at 45% take a third more each, so about 68%". Numbers turn "it's bad" into
  a severity.
- **Be honest about ETAs**: "rolled back, watching for 5 minutes" beats
  "fixed in 2 minutes" that turns out false.

### 5. In AI-pair mode

Incident rounds are talked-through and No-AI: the skill is your judgement
under pressure, and the kit does not list incident among the rounds where
AI-pair is realistic. Use `/mock-interview incident ai-pair` only as practice:
let the assistant play a teammate you can delegate to ("draft the status page
update from these facts", "list what changed in the last hour from this
deploy log"), then check every word before you "send" it. That practises the
IC habit of delegating and reviewing, not deciding by AI. Your level for this
skill rises only from No-AI mocks.

### 6. Common failure patterns

1. **Straight to the logs.** Looks like: "Let me look at the error logs" as
   the first sentence. Costs: confirm and scope at 1-2, and often the
   mitigation cap. Fix: two signals and a scope sentence before any log.
2. **Root cause before rollback.** Looks like: ten minutes on why v7.3.1
   fails while a pre-approved rollback sits there. Costs: mitigation max 2.
   Fix: "what changed?" picks the lever; "why did it break?" waits.
3. **Blaming the flag that is on everywhere.** The red herring: a change that
   touched every region cannot explain a problem in one region. Costs:
   investigation and time. Fix: match the scope of the change to the scope of
   the damage.
4. **Silence to the outside.** Costs: communication at 1, even with a perfect
   fix. Fix: declare the severity and IC early, a first status update within
   the policy time, and a next-update time every time.
5. **Status update in engineer words.** "v7.3.1 pod config key missing in
   in-south." Costs: communication at 2. Fix: customer words: which cities,
   what fails, what to do, when the next update is.
6. **Follow-ups that blame or do nothing.** "Tell Arjun to be careful", or
   "add the missing key". Costs: follow-up at 1-2. Fix: system fixes for the
   class of problem (config checked per region, canary that rolls itself
   back), each with one owner and a way to measure it.

### 7. A full worked round

CampusCart on exam-results day, Kumar interviewing Anu, talked through,
No-AI, 40 minutes. A different lever wins this time.

```
[00:00] I: 10:01 IST, results day. Page: "login success rate < 90% for 5 min". Go.
[00:15] C: Is it real? Can I see the login success graph and the support queue?
[00:30] I: Success 71%, normal 99%. 212 tickets in 10 minutes: "OTP never arrives".
[00:45] C: Real, two signals. Scope: all regions? All login methods?
[01:00] I: All regions. Password login is fine. OTP login fails for 41% of attempts.
[01:20] C: Since when? And what share of logins use OTP today?
[01:30] I: Since 09:52. OTP is 70% of logins today.
[01:45] C: So about 0.7 x 41%, roughly 29% of all logins fail, matching the 71%. On results day
        that's a SEV1 if your policy counts a core path down for over a quarter of users. Is it?
[02:10] I: Yes, SEV1. 
[02:15] C: I'm IC. What changed around 09:52: deploys, flags, vendor status?
[02:30] I: No deploys today. 09:50: flag otp_vendor_b set to 100% (was 0%). Vendor B's status
        page is green.
[02:50] C: The flag lines up and matches the scope: all regions, OTP only. Fastest lever: set
        otp_vendor_b back to 0%, which sends OTPs through vendor A again. Who owns the flag?
[03:10] I: The auth team, and the policy lets the IC flip a flag in a SEV1.
[03:15] C: Then I flip it now and tell the auth team in the channel.
[03:30] I: Done at 10:05. OTP success 98% by 10:08.
[03:45] C: Communicate: channel "SEV1, OTP logins failing since 09:52, otp_vendor_b back to 0%
        at 10:05, recovering; IC Anu, comms: please, someone from support". Status page:
        "Since 9:52 some students did not receive login codes. We switched our SMS provider back
        at 10:05 and codes are arriving again. If a code did not arrive, request a new one.
        Next update 10:30."
[05:30] C: Investigate now: vendor B's delivery reports for the failed OTPs, and whether
        their green status page covers our traffic. I'd also check if the 0% -> 100% jump
        skipped a ramp.
[07:00] I: Vendor B rate-limits at 300 SMS per second. You sent 900.
[07:15] C: So our peak was above their limit and no one checked their quota before 100%.
[08:00] I: Follow-ups?
[08:10] C: Blameless: 1) Flags for vendors ramp 1%, 10%, 50%, 100% with an automatic
        stop on a success-rate drop (owner: auth team, measure: a test that fails a ramp at
        90% success). 2) Vendor quota in the vendor's runbook and an alert at 70% of it
        (owner: SRE, measure: alert fires in a load test). 3) A results-day freeze on vendor
        changes (owner: eng manager, measure: change log shows none on the next results day).
[11:00] I: Good. That's time.
```

| Dimension | Score | Evidence |
|---|---|---|
| confirm alert | 4 | graph + support tickets in 30 s (00:15-00:45) |
| scope impact | 4 | regions, method, since when, share of logins, the math (00:45-01:45) |
| mitigation | 4 | flag back to 0% within 3 minutes of the page, owner checked (02:50-03:15) |
| investigation | 3 | after mitigation, vendor reports and the ramp; the rate limit came from the interviewer (05:30-07:15) |
| communication | 4 | IC, channel, customer-language status page with a next-update time (02:15, 03:45) |
| follow-up | 4 | three blameless items, each with an owner and a measure (08:10) |

Overall (4 + 4 + 4 + 3 + 4 + 4) / 6 = 3.8 / 4 -> score 94 -> pass. Weak
spot: ask for the vendor's limits yourself ("what is their quota?") instead
of waiting to be told.

### 8. How to prepare

The lessons this round draws on most:
- [Capstone: incident drill](/lessons/linux-incident-drill) and
  [Network incident drill](/lessons/net-incident-drill)
- [Observability: metrics, logs and traces](/lessons/sd-observability) and
  [Reliability: SLOs, timeouts, retries and circuit breakers](/lessons/sd-reliability)
- [Rolling updates and rollbacks](/lessons/k8s-rolling-updates) and the
  [Incident drill: the shop is down (503 through the ingress)](/lessons/k8s-incident-drill)
- [Load balancers and reverse proxies](/lessons/net-load-balancers) for traffic shifts
- [Monitoring and logging with CloudWatch](/lessons/cloud-monitoring-logging)
- [The break-fix round - live Linux troubleshooting with the interviewer watching](/lessons/ir-break-fix-round), the hands-on sibling of this round

Practice routine:
1. Memorise the order as one line: confirm, scope, mitigate, investigate,
   communicate, follow up. Say it at the start of every drill.
2. For every outage story you read (company postmortems are public), write
   the first 10 minutes as you would have run them, with a lever.
3. Practise one status update a week in customer words, under 100 words,
   with a next-update time.
4. Run `/mock-interview incident no-ai`, and alternate styles
   (`google-sre`, `razorpay-devops`) to hear different interviewers.

## Do it
Open the lab: a Saturday-night page about checkout errors at TiffinBox. Ask
for facts with `reveal`, confirm and scope the incident with real numbers,
pick the lever, write the round in the six-part order, write the first
customer status update, and write blameless postmortem action items with
owners and measures.

## Check yourself
Take the quiz: the order, which lever fits which scope, the mitigation cap,
the severity math, and what a good status update contains.

## Interview angle
An incident round is passed in the first ten minutes: two signals to confirm,
one sentence of scope with numbers, the fastest safe lever pulled, and a
first update sent. Everything after that is investigation you do calmly,
because the customers are already safe.
