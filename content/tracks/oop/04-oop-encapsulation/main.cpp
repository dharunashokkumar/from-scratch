// Lab: Mobile data pack. Fill in every TODO. main() is ready.
#include <iostream>
#include <string>
using namespace std;

class DataPack {
    static const int LIMIT = 10000;  // the most a pack may hold
    int left;                        // private: only the functions below change it

public:
    DataPack(int start) : left(start) {}

    // TODO: refuse mb <= 0 and mb above what is left. Otherwise spend it.
    bool use(int mb) {
        (void)mb;
        return false;
    }

    // TODO: refuse mb <= 0 and anything that goes above LIMIT. Otherwise add it.
    bool topup(int mb) {
        (void)mb;
        return false;
    }

    // TODO: return the MB that are left.
    int getLeft() const { return 0; }

    // TODO: true when less than 100 MB is left.
    bool isLow() const { return false; }
};

int main() {
    int start, q;
    cin >> start >> q;
    DataPack pack(start);
    while (q--) {
        string cmd;
        int x;
        cin >> cmd;
        if (cmd == "show") {
            cout << pack.getLeft() << " MB" << (pack.isLow() ? " low" : "") << "\n";
            continue;
        }
        cin >> x;
        bool ok = cmd == "use" ? pack.use(x) : pack.topup(x);
        cout << (ok ? "ok" : "refused") << "\n";
    }
}
