// Reference solution: segment-table translator + buddy allocator simulator.
#include <iostream>
#include <map>
#include <set>
#include <string>
using namespace std;

struct Segment { long long base, limit; };
map<long long, Segment> segTable;

string translate(long long s, long long offset) {
    string head = "(" + to_string(s) + "," + to_string(offset) + ") -> ";
    auto it = segTable.find(s);
    if (it == segTable.end()) return head + "TRAP: segment " + to_string(s) + " not in table";
    if (offset >= it->second.limit)
        return head + "TRAP: offset " + to_string(offset) + " >= limit " + to_string(it->second.limit);
    return head + to_string(it->second.base + offset);
}

long long total = 0, minBlock = 0;
map<long long, set<long long>> freeList;           // block size -> free start addresses
struct Used { long long addr, size, requested; };
map<string, Used> used;

void buddyInit(long long t, long long m) {
    total = t; minBlock = m;
    freeList.clear(); used.clear();
    for (long long s = m; s <= t; s *= 2) freeList[s];
    freeList[t].insert(0);
}

string buddyAlloc(const string& name, long long size) {
    long long b = minBlock;
    while (b < size) b *= 2;
    string head = "alloc " + name + " " + to_string(size) + " -> ";
    long long k = b;
    while (k <= total && freeList[k].empty()) k *= 2;
    if (k > total) return head + "FAIL (needs " + to_string(b) + ")";
    long long addr = *freeList[k].begin();
    freeList[k].erase(freeList[k].begin());
    while (k > b) {
        k /= 2;
        freeList[k].insert(addr + k);
    }
    used[name] = {addr, b, size};
    return head + "block " + to_string(addr) + " size " + to_string(b);
}

string buddyFree(const string& name) {
    auto it = used.find(name);
    if (it == used.end()) return "free " + name + " -> FAIL (not allocated)";
    long long addr = it->second.addr, size = it->second.size;
    used.erase(it);
    while (size < total) {
        long long buddy = addr ^ size;
        auto& fl = freeList[size];
        if (!fl.count(buddy)) break;
        fl.erase(buddy);
        addr = min(addr, buddy);
        size *= 2;
    }
    freeList[size].insert(addr);
    return "free " + name + " -> free block " + to_string(addr) + " size " + to_string(size);
}

void show() {
    for (long long s = minBlock; s <= total; s *= 2) {
        cout << s << ":";
        if (freeList[s].empty()) cout << " -";
        for (long long a : freeList[s]) cout << " " << a;
        cout << "\n";
    }
    long long req = 0, blk = 0;
    for (auto& [n, u] : used) { req += u.requested; blk += u.size; }
    cout << "used " << req << " in " << blk << ", internal fragmentation " << blk - req << "\n";
}

int main() {
    string cmd;
    while (cin >> cmd) {
        if (cmd == "segment") {
            long long s, b, l; cin >> s >> b >> l;
            segTable[s] = {b, l};
        } else if (cmd == "translate") {
            long long s, o; cin >> s >> o;
            cout << translate(s, o) << "\n";
        } else if (cmd == "buddy") {
            long long t, m; cin >> t >> m;
            buddyInit(t, m);
        } else if (cmd == "alloc") {
            string n; long long sz; cin >> n >> sz;
            cout << buddyAlloc(n, sz) << "\n";
        } else if (cmd == "free") {
            string n; cin >> n;
            cout << buddyFree(n) << "\n";
        } else if (cmd == "show") {
            show();
        } else {
            cout << "unknown command " << cmd << "\n";
        }
    }
}
