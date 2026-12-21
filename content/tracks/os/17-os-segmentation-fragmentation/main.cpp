// Lab: Segment-table translator + buddy allocator simulator
// Build: g++ -std=c++20 -O2 -Wall -pthread -o main main.cpp
// Run:   ./main < input.txt
// Three TODOs: translate(), buddyAlloc(), buddyFree(). Everything else is done for you.
#include <iostream>
#include <map>
#include <set>
#include <string>
using namespace std;

// ---------------------------------------------------------------------------
// Part 1: segmentation. The segment table maps segment number -> (base, limit).
// ---------------------------------------------------------------------------
struct Segment { long long base, limit; };
map<long long, Segment> segTable;   // filled by "segment" lines

// TODO 1: translate
// Turn a logical address (s, offset) into a physical address, exactly like the MMU:
//   1. Look up segment s in segTable.
//      Not there  -> return "(s,offset) -> TRAP: segment s not in table"
//   2. Limit check: valid offsets are 0 .. limit-1.
//      offset >= limit -> return "(s,offset) -> TRAP: offset <offset> >= limit <limit>"
//   3. Otherwise return "(s,offset) -> <base + offset>"
// Example: segment 2 has base 4300, limit 400.
//   translate(2, 53)  -> "(2,53) -> 4353"
//   translate(2, 400) -> "(2,400) -> TRAP: offset 400 >= limit 400"
// Tip: to_string(x) turns a number into a string.
string translate(long long s, long long offset) {
    // Your code here.
    return "";
}

// ---------------------------------------------------------------------------
// Part 2: buddy allocator. Sizes and addresses are plain numbers (think KB).
// ---------------------------------------------------------------------------
long long total = 0, minBlock = 0;              // set by "buddy <total> <min>"
map<long long, set<long long>> freeList;        // block size -> free block start addresses (sorted)
struct Used { long long addr, size, requested; };
map<string, Used> used;                         // allocation name -> its block

// Given: start a fresh allocator with one free block of size `total` at address 0.
void buddyInit(long long t, long long m) {
    total = t; minBlock = m;
    freeList.clear(); used.clear();
    for (long long s = m; s <= t; s *= 2) freeList[s];   // make an empty list for every size
    freeList[t].insert(0);
}

// TODO 2: buddyAlloc
//   1. b = the smallest power of two that is >= size and >= minBlock (start at minBlock, double).
//   2. k = the SMALLEST block size >= b whose free list is not empty (k <= total).
//      None -> return "alloc <name> <size> -> FAIL (needs <b>)"
//   3. Take the LOWEST address in freeList[k] (a set is sorted: *freeList[k].begin()) and erase it.
//   4. While k > b: split. k = k / 2; the RIGHT half (addr + k) goes into freeList[k];
//      you keep the LEFT half (addr stays the same).
//   5. Record used[name] = {addr, b, size} and
//      return "alloc <name> <size> -> block <addr> size <b>"
// Example (buddy 64 4): alloc A 5 -> b = 8. Only 64 is free: split 64 -> 32+32, 32 -> 16+16,
//   16 -> 8+8. A gets "block 0 size 8"; free lists now 8:{8} 16:{16} 32:{32}.
string buddyAlloc(const string& name, long long size) {
    // Your code here.
    return "alloc " + name + " " + to_string(size) + " -> FAIL (not written yet)";
}

// TODO 3: buddyFree
//   1. name not in used -> return "free <name> -> FAIL (not allocated)"
//   2. Take addr and size from used[name], erase the entry.
//   3. Merge loop, while size < total:
//        buddy = addr ^ size        (XOR flips the one bit that tells left and right twin apart)
//        if buddy is NOT in freeList[size] -> stop.
//        else erase buddy from freeList[size], addr = min(addr, buddy), size = size * 2.
//   4. Insert addr into freeList[size] and
//      return "free <name> -> free block <addr> size <size>"
// Example: block 8 size 8 is freed while block 0 size 8 is free -> buddy of 8 is 0,
//   merge into block 0 size 16, then check block 16 size 16, and so on.
string buddyFree(const string& name) {
    // Your code here.
    return "free " + name + " -> FAIL (not written yet)";
}

// Given: print every free list (smallest size first) and the internal fragmentation.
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
    return 0;
}
