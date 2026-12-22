// Reference solution: contiguous memory allocator (first / best / worst fit)
#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Seg {
    long long start;
    long long size;
    string owner;  // "FREE", "USED" (OS / other programs) or a block name
};

vector<Seg> mem;

int chooseHole(long long size, const string& policy) {
    int pick = -1;
    for (int i = 0; i < (int)mem.size(); i++) {
        if (mem[i].owner != "FREE" || mem[i].size < size) continue;
        if (policy == "first") return i;
        if (pick == -1) { pick = i; continue; }
        if (policy == "best" && mem[i].size < mem[pick].size) pick = i;
        if (policy == "worst" && mem[i].size > mem[pick].size) pick = i;
    }
    return pick;
}

long long allocateIn(int h, const string& name, long long size) {
    long long at = mem[h].start;
    if (mem[h].size == size) {
        mem[h].owner = name;
    } else {
        mem[h].start += size;
        mem[h].size -= size;
        mem.insert(mem.begin() + h, Seg{at, size, name});
    }
    return at;
}

int freeBlock(const string& name) {
    int i = -1;
    for (int k = 0; k < (int)mem.size(); k++)
        if (mem[k].owner == name) { i = k; break; }
    if (i == -1) return -1;
    mem[i].owner = "FREE";
    if (i + 1 < (int)mem.size() && mem[i + 1].owner == "FREE") {
        mem[i].size += mem[i + 1].size;
        mem.erase(mem.begin() + i + 1);
    }
    if (i > 0 && mem[i - 1].owner == "FREE") {
        mem[i - 1].size += mem[i].size;
        mem.erase(mem.begin() + i);
        i--;
    }
    return i;
}

// ---- given ----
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
