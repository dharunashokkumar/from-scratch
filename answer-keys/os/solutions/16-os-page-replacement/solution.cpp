// Reference solution: page replacement simulator (FIFO, LRU, OPT, Clock)
#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Frames {
    vector<int> page;      // page in each frame, -1 = empty
    vector<int> loadedAt;  // reference index when the page was loaded (FIFO)
    vector<int> lastUse;   // reference index of the latest use (LRU)
    vector<int> refBit;    // reference bit (Clock)
    int hand = 0;          // clock hand (Clock)
};

int victimFIFO(const Frames& f) {
    int v = 0;
    for (int i = 1; i < (int)f.page.size(); i++)
        if (f.loadedAt[i] < f.loadedAt[v]) v = i;
    return v;
}

int victimLRU(const Frames& f) {
    int v = 0;
    for (int i = 1; i < (int)f.page.size(); i++)
        if (f.lastUse[i] < f.lastUse[v]) v = i;
    return v;
}

int victimOPT(const Frames& f, const vector<int>& refs, int now) {
    int v = -1, best = -1;
    for (int i = 0; i < (int)f.page.size(); i++) {
        int next = (int)refs.size();  // never used again
        for (int k = now + 1; k < (int)refs.size(); k++)
            if (refs[k] == f.page[i]) { next = k; break; }
        if (next > best) { best = next; v = i; }
    }
    return v;
}

int victimClock(Frames& f) {
    int n = (int)f.page.size();
    while (f.refBit[f.hand] == 1) {
        f.refBit[f.hand] = 0;
        f.hand = (f.hand + 1) % n;
    }
    int v = f.hand;
    f.hand = (f.hand + 1) % n;
    return v;
}

// ---- given ----
int main() {
    string algo;
    bool first = true;
    while (cin >> algo) {
        int nf, n;
        cin >> nf >> n;
        vector<int> refs(n);
        for (auto& r : refs) cin >> r;
        Frames f;
        f.page.assign(nf, -1);
        f.loadedAt.assign(nf, -1);
        f.lastUse.assign(nf, -1);
        f.refBit.assign(nf, 0);
        string upper = algo;
        for (auto& c : upper) c = (char)toupper(c);
        if (!first) cout << "\n";
        first = false;
        cout << upper << ", " << nf << " frames\n";
        int faults = 0, hits = 0;
        for (int t = 0; t < n; t++) {
            int p = refs[t], at = -1;
            for (int i = 0; i < nf; i++)
                if (f.page[i] == p) at = i;
            bool hit = at != -1;
            if (hit) {
                hits++;
                f.lastUse[at] = t;
                f.refBit[at] = 1;
            } else {
                faults++;
                int slot = -1;
                for (int i = 0; i < nf; i++)
                    if (f.page[i] == -1) { slot = i; break; }
                if (slot == -1) {
                    if (algo == "fifo") slot = victimFIFO(f);
                    else if (algo == "lru") slot = victimLRU(f);
                    else if (algo == "opt") slot = victimOPT(f, refs, t);
                    else slot = victimClock(f);
                }
                f.page[slot] = p;
                f.loadedAt[slot] = t;
                f.lastUse[slot] = t;
                f.refBit[slot] = 1;
            }
            cout << p << ":";
            for (int i = 0; i < nf; i++) {
                if (f.page[i] == -1) cout << " -";
                else cout << " " << f.page[i] << (algo == "clock" && f.refBit[i] ? "*" : "");
            }
            cout << " " << (hit ? "H" : "F");
            if (algo == "clock") cout << " hand " << f.hand;
            cout << "\n";
        }
        cout << "faults " << faults << ", hits " << hits << "\n";
    }
}
