# Interview: Synchronization

### Q: What is a race condition? Show one with count++ and explain how to prevent it.
**Mode:** no-ai

A race condition is when the result depends on the timing (interleaving) of threads that share data, and at least one of them writes. `count++` compiles to three steps: load count into a register, add 1, store it back. With count = 5:
```
A: load 5    A: add -> 6    [switch]    B: load 5    B: add -> 6    B: store 6    [switch]    A: store 6
```
Two increments, result 6 instead of 7: a lost update. It is rare, timing dependent and different on each run, which is what makes it hard to find.

The code that touches the shared data is the **critical section**. A correct solution gives (1) mutual exclusion, (2) progress (if nobody is inside, someone who wants in gets in without endless postponement), (3) bounded waiting (no thread is passed over forever).

Prevention: make the read-modify-write indivisible. A mutex around the critical section, an atomic instruction (`std::atomic::fetch_add`, `lock xadd` on x86), or avoid sharing (each thread counts locally and you add the totals after join). Detection: ThreadSanitizer (`-fsanitize=thread`), Go's `-race`, and stress tests with many threads.

**Follow-ups:**
- Is `count++` safe on a single-core CPU? (No: a timer interrupt can still switch threads between the load and the store.)
- Is `x = 5` (a single aligned store of an int) racy? (It will not tear on mainstream CPUs, but in C++ unsynchronized concurrent access with a write is still a data race and undefined behaviour; use std::atomic.)
- Where else do races show up? (Check-then-act: `if (!exists(file)) create(file)`; two web requests booking the last seat; database lost updates without `SELECT ... FOR UPDATE` or a version check.)

### Q: Mutex vs binary semaphore vs counting semaphore. When do you use each?
**Mode:** no-ai

- **Mutex**: a lock with an **owner**. Only the thread that locked it can unlock it. Used for mutual exclusion around shared data. Ownership allows priority inheritance (fixes priority inversion), deadlock and misuse detection, and recursive mutexes.
- **Binary semaphore**: an integer 0 or 1 with `wait` (P: wait until 1, then set 0) and `signal` (V: set 1, wake a waiter). No owner: any thread can signal. Best for **signalling**: start at 0, the consumer waits, the producer signals "data ready".
- **Counting semaphore**: starts at N, the number of identical resources (a pool of 10 DB connections, 3 printers). `wait` takes one, blocking at 0; `signal` returns one.

One-liner: a mutex is a key that only its holder can return; a semaphore is a box of tokens anyone can drop a token into.

**Follow-ups:**
- Can a binary semaphore replace a mutex? (It gives mutual exclusion, but any thread can "unlock" it by mistake, and no priority inheritance.)
- What is the value of a Galvin-style semaphore at -3? (Three threads are blocked waiting on it.)
- Does C++ have semaphores? (Yes since C++20: `std::counting_semaphore<N>` and `std::binary_semaphore`.)

### Q: Spinlock or mutex? How is std::mutex implemented on Linux?
**Mode:** no-ai

A spinlock waits by looping on an atomic test-and-set or compare-and-swap. No sleep, no context switch: best when the critical section is tiny, there are several cores, and the holder cannot sleep while holding it. On a single core, or if the section is long, spinning only burns CPU. The Linux kernel uses spinlocks for short sections (and in interrupt handlers, which cannot sleep), with preemption disabled while held.

A mutex puts waiters to sleep. `std::mutex` on Linux uses glibc's `pthread_mutex_t`, built on the **futex** (fast user-space mutex) system call:
1. Lock: one atomic compare-and-swap in user space, 0 -> 1. If it succeeds (no contention) there is no system call at all.
2. If the lock is taken, mark it "contended" and call `futex(FUTEX_WAIT)`: the kernel puts the thread to sleep on a wait queue keyed by that memory address.
3. Unlock: atomic store; if it was marked contended, call `futex(FUTEX_WAKE)` to wake one sleeper.

Many real locks are hybrid: spin briefly, then sleep (adaptive mutexes, Go's `sync.Mutex`).

**Follow-ups:**
- Why must a kernel spinlock holder not sleep? (A thread waiting for that lock spins forever, maybe on the only CPU that could run the holder.)
- What is a reader-writer lock? (Many readers or one writer at a time: `std::shared_mutex`, `pthread_rwlock`.)

### Q: Explain Peterson's solution. Does it work on today's CPUs?
**Mode:** no-ai

For two threads i and j = 1 - i, with shared `bool flag[2]` and `int turn`:
```cpp
flag[i] = true;  turn = j;
while (flag[j] && turn == j) { }    // busy wait
/* critical section */
flag[i] = false;
```
- Mutual exclusion: both pass the while only if `turn` were i and j at once; it holds one value (the last write wins), so one of them waits.
- Progress: if j is not interested, `flag[j]` is false and i enters at once.
- Bounded waiting: when j tries again it sets `turn = i`, so i gets in next. i waits for at most one entry by j.

On modern hardware, with plain variables, **no**. It needs sequential consistency: each thread's write of its flag must be visible before it reads the other's flag. CPUs buffer stores (store-load reordering is allowed even on x86) and compilers reorder and cache plain variables, so both threads can read the other's flag as false and both enter. With `std::atomic<bool>` / `std::atomic<int>` and the default `memory_order_seq_cst` it works, because that adds a full fence. In practice you use a library mutex; Peterson's is taught to show the three requirements.

**Follow-ups:**
- Does Peterson's work for 3 threads? (Not as is; the filter lock or Lamport's bakery algorithm generalize it.)
- What does a memory fence do? (Forces earlier memory operations to complete or become visible before later ones.)

### Q: An AI wrote this "thread-safe" account class. Review it before it goes into a payments service.
**Mode:** ai-pair

```cpp
class Account {
    std::mutex m;
    std::condition_variable cv;
    long long balance = 0;
public:
    long long get() { return balance; }
    void deposit(long long x) {
        std::lock_guard<std::mutex> lk(m);
        balance += x;
        cv.notify_all();
    }
    bool withdraw(long long x) {
        if (balance < x) return false;            // check
        std::lock_guard<std::mutex> lk(m);
        balance -= x;                              // act
        return true;
    }
    void waitForAtLeast(long long x) {
        std::unique_lock<std::mutex> lk(m);
        if (balance < x) cv.wait(lk);
    }
};
```

Problems:
1. `withdraw` is **check-then-act** outside the lock: two threads both see balance 100, both withdraw 100, balance -100. The check must be inside the same critical section as the subtraction.
2. `get()` reads `balance` without the lock: a data race (undefined behaviour in C++) and a stale value. Lock it, or make balance atomic only if no other invariant depends on it.
3. `waitForAtLeast` uses `if`: after a spurious wakeup, or a deposit too small to reach x, it returns early. Use `cv.wait(lk, [&]{ return balance >= x; });`.

How I verify the fix, instead of trusting a re-generated version: build with `-fsanitize=thread` and run a stress test (8 threads doing random deposits and withdrawals; assert balance never goes negative and that final balance = sum of deposits - sum of successful withdrawals). Run it many times.

Prompt for the AI: "Move the balance check inside the lock in withdraw, lock get(), use the predicate form of cv.wait, and add a TSan stress test that asserts the balance invariant."

**Follow-ups:**
- Why not just make balance `std::atomic`? (withdraw needs check and subtract as one step: a CAS loop works for one variable, but a transfer between two accounts needs a lock, and lock ordering to avoid deadlock.)
- notify inside or outside the lock? (Both are correct here; notifying after unlocking can avoid waking a thread that immediately blocks on the mutex.)

### Q: You asked an AI for a counting semaphore built on a mutex and condition variable to limit concurrent downloads to 4. What do you check before using it?
**Mode:** ai-pair

Checklist for the generated code:
1. `acquire` waits in a loop or with a predicate (`cv.wait(lk, [&]{ return count > 0; })`) and decrements **under the same lock**.
2. `release` increments under the lock and calls `notify_one()` (one permit freed, wake one waiter).
3. The count is never read or written outside the mutex.
4. Release happens on every path: wrap the permit in an RAII guard so an exception in the download does not leak a permit (after 4 leaks, everything hangs).
5. No lock is held during the download itself: only the permit is held.

Test that proves it: like the lab, 12 threads x 10 rounds with 4 permits; each thread increments an atomic `holders` after acquire, records the maximum with a CAS loop, sleeps briefly, decrements, releases. Assert max <= 4 and acquisitions = 120, run it many times and under TSan. Also mention that C++20 already has `std::counting_semaphore<4>`, which you would use in production.

**Follow-ups:**
- What happens if release calls notify_all instead of notify_one? (Still correct with the predicate; just wakes threads that go back to sleep: wasted work, "thundering herd".)
- How would you limit concurrency across 10 machines? (A distributed semaphore: Redis or a database counter with expiry, or a rate limiter at the load balancer.)
