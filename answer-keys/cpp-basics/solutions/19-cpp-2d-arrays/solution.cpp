#include <iostream>
#include <string>
#include <vector>
using namespace std;

using Matrix = vector<vector<int>>;

int diagonalSum(const Matrix& a) {
    int n = a.size();
    int sum = 0;
    for (int i = 0; i < n; i++) {
        sum += a[i][i];
        int other = n - 1 - i;
        if (other != i) {
            sum += a[i][other];
        }
    }
    return sum;
}

Matrix addMatrices(const Matrix& a, const Matrix& b) {
    Matrix result = a;
    int rows = a.size();
    int cols = a[0].size();
    for (int r = 0; r < rows; r++) {
        for (int c = 0; c < cols; c++) {
            result[r][c] += b[r][c];
        }
    }
    return result;
}

Matrix multiply(const Matrix& a, const Matrix& b) {
    int rows = a.size();
    int cols = b[0].size();
    int middle = b.size();
    Matrix result(rows, vector<int>(cols, 0));
    for (int r = 0; r < rows; r++) {
        for (int c = 0; c < cols; c++) {
            for (int k = 0; k < middle; k++) {
                result[r][c] += a[r][k] * b[k][c];
            }
        }
    }
    return result;
}

Matrix rotateRight(const Matrix& a) {
    Matrix result = a;
    int n = a.size();
    for (int r = 0; r < n; r++) {
        for (int c = 0; c < n; c++) {
            result[c][n - 1 - r] = a[r][c];
        }
    }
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
