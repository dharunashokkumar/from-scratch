// Lab: Hostel room log. Fill in every TODO. main() is ready.
#include <iostream>
#include <string>
using namespace std;

class Room {
    string name;
    int days = 0;

public:
    // TODO: no details: name "Guest", 1 day. Print "in Guest 1".
    Room() {}

    // TODO: only a name: 1 day. Print "in <name> 1".
    Room(string n) { (void)n; }

    // TODO: name and days. Print "in <name> <days>".
    Room(string n, int d) { (void)n; (void)d; }

    // TODO: write the destructor. It prints "out <name>".
};

// TODO: for each kind, make one local Room with the right constructor and print "talking".
// kind is "walkin", "name" or "stay".
void visit(string kind, string name, int days) {
    (void)kind; (void)name; (void)days;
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
