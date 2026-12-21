# Interview: Classic synchronization problems

### Q: Write the producer-consumer (bounded buffer) solution with semaphores. What happens if you swap the two waits?
**Mode:** no-ai

```
semaphore mutex = 1;   // protects the buffer itself
semaphore empty = n;   // number of free slots
semaphore full  = 0;   // number of filled slots

producer:                      consumer:
  item = produce();              wait(full);
  wait(empty);                   wait(mutex);
  wait(mutex);                   item = remove();
  add(item);                     signal(mutex);
  signal(mutex);                 signal(empty);
  signal(full);                  consume(item);
```
- `empty` makes a producer sleep when the buffer is full; `full` makes a consumer sleep when it is empty. `mutex` stops two threads changing the buffer's indexes at the same time.
- Invariant: empty + full = n (outside the operations), 0 <= full <= n.

If the producer does `wait(mutex)` before `wait(empty)` and the buffer is full: it takes the mutex, then sleeps on empty while still holding the mutex. A consumer passes `wait(full)` and then blocks on `wait(mutex)`. The only thread that could free a slot is blocked by the one waiting for the slot: deadlock. The same happens on the consumer side with an empty buffer. Swapping the two **signals** is harmless because signal never blocks.

**Follow-ups:**
- With one producer and one consumer, do you still need the mutex? (With a ring buffer where only the producer moves `in` and only the consumer moves `out`, no: a single-producer single-consumer queue can be lock-free with atomic indexes.)
- What is backpressure? (A full buffer makes producers wait, which slows the source down instead of using unbounded memory. Unbounded queues hide overload until memory runs out.)

### Q: Explain the readers-writers problem. Who starves in the classic solution and how do you fix it?
**Mode:** no-ai

Many readers may access shared data together; a writer needs it alone. First solution (readers preference): `rw_mutex = 1`, `mutex = 1`, `read_count = 0`. A reader increments read_count under `mutex`; the **first** reader does `wait(rw_mutex)`; on the way out the **last** reader does `signal(rw_mutex)`. A writer just does `wait(rw_mutex)` / `signal(rw_mutex)`.

Trace: R1 enters (count 1, takes rw_mutex), W waits, R2 enters (count 2), R1 leaves (count 1), R2 leaves (count 0, releases rw_mutex), W writes.

Starvation: if readers keep overlapping, read_count never reaches 0 and the writer waits forever. Writer preference (second problem) stops new readers while a writer waits, which can starve readers. A fair version puts a FIFO "turnstile" semaphore in front: everyone passes it in arrival order, and a writer holding it blocks new readers until it is done.

Real world: `std::shared_mutex` (`lock_shared` / `lock`), `pthread_rwlock_t`, Go `sync.RWMutex` (new readers block once a writer waits), Java `ReentrantReadWriteLock` (optional fair mode), database shared and exclusive row locks. For read-mostly data, RCU (read-copy-update) in the Linux kernel lets readers run with no lock at all.

**Follow-ups:**
- When is a reader-writer lock slower than a plain mutex? (Short critical sections: the extra bookkeeping and the shared counter's cache-line bouncing cost more than the parallel reads save.)
- Can a reader upgrade to a writer? (Not safely in general: two readers both trying to upgrade deadlock. Release and re-acquire as a writer, then re-check.)

### Q: Dining philosophers: show the deadlock and give the solutions. Which one would you use in production code?
**Mode:** no-ai

Five philosophers, five forks; philosopher i uses forks i and (i+1) mod 5. Naive: lock left, then right. If all five lock their left fork at once, each waits for the right fork held by its neighbour: P0 -> P1 -> P2 -> P3 -> P4 -> P0, a circular wait, deadlock.

Solutions:
1. **Resource ordering**: always lock the lower-numbered fork first. P4 takes fork 0 before fork 4, so the cycle cannot form (breaks circular wait).
2. **At most n - 1 at the table**: a semaphore `seats = 4`. Four people, five forks: someone always gets both.
3. **Asymmetric (odd-even)**: odd philosophers take left first, even take right first.
4. **Both or none**: a monitor with states THINKING, HUNGRY, EATING; a philosopher eats only if neither neighbour is eating (breaks hold and wait). Deadlock-free but can starve one philosopher.
5. **Arbitrator (waiter)**: ask a central waiter for permission before picking up forks.

In production I use **lock ordering**: when one operation needs several locks, define a global order (by account id, by memory address, by table name) and always acquire in that order. In C++, `std::scoped_lock(a, b)` locks several mutexes with a built-in deadlock-avoidance algorithm.

**Follow-ups:**
- Deadlock vs livelock vs starvation here? (Deadlock: all blocked forever. Livelock: all keep picking up and putting down forks, nobody eats. Starvation: others eat, one philosopher never does.)
- Does resource ordering cost anything? (Sometimes you must release and re-acquire to respect the order when you discover you need a lower-numbered lock late.)

### Q: Implement a thread-safe blocking queue with a capacity, in the language of your choice.
**Mode:** no-ai

C++ with one mutex and two condition variables:
```cpp
template <class T> class BlockingQueue {
    std::mutex m;
    std::condition_variable notFull, notEmpty;
    std::deque<T> q;
    const size_t cap;
public:
    explicit BlockingQueue(size_t c) : cap(c) {}
    void put(T x) {
        std::unique_lock<std::mutex> lk(m);
        notFull.wait(lk, [&] { return q.size() < cap; });
        q.push_back(std::move(x));
        lk.unlock();
        notEmpty.notify_one();
    }
    T take() {
        std::unique_lock<std::mutex> lk(m);
        notEmpty.wait(lk, [&] { return !q.empty(); });
        T x = std::move(q.front());
        q.pop_front();
        lk.unlock();
        notFull.notify_one();
        return x;
    }
};
```
Points the interviewer listens for: predicate waits (spurious wakeups), two condition variables (one per condition, so `notify_one` wakes the right kind of thread), notifying after unlocking (optional optimisation), and how to shut down (a poison pill per consumer, or a `closed` flag checked in both predicates plus `notify_all`). In Go this is just `make(chan T, cap)`; in Java, `ArrayBlockingQueue`.

**Follow-ups:**
- Add a timeout to take. (`notEmpty.wait_for(lk, timeout, predicate)` returns false on timeout.)
- How do you test it? (Several producers and consumers, capacity 1 and capacity large, check counts and sums like the lab, run under ThreadSanitizer.)

### Q: An AI generated this bounded queue. It passes a single-producer test but hangs in production with 4 producers and 4 consumers. Find the bugs.
**Mode:** ai-pair

```cpp
std::mutex m;
std::condition_variable cv;
std::deque<int> q;
const size_t CAP = 8;

void put(int x) {
    std::unique_lock<std::mutex> lk(m);
    if (q.size() == CAP) cv.wait(lk);
    q.push_back(x);
    cv.notify_one();
}
int take() {
    std::unique_lock<std::mutex> lk(m);
    if (q.empty()) cv.wait(lk);
    int x = q.front(); q.pop_front();
    cv.notify_one();
    return x;
}
```

Bugs:
1. **One condition variable for two conditions.** A consumer's `notify_one` meant for producers can wake another consumer instead. That consumer sees nothing new and sleeps again: the wakeup is lost and producers sleep forever. That is the hang. Use `notFull` and `notEmpty`, or `notify_all` (correct but wasteful).
2. **`if` instead of `while`.** After a spurious wakeup, or when another consumer took the item first, `take` calls `front()` on an empty deque (undefined behaviour) and `put` can push past CAP.

How I verify: a stress test with 4 producers, 4 consumers, CAP = 1 (makes the bugs appear fast), checking total count, sum and max size, with a watchdog for hangs, plus ThreadSanitizer. Capacity 1 and many threads is the case single-threaded tests never reach.

Prompt for the AI: "Use two condition variables (notFull, notEmpty) and predicate waits. Add a stress test: 4 producers, 4 consumers, capacity 1, 10,000 items each, assert counts and sums, fail if it takes over 5 seconds."

**Follow-ups:**
- Would `notify_all` on the single condition variable fix the hang? (Yes, everyone re-checks, but it wakes all threads on every operation.)
- Why does capacity 1 expose bugs fastest? (The buffer flips between full and empty on almost every operation, so both wait paths run constantly.)

### Q: An AI wrote a money transfer with two locks. Under load, the service freezes. Why, and what is the fix?
**Mode:** ai-pair

```cpp
void transfer(Account& from, Account& to, long long amt) {
    std::lock_guard<std::mutex> a(from.m);
    std::lock_guard<std::mutex> b(to.m);
    from.balance -= amt;
    to.balance += amt;
}
```
Thread 1 runs `transfer(A, B)` and locks A. Thread 2 runs `transfer(B, A)` and locks B. Each now waits for the lock the other holds: the dining philosophers with two philosophers. It only happens when transfers in opposite directions overlap, so tests rarely catch it.

Fixes:
1. Lock ordering: lock the account with the smaller id first, whatever the direction.
2. `std::scoped_lock lk(from.m, to.m);` locks both with a deadlock-avoidance algorithm.
3. Also handle `from == to` (locking the same std::mutex twice is undefined behaviour) and check the balance inside the locks.

Verification: a test with 8 threads doing random transfers between 3 accounts in both directions, a watchdog timeout, and the invariant "sum of balances never changes".

**Follow-ups:**
- The accounts live in a database, not in memory. Same bug? (Yes: two transactions updating rows in opposite order deadlock; the database detects it and aborts one. Update rows in a fixed order, for example by primary key.)
- How do you find such a hang in a live process? (`gdb -p PID` then `thread apply all bt`, or `pstack`: two threads each blocked in a lock call, each holding what the other wants.)
