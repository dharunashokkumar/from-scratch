#include <iostream>
#include <string>
#include <vector>
using namespace std;

class Employee {
    string name;

public:
    Employee(string n) : name(n) {}
    string getName() const { return name; }
    virtual int pay() const { return 0; }
    virtual ~Employee() {}
};

class Monthly : public Employee {
    int salary;

public:
    Monthly(string n, int s) : Employee(n), salary(s) {}
    ~Monthly() override { cout << "bye monthly " << getName() << "\n"; }
    int pay() const override { return salary; }
};

class Hourly : public Employee {
    int rate, hours;

public:
    Hourly(string n, int r, int h) : Employee(n), rate(r), hours(h) {}
    ~Hourly() override { cout << "bye hourly " << getName() << "\n"; }
    int pay() const override {
        int extra = hours > 160 ? hours - 160 : 0;
        return rate * (hours + extra);
    }
};

class Sales : public Employee {
    int basic, percent, sales;

public:
    Sales(string n, int b, int p, int s) : Employee(n), basic(b), percent(p), sales(s) {}
    ~Sales() override { cout << "bye sales " << getName() << "\n"; }
    int pay() const override { return basic + sales * percent / 100; }
};

int total(const vector<Employee*>& list) {
    int sum = 0;
    for (const Employee* e : list) sum += e->pay();
    return sum;
}

int main() {
    int q;
    cin >> q;
    vector<Employee*> list;
    while (q--) {
        string kind, name;
        int a, b, c;
        cin >> kind >> name >> a;
        if (kind == "monthly") {
            list.push_back(new Monthly(name, a));
        } else if (kind == "hourly") {
            cin >> b;
            list.push_back(new Hourly(name, a, b));
        } else {
            cin >> b >> c;
            list.push_back(new Sales(name, a, b, c));
        }
    }
    for (Employee* e : list) cout << e->getName() << " gets " << e->pay() << "\n";
    cout << "total " << total(list) << "\n";
    for (Employee* e : list) delete e;
}
