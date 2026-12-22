// Reference solution: Banker's algorithm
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

void computeNeedAndAvailable(State& s) {
    s.need.assign(s.n, Vec(s.m, 0));
    for (int i = 0; i < s.n; i++)
        for (int j = 0; j < s.m; j++) s.need[i][j] = s.maxm[i][j] - s.alloc[i][j];
    s.available = s.total;
    for (int i = 0; i < s.n; i++)
        for (int j = 0; j < s.m; j++) s.available[j] -= s.alloc[i][j];
}

bool leq(const Vec& a, const Vec& b) {
    for (size_t j = 0; j < a.size(); j++)
        if (a[j] > b[j]) return false;
    return true;
}

bool isSafe(const State& s, vector<int>& order) {
    Vec work = s.available;
    vector<bool> finish(s.n, false);
    order.clear();
    while (true) {
        int pick = -1;
        for (int i = 0; i < s.n; i++)
            if (!finish[i] && leq(s.need[i], work)) { pick = i; break; }
        if (pick == -1) break;
        for (int j = 0; j < s.m; j++) work[j] += s.alloc[pick][j];
        finish[pick] = true;
        order.push_back(pick);
    }
    return (int)order.size() == s.n;
}

string request(State& s, int i, const Vec& req) {
    if (!leq(req, s.need[i])) return "DENIED (exceeds need)";
    if (!leq(req, s.available)) return "DENIED (not available)";
    for (int j = 0; j < s.m; j++) {
        s.available[j] -= req[j];
        s.alloc[i][j] += req[j];
        s.need[i][j] -= req[j];
    }
    vector<int> order;
    if (isSafe(s, order)) {
        string r = "GRANTED (safe:";
        for (int p : order) r += " P" + to_string(p);
        return r + ")";
    }
    for (int j = 0; j < s.m; j++) {
        s.available[j] += req[j];
        s.alloc[i][j] -= req[j];
        s.need[i][j] += req[j];
    }
    return "DENIED (unsafe)";
}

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
