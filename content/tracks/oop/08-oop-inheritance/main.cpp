// Lab: College fee office. Fill in every TODO. main() is ready.
#include <iostream>
#include <string>
using namespace std;

class Student {
    string name;
    int fee;

protected:
    int paid = 0;
    // TODO: total minus paid, but never below 0. The children use it too.
    int rest(int total) const { return total; }

public:
    Student(string n, int f) : name(n), fee(f) {}
    string getName() const { return name; }
    void pay(int x) { paid += x; }
    int total() const { return fee; }
    int owes() const { return rest(total()); }
};

// TODO: store rent and months, and write total() with Student::total().
class HostelStudent : public Student {
public:
    HostelStudent(string n, int f, int rent, int months) : Student(n, f) {
        (void)rent;
        (void)months;
    }
    int total() const { return 0; }
    int owes() const { return rest(total()); }
};

// TODO: store the percent, and write total() with Student::total().
class ScholarStudent : public Student {
public:
    ScholarStudent(string n, int f, int percent) : Student(n, f) { (void)percent; }
    int total() const { return 0; }
    int owes() const { return rest(total()); }
};

void print(const Student& s, int total, int owes) {
    cout << s.getName() << ": total " << total << ", owes " << owes << "\n";
}

int main() {
    int q;
    cin >> q;
    while (q--) {
        string kind, name;
        int fee, paid;
        cin >> kind >> name >> fee >> paid;
        if (kind == "day") {
            Student s(name, fee);
            s.pay(paid);
            print(s, s.total(), s.owes());
        } else if (kind == "hostel") {
            int rent, months;
            cin >> rent >> months;
            HostelStudent s(name, fee, rent, months);
            s.pay(paid);
            print(s, s.total(), s.owes());
        } else {
            int percent;
            cin >> percent;
            ScholarStudent s(name, fee, percent);
            s.pay(paid);
            print(s, s.total(), s.owes());
        }
    }
}
