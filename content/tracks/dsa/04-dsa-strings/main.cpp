// Lab: String toolkit
// Fill in the four TODO functions. main() already reads the commands and prints results.
#include <algorithm>
#include <cctype>
#include <iostream>
#include <sstream>
#include <string>
#include <vector>
using namespace std;

// isAnagram: true if b is a rearrangement of a (same letters, same counts).
// a and b contain only lowercase letters 'a'..'z'.
// Different lengths means false.
// Use int cnt[26]: count up for a, count down for b.
// Time O(n), extra space O(1).
bool isAnagram(const string& a, const string& b) {
    // TODO
    return false;
}

// isPalindrome: true if text reads the same both ways after
//   1. ignoring every char that is not a letter or digit (use isalnum), and
//   2. ignoring case (compare tolower of each char).
// Text with no letters or digits at all counts as a palindrome (true).
// Use two indices i and j moving inwards; skip ignored chars.
// Tip: isalnum((unsigned char)c), tolower((unsigned char)c).
// Time O(n), extra space O(1).
bool isPalindrome(const string& text) {
    // TODO
    return false;
}

// compress: run-length encoding. Each run of equal consecutive chars becomes
// the char followed by the run length in decimal: "aaaabbc" -> "a4b2c1",
// "aaaaaaaaaaaa" (12 a's) -> "a12". It is case-sensitive: 'A' and 'a' differ.
// Return the compressed string only if it is STRICTLY shorter than s;
// otherwise return s unchanged ("aaabcc" -> "a3b1c2" has the same length 6, so return "aaabcc").
// s is one word of letters, length >= 1.
// Time O(n). Build the result with += (not s = s + ...).
string compress(const string& s) {
    // TODO
    return "";
}

// reverseWords: reverse the ORDER of the words in line (not the letters).
// Words are separated by one or more spaces; there may be spaces at the start or end.
// Return the words joined by exactly one space, with no space at the start or end.
// "  the sky   is blue " -> "blue is sky the"
// Time O(n).
string reverseWords(const string& line) {
    // TODO: istringstream in(line); read words with >>; then join them backwards
    return "";
}

// ---------------- I/O below: you do not need to change it ----------------
// Commands, one per line:
//   anagram <a> <b>       -> YES or NO
//   palindrome <text...>  -> YES or NO (text is the rest of the line, may contain spaces)
//   compress <s>          -> the result of compress(s)
//   reverse_words <line>  -> the result of reverseWords(rest of the line)
int main() {
    string line;
    while (getline(cin, line)) {
        istringstream in(line);
        string cmd;
        if (!(in >> cmd)) continue;
        // rest = everything after "<cmd> " on this line (may be empty)
        size_t start = line.find(cmd) + cmd.size();
        string rest = start < line.size() ? line.substr(start + 1) : "";
        if (cmd == "anagram") {
            string a, b;
            in >> a >> b;
            cout << (isAnagram(a, b) ? "YES" : "NO") << "\n";
        } else if (cmd == "palindrome") {
            cout << (isPalindrome(rest) ? "YES" : "NO") << "\n";
        } else if (cmd == "compress") {
            string s;
            in >> s;
            cout << compress(s) << "\n";
        } else if (cmd == "reverse_words") {
            cout << reverseWords(rest) << "\n";
        }
    }
    return 0;
}
