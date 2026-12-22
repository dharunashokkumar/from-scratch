// Reference solution: paging address translator, bits math, EAT
#include <cstdio>
#include <iostream>
#include <string>
#include <vector>
using namespace std;
typedef unsigned long long u64;

u64 pageSize = 4096;
vector<long long> table;  // page -> frame, -1 = not in memory

int log2exact(u64 x) {
    int b = 0;
    while ((1ULL << b) < x) b++;
    return b;
}

struct Result {
    u64 page, offset;
    int status;  // 0 ok, 1 page fault, 2 segfault
    u64 physical;
};

Result translate(u64 addr) {
    Result r{};
    int ob = log2exact(pageSize);
    r.page = addr >> ob;
    r.offset = addr & (pageSize - 1);
    if (r.page >= table.size()) { r.status = 2; return r; }
    if (table[r.page] < 0) { r.status = 1; return r; }
    r.status = 0;
    r.physical = (u64)table[r.page] * pageSize + r.offset;
    return r;
}

void bits(int addressBits, u64 psize, u64 pteBytes) {
    int ob = log2exact(psize);
    int pb = addressBits - ob;
    u64 pages = 1ULL << pb;
    printf("bits %d %llu %llu: offset %d, page number %d, pages %llu, table bytes %llu\n", addressBits,
           psize, pteBytes, ob, pb, pages, pages * pteBytes);
}

double eat(double tlb, double mem, double hit) {
    return hit * (tlb + mem) + (1.0 - hit) * (tlb + 2.0 * mem);
}

// ---- given ----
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
