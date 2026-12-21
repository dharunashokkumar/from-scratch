// Lab: Min-heap from scratch  (implement-it-yourself, no std::priority_queue, no std::make_heap)
// The heap lives in a std::vector<int> (allowed as plain storage). You write the sifting.
// Compile and run:  g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt
#include <iostream>
#include <string>
#include <utility>
#include <vector>
using namespace std;

class MinHeap {
public:
    // TODO 3: append x at the end of a, then sift it up. Time O(log n).
    void push(int x) {
        (void)x;
    }

    // TODO 4: if empty return false. Otherwise put the smallest value (a[0]) in out
    // and return true. Do not remove it. Time O(1).
    bool top(int& out) const {
        (void)out;
        return false;
    }

    // TODO 5: if empty return false. Otherwise put a[0] in out, move the LAST item
    // into a[0], remove the last slot (pop_back), sift down from 0, return true.
    // Careful when the heap had exactly one item. Time O(log n).
    bool pop(int& out) {
        (void)out;
        return false;
    }

    int size() const { return (int)a.size(); }

private:
    vector<int> a;   // a[0] is the root; children of i are 2i+1 and 2i+2; parent is (i-1)/2

    // TODO 1: while i is not the root and a[i] < a[parent], swap them and move i up.
    void siftUp(int i) {
        (void)i;
    }

    // TODO 2: while a[i] is bigger than its smaller child, swap with that child and move down.
    // Check that a child index is < a.size() before you read it.
    void siftDown(int i) {
        (void)i;
    }
};

// TODO 6: return the k largest values in DESCENDING order, using a MinHeap of size at most k:
// push each value; if the heap grows past k, pop (this drops the smallest kept value).
// At the end, pop everything (it comes out smallest first) and reverse.
// If k >= values.size(), return all values sorted descending. k = 0 returns {}.
// Time O(n log k), extra space O(k).
vector<int> topK(int k, const vector<int>& values) {
    (void)k; (void)values;
    return {};
}

// ---------- I/O: do not change below this line ----------
int main() {
    MinHeap h;
    string cmd;
    while (cin >> cmd) {
        if (cmd == "push") {
            int x; cin >> x; h.push(x);
        } else if (cmd == "pop" || cmd == "top") {
            int v;
            bool ok = (cmd == "pop") ? h.pop(v) : h.top(v);
            if (ok) cout << v << "\n"; else cout << "error\n";
        } else if (cmd == "size") {
            cout << h.size() << "\n";
        } else if (cmd == "topk") {
            int k, n; cin >> k >> n;
            vector<int> vals(n);
            for (int i = 0; i < n; i++) cin >> vals[i];
            vector<int> res = topK(k, vals);
            if (res.empty()) cout << "empty\n";
            else {
                for (size_t i = 0; i < res.size(); i++) cout << (i ? " " : "") << res[i];
                cout << "\n";
            }
        }
    }
    return 0;
}
