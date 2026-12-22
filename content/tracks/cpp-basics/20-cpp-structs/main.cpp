// Lab: The class register
// Complete the four functions. main is ready.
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

// The average of all marks, or 0 for an empty list.
double average(const vector<Student>& all) {
    // TODO
    return -1;
}

// The student with the highest marks. With equal marks, the first one.
Student best(const vector<Student>& all) {
    Student result = all[0];
    // TODO
    return result;
}

// Change the marks of this student. false if the name is not in the list.
bool setMarks(vector<Student>& all, const string& name, int marks) {
    // TODO: it says true, but the list does not change
    for (Student s : all) {
        if (s.name == name) {
            s.marks = marks;
            return true;
        }
    }
    return false;
}

// Does a come before b? High marks first, then the names from a to z.
bool before(const Student& a, const Student& b) {
    // TODO: this sorts only by name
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
