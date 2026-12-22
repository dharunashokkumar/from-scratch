// Lab: The marks file
// Complete the four functions. main is ready.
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

// Write one line for each student: name, space, marks.
bool save(const string& file, const vector<Student>& all) {
    ofstream out(file);
    // TODO: check if it is open, then write all students
    return true;
}

// Read all students. A missing file gives an empty list.
vector<Student> load(const string& file) {
    vector<Student> all;
    ifstream in(file);
    // TODO
    return all;
}

// Add one line at the end. The old lines must stay.
void addLine(const string& file, const string& line) {
    // TODO: this erases the old lines
    ofstream out(file);
    out << line << "\n";
}

// How many lines contain the word? -1 if the file cannot be opened.
int countLines(const string& file, const string& word) {
    // TODO
    return 0;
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
