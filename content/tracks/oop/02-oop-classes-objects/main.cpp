// Lab: Cricket scorecard. Fill in every TODO. main() is ready.
#include <iostream>
#include <string>
using namespace std;

class Player {
    int fours = 0;  // private: main() cannot touch these
    int sixes = 0;

public:
    string name;
    int runs = 0;
    int balls = 0;

    void play(int r);
    int strikeRate();
    int boundaries();
};

// TODO: add r to runs, count one ball, count a four or a six.
void Player::play(int r) {
    (void)r;
    fours += 0;
    sixes += 0;
}

// TODO: runs per 100 balls, rounded down. 0 when balls is 0.
int Player::strikeRate() {
    return 0;
}

// TODO: fours and sixes together.
int Player::boundaries() {
    return 0;
}

// TODO: more runs wins, then fewer balls. When both are equal return a.
Player* better(Player* a, Player* b) {
    (void)b;
    return a;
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
