#include <iostream>
#include <string>
using namespace std;

class Student {
    string name;
    int fee;

protected:
    int paid = 0;
    int rest(int total) const { return paid >= total ? 0 : total - paid; }

public:
    Student(string n, int f) : name(n), fee(f) {}
    string getName() const { return name; }
    void pay(int x) { paid += x; }
    int total() const { return fee; }
    int owes() const { return rest(total()); }
};

class HostelStudent : public Student {
    int rent, months;

public:
    HostelStudent(string n, int f, int r, int m) : Student(n, f), rent(r), months(m) {}
    int total() const { return Student::total() + rent * months; }
    int owes() const { return rest(total()); }
};

class ScholarStudent : public Student {
    int percent;

public:
    ScholarStudent(string n, int f, int p) : Student(n, f), percent(p) {}
    int total() const { return Student::total() * (100 - percent) / 100; }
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
