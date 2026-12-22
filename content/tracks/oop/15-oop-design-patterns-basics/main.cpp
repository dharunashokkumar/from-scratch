// Lab: Live cricket score. Fill in every TODO. main() is ready.
#include <iostream>
#include <memory>
#include <string>
#include <vector>
using namespace std;

class Display {  // the observer interface. Do not change it.
public:
    virtual string name() const = 0;
    virtual void update(int runs, int wickets, int balls) = 0;
    virtual ~Display() {}
};

// TODO 1: "score: R/W". Then write Rate and Alert beside it.
class Score : public Display {
public:
    string name() const override { return "score"; }
    void update(int runs, int, int) override { cout << "score: " << runs << "\n"; }
};

// TODO 2: the factory. "score", "rate" or "alert", nullptr for any other word.
unique_ptr<Display> makeDisplay(const string& kind) {
    if (kind == "score") return make_unique<Score>();
    return nullptr;
}

class Match {  // the subject
    int runs = 0, wickets = 0, balls = 0;
    vector<unique_ptr<Display>> displays;

public:
    void join(unique_ptr<Display> d) { displays.push_back(move(d)); }

    // TODO 3: change runs, wickets and balls, then tell every display.
    void ball(int r, bool out) {
        runs += r;
        if (out) wickets++;
        balls++;
    }

    // TODO 4: remove the first display with this name. false when there is none.
    bool leave(const string& kind) { return kind.empty(); }
};

int main() {
    Match m;
    int q;
    cin >> q;
    while (q--) {
        string cmd, kind;
        cin >> cmd;
        if (cmd == "join") {
            cin >> kind;
            unique_ptr<Display> d = makeDisplay(kind);
            if (d) m.join(move(d));
            else cout << "unknown display: " << kind << "\n";
        } else if (cmd == "leave") {
            cin >> kind;
            if (!m.leave(kind)) cout << "no such display: " << kind << "\n";
        } else if (cmd == "run") {
            int n;
            cin >> n;
            m.ball(n, false);
        } else {
            m.ball(0, true);
        }
    }
}
