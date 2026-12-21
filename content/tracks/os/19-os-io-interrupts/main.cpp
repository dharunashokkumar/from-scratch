// Lab: Disk-scheduling simulator (FCFS, SSTF, SCAN, C-SCAN, LOOK, C-LOOK)
// Build: g++ -std=c++20 -O2 -Wall -pthread -o main main.cpp
// Run:   ./main < input.txt
// Each function returns the PATH of the disk head: the starting cylinder first, then every
// cylinder the head stops at, in order (requests, plus the disk ends where SCAN/C-SCAN go).
// main() adds up |path[i] - path[i-1]| to get the total head movement. FCFS is done as an example.
#include <algorithm>
#include <cstdlib>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

// Given: First Come First Served. Serve requests in the order they arrived.
vector<long long> fcfs(long long head, const vector<long long>& q) {
    vector<long long> path{head};
    for (long long r : q) path.push_back(r);
    return path;
}

// TODO 1: SSTF (Shortest Seek Time First)
// Repeat until q is empty: pick the request closest to the current position (smallest |r - pos|).
// Tie (two requests equally close): pick the SMALLER cylinder number.
// Move there (push it on path), remove it from q (erase one copy only).
// Example: head 53, queue 98 183 37 122 14 124 65 67 -> path 53 65 67 37 14 98 122 124 183.
vector<long long> sstf(long long head, vector<long long> q) {
    vector<long long> path{head};
    // Your code here.
    return path;
}

// TODO 2: SCAN (look == false) and LOOK (look == true), the elevator.
//   1. Split q: "ahead" = requests in the direction of travel, including the head's own cylinder
//      (up: r >= head, down: r <= head); "behind" = the rest.
//   2. Serve ahead in travel order (up: ascending, down: descending).
//   3. If behind is not empty, turn around:
//        SCAN: first go to the end of the disk (up: maxCyl, down: 0), unless you are already there.
//        LOOK: turn at the last request, no trip to the end.
//      Then serve behind in the new direction (after going up you come down: descending; and the opposite).
//   4. If behind is empty, stop at the last request (no trip to the end, even for SCAN).
// Example: SCAN, head 53, down, max 199 -> path 53 37 14 0 65 67 98 122 124 183 (total 236).
vector<long long> scan(long long head, long long maxCyl, bool up, vector<long long> q, bool look) {
    vector<long long> path{head};
    // Your code here.
    return path;
}

// TODO 3: C-SCAN (look == false) and C-LOOK (look == true), the circular elevator.
// It serves requests in ONE direction only.
//   1. Split q into ahead and behind exactly as in SCAN.
//   2. Serve ahead in travel order.
//   3. If behind is not empty:
//        C-SCAN: go to the end (up: maxCyl, down: 0) unless already there, then JUMP to the other end
//                (up: 0, down: maxCyl) unless the first behind request is exactly that cylinder.
//        C-LOOK: jump straight to the farthest behind request (no ends).
//      Then serve behind in the SAME direction as before (up: ascending, down: descending).
//   The jump is real head movement here: it is counted in the total (this lab's rule).
// Example: C-SCAN, head 53, up, max 199 -> path 53 65 67 98 122 124 183 199 0 14 37 (total 382).
vector<long long> cscan(long long head, long long maxCyl, bool up, vector<long long> q, bool look) {
    vector<long long> path{head};
    // Your code here.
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
    return 0;
}
