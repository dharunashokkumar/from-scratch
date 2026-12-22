#include <iostream>
#include <string>
using namespace std;

class Room {
    string name;
    int days = 0;

public:
    Room() : Room("Guest", 1) {}
    Room(string n) : Room(n, 1) {}
    Room(string n, int d) : name(n), days(d) { cout << "in " << name << " " << days << "\n"; }
    ~Room() { cout << "out " << name << "\n"; }
};

void visit(string kind, string name, int days) {
    if (kind == "walkin") {
        Room r;
        cout << "talking\n";
    } else if (kind == "name") {
        Room r(name);
        cout << "talking\n";
    } else {
        Room r(name, days);
        cout << "talking\n";
    }
}

int main() {
    Room warden("Warden", 365);
    int q;
    cin >> q;
    while (q--) {
        string kind, name;
        int days = 0;
        cin >> kind;
        if (kind != "walkin") cin >> name;
        if (kind == "stay") cin >> days;
        visit(kind, name, days);
    }
}
