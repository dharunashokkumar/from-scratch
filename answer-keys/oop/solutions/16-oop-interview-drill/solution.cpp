#include <iostream>
#include <memory>
#include <string>
#include <vector>
using namespace std;

class Vehicle {
    string plate;
    int since;

public:
    Vehicle(string p, int t) : plate(p), since(t) {}
    virtual ~Vehicle() {}
    const string& getPlate() const { return plate; }
    int getSince() const { return since; }
    virtual int fee(int hours) const = 0;
};

class Bike : public Vehicle {
public:
    Bike(string p, int t) : Vehicle(p, t) {}
    int fee(int hours) const override { return 10 * hours; }
};

class Car : public Vehicle {
public:
    Car(string p, int t) : Vehicle(p, t) {}
    int fee(int hours) const override { return 30 + 20 * (hours - 1); }
};

class ParkingLot {
    vector<unique_ptr<Vehicle>> slots;
    int income = 0;

    int find(const string& plate) const {
        for (size_t i = 0; i < slots.size(); i++)
            if (slots[i] && slots[i]->getPlate() == plate) return (int)i;
        return -1;
    }

public:
    ParkingLot(int n) : slots(n) {}

    int enter(unique_ptr<Vehicle> v) {
        if (find(v->getPlate()) >= 0) return -1;
        for (size_t i = 0; i < slots.size(); i++) {
            if (!slots[i]) {
                slots[i] = move(v);
                return (int)i + 1;
            }
        }
        return 0;
    }

    int leave(const string& plate, int now) {
        int i = find(plate);
        if (i < 0) return -1;
        int hours = (now - slots[i]->getSince() + 59) / 60;
        if (hours < 1) hours = 1;
        int fee = slots[i]->fee(hours);
        income += fee;
        slots[i] = nullptr;
        return fee;
    }

    int freeSlots() const {
        int n = 0;
        for (const auto& s : slots) n += s == nullptr;
        return n;
    }
    int getIncome() const { return income; }
};

int main() {
    int n, q;
    cin >> n >> q;
    ParkingLot lot(n);
    while (q--) {
        string cmd, kind, plate;
        int t;
        cin >> cmd;
        if (cmd == "in") {
            cin >> kind >> plate >> t;
            unique_ptr<Vehicle> v;
            if (kind == "bike") v = make_unique<Bike>(plate, t);
            else v = make_unique<Car>(plate, t);
            int slot = lot.enter(move(v));
            if (slot == -1) cout << "already inside\n";
            else if (slot == 0) cout << "full\n";
            else cout << "slot " << slot << "\n";
        } else if (cmd == "out") {
            cin >> plate >> t;
            int fee = lot.leave(plate, t);
            if (fee < 0) cout << "not found\n";
            else cout << "pay " << fee << "\n";
        } else {
            cout << "free " << lot.freeSlots() << ", income " << lot.getIncome() << "\n";
        }
    }
}
