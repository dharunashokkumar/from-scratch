// Lab: Pointer warm-up (implement it yourself with raw pointers)
// Fill in the four TODO functions. main() already reads the commands and prints results.
#include <iostream>
#include <sstream>
#include <string>
#include <vector>
using namespace std;

// swapByPointer: swap the two ints that a and b point to.
// After the call, *a holds the old *b and *b holds the old *a.
// Time O(1), extra space O(1). a and b may point to equal values.
void swapByPointer(int* a, int* b) {
    int tmp = *a;
    *a = *b;
    *b = tmp;
}

// sumWithPointer: return the sum of arr[0..n-1].
// Rule for this drill: do NOT use arr[i]. Walk a pointer from arr to arr + n.
// Return long long because the sum of many ints can be larger than an int.
// n == 0 means an empty array: return 0 and never dereference arr.
// Time O(n), extra space O(1).
long long sumWithPointer(const int* arr, int n) {
    long long total = 0;
    for (const int* p = arr; p != arr + n; ++p) total += *p;
    return total;
}

// reverseInPlace: reverse arr[0..n-1] in place with two pointers.
// left starts at the first element, right at the last; swap, then move them inwards.
// n == 0 and n == 1 must work (nothing to do).
// Time O(n), extra space O(1).
void reverseInPlace(int* arr, int n) {
    if (n <= 1) return;
    int* left = arr;
    int* right = arr + n - 1;
    while (left < right) {
        int tmp = *left;
        *left = *right;
        *right = tmp;
        ++left;
        --right;
    }
}

// makeCopyOnHeap: allocate a NEW heap array with new int[n], copy arr into it,
// and return the pointer. The caller (main) owns it and calls delete[].
// The copy must be independent: changing arr later must not change the copy.
// If n == 0, return nullptr.
// Time O(n), extra space O(n).
int* makeCopyOnHeap(const int* arr, int n) {
    if (n == 0) return nullptr;
    int* out = new int[n];
    for (int i = 0; i < n; i++) *(out + i) = *(arr + i);
    return out;
}

// ---------------- I/O below: you do not need to change it ----------------
// Commands, one per line:
//   swap a b            -> prints "a' b'" after swapByPointer(&a, &b)
//   sum n v1 .. vn      -> prints the sum
//   reverse n v1 .. vn  -> prints the reversed values, or (empty) when n = 0
//   copy n v1 .. vn     -> copies to the heap, then main sets the original
//                          first value to 999 and prints the copy, or (empty)

static void printArray(const int* arr, int n) {
    if (n == 0 || arr == nullptr) { cout << "(empty)\n"; return; }
    for (int i = 0; i < n; i++) cout << (i ? " " : "") << arr[i];
    cout << "\n";
}

int main() {
    string line;
    while (getline(cin, line)) {
        istringstream in(line);
        string cmd;
        if (!(in >> cmd)) continue;
        if (cmd == "swap") {
            int a, b;
            in >> a >> b;
            swapByPointer(&a, &b);
            cout << a << " " << b << "\n";
            continue;
        }
        int n = 0;
        in >> n;
        vector<int> v(n);
        for (int i = 0; i < n; i++) in >> v[i];
        int* base = v.data();
        if (cmd == "sum") {
            cout << sumWithPointer(base, n) << "\n";
        } else if (cmd == "reverse") {
            reverseInPlace(base, n);
            printArray(base, n);
        } else if (cmd == "copy") {
            int* copy = makeCopyOnHeap(base, n);
            if (n > 0) v[0] = 999;          // change the original after copying
            printArray(copy, n);
            delete[] copy;                  // main owns the heap block
        }
    }
    return 0;
}
