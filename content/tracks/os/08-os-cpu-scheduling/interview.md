# Interview: CPU scheduling

### Q: P1 (AT 0, BT 8), P2 (AT 1, BT 4), P3 (AT 2, BT 9), P4 (AT 3, BT 5). Find the average waiting time under SRTF and under Round Robin with q = 4.
**Mode:** no-ai

State conventions first: time in ms, context switch 0, ties go to the earlier arrival, in RR a new arrival joins the queue before the preempted process.

SRTF:
1. t=0 P1 starts (rem 8). t=1 P2 arrives with 4 < 7 left: preempt P1.
2. t=2 P3 (9) and t=3 P4 (5) do not beat P2's remaining 3 and 2. P2 runs to 5.
3. t=5: P1 7, P3 9, P4 5. P4 runs 5-10. Then P1 10-17, P3 17-26.
```
| P1 | P2     | P4      | P1        | P3          |
0    1        5         10          17            26
WT: P1 = 17-0-8 = 9, P2 = 5-1-4 = 0, P3 = 26-2-9 = 15, P4 = 10-3-5 = 2   avg = 26/4 = 6.50
```
RR q=4:
```
| P1   | P2   | P3   | P4   | P1   | P3   |P4| P3|
0      4      8      12     16     20     24 25  26
queue after t=4: [P2, P3, P4, P1]   P2 finishes at 8   P3 back with 5 left, P4 back with 1 left
WT: P1 = 20-0-8 = 12, P2 = 8-1-4 = 3, P3 = 26-2-9 = 15, P4 = 25-3-5 = 17   avg = 47/4 = 11.75
```
SRTF wins on waiting time (it is optimal when bursts are known). RR has worse waiting but bounded response: every process got the CPU within 9 ms of arriving.

**Follow-ups:**
- Average response time for each? (SRTF: (0+0+15+2)/4 = 4.25. RR: (0+3+6+9)/4 = 4.50.)
- How many context switches in the RR chart? (7: one at every boundary between different processes.)
- What changes if each context switch costs 1 ms? (Every boundary adds 1 ms of idle CPU, so every later completion moves; RR with small q is hurt most.)

### Q: What is the difference between preemptive and non-preemptive scheduling? Classify FCFS, SJF, SRTF, priority and RR.
**Mode:** no-ai

The scheduler can run at four moments: a process (1) blocks for I/O, (2) is interrupted by the timer, (3) becomes ready after I/O, (4) exits. Non-preemptive (cooperative) scheduling decides only at 1 and 4: once a process has the CPU it keeps it until it blocks or ends. Preemptive scheduling may also take the CPU away at 2 and 3.

- Non-preemptive: FCFS, SJF, non-preemptive priority.
- Preemptive: SRTF, preemptive priority, Round Robin (the timer ends each quantum), MLFQ.

Preemption gives better response time and protects against a process that never yields, but needs care with shared data (a process can be stopped in the middle of updating it, which is why the next lessons cover locks). All modern kernels, Linux included, are preemptive, and Linux can also preempt code running inside the kernel.

**Follow-ups:**
- Is RR with a huge quantum preemptive? (Technically yes, the timer still fires, but it behaves like FCFS.)
- Why did old Windows 3.1 and classic Mac OS hang when one app looped forever? (Cooperative scheduling: the app never yielded the CPU.)

### Q: What is starvation? Which algorithms can starve a process, and how do you fix it?
**Mode:** no-ai

Starvation (indefinite blocking) is when a ready process waits forever because others are always chosen first. It is not deadlock: the system keeps doing useful work, just never for that process.

- Can starve: SJF and SRTF (a long job behind an endless stream of short jobs), priority scheduling (low priority behind high), multilevel queue with fixed priority between queues (batch queue behind interactive).
- Cannot starve: FCFS (everyone moves forward in the queue) and Round Robin (each process waits at most (n - 1) * q per round).

Fix: **aging**. Improve a process's priority the longer it waits, for example by 1 every 10 ms. In MLFQ, periodically move long-waiting processes up a queue. Galvin repeats a well-known rumour: when MIT shut down its IBM 7094 in 1973, a low-priority job submitted in 1967 was still waiting.

**Follow-ups:**
- What is priority inversion? (A high-priority task waits for a lock held by a low-priority task, while a medium task keeps the low one off the CPU. Fix: priority inheritance. Mars Pathfinder 1997 is the classic case.)
- Does Linux's fair scheduler starve nice 19 tasks? (No: nice only lowers the weight; every runnable task keeps a share. Real-time SCHED_FIFO tasks can starve normal ones, which is why Linux reserves about 5 percent of CPU for non-RT tasks by default, `sched_rt_runtime_us`.)

### Q: How does Linux actually schedule processes? A box is at 100 percent CPU and an important service is slow. What scheduler knobs do you have?
**Mode:** no-ai

Linux schedules tasks (each thread is a task), with a run queue per CPU core and load balancing between cores. Scheduling classes are checked in order:
1. `SCHED_DEADLINE`, then real-time `SCHED_FIFO` / `SCHED_RR` (static priority 1-99, higher wins, `chrt`). SCHED_RR has a 100 ms default quantum.
2. Normal tasks, `SCHED_OTHER`: a fair scheduler. It was CFS (since 2.6.23): run the task with the smallest virtual runtime, from a red-black tree. Since kernel 6.6 it is EEVDF: among eligible tasks (those not ahead of their fair share) run the one with the earliest virtual deadline.
3. `SCHED_BATCH` and `SCHED_IDLE` for background work.

Nice (-20 to 19) changes a task's weight. Two busy tasks at nice 0 and 5 split the CPU about 75 / 25.

Knobs for the slow service: find the hog (`top`, `ps --sort=-pcpu`), `renice +10` the batch job, run batch work with `nice -n 19` or `SCHED_IDLE`, use cgroups (`systemd` `CPUWeight=`, `CPUQuota=`, container CPU limits) so one service cannot take the whole box, pin with `taskset` or `cpuset` for isolation. Do not give an app a real-time policy to "make it faster": a looping RT task can starve everything else.

**Follow-ups:**
- What is the difference between a container's CPU request and limit? (Request maps to cgroup weight, a share under contention; limit maps to a CFS quota per period, a hard cap that causes throttling even when CPUs are free.)
- What does load average count on Linux? (Runnable tasks plus tasks in uninterruptible D state, averaged over 1, 5 and 15 minutes.)

### Q: An AI wrote this Round Robin simulator for you. It passes the AI's own example but your exam answer key disagrees, and sometimes it hangs. Review it.
**Mode:** ai-pair

```cpp
// procs sorted by arrival; ready is a std::queue<int>
int t = 0, next = 0, done = 0;
ready.push(next++);                       // first process
while (done < n) {
    int i = ready.front(); ready.pop();
    int run = min(q, rem[i]);
    t += run; rem[i] -= run;
    if (rem[i] > 0) ready.push(i);        // preempted one goes back
    while (next < n && arr[next] <= t) ready.push(next++);
    if (rem[i] == 0) { ct[i] = t; done++; }
}
```

How I check it: run the textbook cases where RR is easy to get wrong. (1) P1 (0, 4), P2 (2, 2), q=2: expected P1 0-2, P2 2-4, P1 4-6. (2) Idle gap: P1 (0, 2), P2 (10, 2). (3) First process arriving after 0: P1 (5, 1).

Bugs:
1. Order at the end of a slice: it pushes the preempted process **before** admitting arrivals. Case (1) gives P1 0-4, P2 4-6 (wrong under the standard rule). Admit arrivals first, then push the preempted one.
2. Idle CPU: if the queue is empty but processes remain (case 2, after P1 finishes at 2), `ready.front()` on an empty queue is undefined behaviour: it hangs or crashes. If empty, jump `t` to `arr[next]` and admit.
3. The first process is pushed without checking its arrival: case (3) starts P1 at time 0 and reports CT = 1 instead of 6. Start with `t = arr[0]` or use the idle rule.
4. No first-run time is stored, so response time cannot be computed.

Prompt for the AI: "In this RR loop: admit arrivals with arr <= t before re-queuing the preempted process; when the queue is empty, advance t to the next arrival; record firstRun. Add tests for P1(0,4),P2(2,2),q=2 and for an idle gap."

**Follow-ups:**
- Why simulate preemptive algorithms 1 ms at a time? (Simple and exact for integer times; an event-driven version jumps to the next arrival or completion and is faster for large times.)
- How would you test the simulator without hand answers? (Invariants: total busy time = sum of bursts, every CT >= AT + BT, WT >= 0, RR with huge q equals FCFS, SRTF average WT <= any other algorithm's on the same set.)

### Q: Explain the multilevel feedback queue. Why does it favour interactive programs?
**Mode:** no-ai

MLFQ keeps several ready queues with different priorities and quanta, and moves processes between them based on how they behave. Galvin's example:
1. Queue 0: RR, q = 8 ms. New processes enter here. Highest priority.
2. Queue 1: RR, q = 16 ms. A process that uses its whole 8 ms without blocking is demoted here.
3. Queue 2: FCFS. A process that uses its whole 16 ms is demoted here; it runs only when queues 0 and 1 are empty.
4. Aging: a process waiting too long in a low queue is promoted.

An interactive program (editor, shell) runs for a millisecond and blocks on the keyboard, so it never uses a full quantum and stays in Queue 0: it gets the CPU almost immediately. A CPU-bound job (video encoding) burns its quanta and sinks, where it gets long, efficient slices when nothing interactive is waiting. MLFQ approximates SJF without knowing burst times: it learns them from behaviour.

The parameters that define an MLFQ: number of queues, the algorithm of each queue, when to demote, when to promote, and which queue a new process enters.

**Follow-ups:**
- How can a process game MLFQ? (Do I/O just before its quantum ends to stay in the top queue. Fix: count total CPU used at a level, not per burst.)
- MLQ vs MLFQ in one line? (MLQ: a process is fixed to one queue for life. MLFQ: it moves between queues.)
