#include <iostream>
#include <string>
using namespace std;

class Order {
    inline static int made = 0;
    inline static int total = 0;
    int number;
    int amount = 0;

public:
    Order() : number(++made) {}

    Order& add(int price) {
        amount += price;
        total += price;
        return *this;
    }

    int getNumber() const { return number; }
    int getAmount() const { return amount; }

    static int orders() { return made; }
    static int sales() { return total; }

    const Order& bigger(const Order& other) const {
        if (other.amount > amount) return other;
        return *this;
    }
};

int main() {
    int q;
    cin >> q;
    Order* best = nullptr;
    while (q--) {
        string cmd;
        cin >> cmd;
        if (cmd == "shop") {
            cout << "orders " << Order::orders() << ", sales " << Order::sales() << "\n";
            continue;
        }
        int a, b, c;
        cin >> a;
        Order o;
        if (cmd == "single") {
            o.add(a);
        } else {
            cin >> b >> c;
            o.add(a).add(b).add(c);
        }
        cout << "order " << o.getNumber() << ": " << o.getAmount() << "\n";
        if (best == nullptr) best = new Order(o);
        else *best = best->bigger(o);
    }
    if (best == nullptr) cout << "no orders\n";
    else cout << "biggest: order " << best->getNumber() << "\n";
    delete best;
}
