// Lab: Synchronization drills (race, mutex, atomic, spinlock, counting semaphore)
// Build: g++ -std=c++20 -O2 -Wall -pthread -o main main.cpp
// Run:   ./main < input.txt       (try:  echo "race 4 200000" | ./main  a few times)
//
// You write 4 TODOs:
//   1. countWithMutex     fix the race with std::mutex
//   2. countWithAtomic    same counter with std::atomic, no lock
//   3. SpinLock           a lock built from std::atomic_flag::test_and_set
//   4. CountingSemaphore  acquire / release with std::mutex + std::condition_variable
// Every function prints nothing itself: main prints the results after all threads
// have joined, so the output is the same on every run (once your code is correct).
#include <atomic>
#include <chrono>
#include <condition_variable>
#include <iostream>
#include <mutex>
#include <string>
#include <thread>
#include <vector>
using namespace std;

// Given: counter = counter + 1 as a real load, add and store.
// noinline stops the compiler from merging a million calls into one "+= N",
// so the race you see is the same race as in the lesson's trace.
__attribute__((noinline)) void slowIncrement(long long& v) { v = v + 1; }

// Given: the racy version. T threads each call slowIncrement N times with NO lock.
// The result is usually less than T * N, and different on every run.
long long countRacy(int T, long long N) {
    long long counter = 0;
    vector<thread> ts;
    for (int t = 0; t < T; t++)
        ts.emplace_back([&] { for (long long i = 0; i < N; i++) slowIncrement(counter); });
    for (auto& th : ts) th.join();
    return counter;
}

// TODO 1: countWithMutex
// Same as countRacy, but make the increment a critical section:
// declare one std::mutex next to the counter and hold it (std::lock_guard) around
// slowIncrement. The result must always be exactly T * N.
long long countWithMutex(int T, long long N) {
    long long counter = 0;
    vector<thread> ts;
    for (int t = 0; t < T; t++)
        ts.emplace_back([&] {
            for (long long i = 0; i < N; i++) {
                slowIncrement(counter);  // TODO: this line is not protected yet
            }
        });
    for (auto& th : ts) th.join();
    return counter;
}

// TODO 2: countWithAtomic
// T threads each add 1, N times, to a std::atomic<long long> (fetch_add or ++).
// No mutex. Return the final value (T * N).
long long countWithAtomic(int T, long long N) {
    // Your code here.
    (void)T; (void)N;
    return 0;
}

// TODO 3: SpinLock
// lock():   loop while flag.test_and_set(memory_order_acquire) returns true
//           (true = someone else already holds it). Call this_thread::yield()
//           inside the loop so a waiting thread gives the CPU back.
// unlock(): flag.clear(memory_order_release).
class SpinLock {
    atomic_flag flag;  // C++20: starts clear (unlocked)
public:
    void lock() {
        // Your code here.
    }
    void unlock() {
        // Your code here.
    }
};

// Given: uses your SpinLock to protect the counter.
long long countWithSpin(int T, long long N) {
    long long counter = 0;
    SpinLock s;
    vector<thread> ts;
    for (int t = 0; t < T; t++)
        ts.emplace_back([&] {
            for (long long i = 0; i < N; i++) {
                s.lock();
                slowIncrement(counter);
                s.unlock();
            }
        });
    for (auto& th : ts) th.join();
    return counter;
}

// TODO 4: CountingSemaphore
// count = number of free permits.
// acquire(): lock m with unique_lock; wait on cv until count > 0 (use the predicate
//            form cv.wait(lk, [&]{ ... }) so spurious wakeups are handled); then --count.
// release(): under the lock ++count; then cv.notify_one() to wake one waiter.
class CountingSemaphore {
    mutex m;
    condition_variable cv;
    int count;
public:
    explicit CountingSemaphore(int permits) : count(permits) {}
    void acquire() {
        // Your code here.
    }
    void release() {
        // Your code here.
    }
};

// Given: T threads each do `rounds` times: acquire, note how many threads hold a
// permit right now, hold it for 200 microseconds, release. Tracks the maximum.
struct SemResult { long long acquisitions; int maxHolders; };

SemResult runSemaphore(int T, int K, int rounds) {
    CountingSemaphore sem(K);
    atomic<int> holders{0}, maxHolders{0};
    atomic<long long> acquisitions{0};
    vector<thread> ts;
    for (int t = 0; t < T; t++)
        ts.emplace_back([&] {
            for (int r = 0; r < rounds; r++) {
                sem.acquire();
                int now = ++holders;
                int seen = maxHolders.load();
                // compare-and-swap loop: raise maxHolders to now if now is bigger
                while (now > seen && !maxHolders.compare_exchange_weak(seen, now)) {}
                acquisitions++;
                this_thread::sleep_for(chrono::microseconds(200));
                --holders;
                sem.release();
            }
        });
    for (auto& th : ts) th.join();
    return {acquisitions.load(), maxHolders.load()};
}

// ---- Input and output below are done for you ----
int main() {
    string cmd;
    while (cin >> cmd) {
        if (cmd == "race" || cmd == "mutex" || cmd == "atomic" || cmd == "spin") {
            int T; long long N;
            cin >> T >> N;
            long long got = cmd == "race" ? countRacy(T, N)
                          : cmd == "mutex" ? countWithMutex(T, N)
                          : cmd == "atomic" ? countWithAtomic(T, N)
                          : countWithSpin(T, N);
            long long want = T * N;
            cout << cmd << " threads=" << T << " each=" << N << " counter=" << got
                 << " expected=" << want << " " << (got == want ? "OK" : "WRONG") << "\n";
        } else if (cmd == "semaphore") {
            int T, K, R;
            cin >> T >> K >> R;
            SemResult s = runSemaphore(T, K, R);
            long long want = (long long)T * R;
            bool ok = s.acquisitions == want && s.maxHolders <= K && (want == 0 || s.maxHolders >= 1);
            cout << "semaphore threads=" << T << " permits=" << K << " rounds=" << R
                 << " acquisitions=" << s.acquisitions << " expected=" << want
                 << " max_holders<=" << K << " " << (ok ? "OK" : "WRONG") << "\n";
        } else {
            cout << "unknown command " << cmd << "\n";
            return 1;
        }
    }
    return 0;
}
