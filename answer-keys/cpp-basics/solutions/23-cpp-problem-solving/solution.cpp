#include <algorithm>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

void lostCard() {
    int n = 0;
    cin >> n;
    long long rest = (long long)n * (n + 1) / 2;
    for (int i = 0; i < n - 1; i++) {
        int card = 0;
        cin >> card;
        rest -= card;
    }
    cout << rest << "\n";
}

void oneTrade() {
    int n = 0;
    cin >> n;
    int cheapest = 0;
    int best = 0;
    for (int i = 0; i < n; i++) {
        int price = 0;
        cin >> price;
        if (i == 0 || price < cheapest) {
            cheapest = price;
        }
        if (price - cheapest > best) {
            best = price - cheapest;
        }
    }
    cout << best << "\n";
}

void brackets() {
    string text = "";
    cin >> text;
    int open = 0;
    bool good = true;
    for (char c : text) {
        if (c == '(') {
            open++;
        } else {
            open--;
        }
        if (open < 0) {
            good = false;
        }
    }
    if (good && open == 0) {
        cout << "yes\n";
    } else {
        cout << "no\n";
    }
}

void vote() {
    int n = 0;
    cin >> n;
    vector<string> names(n);
    for (string& name : names) {
        cin >> name;
    }
    sort(names.begin(), names.end());
    string winner = "";
    int best = 0;
    int row = 0;
    for (int i = 0; i < n; i++) {
        if (i > 0 && names[i] == names[i - 1]) {
            row++;
        } else {
            row = 1;
        }
        if (row > best) {
            best = row;
            winner = names[i];
        }
    }
    cout << winner << " " << best << "\n";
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
