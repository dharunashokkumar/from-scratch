---
id: os-cpu-scheduling
title: CPU scheduling (FCFS, SJF, SRTF, priority, Round Robin)
track: os
level: 1
minutes: 60
prerequisites: [os-threads]
skills: [cpu-scheduling, gantt-charts, turnaround-waiting-response-time, round-robin, sjf-srtf, priority-scheduling, mlfq, linux-cfs-eevdf]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A laptop has 8 or 16 CPU cores, but hundreds of processes and threads want to run. Some part of the kernel has to decide, many times every second, "who runs next, and for how long?". That part is the **CPU scheduler**. Its choices decide whether your terminal feels instant, whether a database query waits behind a backup job, and whether a low-priority job ever finishes at all.

In Indian campus placements (TCS, Infosys, Wipro, Accenture, Zoho, product companies) and in GATE, CPU scheduling is the single most asked OS numerical: "draw the Gantt chart for SRTF and find the average waiting time". You must do it by hand, fast, without mistakes. In backend and SRE interviews the same ideas come back as "why is this service slow when the box is busy?", `nice`, CPU limits in containers, and "how does Linux schedule?".

## Picture
![diagram](diagram.d2)

The kernel keeps runnable processes in a **ready queue**. The **short-term scheduler** picks one, the **dispatcher** loads it onto the CPU. A process leaves the CPU when it finishes, waits for I/O, or is **preempted** (pushed off) by a timer interrupt or a more important arrival.

The Gantt charts below are for the one process set used in this whole lesson (P1 to P4). Same work, different order, different waiting times:

![gantt charts](diagram-gantt.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** One railway **reservation counter** with **one clerk**. People stand in a queue, each with a form. Some forms take 1 minute (one ticket), some take 7 minutes (a family of six with changes). The clerk can only serve one person at a time. The station master writes a **rule** on a board that says whose turn is next. Different rules give very different waiting for the same people.

- CPU = the one clerk (does the work, one person at a time)
- process = a person with a form
- arrival time (AT) = the clock time the person joins the queue
- burst time (BT) = how many minutes of the clerk's time their form needs
- ready queue = the line of people waiting at the counter
- scheduler = the rule on the board ("who is next?")
- dispatcher = the act of calling the next person to the window and spreading their form on the desk
- context switch = clerk puts away one form and picks up another (takes a little time, serves no one)
- preemption = the clerk stops a half-done form, sends that person back to the line, and serves someone else
- time quantum (Round Robin) = "each person gets at most 2 minutes, then goes to the back"
- priority = a token colour: red token (1) goes before green token (3); the number is smaller for more important
- starvation = a green-token person who never reaches the window because red tokens keep coming
- aging = every 10 minutes of waiting, the station master upgrades your token one colour
- completion time (CT) = clock time when your form is fully done
- turnaround time (TAT) = CT minus AT (total time you spent at the station)
- waiting time (WT) = TAT minus BT (time you stood in the line, not being served)
- response time (RT) = first time at the window minus AT (how long until the clerk first looks at you)

The rules the station master can write on the board:

```
rule            plain meaning                                   preempts?   what goes wrong
FCFS            serve in order of arrival                       no          one 7-minute form makes 1-minute people wait (convoy effect)
SJF             when free, take the shortest form               no          long forms may wait very long; must know form length in advance
SRTF            always serve the least remaining work           yes         even more starvation of long forms; many switches
Priority (NP)   when free, take the best token (lowest number)  no          low tokens can starve; fix with aging
Priority (P)    a better token arriving pushes the current out  yes         same starvation, more switches
Round Robin q   each person gets q minutes, then back of line   yes         q too big = FCFS; q too small = clerk only shuffles forms
MLQ / MLFQ      several lines with their own rules              yes         needs tuning; MLFQ moves people between lines
```

🎬 **What the system does, step by step.** Round Robin with q = 2 on our set: P1 (AT 0, BT 7), P2 (AT 2, BT 4), P3 (AT 4, BT 1), P4 (AT 5, BT 4). Rule for arrivals: a process that arrives during a slice, or exactly when it ends, joins the queue **before** the process that was just preempted. "rem" = remaining burst.

```
time   event                                        ready queue after it (front ... back)   rem P1 P2 P3 P4
0      P1 arrives, queue was empty, P1 runs 0-2     []                                       7  -  -  -
2      slice ends. P2 arrives at 2: joins first.    [P2, P1]                                 5  4  -  -
       P1 (rem 5) goes to the back.
2      P2 runs 2-4                                  [P1]                                     5  4  -  -
4      slice ends. P3 arrives at 4: joins first.    [P1, P3, P2]                             5  2  1  -
       P2 (rem 2) goes to the back.
4      P1 runs 4-6 (P4 arrives at 5, joins)         [P3, P2, P4]                             5  2  1  4
6      slice ends. P1 (rem 3) to the back           [P3, P2, P4, P1]                         3  2  1  4
6      P3 runs 6-7, needs only 1, FINISHES, CT=7    [P2, P4, P1]                             3  2  0  4
7      P2 runs 7-9, FINISHES, CT=9                  [P4, P1]                                 3  0  0  4
9      P4 runs 9-11, rem 2, to the back             [P1, P4]                                 3  0  0  2
11     P1 runs 11-13, rem 1, to the back            [P4, P1]                                 1  0  0  2
13     P4 runs 13-15, FINISHES, CT=15               [P1]                                     1  0  0  0
15     P1 runs 15-16, FINISHES, CT=16               []                                       0  0  0  0
16     every rem is 0: nothing left, simulation stops

Gantt:  | P1 | P2 | P1 | P3 | P2 | P4 | P1 | P4 | P1 |
        0    2    4    6    7    9    11   13   15   16

         CT   TAT = CT - AT    WT = TAT - BT    RT = first run - AT
P1       16   16 - 0 = 16      16 - 7 = 9       0 - 0 = 0
P2        9    9 - 2 = 7        7 - 4 = 3       2 - 2 = 0
P3        7    7 - 4 = 3        3 - 1 = 2       6 - 4 = 2
P4       15   15 - 5 = 10      10 - 4 = 6       9 - 5 = 4
average       36 / 4 = 9.00    20 / 4 = 5.00    6 / 4 = 1.50
```

What if you forget to subtract the arrival time? P4 would get "WT = 15 - 4 = 11" instead of 6, and doing it for every process (WT = CT - BT: 9, 5, 6, 11) makes the average waiting time jump from 5.00 to 31 / 4 = 7.75: wrong answer, full marks lost.

## Learn

### 1. Who decides, and when
A **CPU burst** is a stretch of time where a process only computes. An **I/O burst** is a stretch where it waits for disk, network or keyboard. Programs alternate: compute, wait, compute, wait. While one process waits, the CPU should run another. That is why we schedule at all.

Three schedulers appear in textbooks:
1. **Long-term scheduler (job scheduler)**: decides which new jobs are admitted into memory. It controls the **degree of multiprogramming** (how many processes are in memory). Batch systems have it; Linux and Windows desktops mostly do not (every program you start is admitted).
2. **Short-term scheduler (CPU scheduler)**: picks the next process from the ready queue. It runs very often (every few milliseconds), so it must be fast. This lesson is about it.
3. **Medium-term scheduler**: **swaps** a process out of memory to disk to reduce load, and swaps it back in later.

The **dispatcher** is the code that gives the CPU to the chosen process: it does the **context switch** (save old registers, load new ones), switches to user mode, and jumps to the right instruction. The time it takes is the **dispatch latency**. The scheduler decides; the dispatcher carries out the decision.

A scheduling decision can happen at four moments: (a) running process starts waiting for I/O, (b) a timer interrupt fires, (c) an I/O finishes and a process becomes ready, (d) a process ends. If the scheduler only acts at (a) and (d), it is **non-preemptive** (cooperative): a process keeps the CPU until it gives it up. If it can also act at (b) and (c), it is **preemptive**. Every modern OS kernel (Linux, Windows, macOS) is preemptive.

### 2. The criteria and the three formulas
- **CPU utilization**: percent of time the CPU is busy (maximize).
- **Throughput**: processes finished per unit time (maximize).
- **Turnaround time**: from arrival to completion (minimize).
- **Waiting time**: time spent in the ready queue (minimize). This is the one the scheduler really controls.
- **Response time**: from arrival to the first time it runs (minimize; matters for interactive programs).

```
TAT = CT - AT          turnaround = completion - arrival
WT  = TAT - BT         waiting    = turnaround - burst
RT  = first run - AT   response   = first time on CPU - arrival
```
For non-preemptive algorithms WT = RT, because a process runs once, start to end. For preemptive ones they differ. In exam numericals, context-switch time is taken as 0 unless the question gives it.

### 3. The process set we use everywhere
```
process   AT   BT   priority (lower number = higher priority)
P1        0    7    3
P2        2    4    1
P3        4    1    4
P4        5    4    2
total burst = 16, so every schedule ends at time 16 (there is no idle gap here)
```
Priority convention: in this lesson, as in Galvin's *Operating System Concepts*, **a lower number means a higher priority**. Some books and questions use the opposite. Always write the convention in your answer.

### 4. FCFS (First Come, First Served)
Non-preemptive. The ready queue is a plain FIFO queue. Steps: at time 0 only P1 is there, it runs 0-7. At 7, P2, P3, P4 are all waiting; P2 arrived first. And so on.
```
| P1          | P2     | P3 | P4     |
0             7        11   12       16

      AT BT CT  TAT  WT
P1     0  7  7    7   0
P2     2  4 11    9   5
P3     4  1 12    8   7
P4     5  4 16   11   7
avg            8.75 4.75
```
**Convoy effect**: short processes stuck behind one long one. Classic example: P1 = 24 ms, P2 = 3 ms, P3 = 3 ms, all at time 0. Order P1, P2, P3 gives WT = (0 + 24 + 27) / 3 = **17 ms**. Order P2, P3, P1 gives (6 + 0 + 3) / 3 = **3 ms**. Same work, 5.7 times more waiting.

### 5. SJF (Shortest Job First, non-preemptive)
When the CPU becomes free, pick the arrived process with the smallest burst. Ties: earlier arrival, then lower process number.
1. t = 0: only P1 has arrived. It runs 0-7 (no preemption, even though shorter jobs arrive at 2, 4, 5).
2. t = 7: waiting are P2 (4), P3 (1), P4 (4). Smallest is P3: runs 7-8.
3. t = 8: P2 (4) and P4 (4) tie on burst; P2 arrived earlier: runs 8-12.
4. t = 12: P4 runs 12-16.
```
| P1          | P3 | P2     | P4     |
0             7    8        12       16

      AT BT CT  TAT  WT
P1     0  7  7    7   0
P2     2  4 12   10   6
P3     4  1  8    4   3
P4     5  4 16   11   7
avg            8.00 4.00
```
SJF is **optimal**: for a set of jobs that are all ready at the same time, no other order gives a smaller average waiting time (proof idea: moving a short job ahead of a long one lowers the short job's wait more than it raises the long job's wait). With staggered arrivals, the preemptive version below (SRTF) is the optimal one. Problem: the OS does not know the next burst. Real systems **predict** it with exponential averaging: `next guess = a * last actual + (1 - a) * last guess`. With a = 0.5, last guess 10 ms and last actual 6 ms, the next guess is 0.5 * 6 + 0.5 * 10 = 8 ms.

### 6. SRTF (Shortest Remaining Time First, preemptive SJF)
At every arrival, compare the new process's burst with the **remaining** time of the running one. If the new one is strictly smaller, preempt.
1. t = 0: P1 runs (rem 7).
2. t = 2: P2 arrives with 4. P1 has 5 left. 4 < 5, so P1 is preempted. P2 runs.
3. t = 4: P3 arrives with 1. P2 has 2 left. 1 < 2: P3 runs 4-5 and finishes.
4. t = 5: P4 arrives with 4. Remaining: P1 5, P2 2, P4 4. P2 runs 5-7 and finishes.
5. t = 7: P1 5, P4 4: P4 runs 7-11. Then P1 runs 11-16.
```
| P1 | P2 | P3 | P2 | P4     | P1         |
0    2    4    5    7        11           16

      AT BT CT  TAT  WT  RT
P1     0  7 16   16   9   0
P2     2  4  7    5   1   0
P3     4  1  5    1   0   0
P4     5  4 11    6   2   2
avg            7.00 3.00 0.50
```
SRTF gives the minimum average waiting time of all algorithms for a given set (assuming bursts are known and a switch costs 0), but long jobs can **starve** if short ones keep arriving.

### 7. Priority scheduling
Each process has a priority number; lowest number runs first. Ties: earlier arrival, then lower process number.

**Non-preemptive**: P1 runs 0-7. At 7 the waiting ones are P2 (1), P3 (4), P4 (2): P2 runs 7-11, then P4 11-15, then P3 15-16.
```
| P1          | P2     | P4     | P3 |
0             7        11       15   16

      AT BT pri CT  TAT  WT
P1     0  7  3   7    7   0
P2     2  4  1  11    9   5
P3     4  1  4  16   12  11
P4     5  4  2  15   10   6
avg                9.50 5.50
```
**Preemptive**: at t = 2, P2 (priority 1) beats P1 (3): P1 is preempted. P3 (4) at t = 4 and P4 (2) at t = 5 do not beat P2. P2 ends at 6. At 6: P1 (3), P3 (4), P4 (2): P4 runs 6-10. Then P1 10-15, then P3 15-16.
```
| P1 | P2     | P4     | P1         | P3 |
0    2        6        10           15   16

      AT BT pri CT  TAT  WT  RT
P1     0  7  3  15   15   8   0
P2     2  4  1   6    4   0   0
P3     4  1  4  16   12  11  11
P4     5  4  2  10    5   1   1
avg                9.00 5.00 3.00
```
See P3: it needs only 1 ms but waits 11 ms, because it has the worst priority. If higher-priority work kept arriving, it would wait forever: **starvation** (also called indefinite blocking). The fix is **aging**: raise a waiting process's priority over time, for example improve it by 1 for every 10 ms it waits, so even priority 4 becomes priority 0 after 40 ms of waiting and must run.

### 8. Round Robin (RR)
Preemptive FCFS with a **time quantum** q. Take the front of the queue, run it for at most q, then: if it finished, it leaves; else it goes to the back. The full trace for q = 2 is in the "step by step" section above: avg TAT 9.00, WT 5.00, RT 1.50.

The tie rule matters: when a new process arrives at the same moment a slice ends, this lesson (and most textbooks) puts **the new arrival first, then the preempted process**. Exams sometimes use the opposite; say which rule you use.

Choosing q:
- q very large: nobody is ever cut off, RR becomes FCFS.
- q very small: the CPU spends its time on context switches. Count the switches in our set (each change of process in the Gantt chart): q = 1 gives 14, q = 2 gives 8, q = 4 gives 4.
- Rule of thumb: q larger than about 80 percent of CPU bursts. Typical quanta are 10 to 100 ms; a context switch costs a few microseconds.

Same set, other quanta (from the lab's simulator): q = 1 gives avg WT 5.50, q = 4 gives avg WT 4.50. RR does not minimize waiting time; it minimizes **response time** and is fair, which is why time-sharing systems use it.

### 9. Multilevel queue and multilevel feedback queue
**Multilevel queue (MLQ)**: several ready queues, one per class, for example system processes, interactive (RR), batch (FCFS). A process stays in its queue for life. Between queues: fixed priority (batch runs only when interactive is empty, so batch can starve) or time slicing (say 80 percent of CPU to interactive, 20 percent to batch).

**Multilevel feedback queue (MLFQ)**: processes **move** between queues based on behaviour. Galvin's example:
1. Queue 0: RR with q = 8 ms. Every new process starts here.
2. If it does not finish its burst within 8 ms, it drops to Queue 1: RR with q = 16 ms.
3. If it still does not finish, it drops to Queue 2: FCFS, run only when queues 0 and 1 are empty.
4. A process that waits too long in a low queue is moved up (aging).
Result: short interactive bursts finish quickly in Queue 0; CPU-heavy jobs sink. MLFQ is defined by: number of queues, algorithm per queue, when to demote, when to promote, and which queue a new process enters.

### 10. How Linux really does it
Linux does not run textbook "priority scheduling" for normal programs.
- Normal tasks (policy `SCHED_OTHER`, also called `SCHED_NORMAL`) use a **fair** scheduler. From kernel 2.6.23 (2007) it was **CFS**, the Completely Fair Scheduler: each task has a **virtual runtime** (CPU time used, scaled by its weight); the task with the smallest virtual runtime runs next, kept in a red-black tree. Since **kernel 6.6 (2023)**, CFS's pick logic was replaced by **EEVDF** (Earliest Eligible Virtual Deadline First): among tasks that have not received more than their fair share, run the one with the earliest virtual deadline. Shorter requested slices get earlier deadlines, which helps latency.
- **Nice values** from -20 (most CPU) to 19 (least), default 0, set with `nice` and `renice`. Nice changes a task's **weight**, not a strict order: each step is roughly a 10 percent change in CPU share. Two busy tasks at nice 0 and nice 5 share the CPU about 75 / 25.
- Real-time policies `SCHED_FIFO` and `SCHED_RR` (priorities 1 to 99, higher number wins, `chrt` command) always run before normal tasks. `SCHED_RR` is the textbook Round Robin, default quantum 100 ms. There is also `SCHED_DEADLINE`.
- Linux schedules **threads** (each is a task), and each CPU core has its own run queue, with load balancing between cores.

### Common mistakes
- Forgetting the arrival time: WT is CT - AT - BT, not CT - BT.
- In SJF (non-preemptive), switching to a shorter job that arrives while another runs. Only SRTF does that.
- In SRTF, preempting on a tie. Preempt only if the new burst is strictly smaller than the remaining time.
- In RR, putting the preempted process before a process that arrived at the same instant (state your rule).
- Leaving out idle time: if nothing has arrived, the CPU is idle; the next process starts at its arrival, not at the previous completion.
- Mixing priority conventions: write "lower number = higher priority" in your answer.
- Averaging over the wrong count: divide by the number of processes.

### Cheat sheet
```
TAT = CT - AT      WT = TAT - BT      RT = first run - AT      avg = sum / n
FCFS   non-preemptive, FIFO, convoy effect                     our set: avg WT 4.75
SJF    non-preemptive, smallest burst, optimal if all arrive at 0  our set: avg WT 4.00
SRTF   preemptive SJF, smallest remaining, optimal overall     our set: avg WT 3.00
Prio   lowest number first; NP 5.50, preemptive 5.00; starvation -> aging
RR q   FIFO + quantum; new arrival before preempted; q=2: WT 5.00, RT 1.50 (best RT)
MLFQ   demote CPU hogs, promote waiters (aging)
Linux  SCHED_OTHER: CFS (2.6.23), EEVDF (6.6+), nice -20..19; RT: SCHED_FIFO / SCHED_RR 1..99
```

## Do it
Lab "Scheduler simulator" (C++): you finish a simulator that reads a list of processes and an algorithm (`fcfs`, `sjf`, `srtf`, `priority`, `priority-p`, `rr q`) and prints the Gantt chart, every process's CT, TAT, WT, RT and the averages. The FCFS and SJF loop is written for you; you write the metrics, the pick rule, the preemptive loop and Round Robin. Its sample test is exactly this lesson's process set, so every table above is checked by the tests.

## Check yourself
Take the quiz in quiz.yaml: compute waiting times by hand, spot the starving process, choose a quantum. Aim for 8/10.

## Interview angle
- Draw the Gantt chart first, then the table with CT, TAT, WT. Say the formulas out loud.
- State your conventions before you start: "lower number = higher priority", "new arrivals join before the preempted process", "context switch time 0".
- Know the one-line verdicts: SJF optimal for average WT (but needs burst prediction), SRTF optimal preemptive, RR best response time, priority needs aging, FCFS convoy effect.
- For backend and SRE roles, connect it to Linux: CFS and EEVDF, `nice`, real-time classes, and that containers get CPU through cgroup limits on top of this scheduler.
- AI-pair rounds: an AI-written scheduler often breaks on idle gaps or RR tie order. Test those first (see interview.md).
