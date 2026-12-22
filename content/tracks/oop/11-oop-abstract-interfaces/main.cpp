// Lab: Three ways to pay. Fill in every TODO. main() is ready.
#include <iostream>
#include <string>
using namespace std;

// TODO 1: turn this into an interface: both functions pure virtual.
class Payment {
public:
    virtual string name() const { return "?"; }
    virtual int pay(int amount) { return amount; }  // the amount taken, or -1
    virtual ~Payment() {}
};

// TODO 2: only multiples of 5.
class Cash : public Payment {
};

// TODO 2: a fee of 2 percent on top, rounded down.
class Card : public Payment {
};

// TODO 2: at most 5000.
class Upi : public Payment {
};

// TODO 3: refuse amounts below 1, otherwise ask p. Return what was taken, 0 when refused.
int checkout(Payment& p, int amount) {
    (void)amount;
    cout << p.name() << ": refused\n";
    return 0;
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
