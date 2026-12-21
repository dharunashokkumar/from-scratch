// Lab: Banker's algorithm (deadlock avoidance)
// Build: g++ -std=c++20 -O2 -Wall -pthread -o main main.cpp
// Run:   ./main < input.txt
//
// You write 3 TODOs:
//   1. computeNeedAndAvailable   Need = Max - Allocation, Available = Total - sum(Allocation)
//   2. isSafe                    the safety algorithm, lowest-index rule, fills the safe sequence
//   3. request                   the resource-request algorithm (check, pretend, safety, keep or undo)
// Processes are numbered from 0 (P0, P1, ...). Resource types are columns 0..m-1.
#include <iostream>
#include <string>
#include <vector>
using namespace std;

using Vec = vector<int>;
using Mat = vector<Vec>;

struct State {
    int n = 0, m = 0;
    Vec total, available;
    Mat alloc, maxm, need;
};

// TODO 1: computeNeedAndAvailable
// Fill s.need (n rows, m columns): need[i][j] = maxm[i][j] - alloc[i][j].
// Fill s.available (m values): total[j] minus the sum of alloc[i][j] over all i.
void computeNeedAndAvailable(State& s) {
    s.need.assign(s.n, Vec(s.m, 0));
    s.available = s.total;
    // Your code here.
}

// Given: true if a[j] <= b[j] for EVERY j (vectors are compared per resource type).
bool leq(const Vec& a, const Vec& b) {
    for (size_t j = 0; j < a.size(); j++)
        if (a[j] > b[j]) return false;
    return true;
}

// TODO 2: isSafe (the safety algorithm)
//   Work = Available; Finish[i] = false for all i; order = empty.
//   Repeat: find the LOWEST i with !Finish[i] and leq(need[i], Work).
//           If there is none, stop. Else Work += alloc[i] (Pi finishes and returns
//           what it HOLDS), Finish[i] = true, order.push_back(i).
//   Return true if every process finished. `order` must hold the picks in order
//   (for an unsafe state it holds the ones that could finish).
// Restart the scan from P0 after every pick: that is the lowest-index rule.
bool isSafe(const State& s, vector<int>& order) {
    order.clear();
    // Your code here.
    (void)s;
    return false;
}

// TODO 3: request (the resource-request algorithm) for process i asking for req.
// Return exactly one of these strings:
//   "DENIED (exceeds need)"     if req > need[i] in any column (state unchanged)
//   "DENIED (not available)"    else if req > available in any column (state unchanged)
//   then PRETEND to grant: available -= req; alloc[i] += req; need[i] -= req; run isSafe.
//   "GRANTED (safe: P1 P3 P0 P2 P4)"   if safe: keep the new state; list the safe sequence
//   "DENIED (unsafe)"           if not safe: UNDO the three changes first
string request(State& s, int i, const Vec& req) {
    // Your code here.
    (void)s; (void)i; (void)req;
    return "DENIED (not implemented)";
}

// ---- Input and output below are done for you ----
static void printVec(const Vec& v) {
    for (size_t j = 0; j < v.size(); j++) cout << (j ? " " : "") << v[j];
}

int main() {
    State s;
    if (!(cin >> s.n >> s.m)) return 0;
    s.total.resize(s.m);
    for (auto& x : s.total) cin >> x;
    s.alloc.assign(s.n, Vec(s.m));
    s.maxm.assign(s.n, Vec(s.m));
    for (auto& row : s.alloc) for (auto& x : row) cin >> x;
    for (auto& row : s.maxm) for (auto& x : row) cin >> x;
    computeNeedAndAvailable(s);

    string cmd;
    while (cin >> cmd) {
        if (cmd == "need") {
            for (int i = 0; i < s.n; i++) { cout << "need P" << i << " "; printVec(s.need[i]); cout << "\n"; }
        } else if (cmd == "available") {
            cout << "available "; printVec(s.available); cout << "\n";
        } else if (cmd == "safe") {
            vector<int> order;
            if (isSafe(s, order)) {
                cout << "SAFE";
                for (int p : order) cout << " P" << p;
                cout << "\n";
            } else {
                vector<bool> done(s.n, false);
                for (int p : order) done[p] = true;
                cout << "UNSAFE finished:";
                if (order.empty()) cout << " -";
                for (int p : order) cout << " P" << p;
                cout << " stuck:";
                for (int i = 0; i < s.n; i++) if (!done[i]) cout << " P" << i;
                cout << "\n";
            }
        } else if (cmd == "request") {
            int i;
            cin >> i;
            Vec req(s.m);
            for (auto& x : req) cin >> x;
            cout << "request P" << i << " ";
            printVec(req);
            cout << ": " << request(s, i, req) << "\n";
        } else {
            cout << "unknown command " << cmd << "\n";
            return 1;
        }
    }
    return 0;
}
