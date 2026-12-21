# Interview: Deadlocks

### Q: Banker's algorithm. Total = (9, 3, 6). Allocation: P0 (1,0,0), P1 (6,1,2), P2 (2,1,1), P3 (0,0,2). Max: P0 (3,2,2), P1 (6,1,3), P2 (3,1,4), P3 (4,2,2). Is the state safe? Can P0's request (0,1,1) be granted?
**Mode:** no-ai

Step 1, Available = Total - column sums of Allocation = (9-9, 3-2, 6-5) = **(0, 1, 1)**.

Step 2, Need = Max - Allocation:
```
      Need
P0    2 2 2
P1    0 0 1
P2    1 0 3
P3    4 2 0
```
Step 3, safety (lowest-index rule; Work after each pick):
```
Work (0,1,1): P0 (2,2,2) no; P1 (0,0,1) yes  -> Work = (0,1,1)+(6,1,2) = (6,2,3)
Work (6,2,3): P0 (2,2,2) yes                 -> Work = (6,2,3)+(1,0,0) = (7,2,3)
Work (7,2,3): P2 (1,0,3) yes                 -> Work = (7,2,3)+(2,1,1) = (9,3,4)
Work (9,3,4): P3 (4,2,0) yes                 -> Work = (9,3,4)+(0,0,2) = (9,3,6) = Total
```
Safe, sequence <P1, P0, P2, P3>.

Step 4, P0 requests (0,1,1): <= Need (2,2,2) yes; <= Available (0,1,1) yes. Pretend: Available = (0,0,0), Need[P0] = (2,1,1). Safety: nobody fits, not even P1, which needs 1 unit of C and there are 0. Unsafe, so **deny**: P0 waits, and the state is restored.

**Follow-ups:**
- Same start, P3 requests (0,1,0)? (Within Need (4,2,0) and Available. Pretend: Available (0,0,1). Safe sequence <P1, P2, P0, P3>, so granted.)
- Is the safe sequence unique? (No. Any valid order is accepted; show Work at every step.)
- What is the time complexity? (Safety O(m x n^2); one request runs it once.)

### Q: What are the four necessary conditions for deadlock, and how can each be prevented?
**Mode:** no-ai

| Condition | Meaning | Prevention | Practical? |
|---|---|---|---|
| Mutual exclusion | a resource is used by one process at a time | make it sharable (read-only data, lock-free structures) | rarely: a mutex is exclusive by definition |
| Hold and wait | hold some resources while waiting for more | request all at once, or release all before asking | wastes resources, can starve |
| No preemption | only the holder can release | if a request fails, release what you hold and retry (`try_lock` + back off) | works for state you can save (CPU, memory) |
| Circular wait | P0 waits for P1 ... waits for P0 | global order on resources, acquire in increasing order | yes: lock ordering is the standard |

All four must hold simultaneously; break one and deadlock cannot happen. In real code: lock ordering (by id or address), `std::scoped_lock` for several mutexes, timeouts on lock acquisition (`try_lock_for`) as a safety net, and keeping critical sections small so you rarely need two locks at once. The Linux kernel's lockdep enforces ordering for kernel locks during testing.

**Follow-ups:**
- What is the difference between prevention and avoidance? (Prevention restricts how requests are made, so a condition can never hold. Avoidance allows all four conditions but checks each request at run time, like Banker's.)
- Why does lock ordering not work across a plugin API? (You cannot control the locks that third-party callbacks take. Do not call unknown code while holding a lock.)

### Q: Deadlock vs starvation vs livelock. Give an example of each.
**Mode:** no-ai

- **Deadlock**: a set of processes each blocked waiting for a resource held by another in the set. Nobody runs, ever. Example: T1 holds lock A and waits for B; T2 holds B and waits for A.
- **Starvation**: one process waits indefinitely while others keep progressing. Example: a low-priority process under priority scheduling, a writer under a readers-preference lock, a philosopher whose neighbours alternate eating.
- **Livelock**: processes are not blocked; they keep changing state in response to each other, but nothing useful happens. Example: two threads each `try_lock` the second lock, fail, release the first and retry in lockstep. Real-world: two people stepping aside in the same direction in a corridor.

Fixes: deadlock by prevention, avoidance or detection plus recovery; starvation by aging or fair (FIFO) queues; livelock by randomized backoff (as Ethernet does after collisions) or an arbitrator.

**Follow-ups:**
- Can a deadlock exist without starvation? (In a deadlock every member starves, so deadlock implies starvation for those processes; the reverse is not true.)
- Is a process spinning on a spinlock forever deadlocked or livelocked? (If the holder is blocked waiting on the spinner, it is a deadlock even though the spinner uses CPU.)

### Q: How do databases deal with deadlocks? How would you find one in a production service?
**Mode:** no-ai

Databases use **detection and recovery**. Each transaction's lock waits form a **wait-for graph**: an edge T1 -> T2 if T1 waits for a lock T2 holds. A cycle is a deadlock. PostgreSQL runs the check when a lock wait passes `deadlock_timeout` (1 second by default) and aborts one transaction with `ERROR: deadlock detected`; MySQL InnoDB detects it immediately and rolls back the transaction that changed fewer rows. The application must retry the aborted transaction. Prevention in SQL: update rows in a consistent order (for example by primary key) and keep transactions short.

In a service (no database involved):
1. Symptoms: requests time out, CPU near 0 percent, thread pool fully busy.
2. Dump all thread stacks: `jstack PID` (Java prints "Found one Java-level deadlock"), `SIGQUIT` to a Go program or the `/debug/pprof/goroutine?debug=2` endpoint, `gdb -p PID` then `thread apply all bt` for C and C++.
3. Find threads blocked in lock calls, write down which lock each holds and which it waits for, draw the wait-for graph, find the cycle.
4. Fix the ordering in code. Restarting only buys time.

**Follow-ups:**
- Why not use Banker's algorithm in a database? (Transactions do not declare their maximum lock set in advance, and the set of transactions changes constantly.)
- How does the database choose a victim? (Cheapest to roll back: fewest changes, youngest, lowest priority; it should avoid choosing the same one again and again.)

### Q: An AI wrote this safety check for a Banker's algorithm homework helper. It says the textbook state is unsafe. Find the bugs.
**Mode:** ai-pair

```cpp
bool isSafe(vector<int> work, vector<vector<int>>& need, vector<vector<int>>& alloc) {
    int n = need.size(), m = work.size();
    vector<bool> finish(n, false);
    for (int i = 0; i < n; i++) {
        int sumNeed = 0, sumWork = 0;
        for (int j = 0; j < m; j++) { sumNeed += need[i][j]; sumWork += work[j]; }
        if (!finish[i] && sumNeed <= sumWork) {
            for (int j = 0; j < m; j++) work[j] += need[i][j];
            finish[i] = true;
        }
    }
    for (bool f : finish) if (!f) return false;
    return true;
}
```

How I check it: run the textbook state (Available (3,3,2), expected safe), Galvin's 12 tape drives (safe <P1, P0, P2>), and a state that is unsafe by hand (Available (0,0,0) with every Need non-zero).

Bugs:
1. **Compares sums**, not each resource type. Need (6,0,0) vs Work (5,3,2): sums 6 <= 10 says "fits", but 6 > 5 drives of type A. It must be `need[i][j] <= work[j]` for every j.
2. **Adds Need** to Work. A finished process returns what it **holds**: `work[j] += alloc[i][j]`.
3. **One pass only.** A process that does not fit early (P0 in the textbook) may fit after later ones finish. Repeat the scan until a full pass picks nobody.
4. Minor: it does not return the safe sequence, which the question asks for, and `need`/`alloc` should be `const&`.

Prompt for the AI: "Compare need and work per resource type, add alloc not need on finish, loop until no process can be picked, return the sequence. Add tests: textbook state gives a safe sequence; a state with Available (0,0,0) and all Need > 0 is unsafe."

**Follow-ups:**
- Bug 3 alone: does it make safe states look unsafe, or unsafe look safe? (Safe look unsafe: it misses processes that would fit later. Bug 1 does the opposite.)
- How do you test a safety checker without hand-made answers? (Brute force for small n: try every permutation and check whether any is a valid sequence; compare with the fast algorithm on thousands of random states.)

### Q: A Go service froze in production. You paste the goroutine dump into an AI assistant and it answers "deadlock between the cache refresher and the request handler: lock the cache before the DB pool everywhere". What do you verify before shipping that fix?
**Mode:** ai-pair

The AI's diagnosis is a hypothesis to check against the evidence, not a fact:
1. **Read the dump myself.** Find the two goroutines it names. Each must be blocked in a lock call (`sync.(*Mutex).Lock`, `semacquire`, or a channel operation) and I must be able to say which lock each holds (from the code at the frames above) and which it waits for. If I cannot draw the cycle from the stacks, the diagnosis is unproven.
2. **Check it is not something else**: a goroutine waiting on a network call with no timeout, a full channel nobody reads (a bounded-buffer bug), or a pool exhausted because connections leak. These also look like a freeze.
3. **Check every path, not just these two.** Search all places that take both locks; the fix ("cache before pool") must hold in every one, including error paths and callbacks. One missed path keeps the bug.
4. **Reproduce it**: a stress test that runs the refresher and handlers concurrently with a timeout, plus `go test -race`. It must hang before the fix and pass after it, many times in a row.
5. **Add a safety net**: lock acquisition with timeouts or context deadlines where possible, and a metric for requests waiting on the pool.

**Follow-ups:**
- Go detects some deadlocks by itself. Which? ("fatal error: all goroutines are asleep - deadlock!" only when every goroutine is blocked; one blocked pair in a busy server is not detected.)
- Why do deadlocks often appear only under load? (The bad interleaving needs both code paths to run at the same moment; low traffic rarely overlaps them.)
