// Reference solution: CPU scheduling simulator
#include <algorithm>
#include <deque>
#include <iomanip>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Proc {
    int id = 0;
    int arrival = 0;
    int burst = 0;
    int priority = 0;
    int remaining = 0;
    int firstRun = -1;
    int completion = 0;
    int tat = 0, wt = 0, rt = 0;
};

struct Segment {
    int start, end;
    int id;  // -1 = idle
};

void addSegment(vector<Segment>& g, int start, int end, int id) {
    if (end <= start) return;
    if (!g.empty() && g.back().id == id && g.back().end == start) {
        g.back().end = end;
        return;
    }
    g.push_back({start, end, id});
}

bool better(const Proc& a, const Proc& b, const string& algo) {
    int ka = 0, kb = 0;
    if (algo == "fcfs") { ka = a.arrival; kb = b.arrival; }
    else if (algo == "sjf") { ka = a.burst; kb = b.burst; }
    else if (algo == "srtf") { ka = a.remaining; kb = b.remaining; }
    else { ka = a.priority; kb = b.priority; }
    if (ka != kb) return ka < kb;
    if (a.arrival != b.arrival) return a.arrival < b.arrival;
    return a.id < b.id;
}

int nextArrivalAfter(const vector<Proc>& p, int t) {
    int best = -1;
    for (const auto& x : p)
        if (x.remaining > 0 && x.arrival > t && (best == -1 || x.arrival < best)) best = x.arrival;
    return best;
}

void runNonPreemptive(vector<Proc>& p, const string& algo, vector<Segment>& g) {
    int t = 0, done = 0, n = p.size();
    while (done < n) {
        int pick = -1;
        for (int i = 0; i < n; i++) {
            if (p[i].remaining == 0 || p[i].arrival > t) continue;
            if (pick == -1 || better(p[i], p[pick], algo)) pick = i;
        }
        if (pick == -1) {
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

void runPreemptive(vector<Proc>& p, const string& algo, vector<Segment>& g) {
    int t = 0, done = 0, n = p.size();
    while (done < n) {
        int pick = -1;
        for (int i = 0; i < n; i++) {
            if (p[i].remaining == 0 || p[i].arrival > t) continue;
            if (pick == -1 || better(p[i], p[pick], algo)) pick = i;
        }
        if (pick == -1) {
            int na = nextArrivalAfter(p, t);
            addSegment(g, t, na, -1);
            t = na;
            continue;
        }
        Proc& x = p[pick];
        if (x.firstRun < 0) x.firstRun = t;
        addSegment(g, t, t + 1, x.id);
        t += 1;
        x.remaining--;
        if (x.remaining == 0) { x.completion = t; done++; }
    }
}

void runRoundRobin(vector<Proc>& p, int q, vector<Segment>& g) {
    int n = p.size();
    vector<int> order(n);
    for (int i = 0; i < n; i++) order[i] = i;
    sort(order.begin(), order.end(), [&](int a, int b) {
        if (p[a].arrival != p[b].arrival) return p[a].arrival < p[b].arrival;
        return p[a].id < p[b].id;
    });
    deque<int> ready;
    int next = 0, t = 0, done = 0;
    auto admit = [&](int upTo) {
        while (next < n && p[order[next]].arrival <= upTo) ready.push_back(order[next++]);
    };
    admit(0);
    while (done < n) {
        if (ready.empty()) {
            int na = p[order[next]].arrival;
            addSegment(g, t, na, -1);
            t = na;
            admit(t);
            continue;
        }
        int i = ready.front();
        ready.pop_front();
        Proc& x = p[i];
        if (x.firstRun < 0) x.firstRun = t;
        int run = min(q, x.remaining);
        addSegment(g, t, t + run, x.id);
        t += run;
        x.remaining -= run;
        admit(t);  // arrivals during the slice, and at its end, go first
        if (x.remaining > 0) ready.push_back(i);
        else { x.completion = t; done++; }
    }
}

void finishMetrics(vector<Proc>& p) {
    for (auto& x : p) {
        x.tat = x.completion - x.arrival;
        x.wt = x.tat - x.burst;
        x.rt = x.firstRun - x.arrival;
    }
}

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
