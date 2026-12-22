#include <iostream>
#include <string>
using namespace std;

class DataPack {
    static const int LIMIT = 10000;
    int left;

public:
    DataPack(int start) : left(start) {}

    bool use(int mb) {
        if (mb <= 0 || mb > left) return false;
        left -= mb;
        return true;
    }

    bool topup(int mb) {
        if (mb <= 0 || left + mb > LIMIT) return false;
        left += mb;
        return true;
    }

    int getLeft() const { return left; }
    bool isLow() const { return left < 100; }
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
