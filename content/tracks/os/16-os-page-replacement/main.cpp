// Lab: page replacement simulator (FIFO, LRU, OPT, Clock / second chance)
// Build: g++ -std=c++20 -O2 -Wall -pthread -o main main.cpp
// Run:   ./main < input.txt
//
// main() does the bookkeeping for you:
//   - on a HIT it sets lastUse[i] = t and refBit[i] = 1 (hand does not move)
//   - on a FAULT with an empty frame it fills the LOWEST empty frame index
//   - on a FAULT with no empty frame it calls your victim function, then puts the
//     new page in that frame with loadedAt = lastUse = t and refBit = 1
// You only decide WHICH frame index to replace. All frames are full when you are called.
#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Frames {
    vector<int> page;      // page in each frame, -1 = empty
    vector<int> loadedAt;  // reference index (time) when the page was loaded   (FIFO)
    vector<int> lastUse;   // reference index (time) of the latest use           (LRU)
    vector<int> refBit;    // reference bit, 1 = used since the hand last passed (Clock)
    int hand = 0;          // clock hand: the frame index the clock looks at next (Clock)
};

// TODO 1: victimFIFO
// Replace the page that has been in memory the longest: the smallest loadedAt.
// Hits do not change loadedAt, so a busy page is still thrown out (that is FIFO's weakness).
int victimFIFO(const Frames& f) {
    // Your code here.
    return 0;
}

// TODO 2: victimLRU
// Replace the page that was used least recently: the smallest lastUse.
int victimLRU(const Frames& f) {
    // Your code here.
    return 0;
}

// TODO 3: victimOPT
// Optimal (Belady): replace the page whose NEXT use in refs (after position now)
// is farthest in the future. A page never used again counts as "infinitely far".
// Tie rule (several pages never used again): pick the LOWEST frame index.
// Hint: give "never used" the value refs.size(), and only replace your pick when a
// later frame's next use is STRICTLY farther.
int victimOPT(const Frames& f, const vector<int>& refs, int now) {
    // Your code here.
    return 0;
}

// TODO 4: victimClock (second chance)
// Look at frame f.hand:
//   refBit == 1 -> give it a second chance: set refBit = 0, move hand = (hand + 1) % n, look again
//   refBit == 0 -> this is the victim
// After choosing the victim, move the hand one step past it: hand = (victim + 1) % n.
// The function changes f (bits and hand), so f is not const here.
int victimClock(Frames& f) {
    // Your code here.
    return 0;
}

// ---- Done for you below: the simulation loop, empty frames, hits, output ----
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
