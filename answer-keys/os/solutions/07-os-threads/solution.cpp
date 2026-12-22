// Reference solution: os-threads lab (split work across k threads)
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

bool isPrime(long long n) {
    if (n < 2) return false;
    if (n % 2 == 0) return n == 2;
    for (long long d = 3; d * d <= n; d += 2)
        if (n % d == 0) return false;
    return true;
}

long long sumRange(Range r) {
    long long s = 0;
    for (long long x = r.first; x <= r.second; x++) s += x;
    return s;
}

long long countPrimes(Range r) {
    long long c = 0;
    for (long long x = r.first; x <= r.second; x++) c += isPrime(x);
    return c;
}

vector<Range> splitRange(long long a, long long b, int k) {
    vector<Range> out;
    long long len = b - a + 1;
    long long base = len / k, extra = len % k;
    long long lo = a;
    for (int i = 0; i < k; i++) {
        long long size = base + (i < extra ? 1 : 0);
        out.push_back({lo, lo + size - 1});
        lo += size;
    }
    return out;
}

vector<long long> runParallel(const vector<Range>& chunks, const function<long long(Range)>& work) {
    vector<long long> results(chunks.size(), 0);
    vector<thread> ts;
    for (size_t i = 0; i < chunks.size(); i++)
        ts.emplace_back([&, i] { results[i] = work(chunks[i]); });
    for (auto& t : ts) t.join();
    return results;
}

atomic<long long> shared_counter{0};

struct StackReport {
    vector<int> locals;
    long long shared = 0;
    int distinctStacks = 0;
    bool sameGlobal = false;
};

StackReport stacksDemo(int k) {
    shared_counter = 0;
    vector<int> locals(k, 0);
    vector<const void*> localAddr(k), globalAddr(k);
    barrier sync(k);
    vector<thread> ts;
    for (int i = 0; i < k; i++) {
        ts.emplace_back([&, i] {
            int local = 0;
            for (int r = 0; r < 1000; r++) {
                local++;
                shared_counter.fetch_add(1);
            }
            localAddr[i] = &local;
            globalAddr[i] = &shared_counter;
            sync.arrive_and_wait();
            locals[i] = local;
        });
    }
    for (auto& t : ts) t.join();
    StackReport rep;
    rep.locals = locals;
    rep.shared = shared_counter.load();
    rep.distinctStacks = (int)set<const void*>(localAddr.begin(), localAddr.end()).size();
    rep.sameGlobal = set<const void*>(globalAddr.begin(), globalAddr.end()).size() == 1;
    return rep;
}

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
