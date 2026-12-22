// Lab: Canteen wallet. Fill in every TODO. main() is ready.
#include <iostream>
#include <string>
using namespace std;

struct Wallet {
    string owner;
    int balance = 0;

    // TODO: put amount rupees into the wallet.
    void add(int amount) {
        (void)amount;  // remove this line when you use amount
    }

    // TODO: if balance is enough, take price away and return true.
    // Otherwise change nothing and return false.
    bool buy(int price) {
        (void)price;
        return false;
    }

    // TODO: print "<owner> has <balance>" and a new line.
    void print() {
    }
};

int main() {
    Wallet w;
    int q;
    cin >> w.owner >> q;
    while (q--) {
        string cmd;
        int x;
        cin >> cmd;
        if (cmd == "add") {
            cin >> x;
            w.add(x);
        } else if (cmd == "buy") {
            cin >> x;
            cout << (w.buy(x) ? "ok" : "not enough") << "\n";
        } else if (cmd == "show") {
            w.print();
        }
    }
}
