#include <iostream>
#include <string>
#include <utility>
#include <vector>
using namespace std;

class MinHeap {
public:
    void push(int x) {
        a.push_back(x);
        siftUp((int)a.size() - 1);
    }

    bool top(int& out) const {
        if (a.empty()) return false;
        out = a[0];
        return true;
    }

    bool pop(int& out) {
        if (a.empty()) return false;
        out = a[0];
        a[0] = a.back();
        a.pop_back();
        if (!a.empty()) siftDown(0);
        return true;
    }

    int size() const { return (int)a.size(); }

private:
    vector<int> a;

    void siftUp(int i) {
        while (i > 0) {
            int p = (i - 1) / 2;
            if (a[p] <= a[i]) break;
            swap(a[p], a[i]);
            i = p;
        }
    }

    void siftDown(int i) {
        int n = (int)a.size();
        while (true) {
            int l = 2 * i + 1, r = 2 * i + 2, smallest = i;
            if (l < n && a[l] < a[smallest]) smallest = l;
            if (r < n && a[r] < a[smallest]) smallest = r;
            if (smallest == i) break;
            swap(a[i], a[smallest]);
            i = smallest;
        }
    }
};

vector<int> topK(int k, const vector<int>& values) {
    MinHeap h;
    for (int x : values) {
        h.push(x);
        if (h.size() > k) { int dropped; h.pop(dropped); }
    }
    vector<int> res(h.size());
    for (int i = (int)res.size() - 1; i >= 0; i--) h.pop(res[i]);
    return res;
}

// ---------- I/O (same as the starter) ----------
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
