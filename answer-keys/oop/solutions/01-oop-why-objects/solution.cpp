#include <iostream>
#include <string>
using namespace std;

struct Wallet {
    string owner;
    int balance = 0;

    void add(int amount) { balance += amount; }

    bool buy(int price) {
        if (balance < price) return false;
        balance -= price;
        return true;
    }

    void print() { cout << owner << " has " << balance << "\n"; }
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
