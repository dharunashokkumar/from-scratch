// Lab: Fractions. Fill in every TODO. The rest is ready.
#include <iostream>
#include <numeric>
#include <string>
using namespace std;

class Fraction {
    int top;
    int bottom;

public:
    Fraction(int t, int b) : top(t), bottom(b) {  // brings itself to lowest terms
        int g = gcd(top, bottom);                 // greatest common divisor
        top /= g;
        bottom /= g;
    }

    // TODO: return the sum as a new Fraction.
    Fraction operator+(const Fraction& o) const {
        (void)o;
        return *this;
    }

    // TODO: return the product as a new Fraction.
    Fraction operator*(const Fraction& o) const {
        (void)o;
        return *this;
    }

    // TODO: true when both are the same number.
    bool operator==(const Fraction& o) const {
        (void)o;
        return false;
    }

    // TODO: true when this one is smaller. Do not divide.
    bool operator<(const Fraction& o) const {
        (void)o;
        return false;
    }

    // TODO: "top/bottom", or only "top" when bottom is 1.
    friend ostream& operator<<(ostream& out, const Fraction& f) {
        out << f.top;
        return out;
    }
};

int main() {
    int q;
    cin >> q;
    while (q--) {
        int a, b, c, d;
        string op;
        cin >> a >> b >> op >> c >> d;
        Fraction x(a, b), y(c, d);
        cout << x << " " << op << " " << y;
        if (op == "+") cout << " = " << x + y << "\n";
        else if (op == "*") cout << " = " << x * y << "\n";
        else {
            bool yes = op == "==" ? x == y : x < y;
            cout << " is " << (yes ? "true" : "false") << "\n";
        }
    }
}
