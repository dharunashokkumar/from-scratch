### Q: What is the difference between logs, metrics and traces?
**Mode:** no-ai

Metrics are numbers over time, for example errors per minute. They are cheap, and I use them for
dashboards and alerts. Logs are lines about single events, and they tell me exactly what happened. A
trace follows one request through several services and shows where the time was spent. In a failure I
usually go from the metric, which says that something is wrong, to the trace or the log, which says
where and why.

**Follow-ups:**
- How do you connect them? (With a request id that stands in the log lines and in the trace, and with the version of the app as a label.)

### Q: Explain SLI, SLO and error budget.
**Mode:** no-ai

The SLI is what I measure, for example the share of successful orders. The SLO is my goal for it, for
example 99.9 percent in 30 days. The error budget is what the goal allows to fail, here 0.1 percent of
the orders. If there is budget left, we can release and take some risk. If it is used up, we work on
stability first. So speed and safety are decided with one agreed number.

**Follow-ups:**
- And the SLA? (A contract with the customer, often with a penalty. The internal goal is usually stricter.)
- Why not 100 percent? (Every further step costs much more, and users hardly notice it, because their own network fails more often.)

### Q: What are the DORA metrics?
**Mode:** no-ai

They describe how well a team delivers software. The throughput side has change lead time, deployment
frequency, and failed deployment recovery time. The instability side has the change fail rate and the
newer deployment rework rate. Many people still speak of four metrics, from before the last one was
added. The research shows that speed and stability usually go together, because small changes help both.

**Follow-ups:**
- How would you misuse them? (By making them a target for people or by comparing different teams. Then the numbers get better and the work does not.)

### Q: Tell me how you would run an incident review.
**Mode:** no-ai

First the damage is stopped, then we meet within a few days. We write down what users noticed and a
timeline with facts. Then we ask why it was possible: why no test caught it, why the alert was late. We
do not look for a guilty person, because people who fear punishment hide information. We also write what
went well. At the end there are a few actions, each with an owner and a date, and somebody checks later
that they were done.

**Follow-ups:**
- What if one person really made a mistake? (Then I ask why the system let one mistake reach the users, and change that.)
