// Reference solution: disk-scheduling simulator.
#include <algorithm>
#include <cstdlib>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

vector<long long> fcfs(long long head, const vector<long long>& q) {
    vector<long long> path{head};
    for (long long r : q) path.push_back(r);
    return path;
}

vector<long long> sstf(long long head, vector<long long> q) {
    vector<long long> path{head};
    long long pos = head;
    while (!q.empty()) {
        size_t best = 0;
        for (size_t i = 1; i < q.size(); i++) {
            long long d = llabs(q[i] - pos), bd = llabs(q[best] - pos);
            if (d < bd || (d == bd && q[i] < q[best])) best = i;
        }
        pos = q[best];
        path.push_back(pos);
        q.erase(q.begin() + best);
    }
    return path;
}

// SCAN (look = false) or LOOK (look = true).
vector<long long> scan(long long head, long long maxCyl, bool up, vector<long long> q, bool look) {
    vector<long long> path{head};
    vector<long long> ahead, behind;
    for (long long r : q) ((up ? r >= head : r <= head) ? ahead : behind).push_back(r);
    sort(ahead.begin(), ahead.end());
    sort(behind.begin(), behind.end());
    if (!up) reverse(ahead.begin(), ahead.end());      // down: nearest first = biggest first
    if (up) reverse(behind.begin(), behind.end());     // after turning down: biggest first
    for (long long r : ahead) path.push_back(r);
    if (!behind.empty()) {
        long long end = up ? maxCyl : 0;
        if (!look && path.back() != end) path.push_back(end);
        for (long long r : behind) path.push_back(r);
    }
    return path;
}

// C-SCAN (look = false) or C-LOOK (look = true).
vector<long long> cscan(long long head, long long maxCyl, bool up, vector<long long> q, bool look) {
    vector<long long> path{head};
    vector<long long> ahead, behind;
    for (long long r : q) ((up ? r >= head : r <= head) ? ahead : behind).push_back(r);
    sort(ahead.begin(), ahead.end());
    sort(behind.begin(), behind.end());
    if (!up) { reverse(ahead.begin(), ahead.end()); reverse(behind.begin(), behind.end()); }
    for (long long r : ahead) path.push_back(r);
    if (!behind.empty()) {
        if (!look) {
            long long end = up ? maxCyl : 0, other = up ? 0 : maxCyl;
            if (path.back() != end) path.push_back(end);
            if (behind.front() != other) path.push_back(other);
        }
        for (long long r : behind) path.push_back(r);
    }
    return path;
}

int main() {
    string alg, dir;
    long long head, maxCyl;
    int n;
    while (cin >> alg >> head >> maxCyl >> dir >> n) {
        vector<long long> q(n);
        for (auto& x : q) cin >> x;
        bool up = dir == "up";
        vector<long long> path;
        if (alg == "FCFS") path = fcfs(head, q);
        else if (alg == "SSTF") path = sstf(head, q);
        else if (alg == "SCAN") path = scan(head, maxCyl, up, q, false);
        else if (alg == "LOOK") path = scan(head, maxCyl, up, q, true);
        else if (alg == "CSCAN") path = cscan(head, maxCyl, up, q, false);
        else if (alg == "CLOOK") path = cscan(head, maxCyl, up, q, true);
        else { cout << "unknown algorithm " << alg << "\n"; continue; }
        long long total = 0;
        for (size_t i = 1; i < path.size(); i++) total += llabs(path[i] - path[i - 1]);
        cout << alg << " path:";
        for (long long p : path) cout << " " << p;
        cout << "\n" << alg << " total: " << total << "\n";
    }
}
