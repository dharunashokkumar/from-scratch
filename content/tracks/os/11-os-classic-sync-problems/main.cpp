// Lab: Bounded buffer and dining philosophers
// Build: g++ -std=c++20 -O2 -Wall -pthread -o main main.cpp
// Run:   ./main < input.txt       (try: echo "dining 5 20" | ./main   and watch it freeze)
//
// You write 4 TODOs:
//   1. BoundedBuffer::put    wait while full, add, wake a consumer
//   2. BoundedBuffer::take   wait while empty, remove, wake a producer
//   3. forkOrder             resource ordering: lower-numbered fork first
//   4. Table::sitDown / standUp   at most n-1 philosophers at the table
// main prints every result after all threads have joined, so correct code gives
// the same output on every run. A watchdog prints STUCK and exits if nothing
// happens for 3 seconds (a deadlock or a lost wakeup).
#include <algorithm>
#include <atomic>
#include <chrono>
#include <condition_variable>
#include <cstdlib>
#include <deque>
#include <iostream>
#include <mutex>
#include <semaphore>
#include <string>
#include <thread>
#include <utility>
#include <vector>
using namespace std;

const long long STOP = -1;

// Bounded buffer: a FIFO queue that holds at most cap items.
// Producers call put, consumers call take. STOP (-1) is the poison pill.
class BoundedBuffer {
    mutex m;
    condition_variable notFull, notEmpty;
    deque<long long> q;
    size_t cap;
    size_t maxSize = 0;
    void noteSize() { maxSize = max(maxSize, q.size()); }
public:
    explicit BoundedBuffer(size_t capacity) : cap(capacity) {}
    // TODO 1: put
    // 1. std::unique_lock<std::mutex> lk(m);
    // 2. notFull.wait(lk, predicate "q.size() < cap")   (sleeps while the buffer is full)
    // 3. q.push_back(x); then call noteSize() (records the largest size ever seen)
    // 4. notEmpty.notify_one()                         (a consumer may be waiting)
    // The starter version has no lock and never waits: it is wrong.
    void put(long long x) {
        q.push_back(x);
        noteSize();
    }

    // TODO 2: take
    // 1. std::unique_lock<std::mutex> lk(m);
    // 2. notEmpty.wait(lk, predicate "!q.empty()")      (sleeps while the buffer is empty)
    // 3. x = q.front(); q.pop_front();
    // 4. notFull.notify_one()                          (a producer may be waiting)
    // 5. return x
    // The starter version never waits: on an empty buffer it returns STOP, so
    // consumers quit too early.
    long long take() {
        if (q.empty()) return STOP;
        long long x = q.front();
        q.pop_front();
        return x;
    }
    size_t maxSeen() {
        lock_guard<mutex> lk(m);
        return maxSize;
    }
};

// Given: exits with STUCK if `progress` does not change for 3 seconds.
class Watchdog {
    atomic<long long>& progress;
    atomic<bool> done{false};
    thread th;
    string what;
public:
    Watchdog(atomic<long long>& p, string w) : progress(p), what(std::move(w)) {
        th = thread([this] {
            long long last = -1;
            auto since = chrono::steady_clock::now();
            while (!done.load()) {
                this_thread::sleep_for(chrono::milliseconds(50));
                long long now = progress.load();
                if (now != last) { last = now; since = chrono::steady_clock::now(); }
                else if (chrono::steady_clock::now() - since > chrono::seconds(3)) {
                    cout << "STUCK: " << what << " made no progress for 3 seconds (deadlock or lost wakeup)" << endl;
                    _Exit(1);
                }
            }
        });
    }
    ~Watchdog() { done = true; th.join(); }
};

// ---- Everything below is done for you ----
void runBuffer(int P, int C, int cap, long long items) {
    BoundedBuffer buf(cap);
    atomic<long long> produced{0}, consumed{0}, sumP{0}, sumC{0};
    {
        Watchdog wd(consumed, "bounded buffer");
        vector<thread> prod, cons;
        for (int c = 0; c < C; c++)
            cons.emplace_back([&] {
                while (true) {
                    long long x = buf.take();
                    if (x == STOP) break;
                    sumC += x;
                    consumed++;
                }
            });
        for (int p = 0; p < P; p++)
            prod.emplace_back([&, p] {
                for (long long i = 1; i <= items; i++) {
                    long long v = (long long)(p + 1) * 1000000 + i;
                    buf.put(v);
                    sumP += v;
                    produced++;
                }
            });
        for (auto& t : prod) t.join();
        for (int c = 0; c < C; c++) buf.put(STOP);
        for (auto& t : cons) t.join();
    }
    size_t mx = buf.maxSeen();
    bool ok = produced == consumed && sumP == sumC && mx <= (size_t)cap &&
              (produced == 0 || mx >= 1) && produced == (long long)P * items;
    cout << "buffer producers=" << P << " consumers=" << C << " capacity=" << cap << " items_each=" << items << "\n";
    cout << "produced=" << produced << " consumed=" << consumed << " sum_produced=" << sumP
         << " sum_consumed=" << sumC << " max_size<=" << cap << " " << (ok ? "OK" : "WRONG") << "\n";
}

// TODO 3: forkOrder
// Philosopher i sits between fork i (left) and fork (i + 1) % n (right).
// Return {first, second}: the order in which to lock the two forks.
// The starter returns {left, right} for everyone: when all philosophers hold
// their left fork, each waits for the next one's fork -> circular wait, deadlock.
// Fix: always lock the LOWER-numbered fork first (for the last philosopher that
// is fork 0, the right fork).
pair<int, int> forkOrder(int i, int n) {
    int left = i, right = (i + 1) % n;
    return {left, right};
}

// TODO 4: Table (the "waiter" fix)
// With rule=waiter every philosopher still takes left then right (the naive
// order!), but must sit down first. If at most n-1 philosophers hold forks,
// at least one of them can always get both forks, so the cycle cannot close.
// sitDown():  seats.acquire()   (blocks when n-1 philosophers are seated)
// standUp():  seats.release()
struct Table {
    counting_semaphore<64> seats;
    explicit Table(int n) : seats(n - 1) {}
    void sitDown() {
        // Your code here.
    }
    void standUp() {
        // Your code here.
    }
};

void runDining(int n, int meals, bool waiter) {
    vector<mutex> forks(n);
    vector<atomic<int>> user(n);
    for (auto& u : user) u = -1;
    vector<int> ate(n, 0);
    atomic<long long> total{0}, conflicts{0};
    Table table(n);
    {
        Watchdog wd(total, waiter ? "dining philosophers (waiter)" : "dining philosophers (ordering)");
        vector<thread> ts;
        for (int i = 0; i < n; i++)
            ts.emplace_back([&, i] {
                for (int k = 0; k < meals; k++) {
                    this_thread::yield();  // think
                    int first, second;
                    if (waiter) {
                        table.sitDown();
                        first = i; second = (i + 1) % n;  // naive order, safe because of the waiter
                    } else {
                        tie(first, second) = forkOrder(i, n);
                    }
                    forks[first].lock();
                    this_thread::sleep_for(chrono::microseconds(100));
                    forks[second].lock();
                    if (user[first].exchange(i) != -1) conflicts++;
                    if (user[second].exchange(i) != -1) conflicts++;
                    ate[i]++;
                    total++;
                    user[first] = -1;
                    user[second] = -1;
                    forks[second].unlock();
                    forks[first].unlock();
                    if (waiter) table.standUp();
                }
            });
        for (auto& t : ts) t.join();
    }
    cout << "dining philosophers=" << n << " meals_each=" << meals << " rule=" << (waiter ? "waiter" : "ordering") << "\n";
    bool ok = conflicts == 0 && total == (long long)n * meals;
    for (int i = 0; i < n; i++) {
        cout << "P" << i << " ate " << ate[i] << "\n";
        if (ate[i] != meals) ok = false;
    }
    cout << "total=" << total << " expected=" << (long long)n * meals << " fork_conflicts=" << conflicts << " "
         << (ok ? "OK" : "WRONG") << "\n";
}

int main() {
    string cmd;
    while (cin >> cmd) {
        if (cmd == "buffer") {
            int P, C, cap; long long items;
            cin >> P >> C >> cap >> items;
            runBuffer(P, C, cap, items);
        } else if (cmd == "dining" || cmd == "dining-waiter") {
            int n, meals;
            cin >> n >> meals;
            runDining(n, meals, cmd == "dining-waiter");
        } else {
            cout << "unknown command " << cmd << "\n";
            return 1;
        }
    }
    return 0;
}
