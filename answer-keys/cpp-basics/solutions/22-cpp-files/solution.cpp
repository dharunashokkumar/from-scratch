#include <cstdio>
#include <fstream>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Student {
    string name = "";
    int marks = 0;
};

bool save(const string& file, const vector<Student>& all) {
    ofstream out(file);
    if (!out) {
        return false;
    }
    for (const Student& s : all) {
        out << s.name << " " << s.marks << "\n";
    }
    return true;
}

vector<Student> load(const string& file) {
    vector<Student> all;
    ifstream in(file);
    Student s;
    while (in >> s.name >> s.marks) {
        all.push_back(s);
    }
    return all;
}

void addLine(const string& file, const string& line) {
    ofstream out(file, ios::app);
    out << line << "\n";
}

int countLines(const string& file, const string& word) {
    ifstream in(file);
    if (!in) {
        return -1;
    }
    int count = 0;
    string line = "";
    while (getline(in, line)) {
        if (line.find(word) != string::npos) {
            count++;
        }
    }
    return count;
}

// ---------- main is ready, you do not need to change it ----------
int main() {
    const string marksFile = "lab_marks.txt";
    const string logFile = "lab_log.txt";
    // start clean: delete the files of the last run
    remove(marksFile.c_str());
    remove(logFile.c_str());

    string command;
    while (cin >> command) {
        if (command == "save") {
            int n = 0;
            cin >> n;
            vector<Student> all(n);
            for (Student& s : all) {
                cin >> s.name >> s.marks;
            }
            if (save(marksFile, all)) {
                cout << "saved\n";
            } else {
                cout << "cannot write\n";
            }
        }
        if (command == "load") {
            vector<Student> all = load(marksFile);
            for (const Student& s : all) {
                cout << s.name << " " << s.marks << "\n";
            }
            cout << all.size() << " students\n";
        }
        if (command == "log") {
            string text;
            getline(cin >> ws, text);
            addLine(logFile, text);
        }
        if (command == "count") {
            string word;
            cin >> word;
            cout << countLines(logFile, word) << "\n";
        }
    }
    remove(marksFile.c_str());
    remove(logFile.c_str());
}
