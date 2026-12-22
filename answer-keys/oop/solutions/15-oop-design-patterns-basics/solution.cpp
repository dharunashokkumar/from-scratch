#include <iostream>
#include <memory>
#include <string>
#include <vector>
using namespace std;

class Display {
public:
    virtual string name() const = 0;
    virtual void update(int runs, int wickets, int balls) = 0;
    virtual ~Display() {}
};

class Score : public Display {
public:
    string name() const override { return "score"; }
    void update(int runs, int wickets, int) override {
        cout << "score: " << runs << "/" << wickets << "\n";
    }
};

class Rate : public Display {
public:
    string name() const override { return "rate"; }
    void update(int runs, int, int balls) override { cout << "rate: " << runs * 6 / balls << "\n"; }
};

class Alert : public Display {
    int last = 0;

public:
    string name() const override { return "alert"; }
    void update(int, int wickets, int) override {
        if (wickets > last) cout << "alert: wicket!\n";
        last = wickets;
    }
};

unique_ptr<Display> makeDisplay(const string& kind) {
    if (kind == "score") return make_unique<Score>();
    if (kind == "rate") return make_unique<Rate>();
    if (kind == "alert") return make_unique<Alert>();
    return nullptr;
}

class Match {
    int runs = 0, wickets = 0, balls = 0;
    vector<unique_ptr<Display>> displays;

public:
    void join(unique_ptr<Display> d) { displays.push_back(move(d)); }

    void ball(int r, bool out) {
        runs += r;
        if (out) wickets++;
        balls++;
        for (auto& d : displays) d->update(runs, wickets, balls);
    }

    bool leave(const string& kind) {
        for (size_t i = 0; i < displays.size(); i++) {
            if (displays[i]->name() == kind) {
                displays.erase(displays.begin() + i);
                return true;
            }
        }
        return false;
    }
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
