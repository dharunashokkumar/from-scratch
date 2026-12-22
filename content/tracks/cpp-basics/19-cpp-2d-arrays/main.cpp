// Lab: The matrix
// Complete the four functions. main is ready.
// Matrix is a short name for a vector of vectors.
#include <iostream>
#include <string>
#include <vector>
using namespace std;

using Matrix = vector<vector<int>>;

// The sum of both diagonals. A box that is on both counts once.
int diagonalSum(const Matrix& a) {
    int n = a.size();
    int sum = 0;
    for (int i = 0; i < n; i++) {
        sum += a[i][i];
        // TODO: the other diagonal is missing
    }
    return sum;
}

// Box by box: a + b. Both have the same size.
Matrix addMatrices(const Matrix& a, const Matrix& b) {
    Matrix result = a;
    // TODO
    return result;
}

// Row of a times column of b.
Matrix multiply(const Matrix& a, const Matrix& b) {
    int rows = a.size();
    int cols = b[0].size();
    Matrix result(rows, vector<int>(cols, 0));
    // TODO
    return result;
}

// Turn the square matrix by 90 degrees to the right.
Matrix rotateRight(const Matrix& a) {
    Matrix result = a;
    // TODO
    return result;
}

// ---------- main is ready, you do not need to change it ----------
Matrix readMatrix() {
    int rows = 0, cols = 0;
    cin >> rows >> cols;
    Matrix a(rows, vector<int>(cols, 0));
    for (vector<int>& row : a) {
        for (int& x : row) {
            cin >> x;
        }
    }
    return a;
}

void show(const Matrix& a) {
    for (const vector<int>& row : a) {
        for (int x : row) {
            cout << x << " ";
        }
        cout << "\n";
    }
}

int main() {
    string command;
    while (cin >> command) {
        Matrix a = readMatrix();
        if (command == "diagonal") {
            cout << diagonalSum(a) << "\n";
        }
        if (command == "add") {
            Matrix b = readMatrix();
            show(addMatrices(a, b));
        }
        if (command == "multiply") {
            Matrix b = readMatrix();
            show(multiply(a, b));
        }
        if (command == "rotate") {
            show(rotateRight(a));
        }
    }
}
