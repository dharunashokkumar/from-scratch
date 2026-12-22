// Reference solution: synchronization drills
#include <atomic>
#include <chrono>
#include <condition_variable>
#include <iostream>
#include <mutex>
#include <string>
#include <thread>
#include <vector>
using namespace std;

__attribute__((noinline)) void slowIncrement(long long& v) { v = v + 1; }

long long countRacy(int T, long long N) {
    long long counter = 0;
    vector<thread> ts;
    for (int t = 0; t < T; t++)
        ts.emplace_back([&] { for (long long i = 0; i < N; i++) slowIncrement(counter); });
    for (auto& th : ts) th.join();
    return counter;
}

long long countWithMutex(int T, long long N) {
    long long counter = 0;
    mutex m;
    vector<thread> ts;
    for (int t = 0; t < T; t++)
        ts.emplace_back([&] {
            for (long long i = 0; i < N; i++) {
                lock_guard<mutex> lk(m);
                slowIncrement(counter);
            }
        });
    for (auto& th : ts) th.join();
    return counter;
}

long long countWithAtomic(int T, long long N) {
    atomic<long long> counter{0};
    vector<thread> ts;
    for (int t = 0; t < T; t++)
        ts.emplace_back([&] { for (long long i = 0; i < N; i++) counter.fetch_add(1); });
    for (auto& th : ts) th.join();
    return counter.load();
}

class SpinLock {
    atomic_flag flag;  // C++20: starts clear
public:
    void lock() {
        while (flag.test_and_set(memory_order_acquire)) this_thread::yield();
    }
    void unlock() { flag.clear(memory_order_release); }
};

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

class CountingSemaphore {
    mutex m;
    condition_variable cv;
    int count;
public:
    explicit CountingSemaphore(int permits) : count(permits) {}
    void acquire() {
        unique_lock<mutex> lk(m);
        cv.wait(lk, [&] { return count > 0; });
        --count;
    }
    void release() {
        {
            lock_guard<mutex> lk(m);
            ++count;
        }
        cv.notify_one();
    }
};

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
