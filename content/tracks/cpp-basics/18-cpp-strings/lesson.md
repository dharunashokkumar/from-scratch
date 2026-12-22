---
id: cpp-strings
title: "Strings, work with text"
track: cpp-basics
level: 0
minutes: 30
prerequisites: [cpp-vector]
skills: [string-operations, palindrome, letter-counting]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Names, messages, passwords, addresses: most data in the world is text. In placement tests, strings are the second big topic next to arrays: reverse a string, check a palindrome, count the vowels, compare two words. The good news: a string is almost an array of letters, so you already know half of this lesson.

## Picture
![diagram](diagram.d2)
The text `"Madurai"` is a row of 7 `char` boxes. The first letter has the index 0.

## 💡 Understand it simply

**🏠 Real-life picture**
Think of a string of beads, where each bead has one letter. You can count the beads. You can look at bead number 3, or swap it for another. You can tie a second string to the end. You can cut out a short piece and keep it as a new string. To see if a word reads the same from both sides, you put one finger on the first bead and one on the last, and move them towards the middle.

- `string` = the whole string of beads (text of any length)
- `char` = one bead (a single letter, digit, space or sign)
- `s[i]` = bead number i (the first is 0)
- `s.size()` = the number of beads (spaces count too)
- `+` = tie two strings together (joins texts)
- `substr` = a cut-out piece (you say where to start and how many beads)
- `find` = search for a word or letter (gives back the position)

The tools you need most:

```
FOR s = "placement"       RESULT          MEANING
s.size()                  9               number of characters
s[0]                      p               the first one
s.back()                  t               the last one
s.substr(0, 5)            place           start at 0, take 5
s.substr(5)               ment            from 5 to the end
s.find("cement")          3               position of the first match
s.find("x")               string::npos    a special number: not found
s + "!"                   placement!      joined text
```

**🎬 What the program does, step by step**

Is "level" a palindrome (the same forwards and backwards)?

```
string s = "level";
int left = 0, right = s.size() - 1;
bool same = true;
while (left < right) {
    if (s[left] != s[right]) { same = false; }
    left++;  right--;
}

ROUND     left   right    LETTERS     EQUAL?    same
start     0      4        -           -         true
1         0      4        l and l     yes       true
2         1      3        e and e     yes       true
stop      2      2        2 < 2 is no           true
```

If you start with `right = s.size()`, you compare the first letter with a place behind the word, and every answer is "no".

## Learn

### 1. A string is a row of letters
The square brackets and the loop work as with an array.

```cpp
#include <iostream>
#include <string>
using namespace std;

int main() {
    string word = "chennai";
    cout << word.size() << " letters\n";
    cout << word[0] << " and " << word.back() << "\n";
    word[0] = 'C';
    cout << word << "\n";
    for (char c : word) {
        cout << c << "-";
    }
    cout << "\n";
    return 0;
}
```

Output:

```text
7 letters
c and i
Chennai
C-h-e-n-n-a-i-
```

`word[0]` is a `char`, so you compare it with single quotes: `word[0] == 'C'`. Double quotes would be a text, and the compiler refuses that comparison.

`size()` and `length()` give the same number. Spaces and signs are counted as well: `"a b"` has the size 3.

A string can grow. `word += '!'` or `word.push_back('!')` adds one letter to the end.

### 2. Count what you see
Go through the letters and ask a question about each one. The header `cctype` has ready questions.

```cpp
#include <cctype>
#include <iostream>
#include <string>
using namespace std;

int main() {
    string s = "Room 42, Block B";
    int letters = 0, digits = 0, spaces = 0;
    for (char c : s) {
        if (isalpha(c)) {
            letters++;
        } else if (isdigit(c)) {
            digits++;
        } else if (c == ' ') {
            spaces++;
        }
    }
    cout << letters << " " << digits << " " << spaces << "\n";
    return 0;
}
```

Output:

```text
10 2 3
```

`isalpha` asks "is it a letter?", and `isdigit` asks "is it a digit from 0 to 9?". There are also `isupper` for capital letters and `islower` for small letters.

The comma is none of the three, so nobody counts it. 10 + 2 + 3 is 15, and the text has 16 characters. This little check tells you that nothing was lost by mistake.

### 3. Big letters, small letters
For the computer, `'A'` and `'a'` are different, because they have different numbers: 65 and 97. So "Anu" and "anu" are not equal. Turn both into small letters before you compare.

```cpp
#include <cctype>
#include <iostream>
#include <string>
using namespace std;

int main() {
    string name = "RaVi";
    for (char& c : name) {
        c = tolower(c);
    }
    cout << name << "\n";
    name[0] = toupper(name[0]);
    cout << name << "\n";
    char next = 'c' + 1;
    cout << next << " " << 'f' - 'a' << "\n";
    return 0;
}
```

Output:

```text
ravi
Ravi
d 5
```

Notice the `&` in `char& c`. Without it you change only a copy of each letter, and `name` stays as it was.

The last line uses the numbers behind the letters. `'c' + 1` is the next letter, d. And `'f' - 'a'` is 5: the distance from a to f. So every small letter gets a number from 0 to 25. You will need this trick in a moment.

### 4. Turn a word around
There are three good ways to reverse a string. Know at least the first two.

```cpp
#include <algorithm>
#include <iostream>
#include <string>
using namespace std;

int main() {
    string s = "stop";
    string back = "";
    for (int i = (int)s.size() - 1; i >= 0; i--) {
        back += s[i];
    }
    cout << back << "\n";
    reverse(s.begin(), s.end());
    cout << s << "\n";
    return 0;
}
```

Output:

```text
pots
pots
```

The first way walks from the last letter to the first and builds a new string. The second uses the ready tool from `algorithm`. The third way swaps the outer letters step by step until the middle, exactly as you did with an array.

In an interview, they often say "without the library function". Then write the first or the third way.

A word that is equal to its own reverse is a **palindrome**, such as "madam". You saw a check without a second string in the trace above.

### 5. Cut and search
`substr(start, count)` gives a piece as a new string. `find` gives the position of a text.

```cpp
#include <iostream>
#include <string>
using namespace std;

int main() {
    string mail = "anu@example.com";
    int at = mail.find('@');
    string user = mail.substr(0, at);
    string host = mail.substr(at + 1);
    cout << user << " | " << host << "\n";
    if (mail.find("gmail") == string::npos) {
        cout << "not a gmail address\n";
    }
    return 0;
}
```

Output:

```text
anu | example.com
not a gmail address
```

`@` is at the index 3. So the first 3 letters are the user name, and the rest starts at index 4.

Pay attention: the second number of `substr` is a count and not an end position. For letters 2 to 4 you write `substr(2, 3)`.

`string::npos` means "no position". Always check for it before you use the result, because it is a huge number.

### 6. Words in a sentence
You know `getline` for a full line, and `>>` for a single word. A `stringstream` joins the two ideas: it treats a string like keyboard input.

```cpp
#include <iostream>
#include <sstream>
#include <string>
using namespace std;

int main() {
    string line = "";
    getline(cin, line);
    stringstream words(line);
    string w = "";
    int count = 0;
    string longest = "";
    while (words >> w) {
        count++;
        if (w.size() > longest.size()) {
            longest = w;
        }
    }
    cout << count << " words, longest: " << longest << "\n";
    return 0;
}
```

When you type `the train to Madurai is late`, you get:

```text
6 words, longest: Madurai
```

You need the header `sstream`. `words >> w` takes one word after the other, just like `cin >> w`. At the end of the line it counts as false, and the loop stops.

Counting spaces is a weaker way: two spaces in a row would give one word too many.

### 7. How often does each letter appear?
Now the distance trick pays off. 26 letters need 26 boxes, and `c - 'a'` is the index.

```cpp
#include <iostream>
#include <string>
using namespace std;

int main() {
    string s = "banana";
    int count[26] = {};
    for (char c : s) {
        count[c - 'a']++;
    }
    for (int i = 0; i < 26; i++) {
        if (count[i] > 0) {
            char letter = 'a' + i;
            cout << letter << count[i] << " ";
        }
    }
    cout << "\n";
    return 0;
}
```

Output:

```text
a3 b1 n2
```

This works for small letters only. For a capital B the index would be negative, so call `tolower` first and skip everything that is not a letter.

With this one array you can solve a whole family of questions. Two words are **anagrams** if they use the same letters equally often, such as "listen" and "silent". The first letter that appears only once, the most frequent letter, a missing letter: always the same 26 boxes.

## Do it
Lab: **The text desk**. You write four functions: count the vowels, check a palindrome that ignores capital letters and signs, turn the order of the words around, and check for anagrams.
Edit `main.cpp`, then run the tests. The `main` part is ready and reads full lines.

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- Reverse a string, palindrome and anagram: practise all three without a library function.
- Ask before you start: do capital letters matter? Do spaces count?
- Say the cost: one walk through the text is enough for all three.
- The interview part of this unit has the full answers.
