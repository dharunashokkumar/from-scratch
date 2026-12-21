// Lab: contiguous memory allocator (first fit, best fit, worst fit)
// Build: g++ -std=c++20 -O2 -Wall -pthread -o main main.cpp
// Run:   ./main < input.txt
//
// Memory is a list of segments sorted by start address. Each segment is one of:
//   "FREE"  a hole you may allocate from
//   "USED"  taken by the OS or other programs (never touched by alloc or free)
//   a name  a block you allocated ("A", "B", ...)
// Example after "memory 1000", "hole 0 1000", "alloc A 300 first":
//   mem = { {0, 300, "A"}, {300, 700, "FREE"} }
#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Seg {
    long long start;
    long long size;
    string owner;  // "FREE", "USED" (OS / other programs) or a block name
};

vector<Seg> mem;  // always sorted by start, segments touch each other, no gaps

// TODO 1: chooseHole
// Return the index in mem of the FREE segment to use for a request of `size`,
// or -1 if no FREE segment has size >= size.
//   policy "first": the first FREE segment (lowest address) that is big enough.
//   policy "best":  the smallest FREE segment that is big enough.
//   policy "worst": the largest FREE segment.
// Ties (two holes of the same size): pick the LOWEST address (the earlier index).
int chooseHole(long long size, const string& policy) {
    // Your code here.
    return -1;
}

// TODO 2: allocateIn
// Put block `name` of `size` at the START (lowest address) of hole mem[h].
// Return the start address of the new block.
//   Exact fit (hole size == size): the hole simply becomes the block (change owner).
//   Otherwise split: insert {hole.start, size, name} before the hole,
//   then the hole keeps the rest: start += size, size -= size.
long long allocateIn(int h, const string& name, long long size) {
    // Your code here.
    return -1;
}

// TODO 3: freeBlock
// Find the segment owned by `name`. If none, return -1.
// Mark it "FREE", then merge (coalesce) it with a FREE neighbour on the right
// and a FREE neighbour on the left, so two holes never sit next to each other.
// Return the index of the final merged hole.
// Never merge with "USED" segments or other blocks.
int freeBlock(const string& name) {
    // Your code here.
    return -1;
}

// ---- Done for you below: hole setup, stats, input and output ----
static void freeStats(long long& total, long long& largest, int& holes) {
    total = 0; largest = 0; holes = 0;
    for (auto& s : mem)
        if (s.owner == "FREE") { total += s.size; holes++; if (s.size > largest) largest = s.size; }
}

static void addHole(long long start, long long size) {
    for (int i = 0; i < (int)mem.size(); i++) {
        Seg& s = mem[i];
        if (s.owner == "USED" && s.start <= start && start + size <= s.start + s.size) {
            vector<Seg> parts;
            if (start > s.start) parts.push_back({s.start, start - s.start, "USED"});
            parts.push_back({start, size, "FREE"});
            if (start + size < s.start + s.size)
                parts.push_back({start + size, s.start + s.size - start - size, "USED"});
            mem.erase(mem.begin() + i);
            mem.insert(mem.begin() + i, parts.begin(), parts.end());
            return;
        }
    }
}

int main() {
    string cmd;
    while (cin >> cmd) {
        if (cmd == "memory") {
            long long total; cin >> total;
            mem.assign(1, Seg{0, total, "USED"});
        } else if (cmd == "hole") {
            long long st, sz; cin >> st >> sz;
            addHole(st, sz);
        } else if (cmd == "alloc") {
            string name, policy; long long size;
            cin >> name >> size >> policy;
            int h = chooseHole(size, policy);
            if (h == -1) {
                long long t, l; int n; freeStats(t, l, n);
                cout << "alloc " << name << " " << size << " " << policy << ": FAIL (free " << t
                     << ", largest hole " << l << ")\n";
            } else {
                long long at = allocateIn(h, name, size);
                cout << "alloc " << name << " " << size << " " << policy << ": at " << at << "\n";
            }
        } else if (cmd == "free") {
            string name; cin >> name;
            int i = freeBlock(name);
            if (i == -1) cout << "free " << name << ": no such block\n";
            else cout << "free " << name << ": hole " << mem[i].start << "-"
                      << mem[i].start + mem[i].size - 1 << " size " << mem[i].size << "\n";
        } else if (cmd == "print") {
            for (auto& s : mem)
                cout << s.start << "-" << s.start + s.size - 1 << " " << s.owner << " " << s.size << "\n";
            long long t, l; int n; freeStats(t, l, n);
            cout << "free total " << t << ", holes " << n << ", largest " << l << "\n";
        } else {
            cout << "unknown command " << cmd << "\n";
        }
    }
}
