#include <iostream>
#include <numeric>
#include <string>
using namespace std;

class Fraction {
    int top;
    int bottom;

public:
    Fraction(int t, int b) : top(t), bottom(b) {
        int g = gcd(top, bottom);
        top /= g;
        bottom /= g;
    }

    Fraction operator+(const Fraction& o) const {
        return Fraction(top * o.bottom + o.top * bottom, bottom * o.bottom);
    }

    Fraction operator*(const Fraction& o) const {
        return Fraction(top * o.top, bottom * o.bottom);
    }

    bool operator==(const Fraction& o) const { return top == o.top && bottom == o.bottom; }

    bool operator<(const Fraction& o) const { return top * o.bottom < o.top * bottom; }

    friend ostream& operator<<(ostream& out, const Fraction& f) {
        out << f.top;
        if (f.bottom != 1) out << "/" << f.bottom;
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
