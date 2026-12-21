// Lab: paging address translator, page table size math, effective access time
// Build: g++ -std=c++20 -O2 -Wall -pthread -o main main.cpp
// Run:   ./main < input.txt
#include <cstdio>
#include <iostream>
#include <string>
#include <vector>
using namespace std;
typedef unsigned long long u64;

u64 pageSize = 4096;       // set by "pagesize"; always a power of two
vector<long long> table;   // set by "table": table[page] = frame number, or -1 = not in memory

// Given: number of bits b with 2^b == x (x is a power of two). log2exact(4096) == 12.
int log2exact(u64 x) {
    int b = 0;
    while ((1ULL << b) < x) b++;
    return b;
}

struct Result {
    u64 page, offset;
    int status;    // 0 = ok, 1 = page fault, 2 = segfault
    u64 physical;  // only meaningful when status == 0
};

// TODO 1: translate
// Split the logical address into page number and offset, then look up the table.
//   page   = addr / pageSize   (same as addr >> log2exact(pageSize))
//   offset = addr % pageSize   (same as addr & (pageSize - 1))
//   page >= table.size()  -> status 2 (SEGFAULT: outside the process)
//   table[page] == -1     -> status 1 (PAGE FAULT: valid page, not in RAM)
//   otherwise             -> status 0, physical = frame * pageSize + offset
// Always fill page and offset, even for faults (the output prints them).
Result translate(u64 addr) {
    Result r{};
    // Your code here.
    return r;
}

// TODO 2: bits
// For an address of addressBits bits, page size psize bytes and page table entries
// of pteBytes bytes, print ONE line exactly like this (32-bit, 4 KB pages, 4-byte entries):
//   bits 32 4096 4: offset 12, page number 20, pages 1048576, table bytes 4194304
// offset bits = log2(psize); page number bits = addressBits - offset bits;
// pages = 2^(page number bits); table bytes = pages * pteBytes.
// Use 1ULL << n for powers of two and printf with %llu for u64 values.
void bits(int addressBits, u64 psize, u64 pteBytes) {
    // Your code here.
}

// TODO 3: eat
// Effective access time with a TLB (one-level page table), all times in ns:
//   TLB hit  (probability hit):     tlb + mem          (TLB gives the frame, then 1 memory access)
//   TLB miss (probability 1 - hit): tlb + mem + mem    (read the page table entry, then the data)
//   EAT = hit * (tlb + mem) + (1 - hit) * (tlb + 2 * mem)
// Example: eat(20, 100, 0.80) = 0.8 * 120 + 0.2 * 220 = 140. main prints it with 2 decimals.
double eat(double tlb, double mem, double hit) {
    // Your code here.
    return 0.0;
}

// ---- Done for you below: input parsing and output ----
static u64 parseAddr(const string& s) {
    if (s.size() > 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X')) return stoull(s.substr(2), nullptr, 16);
    return stoull(s, nullptr, 10);
}

int main() {
    string cmd;
    while (cin >> cmd) {
        if (cmd == "pagesize") {
            cin >> pageSize;
        } else if (cmd == "table") {
            int n; cin >> n;
            table.assign(n, -1);
            for (auto& f : table) cin >> f;
        } else if (cmd == "translate") {
            string s; cin >> s;
            u64 a = parseAddr(s);
            Result r = translate(a);
            printf("%llu (0x%llx): page %llu offset %llu -> ", a, a, r.page, r.offset);
            if (r.status == 2) printf("SEGFAULT (table has %zu pages)\n", table.size());
            else if (r.status == 1) printf("PAGE FAULT (page not in memory)\n");
            else printf("frame %lld -> physical %llu (0x%llx)\n", table[r.page], r.physical, r.physical);
        } else if (cmd == "bits") {
            int ab; u64 ps, pte; cin >> ab >> ps >> pte;
            bits(ab, ps, pte);
        } else if (cmd == "eat") {
            double t, m, h; cin >> t >> m >> h;
            printf("EAT %.2f ns\n", eat(t, m, h));
        } else {
            printf("unknown command %s\n", cmd.c_str());
        }
    }
}
