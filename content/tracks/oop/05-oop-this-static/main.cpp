// Lab: Coffee counter. Fill in every TODO. main() is ready.
#include <iostream>
#include <string>
using namespace std;

class Order {
    inline static int made = 0;   // one counter for the whole shop
    inline static int total = 0;  // money of the whole shop
    int number;
    int amount = 0;

public:
    // TODO: raise made and give this order its number.
    Order() : number(0) {}

    // TODO: raise amount and total, then return this order.
    // Something is missing in the return type too.
    Order add(int price) {
        (void)price;
        return *this;
    }

    int getNumber() const { return number; }
    int getAmount() const { return amount; }

    // TODO: the number of orders made so far.
    static int orders() { return 0; }

    // TODO: the money of all orders together.
    static int sales() { return total; }

    // TODO: the order with the larger amount. Equal: this one.
    const Order& bigger(const Order& other) const { return other; }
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
