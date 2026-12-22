#include <cctype>
#include <iostream>
#include <sstream>
#include <string>
using namespace std;

int countVowels(const string& s) {
    int count = 0;
    for (char c : s) {
        char k = tolower(c);
        if (k == 'a' || k == 'e' || k == 'i' || k == 'o' || k == 'u') {
            count++;
        }
    }
    return count;
}

bool isPalindrome(const string& s) {
    string clean = "";
    for (char c : s) {
        if (isalpha(c) || isdigit(c)) {
            clean += tolower(c);
        }
    }
    int left = 0;
    int right = (int)clean.size() - 1;
    while (left < right) {
        if (clean[left] != clean[right]) {
            return false;
        }
        left++;
        right--;
    }
    return true;
}

string reverseWords(const string& s) {
    stringstream words(s);
    string w = "";
    string result = "";
    while (words >> w) {
        if (result.empty()) {
            result = w;
        } else {
            result = w + " " + result;
        }
    }
    return result;
}

bool areAnagrams(const string& a, const string& b) {
    int count[26] = {};
    for (char c : a) {
        count[tolower(c) - 'a']++;
    }
    for (char c : b) {
        count[tolower(c) - 'a']--;
    }
    for (int i = 0; i < 26; i++) {
        if (count[i] != 0) {
            return false;
        }
    }
    return true;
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
