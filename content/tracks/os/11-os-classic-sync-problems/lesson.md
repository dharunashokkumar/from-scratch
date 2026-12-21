---
id: os-classic-sync-problems
title: "Classic synchronization problems: producer-consumer, readers-writers, dining philosophers"
track: os
level: 1
minutes: 55
prerequisites: [os-synchronization]
skills: [producer-consumer, bounded-buffer, readers-writers, dining-philosophers, condition-variables, resource-ordering]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Three small stories from the 1960s and 70s (Dijkstra, Courtois and others) cover almost every concurrency bug you will meet:
- **Producer-consumer (bounded buffer)**: a web server's request queue, a Kafka topic, a Go channel, a log shipper's buffer, a pipe between `cat` and `grep`. Someone fills, someone empties, the space is limited.
- **Readers-writers**: a config or cache that is read thousands of times a second and updated rarely. Databases, `std::shared_mutex`, `pthread_rwlock`.
- **Dining philosophers**: several workers that each need two locks. Two bank transfers locking accounts A and B in opposite orders is this exact bug.

Interviewers ask "write the bounded buffer with semaphores", "what happens if you swap the two waits?", "how do you stop the philosophers from deadlocking?". You must trace the semaphore values step by step and name the fix.

## Picture
![diagram](diagram.d2)

The bounded buffer: producers wait on `empty` (free slots), consumers wait on `full` (filled slots), and `mutex` lets one thread touch the buffer at a time.

![dining philosophers](diagram-dining.d2)

Five philosophers, five forks. If everyone picks up their left fork first, each waits for a fork held by the next one: a cycle, so nobody ever eats.

![readers and writers](diagram-readers-writers.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A **hostel mess** at breakfast.
1. The **cook** makes dosas and puts each plate on a **serving shelf** that holds only **3 plates**. **Students** take plates from the shelf. If the shelf is full, the cook waits; if it is empty, the students wait. Only one hand may be on the shelf at a time, or two people grab the same plate.
2. The **menu board** at the door: any number of students can read it at the same time, but when the mess manager rewrites it, nobody may read (they would see half a menu), and the manager waits until the readers step away.
3. Five friends sit at a **round table** with **five spoons**, one between each pair. Each needs **two** spoons (left and right) to eat. If all five pick up the left spoon at the same moment, each waits for the right spoon forever.

- producer = the cook (creates items)
- consumer = a student (takes items)
- bounded buffer = the shelf with 3 places (fixed capacity)
- `empty` semaphore = number of free places on the shelf (starts at 3)
- `full` semaphore = number of plates on the shelf (starts at 0)
- `mutex` = "one hand on the shelf at a time" (protects the shelf itself)
- reader = a student reading the menu (many can read together)
- writer = the manager rewriting the menu (needs the board alone)
- `read_count` = how many students are reading right now
- `rw_mutex` = the board's "being rewritten" lock; the first reader takes it, the last reader gives it back
- writer starvation = a stream of readers so long that the manager never gets a turn
- philosopher = a friend at the table (a thread)
- fork / spoon = a lock (a resource that one thread holds at a time)
- deadlock = everyone holds one spoon and waits for another, forever
- resource ordering = rule "always pick up the lower-numbered spoon first"
- waiter = a rule that only 4 of the 5 may sit down at once

The problems and their standard fixes:

```
problem                bug                                         standard fix                          side effect
bounded buffer         consumer reads empty slot / producer         empty, full counting semaphores +    none if waits are in the right order
                       overwrites full slot                         mutex (or mutex + 2 cond. vars)
bounded buffer         wait(mutex) BEFORE wait(empty)                always wait on the counting          -
                       -> deadlock when the buffer is full           semaphore first, mutex second
readers-writers (1st)  writer and reader at the same time            rw_mutex + read_count + mutex        writers can starve
readers-writers (2nd)  same                                          writer preference                    readers can starve
readers-writers (fair) starvation                                    FIFO turnstile semaphore             a little slower
dining philosophers    all take left fork -> circular wait           resource ordering (lower first)      none, nobody starves forever with fair locks
dining philosophers    same                                          at most n-1 at the table (waiter)    one extra semaphore
dining philosophers    same                                          odd take left first, even right      asymmetric code
dining philosophers    same                                          take both forks or none (monitor)    a philosopher can starve
```

🎬 **What the system does, step by step.** Bounded buffer with **capacity 2**: `empty = 2`, `full = 0`, `mutex = 1`. One producer (cook) makes 3 items A, B, C; one consumer (student) takes them.

```
event                                         empty  full  mutex  buffer     who is blocked
start                                         2      0     1      []         -
student: wait(full)                           2      0     1      []         student (full is 0)
cook: wait(empty)  2 -> 1                     1      0     1      []         student
cook: wait(mutex), put A, signal(mutex)       1      0     1      [A]        student
cook: signal(full) 0 -> 1, wakes student      1      0*    1      [A]        -   (*student's wait takes it: 1 -> 0)
cook: wait(empty)  1 -> 0                     0      0     1      [A]        -
cook: wait(mutex), put B, signal(mutex)       0      0     1      [A, B]     -
cook: signal(full) 0 -> 1                     0      1     1      [A, B]     -
cook: wait(empty)  empty is 0: BLOCKS         0      1     1      [A, B]     cook (shelf full)
student: wait(mutex), take A, signal(mutex)   0      1     1      [B]        cook
student: signal(empty) 0 -> 1, wakes cook     0*     1     1      [B]        -   (*cook's wait takes it: 1 -> 0)
cook: wait(mutex), put C, signal(mutex)       0      1     1      [B, C]     -
cook: signal(full) 1 -> 2                     0      2     1      [B, C]     -   (cook is done: 3 items made)
student: wait(full) 2 -> 1, take B, signal    1      1     1      [C]        -
student: wait(full) 1 -> 0, take C, signal    2      0     1      []         -
student: wait(full)                           2      0     1      []         student: nothing left, waits
```
Rules that always hold: `empty + full = capacity` whenever nobody is between the two calls, and the buffer never holds more than 2.

Now **swap the cook's two waits** (wait(mutex) first, then wait(empty)) and start from a full shelf [A, B], empty = 0, full = 2:

```
event                                         mutex  empty  full   result
cook: wait(mutex)  1 -> 0 (cook holds it)     0      0      2
cook: wait(empty)  empty is 0: cook BLOCKS    0      0      2      cook sleeps HOLDING the mutex
student: wait(full) 2 -> 1                    0      0      1
student: wait(mutex) mutex is 0: BLOCKS       0      0      1      student sleeps, waiting for the cook
                                                                   cook waits for the student to free a slot
                                                                   -> DEADLOCK, forever
```

Dining philosophers, 5 of them (P0 to P4), fork i is between Pi and P(i+1). Pi's left fork is i, its right fork is (i+1) mod 5.

```
naive rule: take left fork, then right fork
event                     fork0  fork1  fork2  fork3  fork4   waiting for
P0 takes fork 0           P0     -      -      -      -
P1 takes fork 1           P0     P1     -      -      -
P2 takes fork 2           P0     P1     P2     -      -
P3 takes fork 3           P0     P1     P2     P3     -
P4 takes fork 4           P0     P1     P2     P3     P4
P0 wants fork 1           (held by P1)                          P0 -> P1
P1 wants fork 2  ...  P4 wants fork 0 (held by P0)              P0->P1->P2->P3->P4->P0  CYCLE = DEADLOCK

resource ordering: always take the LOWER numbered fork first
P0 needs {0,1}: takes 0, then 1.  P1 {1,2}.  P2 {2,3}.  P3 {3,4}.  P4 needs {4,0}: takes 0 FIRST, then 4.
P0 takes fork 0           P0     -      -      -      -
P1 takes fork 1           P0     P1     -      -      -
P2 takes fork 2           P0     P1     P2     -      -
P3 takes fork 3           P0     P1     P2     P3     -
P4 wants fork 0           held by P0: P4 waits holding NOTHING
P3 takes fork 4           P0     P1     P2     P3     P3      P3 EATS (has 3 and 4)
P3 puts down 3 and 4      P0     P1     P2     -      -       P2 can take 3 and eat, then P1, then P0 ...
```

What if P4 follows the same "lower first" rule but someone "optimizes" it back to left-then-right? The cycle P0 -> P1 -> P2 -> P3 -> P4 -> P0 can form again, and the program freezes with no error message. The lab's starter freezes exactly like this.

## Learn

### 1. Producer-consumer with semaphores
A **bounded buffer** is a fixed-size queue (here capacity n) shared by producers and consumers. Two things can go wrong: a consumer takes from an empty buffer, or a producer adds to a full one. Plus the usual race on the buffer's own data (two producers writing the same slot). Galvin's solution uses three semaphores:
```
semaphore mutex = 1;    // one thread inside the buffer at a time
semaphore empty = n;    // free slots
semaphore full  = 0;    // filled slots

producer:                          consumer:
  while (true) {                     while (true) {
    item = produce();                  wait(full);
    wait(empty);                       wait(mutex);
    wait(mutex);                       item = remove();
    add(item);                         signal(mutex);
    signal(mutex);                     signal(empty);
    signal(full);                      consume(item);
  }                                  }
```
Read it as: "to add, first reserve a free slot, then lock the buffer". `empty` and `full` do the counting and the sleeping; `mutex` only protects the queue's pointers.

### 2. Why the order of waits matters
The **two waits** must be in this order: counting semaphore first, mutex second. If a producer takes `mutex` first and then sleeps on `empty` (buffer full), it sleeps while holding the mutex. Every consumer then blocks on `mutex` and can never free a slot. That is a **deadlock** (the trace above shows it with capacity 2).

The two **signals** can be in either order without deadlock, because signal never blocks. Releasing `mutex` first is still better: the woken thread will not immediately block on it.

### 3. The same thing with a mutex and two condition variables
In C++, Java or Go you usually write it as a monitor (this is what the lab asks for):
```cpp
void put(long long x) {
    std::unique_lock<std::mutex> lk(m);
    notFull.wait(lk, [&] { return q.size() < cap; });   // like wait(empty)
    q.push_back(x);
    notEmpty.notify_one();                               // like signal(full)
}
long long take() {
    std::unique_lock<std::mutex> lk(m);
    notEmpty.wait(lk, [&] { return !q.empty(); });      // like wait(full)
    long long x = q.front(); q.pop_front();
    notFull.notify_one();                                // like signal(empty)
    return x;
}
```
Here waiting on a condition variable **releases** the mutex while sleeping, so the "wrong order" deadlock cannot happen. The counts are just `q.size()` and `cap - q.size()`.

How do consumers know when to stop? A common trick is a **poison pill**: when all producers are done, put one special STOP value per consumer. A consumer that takes STOP exits. The lab uses -1.

### 4. Readers-writers
Many **readers** may read at the same time (reading does not change data). A **writer** needs exclusive access: no other writer and no reader. The **first readers-writers problem** (readers preference):
```
semaphore rw_mutex = 1;   // held by a writer, or by the group of readers
semaphore mutex = 1;      // protects read_count
int read_count = 0;

writer:                         reader:
  wait(rw_mutex);                 wait(mutex);
  write();                        read_count++;
  signal(rw_mutex);               if (read_count == 1) wait(rw_mutex);   // first reader locks out writers
                                  signal(mutex);
                                  read();
                                  wait(mutex);
                                  read_count--;
                                  if (read_count == 0) signal(rw_mutex); // last reader lets writers in
                                  signal(mutex);
```
Step by step, readers R1, R2 and writer W:
1. R1 enters: read_count 0 -> 1, first reader, takes rw_mutex (1 -> 0). R1 reads.
2. W arrives: wait(rw_mutex) is 0, W sleeps.
3. R2 enters: read_count 1 -> 2, not the first, does not touch rw_mutex. R2 reads alongside R1.
4. R1 leaves: read_count 2 -> 1. Not the last. W still sleeps.
5. R2 leaves: read_count 1 -> 0, last reader, signal(rw_mutex): W wakes and writes alone.

**Writer starvation**: if a new reader arrives before read_count ever reaches 0, the writer waits forever. The **second readers-writers problem** gives writers priority (once a writer waits, no new reader may start), which can starve readers instead. The usual **fair fix** adds one more semaphore, a "turnstile" that every reader and writer must pass in arrival order: a waiting writer holds the turnstile, so new readers queue behind it. Real libraries let you choose: `pthread_rwlock` has a writer-preference option on glibc, `std::shared_mutex` leaves the policy to the implementation, Go's `sync.RWMutex` blocks new readers once a writer is waiting.

### 5. Dining philosophers
Five philosophers sit at a round table, with one fork between each pair (5 forks). A philosopher thinks, gets hungry, picks up the left fork and the right fork (one at a time), eats, puts both down. Each fork is a lock:
```
while (true) {
    wait(fork[i]);              // left
    wait(fork[(i + 1) % 5]);    // right
    eat();
    signal(fork[i]);
    signal(fork[(i + 1) % 5]);
    think();
}
```
If all five pick up their left fork at the same moment, every fork is held and every philosopher waits for the right one, held by the neighbour: a **circular wait**, a deadlock (trace above). Fixes, each breaking the cycle a different way:
1. **Resource ordering**: number the forks and always pick up the **lower-numbered** fork first. P4 needs forks 4 and 0, so it picks 0 first. The cycle cannot close. This is the fix used in real code: "always lock accounts in order of account number".
2. **At most four at the table (waiter / arbitrator)**: a counting semaphore `seats = 4`. With only 4 philosophers holding forks among 5 forks, at least one of them can get both. (A "waiter" who hands out permission is the same idea.)
3. **Odd-even (asymmetric)**: odd-numbered philosophers pick up left first, even-numbered pick up right first. Neighbours then compete for the same first fork.
4. **Both or none**: pick up the forks only if both are free, inside a critical section (Galvin's monitor solution with states THINKING, HUNGRY, EATING). Deadlock-free, but a philosopher can starve if both neighbours keep eating in turns.

Deadlock is not the only danger: **starvation** means one philosopher never gets both forks while others keep eating. With fair (FIFO) locks, the ordering fix does not starve anyone.

### 6. What the lab builds
- A `BoundedBuffer` class with `put` and `take` using one mutex and two condition variables. The test runs P producers and C consumers and checks: items produced = items consumed, the sum of produced values = the sum of consumed values (nothing lost, nothing duplicated), and the buffer never held more than its capacity.
- Dining philosophers with real `std::mutex` forks and a small pause between the two pickups, which makes the naive version freeze almost every time. You fix it with resource ordering, and separately with the "at most n-1 seats" rule using a C++20 `std::counting_semaphore`. A watchdog prints `STUCK` if no meal is eaten for 3 seconds.

### Common mistakes
- Swapping `wait(empty)` and `wait(mutex)` in the producer (or `wait(full)` and `wait(mutex)` in the consumer): deadlock when the buffer is full (or empty).
- Using one condition variable and `notify_one` for both "not full" and "not empty": the wrong kind of thread may be woken and the signal is lost.
- `if` instead of `while` (or the predicate form) around `cv.wait`.
- Forgetting that the first readers-writers solution starves writers.
- Fixing dining philosophers with `try_lock` and retry without backoff: no deadlock, but **livelock** (everyone keeps picking up and putting down).
- Thinking resource ordering means "left first": it means "lower number first", which for the last philosopher is the right fork.

### Cheat sheet
```
bounded buffer   mutex=1, empty=n, full=0
  producer       wait(empty); wait(mutex); add; signal(mutex); signal(full)
  consumer       wait(full);  wait(mutex); remove; signal(mutex); signal(empty)
  rule           counting semaphore BEFORE mutex, else deadlock when full/empty
  C++            mutex + notFull + notEmpty, wait with predicate, poison pill to stop
readers-writers  rw_mutex=1, mutex=1, read_count; first reader locks, last reader unlocks
                 1st problem: writers starve; 2nd: readers starve; fair: turnstile
dining (n=5)     all left first -> circular wait -> deadlock
  fixes          lower-numbered fork first | at most n-1 seated | odd/even | both-or-none monitor
```

## Do it
Lab "Bounded buffer and dining philosophers" (C++): implement `put` and `take` of a bounded buffer with a mutex and two condition variables, then stop the philosophers from deadlocking with resource ordering, and again with a seat limit (`std::counting_semaphore`). The output (totals, sums, meals per philosopher) is printed after all threads join, so it is the same on every run.

## Check yourself
Take the quiz in quiz.yaml: semaphore values in a bounded-buffer trace, the swapped-waits deadlock, readers-writers starvation, the four dining fixes. Aim for 7/9.

## Interview angle
- Write the bounded buffer from memory with the three semaphores and their start values (1, n, 0). Then say why the counting wait comes before the mutex wait.
- For readers-writers, name who starves in each version, and the turnstile fix.
- For dining philosophers, draw the cycle, then name the Coffman condition each fix breaks (next lesson): ordering and odd-even break circular wait, n-1 seats breaks circular wait by leaving a free fork, both-or-none breaks hold and wait.
- Connect to real systems: request queues and backpressure (bounded buffer), `std::shared_mutex` and database read locks (readers-writers), lock ordering for transfers between two accounts (dining).
- AI-pair: generated producer-consumer code often uses one condition variable for both directions or waits with `if`. Test with several producers and consumers and a capacity of 1 (see interview.md).
