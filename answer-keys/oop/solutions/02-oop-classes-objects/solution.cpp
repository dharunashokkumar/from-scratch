#include <iostream>
#include <string>
using namespace std;

class Player {
    int fours = 0;
    int sixes = 0;

public:
    string name;
    int runs = 0;
    int balls = 0;

    void play(int r);
    int strikeRate();
    int boundaries();
};

void Player::play(int r) {
    runs += r;
    balls++;
    if (r == 4) fours++;
    if (r == 6) sixes++;
}

int Player::strikeRate() {
    if (balls == 0) return 0;
    return runs * 100 / balls;
}

int Player::boundaries() { return fours + sixes; }

Player* better(Player* a, Player* b) {
    if (a->runs != b->runs) return a->runs > b->runs ? a : b;
    return b->balls < a->balls ? b : a;
}

void show(Player* p) {
    cout << p->name << ": " << p->runs << " off " << p->balls << ", SR " << p->strikeRate()
         << ", boundaries " << p->boundaries() << "\n";
}

int main() {
    Player a, b;
    int q;
    cin >> a.name >> b.name >> q;
    while (q--) {
        string who;
        int r;
        cin >> who >> r;
        if (who == a.name) a.play(r);
        else b.play(r);
    }
    show(&a);
    show(&b);
    cout << "Best: " << better(&a, &b)->name << "\n";
}
