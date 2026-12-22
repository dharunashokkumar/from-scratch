#include <algorithm>
#include <iomanip>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Student {
    string name = "";
    int marks = 0;
};

double average(const vector<Student>& all) {
    if (all.empty()) {
        return 0;
    }
    double sum = 0;
    for (const Student& s : all) {
        sum += s.marks;
    }
    return sum / all.size();
}

Student best(const vector<Student>& all) {
    Student result = all[0];
    for (const Student& s : all) {
        if (s.marks > result.marks) {
            result = s;
        }
    }
    return result;
}

bool setMarks(vector<Student>& all, const string& name, int marks) {
    for (Student& s : all) {
        if (s.name == name) {
            s.marks = marks;
            return true;
        }
    }
    return false;
}

bool before(const Student& a, const Student& b) {
    if (a.marks != b.marks) {
        return a.marks > b.marks;
    }
    return a.name < b.name;
}

// ---------- main is ready, you do not need to change it ----------
int main() {
    vector<Student> all;
    string command;
    cout << fixed << setprecision(2);
    while (cin >> command) {
        if (command == "add") {
            Student s;
            cin >> s.name >> s.marks;
            all.push_back(s);
        }
        if (command == "average") {
            cout << average(all) << "\n";
        }
        if (command == "best") {
            Student s = best(all);
            cout << s.name << " " << s.marks << "\n";
        }
        if (command == "set") {
            string name;
            int marks = 0;
            cin >> name >> marks;
            if (setMarks(all, name, marks)) {
                cout << "changed\n";
            } else {
                cout << "not found\n";
            }
        }
        if (command == "list") {
            vector<Student> sorted = all;
            sort(sorted.begin(), sorted.end(), before);
            for (const Student& s : sorted) {
                cout << s.name << " " << s.marks << "\n";
            }
        }
    }
}
