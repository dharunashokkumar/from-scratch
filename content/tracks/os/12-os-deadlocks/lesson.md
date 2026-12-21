---
id: os-deadlocks
title: "Deadlocks: Coffman conditions, resource allocation graphs, Banker's algorithm"
track: os
level: 2
minutes: 70
prerequisites: [os-classic-sync-problems]
skills: [deadlock, coffman-conditions, resource-allocation-graph, deadlock-prevention, bankers-algorithm, deadlock-detection, deadlock-recovery, livelock-starvation]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A deadlock is the quietest failure there is: no crash, no error, CPU near 0 percent, and the service simply stops answering. Two threads each hold one lock and wait for the other's. Two database transactions each lock one row and wait for the other's row. Two pods each wait for the other to become ready.

Deadlocks are a guaranteed OS interview topic, and **Banker's algorithm** is a top-3 numerical in Indian campus placements and GATE (with CPU scheduling and page replacement): "find the Need matrix, is the state safe, give the safe sequence, can this request be granted?". In backend interviews it comes as "how do you prevent deadlocks in your code?" (lock ordering) and "how does a database handle them?" (detection and killing a victim).

## Picture
![diagram](diagram.d2)

A **resource allocation graph** (RAG). Circles are processes, boxes are resource types (dots inside = instances). An arrow from a process to a resource is a **request**; an arrow from a resource to a process is an **assignment**. Here every resource has one instance and there is a cycle, so these processes are deadlocked.

![bankers](diagram-bankers.d2)

The textbook Banker's example: 5 processes, 3 resource types (A = 10, B = 5, C = 7 instances in total). The safety check finds an order in which every process can finish.

## 💡 Understand it simply

🏠 **Real-life picture.** A **tool rental shop** on a busy road has **10 drills (A), 5 ladders (B) and 7 cement mixers (C)**. Building contractors rent tools. Each contractor tells the owner, on day one, the **most** of each tool they could ever need for their job. A contractor gives tools back only when the job is finished, never halfway. One bad day: contractor Ravi holds the only free ladder and waits for a drill; contractor Anu holds that drill and waits for Ravi's ladder. Both wait forever. The careful owner (the **banker**) avoids this: before lending anything, the owner checks on paper, "if I lend this, can I still find some order in which every contractor finishes and returns everything?" If yes, lend. If no, the contractor waits, even though the tool is on the shelf.

- process = a contractor (Pi)
- resource type = a kind of tool (A drills, B ladders, C mixers)
- instance = one physical drill, ladder or mixer
- Allocation = tools a contractor holds right now
- Max = the most of each tool that contractor declared on day one
- Need = Max - Allocation (what they may still ask for)
- Available = tools on the shelf now (total - everything lent out)
- request = a contractor asks for some more tools
- deadlock = contractors each holding tools and waiting for each other's, forever
- mutual exclusion = one drill is used by one contractor at a time
- hold and wait = keeping your ladder while you wait for a drill
- no preemption = the owner cannot snatch tools back from a half-done job
- circular wait = Ravi waits for Anu, Anu waits for Ravi (a ring)
- safe state = there is SOME order in which every contractor can finish
- safe sequence = that order, for example P1, P3, P0, P2, P4
- Work = the shelf in the owner's paper simulation (grows as each finished contractor returns tools)
- Finish[i] = a tick next to contractor i in that simulation

Four ways to deal with deadlock:

```
strategy     plain meaning                                       cost                                  used by
prevention   design so one of the 4 conditions can never hold    rules on how locks are taken          lock ordering in your code, Linux lockdep checks it
avoidance    check every request; grant only if still safe       must know Max in advance; O(m n^2)    Banker's algorithm (textbooks; rare in real OSes)
detection    let it happen, find cycles, then recover            kill or roll back a victim            databases (PostgreSQL, MySQL InnoDB)
ignore       assume it is rare; a human restarts things          occasional hangs                      Linux and Windows for application locks (ostrich)
```

🎬 **What the system does, step by step.** Banker's safety algorithm on the textbook state. Rule used in this lesson and the lab: in every round, scan P0, P1, P2, ... and pick the **lowest-numbered** unfinished process whose Need <= Work.

```
           Allocation   Max       Need = Max - Alloc
           A  B  C      A  B  C   A  B  C
P0         0  1  0      7  5  3   7  4  3
P1         2  0  0      3  2  2   1  2  2
P2         3  0  2      9  0  2   6  0  0
P3         2  1  1      2  2  2   0  1  1
P4         0  0  2      4  3  3   4  3  1
sum alloc  7  2  5      total 10 5 7    Available = (10-7, 5-2, 7-5) = (3, 3, 2)

round  Work before   check (Need <= Work?)                      pick   Work after = Work + Alloc      Finish P0..P4
start  -             -                                          -      (3, 3, 2)                      F F F F F
1      (3, 3, 2)     P0 (7,4,3) no: 7>3   P1 (1,2,2) YES        P1     (3,3,2)+(2,0,0) = (5, 3, 2)    F T F F F
2      (5, 3, 2)     P0 no: 7>5   P2 (6,0,0) no: 6>5            P3     (5,3,2)+(2,1,1) = (7, 4, 3)    F T F T F
                     P3 (0,1,1) YES
3      (7, 4, 3)     P0 (7,4,3) YES                             P0     (7,4,3)+(0,1,0) = (7, 5, 3)    T T F T F
4      (7, 5, 3)     P2 (6,0,0) YES                             P2     (7,5,3)+(3,0,2) = (10, 5, 5)   T T T T F
5      (10, 5, 5)    P4 (4,3,1) YES                             P4     (10,5,5)+(0,0,2) = (10, 5, 7)  T T T T T
6      (10, 5, 7)    nobody left unfinished: loop stops         -      Work = total, as it must

all Finish = T  ->  SAFE, safe sequence  <P1, P3, P0, P2, P4>
```

Now P1 asks for (1, 0, 2):

```
check                                   values                                   result
Request <= Need[P1]?                    (1,0,2) <= (1,2,2)                       yes
Request <= Available?                   (1,0,2) <= (3,3,2)                       yes
pretend to grant                        Available = (2,3,0)  Alloc[P1] = (3,0,2)  Need[P1] = (0,2,0)
safety round 1                          Work (2,3,0): P0 no, P1 (0,2,0) YES      Work = (5,3,2)
safety round 2                          P0 no, P2 no, P3 (0,1,1) YES             Work = (7,4,3)
safety round 3                          P0 (7,4,3) YES                           Work = (7,5,3)
safety round 4                          P2 (6,0,0) YES                           Work = (10,5,5)
safety round 5                          P4 (4,3,1) YES                           Work = (10,5,7)
all finish                              safe sequence <P1, P3, P0, P2, P4>       GRANTED (keep the new state)
```

From that new state (Available = (2, 3, 0)), P0 asks for (0, 2, 0):

```
Request <= Need[P0]?        (0,2,0) <= (7,4,3)                  yes
Request <= Available?       (0,2,0) <= (2,3,0)                  yes
pretend                     Available = (2,1,0)   Need[P0] = (7,2,3)
safety round 1              Work (2,1,0): P0 (7,2,3) no, P1 (0,2,0) no: 2>1, P2 (6,0,0) no,
                            P3 (0,1,1) no: 1>0, P4 (4,3,1) no      nobody can run, loop stops
Finish = F F F F F          UNSAFE -> roll back the pretend step, P0 must WAIT (DENIED)
```

What if the owner only checks "is the tool on the shelf?" and lends P0 the 2 ladders? Nobody is deadlocked yet, but the state is **unsafe**: if every contractor now asks for their full Max, no one can finish, and the shop can slide into deadlock with tools still out.

## Learn

### 1. What a deadlock is
A set of processes (or threads) is **deadlocked** when each one is waiting for an event (usually a resource being released) that only another process in the same set can cause. None of them can ever move. Example: thread T1 holds mutex A and waits for mutex B; T2 holds B and waits for A.

A process uses a resource in three steps: **request** (wait if not available), **use**, **release**. Resources can be locks, semaphores, memory, files, devices, database rows.

### 2. The four Coffman conditions
A deadlock can happen only if **all four** hold at the same time (Coffman, 1971):
1. **Mutual exclusion**: at least one resource is held in a non-sharable mode (one user at a time).
2. **Hold and wait**: a process holds at least one resource while waiting for another.
3. **No preemption**: a resource cannot be taken away; it is released only voluntarily by the holder.
4. **Circular wait**: there is a chain P0 -> P1 -> ... -> Pn -> P0 where each waits for a resource held by the next.

They are **necessary** conditions. Break any one and deadlock is impossible.

### 3. Resource allocation graph (RAG)
- Nodes: processes (circles) and resource types (boxes with one dot per instance).
- **Request edge** Pi -> Rj: Pi is waiting for an instance of Rj.
- **Assignment edge** Rj -> Pi: an instance of Rj is held by Pi.

Rules to remember:
1. **No cycle: no deadlock.**
2. **Cycle, and every resource in it has exactly one instance: deadlock** (the cycle is necessary and sufficient).
3. **Cycle with multi-instance resources: maybe deadlock.** Galvin's example: P1 -> R1 -> P3 -> R2 -> P1 is a cycle. But R1 has a second instance held by P2, and R2 has a second instance held by P4, and neither P2 nor P4 is waiting for anything. When P4 finishes and releases its R2, P3 gets it, finishes, and the cycle is gone. So here a cycle is necessary but not sufficient. (Drawn right below.)

![cycle without deadlock](diagram-rag-multi.d2)

### 4. Prevention: make one condition impossible
1. **Mutual exclusion**: make the resource sharable (read-only files, lock-free data). Not possible for a printer or a mutex, so usually not an option.
2. **Hold and wait**: request **all** resources at once before starting, or release everything you hold before asking for more. Simple, but resources sit idle and a process needing many popular resources can starve.
3. **No preemption**: if a process holding resources asks for one that is not free, it releases all it holds and retries later. In code: `try_lock` the second lock; if it fails, unlock the first and back off. Works for things whose state can be saved (CPU registers, memory pages), not for a half-printed page.
4. **Circular wait**: give every resource a number and always request them in **increasing order**. This is the one used in real code: "lock accounts in order of account id", "always lock the parent directory before the child". The Linux kernel's **lockdep** validator records the order in which kernel locks are taken during testing and warns when two code paths use opposite orders, before a deadlock ever happens. C++ `std::scoped_lock(a, b)` acquires several mutexes without deadlock.

### 5. Avoidance: safe states and Banker's algorithm
Avoidance needs extra information: every process declares its **maximum** need in advance. The system then grants a request only if the result is a **safe state**.
- **Safe state**: there exists a **safe sequence** <P1, P2, ..., Pn> such that each Pi's remaining need can be met by the currently available resources plus everything held by the processes before it in the sequence.
- Safe implies no deadlock. **Unsafe does not mean deadlocked**: it means deadlock is possible if processes ask for their maximum. Deadlocked states are a subset of unsafe states.

Data structures for n processes and m resource types:
```
Available[m]       free instances of each type
Max[n][m]          maximum demand of each process
Allocation[n][m]   currently held
Need[n][m]         = Max - Allocation   (remaining possible requests)
```
**Safety algorithm** (O(m x n^2)):
1. Work = Available; Finish[i] = false for all i.
2. Find an i with Finish[i] == false and Need[i] <= Work (every component). If none, go to step 4.
3. Work = Work + Allocation[i] (Pi runs to the end and returns everything); Finish[i] = true; go to step 2.
4. If Finish[i] is true for all i, the state is safe, and the order of picks is a safe sequence.

**Resource-request algorithm** for a request vector Request_i:
1. If Request_i > Need[i] in any component: error (the process went over its declared maximum).
2. If Request_i > Available in any component: Pi must wait (not enough free now).
3. Pretend to grant: Available -= Request_i; Allocation[i] += Request_i; Need[i] -= Request_i.
4. Run the safety algorithm. Safe: the grant stands. Unsafe: undo step 3; Pi waits.

The full textbook trace is in the "step by step" section above. Two notes for exams:
- Several safe sequences usually exist. Galvin's book gives <P1, P3, P4, P2, P0>; the lowest-index rule used here gives <P1, P3, P0, P2, P4>. Both are correct. An examiner accepts any valid sequence with a correct trace, so always show Work after each step.
- A single-resource example (Galvin's 12 tape drives): P0 has 5 of max 10, P1 has 2 of max 4, P2 has 2 of max 9, so 3 are free. Safe sequence <P1, P0, P2>: P1 needs 2 (3 free, finishes, 5 free), P0 needs 5 (finishes, 10 free), P2 needs 7 (finishes, 12 free). If P2 is given 1 more drive, only 2 are free: P1 can finish (4 free), but then P0 needs 5 and P2 needs 6. Unsafe.

Limits of Banker's: processes must declare a maximum in advance, the number of processes and resources must be fixed, and it costs O(m n^2) per request. That is why general-purpose OSes do not use it.

### 6. Detection and recovery
Let deadlocks happen, find them, and fix them.
- **Single instance per resource: wait-for graph.** Remove the resource nodes from the RAG: draw Pi -> Pj if Pi waits for a resource held by Pj. A cycle means deadlock. Finding a cycle is O(n^2) with DFS. Databases do exactly this: PostgreSQL checks for a cycle when a lock wait exceeds `deadlock_timeout` (1 second by default) and aborts one transaction with "deadlock detected"; MySQL InnoDB detects it immediately and rolls back the smaller transaction.
- **Multiple instances:** an algorithm shaped like the safety algorithm, but it compares each process's current **Request** (what it is waiting for now) instead of Need, and starts with Finish[i] = true for processes holding nothing. Processes left unfinished are deadlocked.
- **When to run detection:** on every blocked request (expensive), every few minutes, or when CPU use drops.

**Recovery:**
1. **Terminate processes**: abort all deadlocked ones (simple, wastes work), or abort one at a time until the cycle is gone. Pick the victim by priority, time already run, resources held, how many more it needs.
2. **Preempt resources**: take resources from a victim, **roll it back** to a checkpoint (or restart it), give the resources to others. Count how many times a process was chosen, so the same one is not always the victim (starvation).

### 7. Ignore it: the ostrich approach
Most general-purpose OSes, including Linux and Windows, do not prevent or detect deadlocks between application threads: it is the programmer's job, and if it happens a human or a watchdog restarts the program. The cost of avoidance on every lock would be too high for a rare event. Linux does help inside the kernel: lockdep during development, and the hung-task detector, which logs a warning when a task has been stuck in uninterruptible sleep for 120 seconds (`kernel.hung_task_timeout_secs`). In user space you find deadlocks with `gdb -p PID` then `thread apply all bt`: two threads blocked in lock calls, each holding what the other wants.

### 8. Deadlock vs starvation vs livelock
```
             who waits                      are they running?       ever ends by itself?
deadlock     a set, each for another in it  no, all blocked         no
starvation   one process, others progress   others yes              maybe never (needs aging / fairness)
livelock     a set, reacting to each other  yes, busy but useless   maybe never (needs random backoff)
```
Livelock example: two people in a narrow corridor both step left, then both step right, forever. In code: two threads that `try_lock`, fail, release, and retry in perfect step.

### Common mistakes
- Saying "unsafe state = deadlock". Unsafe means deadlock is possible, not certain.
- Saying "a cycle in the RAG always means deadlock". Only with one instance per resource type.
- Forgetting Need = Max - Allocation and using Max in the safety check.
- Adding the Need (instead of the Allocation) to Work when a process finishes. A finished process returns what it **holds**.
- In the request algorithm, forgetting the first check (Request <= Need) or forgetting to roll back after an unsafe result.
- Comparing vectors by their sum. Need <= Work must hold for **every** resource type.
- Thinking Linux runs Banker's algorithm. It does not.

### Cheat sheet
```
Coffman (all 4 needed):  mutual exclusion, hold and wait, no preemption, circular wait
RAG:  no cycle -> no deadlock | cycle + single instances -> deadlock | cycle + multi -> maybe
Prevention:  break one condition; in practice LOCK ORDERING (breaks circular wait)
Need = Max - Allocation         Available = Total - sum(Allocation)
Safety:  Work = Available; repeat: pick unfinished i with Need[i] <= Work; Work += Alloc[i]; Finish[i] = T
Request: Req <= Need? (else error)  Req <= Avail? (else wait)  pretend, run safety, keep or undo
Textbook (A10 B5 C7): Need P0 743 P1 122 P2 600 P3 011 P4 431, Avail 332
  safe <P1,P3,P0,P2,P4> (lowest-index rule)   P1 req (1,0,2) GRANTED   then P4 (3,3,0) wait   P0 (0,2,0) UNSAFE
Detection: wait-for graph cycle (single instance); safety-like algorithm with Request (multi)
Recovery: kill victim(s) or preempt + rollback      Ignore: Linux/Windows for app locks
```

## Do it
Lab "Banker's algorithm" (C++): read Total, Allocation and Max, compute Need and Available, run the safety algorithm with the lowest-index rule, and process requests with the resource-request algorithm (GRANTED with the new safe sequence, or DENIED with the reason). The first test is exactly this lesson's textbook state, so every number above is checked.

## Check yourself
Take the quiz in quiz.yaml: compute a Need row, finish a safety trace, decide on requests, read a RAG, name the Coffman condition each fix breaks. Aim for 8/10.

## Interview angle
- List the four Coffman conditions in order and give one way to break each. Say which one you use in real code: lock ordering (circular wait).
- For a Banker's question: write Need first, then a table of Work after each step, then the sequence. Then say "any valid safe sequence is accepted".
- Be precise: unsafe is not deadlock; a RAG cycle means deadlock only with single instances.
- Mention what real systems do: databases detect and kill a victim, Linux ignores application deadlocks but uses lockdep in the kernel, Java and Go can dump all thread stacks to show the cycle.
- AI-pair: AI-written Banker's code often adds Need instead of Allocation to Work, or skips the rollback. Test with the textbook state (see interview.md).
