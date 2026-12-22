#include <iostream>
#include <memory>
#include <string>
#include <vector>
using namespace std;

struct Student {
    string name;
    int marks;
};

class Format {
public:
    virtual string head() const = 0;
    virtual string row(const Student& s) const = 0;
    virtual string foot(int count) const = 0;
    virtual ~Format() {}
};

class Plain : public Format {
public:
    string head() const override { return "Marks\n"; }
    string row(const Student& s) const override { return s.name + ": " + to_string(s.marks) + "\n"; }
    string foot(int count) const override { return to_string(count) + " students\n"; }
};

class Csv : public Format {
public:
    string head() const override { return "name,marks\n"; }
    string row(const Student& s) const override { return s.name + "," + to_string(s.marks) + "\n"; }
    string foot(int) const override { return ""; }
};

class Html : public Format {
public:
    string head() const override { return "<table>\n"; }
    string row(const Student& s) const override {
        return "<tr><td>" + s.name + "</td><td>" + to_string(s.marks) + "</td></tr>\n";
    }
    string foot(int) const override { return "</table>\n"; }
};

class Report {
    vector<Student> all;

public:
    void add(const Student& s) { all.push_back(s); }
    void write(const Format& f) const {
        cout << f.head();
        for (const Student& s : all) cout << f.row(s);
        cout << f.foot((int)all.size());
    }
};

unique_ptr<Format> pick(const string& name) {
    if (name == "plain") return make_unique<Plain>();
    if (name == "csv") return make_unique<Csv>();
    if (name == "html") return make_unique<Html>();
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
