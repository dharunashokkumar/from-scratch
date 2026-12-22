// Lab: Student and teacher in one. Fill in every TODO. main() is ready.
#include <iostream>
#include <string>
using namespace std;

class Person {
protected:
    string name;

public:
    Person(string n) : name(n) { cout << "Person " << name << "\n"; }
};

// TODO 1: Student and Teacher must share one Person.
class Student : public Person {
protected:
    int marks;

public:
    Student(string n, int m) : Person(n), marks(m) { cout << "Student " << marks << "\n"; }
    void studentOffice() const { cout << "student office: " << name << "\n"; }
};

class Teacher : public Person {
protected:
    int salary;

public:
    Teacher(string n, int s) : Person(n), salary(s) { cout << "Teacher " << salary << "\n"; }
    void teacherOffice() const { cout << "teacher office: " << name << "\n"; }
};

class Assistant : public Student, public Teacher {
public:
    // TODO 2: build the shared Person here too.
    Assistant(string n, int m, int s) : Student(n, m), Teacher(n, s) { cout << "Assistant\n"; }

    // TODO 3: change the name.
    void rename(string n) { (void)n; }

    // TODO 3: print "name marks salary".
    void card() const { cout << marks << " " << salary << "\n"; }
};

int main() {
    string name;
    int marks, salary, q;
    cin >> name >> marks >> salary >> q;
    Assistant a(name, marks, salary);
    while (q--) {
        string cmd;
        cin >> cmd;
        if (cmd == "rename") {
            cin >> name;
            a.rename(name);
        } else if (cmd == "student") {
            a.studentOffice();
        } else if (cmd == "teacher") {
            a.teacherOffice();
        } else {
            a.card();
        }
    }
}
