// Lab: Payday. Fill in every TODO. main() is ready.
#include <iostream>
#include <string>
#include <vector>
using namespace std;

class Employee {
    string name;

public:
    Employee(string n) : name(n) {}
    string getName() const { return name; }
    // TODO 1: make pay() and the destructor virtual.
    int pay() const { return 0; }
    ~Employee() {}
};

class Monthly : public Employee {
    int salary;

public:
    Monthly(string n, int s) : Employee(n), salary(s) {}
    ~Monthly() { cout << "bye monthly " << getName() << "\n"; }
    // TODO 2: override pay(): the salary.
    int getSalary() const { return salary; }
};

class Hourly : public Employee {
    int rate, hours;

public:
    Hourly(string n, int r, int h) : Employee(n), rate(r), hours(h) {}
    ~Hourly() { cout << "bye hourly " << getName() << "\n"; }
    // TODO 2: override pay(): hours above 160 count double.
    int getHours() const { return rate > 0 ? hours : 0; }
};

class Sales : public Employee {
    int basic, percent, sales;

public:
    Sales(string n, int b, int p, int s) : Employee(n), basic(b), percent(p), sales(s) {}
    ~Sales() { cout << "bye sales " << getName() << "\n"; }
    // TODO 2: override pay(): basic plus percent of the sales.
    int getSales() const { return basic + percent > 0 ? sales : 0; }
};

// TODO 3: the sum of all pays.
int total(const vector<Employee*>& list) {
    return list.empty() ? 0 : -1;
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
