// Lab: Four small stories
// For every story: input, output, example by hand, steps in words, code, edge cases.
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

void lostCard() {
    int n = 0;
    cin >> n;
    // steps in words:
    //   TODO 1
}

void oneTrade() {
    int n = 0;
    cin >> n;
    // steps in words:
    //   TODO 2
}

void brackets() {
    string text = "";
    cin >> text;
    // steps in words:
    //   TODO 3
}

void vote() {
    int n = 0;
    cin >> n;
    // steps in words:
    //   TODO 4
}

// ---------- main is ready, you do not need to change it ----------
int main() {
    int task = 0;
    cin >> task;
    if (task == 1) {
        lostCard();
    }
    if (task == 2) {
        oneTrade();
    }
    if (task == 3) {
        brackets();
    }
    if (task == 4) {
        vote();
    }
}
