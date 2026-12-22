#include <iostream>
#include <string>
using namespace std;

class Payment {
public:
    virtual string name() const = 0;
    virtual int pay(int amount) = 0;
    virtual ~Payment() {}
};

class Cash : public Payment {
public:
    string name() const override { return "cash"; }
    int pay(int amount) override { return amount % 5 == 0 ? amount : -1; }
};

class Card : public Payment {
public:
    string name() const override { return "card"; }
    int pay(int amount) override { return amount + amount * 2 / 100; }
};

class Upi : public Payment {
public:
    string name() const override { return "upi"; }
    int pay(int amount) override { return amount > 5000 ? -1 : amount; }
};

int checkout(Payment& p, int amount) {
    int taken = amount < 1 ? -1 : p.pay(amount);
    if (taken < 0) {
        cout << p.name() << ": refused\n";
        return 0;
    }
    cout << p.name() << ": paid " << taken << "\n";
    return taken;
}

int main() {
    Cash cash;
    Card card;
    Upi upi;
    int q, sum = 0;
    cin >> q;
    while (q--) {
        string way;
        int amount;
        cin >> way >> amount;
        Payment* p = &cash;
        if (way == "card") p = &card;
        if (way == "upi") p = &upi;
        sum += checkout(*p, amount);
    }
    cout << "money in: " << sum << "\n";
}
