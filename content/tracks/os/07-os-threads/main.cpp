// Lab: split work across k threads with std::thread
// Build: g++ -std=c++20 -O2 -Wall -pthread -o main main.cpp
// Run:   ./main < input.txt
// Rule for fixed output: threads never print. Each thread writes only its OWN slot of a
// vector; the main thread prints everything after join().
#include <atomic>
#include <barrier>
#include <functional>
#include <iostream>
#include <set>
#include <string>
#include <thread>
#include <utility>
#include <vector>
using namespace std;

using Range = pair<long long, long long>;   // [first, second]; empty when first > second

// ---- Work functions (done for you). Each one handles ONE chunk. ----
bool isPrime(long long n) {
    if (n < 2) return false;
    if (n % 2 == 0) return n == 2;
    for (long long d = 3; d * d <= n; d += 2)
        if (n % d == 0) return false;
    return true;
}

long long sumRange(Range r) {               // a + (a+1) + ... + b, done the slow way on purpose
    long long s = 0;
    for (long long x = r.first; x <= r.second; x++) s += x;
    return s;
}

long long countPrimes(Range r) {
    long long c = 0;
    for (long long x = r.first; x <= r.second; x++) c += isPrime(x);
    return c;
}

// TODO 1: splitRange
// Split the numbers a..b (a <= b) into exactly k consecutive chunks, in order.
//   len = b - a + 1, base = len / k, extra = len % k
//   chunk i has base + 1 numbers if i < extra, else base numbers.
// Example: a = 1, b = 10, k = 3 -> [1,4] [5,7] [8,10]
// A chunk with 0 numbers is written as {lo, lo - 1} (first > second means empty).
vector<Range> splitRange(long long a, long long b, int k) {
    // Your code here.
    return {{a, b}};
}

// TODO 2: runParallel
// Start one std::thread per chunk. Thread i computes work(chunks[i]) and stores it in
// results[i] (its own slot, so no two threads write the same memory).
// Then join() EVERY thread before returning. Never return while a thread still runs.
// Hint: ts.emplace_back([&, i] { results[i] = work(chunks[i]); });
vector<long long> runParallel(const vector<Range>& chunks, const function<long long(Range)>& work) {
    vector<long long> results(chunks.size(), 0);
    // Your code here.
    return results;
}

// ---- Shared global vs a thread's own stack ----
atomic<long long> shared_counter{0};        // ONE copy in the data segment, seen by every thread

struct StackReport {
    vector<int> locals;      // final value of each thread's own local variable
    long long shared = 0;    // final value of the shared global
    int distinctStacks = 0;  // how many different addresses the k locals had
    bool sameGlobal = false; // did every thread see the global at the same address?
};

// TODO 3: stacksDemo
// Start k threads. Thread i:
//   1. declares  int local = 0;   (this lives on thread i's OWN stack)
//   2. 1000 times: local++ and shared_counter.fetch_add(1)
//   3. stores &local in localAddr[i] and &shared_counter in globalAddr[i]
//   4. calls sync.arrive_and_wait()  (keeps all k threads alive at the same moment, so
//      no stack can be reused by another thread before we compare addresses)
//   5. stores local in locals[i]
// After joining all threads, fill the report: shared = shared_counter, distinctStacks =
// number of different addresses in localAddr (use a set), sameGlobal = all globalAddr equal.
StackReport stacksDemo(int k) {
    shared_counter = 0;
    vector<int> locals(k, 0);
    vector<const void*> localAddr(k), globalAddr(k);
    barrier sync(k);
    // Your code here.
    StackReport rep;
    return rep;
}

// ---- Input and output below are done for you ----
int main() {
    string cmd;
    while (cin >> cmd) {
        if (cmd == "sum" || cmd == "primes") {
            long long a, b; int k;
            cin >> a >> b >> k;
            vector<Range> chunks = splitRange(a, b, k);
            vector<long long> res = cmd == "sum" ? runParallel(chunks, sumRange)
                                                 : runParallel(chunks, countPrimes);
            long long total = 0;
            for (size_t i = 0; i < chunks.size() && i < res.size(); i++) {
                cout << "thread " << i << ": ";
                if (chunks[i].first > chunks[i].second) cout << "empty";
                else cout << "[" << chunks[i].first << ", " << chunks[i].second << "]";
                cout << " -> " << res[i] << "\n";
                total += res[i];
            }
            cout << cmd << " total: " << total << "\n";
        } else if (cmd == "stacks") {
            int k; cin >> k;
            StackReport r = stacksDemo(k);
            for (size_t i = 0; i < r.locals.size(); i++)
                cout << "thread " << i << ": local = " << r.locals[i] << "\n";
            cout << "shared = " << r.shared << "\n";
            cout << "distinct stack addresses: " << r.distinctStacks << "\n";
            cout << "same global address: " << (r.sameGlobal ? "yes" : "no") << "\n";
        } else {
            cout << "unknown command " << cmd << "\n";
        }
    }
    return 0;
}
