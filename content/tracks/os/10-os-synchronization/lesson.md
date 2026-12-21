---
id: os-synchronization
title: Synchronization (race conditions, locks, semaphores, monitors)
track: os
level: 1
minutes: 60
prerequisites: [os-context-switch]
skills: [race-conditions, critical-section, peterson-solution, test-and-set-cas, spinlock-vs-mutex, semaphores, condition-variables, cpp-atomics]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Two threads add 1 to the same counter a million times each, and the answer is 1,312,447 instead of 2,000,000. No crash, no error message, a different wrong number every run. This is a **race condition**, and it is the most common and most expensive kind of bug in servers: double-booked seats, money counted twice, a cache that returns another user's data.

Every OS interview asks about it: "what is a critical section?", "mutex vs semaphore?", "why is `count++` not safe?", "spinlock or mutex?". Indian campus interviews love "mutex vs binary semaphore" and Peterson's solution; product companies ask you to make a class thread-safe and explain why. Backend and SRE work uses the same tools daily: Go's `sync.Mutex`, Java's `synchronized`, database row locks, Redis `INCR`, Kubernetes leader election.

## Picture
![diagram](diagram.d2)

Two threads each do `count++` once. Because `count++` is three separate steps (load, add, store), the context switch can land in the middle. Both threads load 5, both store 6. One increment is lost.

A semaphore with 2 permits, used by three threads:

![semaphore](diagram-semaphore.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A hostel has two gates. At each gate a **watchman** counts students coming in. The total is written on **one whiteboard** in the office. To add a student, a watchman walks to the board, **reads** the number, **adds 1 in their head**, **wipes and writes** the new number. If both watchmen read "5" at the same moment, both write "6": one student vanished from the count. The warden's fix: there is **one marker pen** on a hook. Only the watchman holding the pen may touch the board. The laundry room down the hall has **3 washing machines** and a box with **3 tokens**: take a token to use a machine, put it back when done, and if the box is empty, sit on the bench and wait.

- thread = a watchman (does the work, can be paused at any moment)
- shared variable `count` = the number on the whiteboard
- register = the number the watchman holds in their head
- `count++` (load, add, store) = read the board, add 1 in your head, write it back (three steps, not one)
- context switch = a watchman is called away in the middle of the three steps
- race condition = the final number depends on who was paused where
- critical section = the time a watchman is reading-adding-writing the board
- mutex / lock = the one marker pen on the hook (take it before the board, hang it back after)
- lock owner = the watchman holding the pen (only that watchman may hang it back)
- spinlock = waiting by the hook, checking again and again (busy, wastes your time)
- blocking (sleeping) mutex = sitting on the bench and asking to be called when the pen is back
- atomic operation = a counter clicker that adds 1 in one click; it cannot be half done
- test-and-set = grab the pen and learn in the same instant whether someone else already had it
- counting semaphore = the token box for the 3 washing machines (value = tokens in the box)
- wait / P = take a token; if the box is empty, sit and wait
- signal / V = put a token back and wake one person on the bench
- binary semaphore = a box that holds at most 1 token (anyone may put it back, not only the taker)
- monitor = a room with one door that admits one person at a time, plus benches inside (condition variables) where you wait for "a machine is free"

The tools, and what each costs:

```
tool                   plain meaning                                    if misused
plain int count++      read, add, write: three steps                    lost updates (race)
std::atomic<int>       one-click counter, done by a CPU instruction     only protects ONE variable
spinlock               loop until the pen is free (busy waiting)        burns CPU if held long or while sleeping
mutex                  take the pen or sleep until it is free           forget unlock = everyone waits forever
binary semaphore       token box with 0 or 1 token, no owner            anyone can signal it, so no ownership checks
counting semaphore     token box with N tokens                          wrong order of waits can deadlock (next lesson)
condition variable     bench inside the room, woken by a signal         waking without re-checking the condition
monitor                lock + condition variables bundled in one object only as good as the conditions you check
```

🎬 **What the system does, step by step.** Two threads, A and B, each run `count++` once. `count` starts at 5. On x86-64 the compiler turns `count++` into: `mov eax, [count]` (load), `add eax, 1`, `mov [count], eax` (store). Each thread has its own register `eax`.

```
step  who   instruction            A.eax   B.eax   count in memory
0     -     (start)                -       -       5
1     A     load  eax <- count     5       -       5
2     A     add   eax = eax + 1    6       -       5
      --- timer interrupt: context switch from A to B (A's eax=6 is saved in A's thread control block) ---
3     B     load  eax <- count     6*      5       5        (* A's value is parked in A's saved state)
4     B     add   eax = eax + 1    6*      6       5
5     B     store count <- eax     6*      6       6
      --- context switch from B back to A (A's eax=6 restored) ---
6     A     store count <- eax     6       6       6        <- should be 7: B's increment is LOST

Same two threads with a mutex m around count++:
1     A     lock(m)                m free -> A owns m                   count 5
2     A     load, add              A.eax = 6                            count 5
      --- switch to B ---
3     B     lock(m)                m owned by A -> B sleeps (blocked)   count 5
      --- switch back to A ---
4     A     store                  count = 6
5     A     unlock(m)              m free, B woken up
6     B     lock(m) succeeds       B owns m
7     B     load, add, store       B.eax 6 -> 7                         count 7
8     B     unlock(m)              m free                               count 7   correct
```

Semaphore `printers = 2`, three threads Ravi, Anu and Kumar each print one job:

```
event                          printers value   holding a printer   sleeping in wait()
start                          2                -                   -
Ravi:  wait(printers)          1                Ravi                -
Anu:   wait(printers)          0                Ravi, Anu           -
Kumar: wait(printers)          0  (value is 0)  Ravi, Anu           Kumar
Ravi:  signal(printers)        1, wakes Kumar   Anu                 -     (Kumar is ready, not yet running)
Kumar: wait() returns          0                Anu, Kumar          -
Anu:   signal(printers)        1                Kumar               -
Kumar: signal(printers)        2                -                   -     back to the start value, nobody waits
```

What if one watchman forgets to take the pen (one code path updates `count` without the lock)? The lock protects nothing: every path that touches `count` must use the same lock, or the race comes back.

## Learn

### 1. Race condition: why `count++` is not one step
A **race condition** is when the result depends on the timing (the interleaving) of threads or processes that share data. `count++` looks like one operation, but the CPU does **load** (memory to register), **add** (in the register), **store** (register to memory). A context switch, or another core running at the same time, can come between any two of them. The trace above is the classic answer: both read 5, the result is 6 instead of 7.

In the lab, 4 threads adding 200,000 each should give 800,000. A real run without a lock printed `counter=278018`. Run it again and you get a different wrong number. That is the signature of a race: wrong, and different every time.

### 2. The critical-section problem and its 3 requirements
The **critical section** is the part of the code that touches shared data. Each thread's code looks like:
```
entry section       (ask for permission)
critical section    (touch shared data)
exit section        (give the permission back)
remainder section   (everything else)
```
A correct solution must satisfy three requirements (Galvin's definition):
1. **Mutual exclusion**: at most one thread is inside its critical section at a time.
2. **Progress**: if nobody is inside and some threads want to enter, the choice of who enters next cannot be postponed forever, and only threads that want to enter take part in the choice.
3. **Bounded waiting**: after a thread asks to enter, there is a limit on how many times others can enter before it. No thread waits forever (no starvation).

### 3. Peterson's solution (two threads, software only)
Shared: `bool flag[2] = {false, false}; int turn;`. Thread i (the other one is j = 1 - i):
```cpp
flag[i] = true;        // I want to enter
turn = j;              // but you go first if you also want to
while (flag[j] && turn == j) { }   // wait while you want it AND it is your turn
// critical section
flag[i] = false;       // I am done
```
Walkthrough: A (i=0) sets flag[0]=true, turn=1. B (i=1) sets flag[1]=true, turn=0. `turn` holds the last write, 0. A checks: flag[1] true but turn==1? No, so A enters. B checks: flag[0] true and turn==0: yes, B waits. When A sets flag[0]=false, B's loop ends.
- Mutual exclusion: both could pass only if turn were 0 and 1 at once.
- Progress: if j does not want in, flag[j] is false and i enters at once.
- Bounded waiting: after j leaves and tries again, j sets turn = i, so i enters next. At most one turn of waiting.

**Why it breaks on modern CPUs:** it assumes loads and stores happen in program order. They do not. A core keeps its stores in a **store buffer** and may read `flag[j]` before its own `flag[i] = true` is visible to the other core (store-load reordering, allowed even on x86). Both threads then see the other's flag as false and both enter. Compilers also reorder or cache plain variables. Fix: make `flag` and `turn` `std::atomic` with the default sequentially consistent order, which inserts memory fences. In practice nobody writes Peterson's: you use the hardware instructions below through a library lock. It is still asked because it shows the three requirements clearly.

### 4. Hardware help: test-and-set and compare-and-swap
CPUs provide instructions that read and modify memory **atomically** (as one indivisible step, even across cores).
- **test_and_set(&lock)**: set lock to true and return the **old** value, in one step. Lock: `while (test_and_set(&lock)) {}` then critical section, then `lock = false`. If the old value was false, you got the lock.
- **compare_and_swap(&value, expected, new)**: if `value == expected`, set it to `new`; always return the old value. Lock: `while (compare_and_swap(&lock, 0, 1) != 0) {}`. x86 has `lock cmpxchg`; ARM has load-linked / store-conditional (and newer ARM has `CAS` too).

These simple locks give mutual exclusion and progress but not bounded waiting: an unlucky thread can lose the race every time. (Galvin shows a version with a `waiting[]` array that hands the lock to the next waiting thread in order.)

In C++: `std::atomic_flag::test_and_set`, `std::atomic<T>::compare_exchange_weak/strong`, `fetch_add`.

### 5. Spinlock vs mutex
- **Spinlock**: a lock that waits by looping (busy waiting). No context switch, so it is the fastest choice when the critical section is a few instructions and the holder is running on another core. Bad on one core (the holder cannot run while you spin) and fatal if the holder sleeps while holding it. The Linux kernel uses spinlocks for short sections, and disables preemption while one is held.
- **Mutex (sleeping lock)**: if the lock is taken, the thread is put to sleep and woken when it is released. Costs a context switch, but uses no CPU while waiting. Linux user-space mutexes (glibc `pthread_mutex`, used by `std::mutex`) are built on the **futex** system call: the uncontended case is one atomic instruction in user space; only when there is contention does the thread call into the kernel to sleep.
- Rule: hold any lock for as short a time as you can. Spin only for very short sections on multicore; otherwise sleep.

### 6. Semaphores
A **semaphore** S is an integer used only through two atomic operations (Dijkstra's names P and V):
```
wait(S)   / P / down:    while (S <= 0) wait;   S--;
signal(S) / V / up:      S++;   (wake one waiter, if any)
```
Real implementations do not busy-wait: `wait` puts the thread on the semaphore's waiting list and blocks it; `signal` moves one waiter back to the ready queue. In Galvin's version the value may go negative, and then -S is the number of waiting threads.

- **Counting semaphore**: value starts at N, the number of identical resources (3 washing machines, a pool of 10 database connections). At most N holders at once. The lab checks exactly this.
- **Binary semaphore**: value 0 or 1. Can be used like a lock, or for **signalling**: start at 0; thread B does `wait(done)`; thread A does its work and then `signal(done)`. B is guaranteed to run after A's work.

### 7. Mutex vs binary semaphore (the classic question)
They look the same (0 or 1), but:
1. **Ownership**: a mutex has an owner. Only the thread that locked it may unlock it. A semaphore has no owner; any thread can signal it.
2. **Purpose**: mutex = mutual exclusion (protect data). Semaphore = counting resources or signalling between threads.
3. **Because of ownership**, a mutex can support priority inheritance (to fix priority inversion), recursive locking, and error checking ("you unlocked a mutex you do not own"). A semaphore cannot.

### 8. Monitors and condition variables
Raw semaphores are easy to get wrong (swap one wait and signal and the program deadlocks). A **monitor** is a higher-level construct: an object whose methods run with an implicit lock, so only one thread is active inside at a time, plus **condition variables** to wait for a condition inside it.
- `x.wait()`: release the monitor lock and sleep until signalled; re-acquire the lock before returning.
- `x.signal()`: wake one thread waiting on x (if none, nothing happens; unlike a semaphore, the signal is not remembered).

Java's `synchronized` with `wait()` / `notify()` is a monitor. In C++ you build one from `std::mutex` plus `std::condition_variable`. Because wakeups can be **spurious** (a thread may wake with no signal) and another thread may grab the resource first, always wait in a loop on a condition:
```cpp
std::unique_lock<std::mutex> lk(m);
cv.wait(lk, [&] { return count > 0; });   // same as: while (!(count > 0)) cv.wait(lk);
--count;
```
That is exactly the counting semaphore you build in the lab: `acquire` waits until `count > 0` then decrements; `release` increments under the lock and calls `notify_one()`.

### 9. Atomics in C++
- `std::atomic<long long> c{0}; c.fetch_add(1);` (or `c++`) is one atomic read-modify-write: no lock, no lost updates.
- `compare_exchange_weak(expected, desired)` is CAS: used to build lock-free updates such as "update the maximum": `while (now > seen && !mx.compare_exchange_weak(seen, now)) {}`.
- `memory_order`: the default `seq_cst` is the safest. `acquire` on lock and `release` on unlock is enough for a lock. `relaxed` gives atomicity but no ordering with other variables.
- An atomic protects one variable. If two variables must change together (move money from account A to account B), use a mutex.
- `volatile` is **not** a synchronization tool in C++: it does not make operations atomic or ordered between threads.

### Common mistakes
- Thinking `count++`, `x += 5` or `if (!seen) seen = true` is one step. Each is a read and a write.
- Locking in one code path but not another that touches the same data.
- Holding a lock while doing slow I/O, so every other thread waits on the disk.
- Using `if` instead of `while` around a condition variable wait.
- Calling `signal` on a condition variable and expecting it to be remembered like a semaphore.
- Spinning on a single-core machine or while the holder may sleep.
- Writing Peterson's with plain variables on a modern CPU and expecting it to work.

### Cheat sheet
```
race            result depends on interleaving; count++ = load, add, store
CS rules        mutual exclusion, progress, bounded waiting
Peterson        flag[i]=true; turn=j; while(flag[j] && turn==j); ... flag[i]=false   (needs fences today)
TAS / CAS       atomic hardware read-modify-write; basis of every lock
spinlock        busy-wait; tiny sections on multicore; kernel uses it
mutex           sleep while waiting; has an OWNER; futex on Linux
semaphore       wait/P: S-- (block if 0)   signal/V: S++ (wake one)   counting N or binary 0/1
mutex vs binsem ownership + purpose (protect vs signal)
monitor         one thread inside + condition variables; wait in a while loop
C++             std::mutex + lock_guard, std::atomic fetch_add / CAS, condition_variable
```

## Do it
Lab "Synchronization drills" (C++, `std::thread`): run the given racy counter and see the wrong total, then fix the counter with `std::mutex`, rewrite it with `std::atomic`, build a spinlock from `std::atomic_flag::test_and_set`, and build a counting semaphore from a mutex and a condition variable. The tests check exact totals and that the semaphore never lets more than N threads in at once.

## Check yourself
Take the quiz in quiz.yaml: interleavings, the three requirements, Peterson's, mutex vs semaphore, condition variables. Aim for 8/10.

## Interview angle
- Draw the load-add-store interleaving for `count++`. It answers "what is a race condition" better than any definition.
- Name all three critical-section requirements, and say which one a simple test-and-set lock misses (bounded waiting).
- "Mutex vs binary semaphore": ownership first, then purpose (protect data vs signal or count).
- "Spinlock vs mutex": length of the critical section, number of cores, and whether the holder can sleep.
- Mention real systems: futex under `pthread_mutex`, `std::atomic` for counters, database row locks for the same problem across machines.
- AI-pair: AI-written thread-safe code often locks the write but not the read, or waits on a condition variable with `if`. Check those first (see interview.md).
