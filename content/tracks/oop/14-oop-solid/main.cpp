// Lab: Marks in three formats. Fill in every TODO. main() is ready.
#include <iostream>
#include <memory>
#include <string>
#include <vector>
using namespace std;

struct Student {
    string name;
    int marks;
};

class Format {  // the promise. Do not change it.
public:
    virtual string head() const = 0;
    virtual string row(const Student& s) const = 0;
    virtual string foot(int count) const = 0;
    virtual ~Format() {}
};

// TODO 1: finish Plain, then write Csv and Html beside it.
class Plain : public Format {
public:
    string head() const override { return "Marks\n"; }
    string row(const Student& s) const override { return s.name + "\n"; }
    string foot(int count) const override { return count < 0 ? "?" : ""; }
};

class Report {
    vector<Student> all;

public:
    void add(const Student& s) { all.push_back(s); }

    // TODO 2: head, one row for each student, foot.
    void write(const Format& f) const { cout << f.head(); }
};

// TODO 3: the format with this name, or nullptr.
unique_ptr<Format> pick(const string& name) {
    if (name == "plain") return make_unique<Plain>();
    return nullptr;
}

int main() {
    Report r;
    int n, q;
    cin >> n;
    while (n--) {
        Student s;
        cin >> s.name >> s.marks;
        r.add(s);
    }
    cin >> q;
    while (q--) {
        string name;
        cin >> name;
        unique_ptr<Format> f = pick(name);
        if (f == nullptr) cout << "unknown format: " << name << "\n";
        else r.write(*f);
    }
}
