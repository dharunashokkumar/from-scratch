// Lab: Parking lot. Fill in every TODO. main() is ready.
#include <iostream>
#include <memory>
#include <string>
#include <vector>
using namespace std;

class Vehicle {
    string plate;
    int since;  // minute of arrival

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
    // TODO 1: 10 for each hour.
    int fee(int hours) const override { return hours * 0; }
};

class Car : public Vehicle {
public:
    Car(string p, int t) : Vehicle(p, t) {}
    // TODO 1: 30 for the first hour, 20 for each more.
    int fee(int hours) const override { return hours * 0; }
};

class ParkingLot {
    vector<unique_ptr<Vehicle>> slots;  // nullptr = free
    int income = 0;

public:
    ParkingLot(int n) : slots(n) {}

    // TODO 2: return the slot number (from 1), 0 when full, -1 when the plate is already inside.
    int enter(unique_ptr<Vehicle> v) { return v ? 0 : -1; }

    // TODO 3: return the fee, or -1 when the plate is not inside.
    int leave(const string& plate, int now) { return plate.empty() ? now : -1; }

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
