// Lab: The text desk
// Complete the four functions. main is ready.
#include <cctype>
#include <iostream>
#include <sstream>
#include <string>
using namespace std;

// How many vowels (a e i o u, big or small) are in s?
int countVowels(const string& s) {
    int count = 0;
    // TODO: this counts only the small a
    for (char c : s) {
        if (c == 'a') {
            count++;
        }
    }
    return count;
}

// The same forwards and backwards? Ignore capital letters, spaces and signs.
bool isPalindrome(const string& s) {
    // TODO
    return s.empty();
}

// "I like tea" becomes "tea like I".
string reverseWords(const string& s) {
    // TODO
    return s;
}

// Same letters, equally often? Ignore capital letters.
bool areAnagrams(const string& a, const string& b) {
    // TODO: this checks only the length
    return a.size() == b.size();
}

// ---------- main is ready, you do not need to change it ----------
void yesNo(bool answer) {
    if (answer) {
        cout << "yes\n";
    } else {
        cout << "no\n";
    }
}

int main() {
    string command;
    while (cin >> command) {
        string text;
        if (command == "anagram") {
            string other;
            cin >> text >> other;
            yesNo(areAnagrams(text, other));
        } else {
            getline(cin, text);
            if (command == "vowels") {
                cout << countVowels(text) << "\n";
            }
            if (command == "palindrome") {
                yesNo(isPalindrome(text));
            }
            if (command == "words") {
                cout << reverseWords(text) << "\n";
            }
        }
    }
}
