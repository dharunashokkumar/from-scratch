#include <iostream>
#include <string>
using namespace std;

int sumOf(const int a[], int n) {
    int sum = 0;
    for (int i = 0; i < n; i++) {
        sum += a[i];
    }
    return sum;
}

int secondLargest(const int a[], int n) {
    int best = -1;
    for (int i = 0; i < n; i++) {
        if (a[i] > best) {
            best = a[i];
        }
    }
    int second = -1;
    for (int i = 0; i < n; i++) {
        if (a[i] != best && a[i] > second) {
            second = a[i];
        }
    }
    return second;
}

void reverseArray(int a[], int n) {
    int left = 0;
    int right = n - 1;
    while (left < right) {
        int temp = a[left];
        a[left] = a[right];
        a[right] = temp;
        left++;
        right--;
    }
}

void rotateLeft(int a[], int n) {
    if (n == 0) {
        return;
    }
    int first = a[0];
    for (int i = 0; i < n - 1; i++) {
        a[i] = a[i + 1];
    }
    a[n - 1] = first;
}

// ---------- main is ready, you do not need to change it ----------
void show(const int a[], int n) {
    for (int i = 0; i < n; i++) {
        cout << a[i] << " ";
    }
    cout << "\n";
}

int main() {
    string command;
    while (cin >> command) {
        int n = 0;
        int a[100] = {};
        cin >> n;
        for (int i = 0; i < n; i++) {
            cin >> a[i];
        }
        if (command == "sum") {
            cout << sumOf(a, n) << "\n";
        }
        if (command == "second") {
            cout << secondLargest(a, n) << "\n";
        }
        if (command == "reverse") {
            reverseArray(a, n);
            show(a, n);
        }
        if (command == "rotate") {
            rotateLeft(a, n);
            show(a, n);
        }
    }
}
