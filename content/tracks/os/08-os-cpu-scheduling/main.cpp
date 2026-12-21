// Lab: CPU scheduler simulator
// Build: g++ -std=c++20 -O2 -Wall -pthread -o main main.cpp
// Run:   ./main < input.txt
//
// You get: input parsing, output printing, Gantt segment merging, and the
// non-preemptive loop (used by fcfs, sjf, priority).
// You write 4 TODOs:
//   1. finishMetrics   TAT, WT, RT from CT, arrival, burst, first run
//   2. better          the pick rule of each algorithm, with the tie-breaks
//   3. runPreemptive   srtf and priority-p, one millisecond at a time
//   4. runRoundRobin   rr with quantum q and the exact queue rule
// Time is in whole milliseconds. Context switches cost 0.
#include <algorithm>
#include <deque>
#include <iomanip>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Proc {
    int id = 0;         // the number after P (P3 -> 3)
    int arrival = 0;    // AT
    int burst = 0;      // BT
    int priority = 0;   // lower number = higher priority
    int remaining = 0;  // burst still to run; 0 = finished
    int firstRun = -1;  // time it first got the CPU (-1 = not yet)
    int completion = 0; // CT
    int tat = 0, wt = 0, rt = 0;
};

struct Segment {
    int start, end;
    int id;  // -1 = idle
};

// Given: append a Gantt segment [start, end). Merges with the previous segment
// when it is the same process (or idle) and touches it, so P1 0-1 + P1 1-2 = P1 0-2.
void addSegment(vector<Segment>& g, int start, int end, int id) {
    if (end <= start) return;
    if (!g.empty() && g.back().id == id && g.back().end == start) {
        g.back().end = end;
        return;
    }
    g.push_back({start, end, id});
}

// Given: earliest arrival time strictly after t among unfinished processes (-1 if none).
int nextArrivalAfter(const vector<Proc>& p, int t) {
    int best = -1;
    for (const auto& x : p)
        if (x.remaining > 0 && x.arrival > t && (best == -1 || x.arrival < best)) best = x.arrival;
    return best;
}

// TODO 1: finishMetrics
// For every process: tat = completion - arrival; wt = tat - burst; rt = firstRun - arrival.
void finishMetrics(vector<Proc>& p) {
    // Your code here.
    (void)p;
}

// TODO 2: better
// Return true if process a should be picked before process b under algo.
// The key that is compared first:
//   fcfs                arrival   (smaller first)
//   sjf                 burst     (smaller first)
//   srtf                remaining (smaller first)
//   priority/priority-p priority  (smaller number first)
// If the keys are equal: earlier arrival wins; if that is equal too: smaller id wins.
// (So a running process is never preempted by a tie: it arrived earlier.)
// The starter version below only knows fcfs.
bool better(const Proc& a, const Proc& b, const string& algo) {
    (void)algo;
    if (a.arrival != b.arrival) return a.arrival < b.arrival;
    return a.id < b.id;
}

// Given: non-preemptive scheduling (fcfs, sjf, priority).
// Loop until all processes are done:
//   pick the best arrived, unfinished process; if none has arrived, the CPU is idle
//   until the next arrival; else run the picked one to completion.
void runNonPreemptive(vector<Proc>& p, const string& algo, vector<Segment>& g) {
    int t = 0, done = 0, n = p.size();
    while (done < n) {
        int pick = -1;
        for (int i = 0; i < n; i++) {
            if (p[i].remaining == 0 || p[i].arrival > t) continue;
            if (pick == -1 || better(p[i], p[pick], algo)) pick = i;
        }
        if (pick == -1) {  // nobody has arrived yet: idle gap
            int na = nextArrivalAfter(p, t);
            addSegment(g, t, na, -1);
            t = na;
            continue;
        }
        Proc& x = p[pick];
        if (x.firstRun < 0) x.firstRun = t;
        addSegment(g, t, t + x.burst, x.id);
        t += x.burst;
        x.remaining = 0;
        x.completion = t;
        done++;
    }
}

// TODO 3: runPreemptive (srtf, priority-p)
// Same shape as runNonPreemptive, but run the picked process for ONE millisecond
// only, then pick again (a new arrival may now be better):
//   - pick the best arrived, unfinished process with better(); none -> idle gap
//   - set firstRun if it is the first time; addSegment(g, t, t + 1, id); t += 1;
//     remaining -= 1; if remaining == 0: completion = t, done++.
void runPreemptive(vector<Proc>& p, const string& algo, vector<Segment>& g) {
    // Your code here.
    (void)p; (void)algo; (void)g;
}

// TODO 4: runRoundRobin
// Ready queue = FIFO (std::deque<int> of indexes into p).
//   1. Put processes into the queue in order of arrival (ties: smaller id first).
//      At t = 0 admit everyone with arrival <= 0.
//   2. If the queue is empty: CPU idle until the next arrival, admit, continue.
//   3. Pop the front. Run it for min(q, remaining) ms (set firstRun, addSegment).
//   4. After the slice ends at time t, FIRST admit every process with arrival <= t
//      (they arrived during the slice or exactly at its end), THEN push the
//      preempted process to the back if it still has work. If it finished,
//      set its completion.
void runRoundRobin(vector<Proc>& p, int q, vector<Segment>& g) {
    // Your code here.
    (void)p; (void)q; (void)g;
}

// ---- Input and output below are done for you ----
int main() {
    string algo;
    while (cin >> algo) {
        int q = 0;
        if (algo == "rr") cin >> q;
        int n;
        cin >> n;
        vector<Proc> p(n);
        for (auto& x : p) {
            cin >> x.id >> x.arrival >> x.burst >> x.priority;
            x.remaining = x.burst;
        }
        vector<Segment> g;
        if (algo == "fcfs" || algo == "sjf" || algo == "priority") runNonPreemptive(p, algo, g);
        else if (algo == "srtf" || algo == "priority-p") runPreemptive(p, algo, g);
        else if (algo == "rr") runRoundRobin(p, q, g);
        else { cout << "unknown algorithm " << algo << "\n"; return 1; }
        finishMetrics(p);

        cout << "algo " << algo;
        if (algo == "rr") cout << " q=" << q;
        cout << "\ngantt";
        for (const auto& s : g)
            cout << " " << s.start << "-" << s.end << ":" << (s.id < 0 ? string("idle") : "P" + to_string(s.id));
        cout << "\n";
        sort(p.begin(), p.end(), [](const Proc& a, const Proc& b) { return a.id < b.id; });
        long long st = 0, sw = 0, sr = 0;
        for (const auto& x : p) {
            cout << "P" << x.id << " ct=" << x.completion << " tat=" << x.tat << " wt=" << x.wt
                 << " rt=" << x.rt << "\n";
            st += x.tat; sw += x.wt; sr += x.rt;
        }
        cout << fixed << setprecision(2) << "avg tat=" << (double)st / n << " wt=" << (double)sw / n
             << " rt=" << (double)sr / n << "\n";
        cout.unsetf(ios::fixed);
    }
    return 0;
}
