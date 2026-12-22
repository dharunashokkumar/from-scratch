---
id: dsa-strings
title: Strings
track: dsa
level: 0
minutes: 30
prerequisites: [dsa-arrays]
skills: [string-basics, frequency-count, palindrome, string-building]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Backend and DevOps work is full of text: log lines, HTTP headers, config files, command output. Parsing and comparing them fast matters when you process millions of lines. In OAs, anagram, palindrome and "compress the string" questions appear constantly, and they all reduce to array tricks on characters.

## Picture
![diagram](diagram.d2)
Top: the string "level" is just 5 chars in a row, with indices and their ASCII numbers. Bottom: a `cnt[26]` array where slot `c - 'a'` counts how many times letter c appears.

## 💡 Understand it simply

**🏠 Real-life picture**
A string is a row of letter tiles on a rack, like in a word game. Each tile sits in a numbered slot (0, 1, 2, ...), and every tile has a small number printed on its back: its ASCII code ('a' is 97, 'b' is 98, ..., 'A' is 65, '0' is 48). To check whether two words use the same letters, you do what election volunteers do with ballot slips: keep a tally sheet with 26 boxes, one per letter, put a stroke in a box for each tile of the first word, then rub out a stroke for each tile of the second word. To check a palindrome, two friends start at the two ends of the rack and walk towards each other, comparing tiles, and they simply step over sticker tiles like commas and spaces.

- string = the row of letter tiles
- `char` = one tile; its value is the number on the back (ASCII code)
- `s[i]` = the tile in slot i (jump straight to it, O(1))
- `s.size()` = how many tiles are on the rack
- `c - 'a'` = which tally box the tile goes to ('a' -> 0, 'd' -> 3, 'z' -> 25)
- `int cnt[26]` = the tally sheet with 26 boxes
- `cnt[c - 'a']++` = put a stroke in that letter's box
- `--cnt[c - 'a']` = rub out a stroke; a box below 0 means word b has an extra letter
- anagram = two racks with exactly the same tally
- `i` and `j` = the two friends walking in from the left end and the right end
- `isalnum` = "is this a real letter or digit tile?" (otherwise it is a sticker to step over)
- `tolower` = treat 'A' and 'a' as the same tile
- `s += t` = add tiles to the end of your rack
- `s = s + t` = build a brand new rack, copy every old tile onto it, then add t
- `substr(pos, len)` = photocopy part of the rack (costs one step per tile copied)

String operations and their cost:

```
OPERATION             PLAIN MEANING                              COST
s[i], s.size()        tile in slot i / count of tiles            O(1)
s.push_back(c)        add one tile at the end                    amortized O(1)
s += t                add t's tiles at the end                   amortized O(len(t))
s = s + t             new rack, copy all of s, then t            O(len(s) + len(t)) every time
s.substr(pos, len)    copy len tiles into a new string           O(len)
a == b, a < b         compare tile by tile until a difference    O(min length)
s.find(t)             try t at every starting slot               O(n * m) worst case
reverse(s)            swap tiles from both ends inwards          O(n)
cnt[c - 'a']++        one stroke on the tally sheet              O(1), sheet is O(26) = O(1) space
```

**🎬 What the program does, step by step**

Trace 1: `isAnagram("listen", "silent")` with a tally sheet (only non-zero boxes are shown).

```
first check: both words have 6 tiles, so go on (different lengths would be NO at once)
then: one stroke in the box for every tile of a, then rub out one stroke for every tile of b
a box that would drop below 0 -> stop, the answer is NO

STEP            TILE   BOX (c - 'a')   TALLY SHEET AFTER
count up a      l      11              {l:1}
                i      8               {i:1, l:1}
                s      18              {i:1, l:1, s:1}
                t      19              {i:1, l:1, s:1, t:1}
                e      4               {e:1, i:1, l:1, s:1, t:1}
                n      13              {e:1, i:1, l:1, n:1, s:1, t:1}
count down b    s      18              {e:1, i:1, l:1, n:1, t:1}
                i      8               {e:1, l:1, n:1, t:1}
                l      11              {e:1, n:1, t:1}
                e      4               {n:1, t:1}
                n      13              {t:1}
                t      19              {}            no box went below 0
no tiles left in b -> loop stops, return true (YES)
```

The same idea on `isAnagram("aab", "abb")`:

```
count up a      a, a, b                {a:2, b:1}
count down b    a                      {a:1, b:1}
                b                      {a:1}
                b                      {a:1, b:-1}   below 0 -> return false at once (NO)
```

Trace 2: `isPalindrome("No 'x' in Nixon")`. Slots: 0 N, 1 o, 2 space, 3 ', 4 x, 5 ', 6 space, 7 i, 8 n, 9 space, 10 N, 11 i, 12 x, 13 o, 14 n.

```
start: i = 0, j = 14 (the last slot). While i < j, exactly one of these happens:
    tile i is not a letter or digit   -> skip it, i moves right
    tile j is not a letter or digit   -> skip it, j moves left
    the two tiles differ (lowercase)  -> stop, the answer is NO
    they match                        -> both friends step inwards

ROUND   i   t[i]    j   t[j]   ACTION
1       0   N       14  n      n == n, match -> i = 1, j = 13
2       1   o       13  o      o == o, match -> i = 2, j = 12
3       2   space   12  x      not a letter -> skip, i = 3
4       3   '       12  x      not a letter -> skip, i = 4
5       4   x       12  x      x == x, match -> i = 5, j = 11
6       5   '       11  i      not a letter -> skip, i = 6
7       6   space   11  i      not a letter -> skip, i = 7
8       7   i       11  i      i == i, match -> i = 8, j = 10
9       8   n       10  N      n == n (after tolower), match -> i = 9, j = 9
10      9           9          i < j is false -> loop stops, return true (YES)
```

On "Race a car" the friends match r/r, a/a, c/c, skip the space at slot 6, then compare 'e' (slot 3) with 'a' (slot 5): mismatch, NO.

What if you call `cnt[c - 'a']++` on an uppercase 'L'? 'L' - 'a' is 76 - 97 = -21, so you write outside the tally sheet: undefined behaviour, often a silent wrong answer.
What if you forget `tolower`? "No 'x' in Nixon" fails in round 1 because 'N' (78) is not 'n' (110).
What if you build the answer with `s = s + c` in a loop over 10^5 chars? Each round copies the whole string so far, about 5 * 10^9 char copies in total, instead of 10^5 with `s += c`.

## Learn
Strings look new, but every trick in this lesson is an array trick on characters. We build it up step by step.

### 1. A string is a row of small numbers
`std::string s = "level";` stores 5 characters contiguously on the heap (short strings may live inside the object itself, called the small string optimisation), plus a size. `s[i]` is O(1), `s.size()` is O(1). Indices go from 0 to `s.size() - 1`, exactly like a vector.

Each `char` is one byte holding a number. In ASCII, 'a'..'z' are 97..122, 'A'..'Z' are 65..90, '0'..'9' are 48..57. Letters of one case are consecutive, so subtraction gives positions:

```cpp
char c = 'd';
int idx = c - 'a';         // 3
char up = c - 'a' + 'A';   // 'D' (or use toupper)
int digit = '7' - '0';     // 7
```

The `<cctype>` helpers: `isalpha` (letter?), `isdigit` (digit?), `isalnum` (letter or digit?), `isspace`, `tolower`, `toupper`. Cast to `unsigned char` before calling them: `isalnum((unsigned char)c)`. A plain `char` can be negative for non-ASCII bytes, and passing a negative value is undefined behaviour.

### 2. Frequency arrays (counting letters)
Problem: how many times does each letter appear?

1. **Naive way.** For each of the 26 letters, scan the whole string: 26 * n steps. Fine, but clumsy. For "any character" counting you might reach for a map.
2. **Better idea.** One array of 26 counters. Each char tells you its own box: `c - 'a'`.

```cpp
int cnt[26] = {0};                  // all boxes start at 0
for (char c : s) cnt[c - 'a']++;    // only for lowercase 'a'..'z'
```

Cost: O(n) time, O(1) extra space (26 is a constant, it does not grow with n). For any byte use `int cnt[256]` indexed by `(unsigned char)c`.

### 3. Anagram check
Two words are **anagrams** if one is a rearrangement of the other: the same letters with the same counts ("listen" and "silent").

1. **Naive way.** Sort both strings and compare: O(n log n).
2. **Better idea.** Different lengths: not anagrams. Otherwise count up for a, count down for b. If any box goes below 0, b has a letter a does not have enough of.

3. **Why no final check?** The lengths are equal, so if no box ever went below 0, every box must end at exactly 0.

You write `isAnagram` in the lab. Here is the same tally sheet on a neighbour problem: can you cut the letters of `note` out of a newspaper headline?

```cpp
bool canCutOut(const std::string& headline, const std::string& note) {
    int cnt[26] = {0};
    for (char c : headline) cnt[c - 'a']++;      // letters we have
    for (char c : note) {
        cnt[c - 'a']--;                          // use one up
        if (cnt[c - 'a'] < 0) return false;      // needed one more than we have
    }
    return true;                                 // left-over letters are fine here
}
```

`canCutOut("newspaper", "paper")` is true. `canCutOut("paper", "newspaper")` is false: there is no 'n' to cut out. Think about what an anagram needs on top of this: no letter may be left over.

4. **Cost.** O(n) time, O(1) extra space.

### 4. Palindromes with two indices
A **palindrome** reads the same both ways ("level"). Put `i` at the start and `j` at the end and move them inwards.

1. If `t[i]` is not a letter or digit, skip it: `i++`.
2. Else if `t[j]` is not a letter or digit, skip it: `j--`.
3. Else compare `tolower` of both. Different: not a palindrome. Same: `i++`, `j--`.
4. Stop when `i >= j`: everything matched.

The core of it, for a clean word with no spaces, commas or capitals:

```cpp
bool isMirrorWord(const std::string& w) {
    int i = 0, j = (int)w.size() - 1;
    while (i < j) {
        if (w[i] != w[j]) return false;
        i++; j--;
    }
    return true;
}
```

In the lab you extend this core with the two skip rules and `tolower`. After a skip, go back to the top of the loop, because the next tile may need skipping too.

Cost: each round moves i or j by one, so at most n rounds: O(n) time, O(1) space. An empty string gives j = -1, the loop never runs, and the answer is true. Text with no letters or digits ("!!") is also true.

### 5. Reversing and splitting words
`std::reverse(s.begin(), s.end())` is O(n): it swaps `s[i]` and `s[j]` while moving inwards, the same two-index pattern. To reverse the **order of words** (not letters), split into words, then join them backwards.
An `istringstream` with `>>` reads words separated by any amount of whitespace, and skips spaces at the start and end for you:

```cpp
std::string longestWord(const std::string& line) {
    std::istringstream in(line);
    std::string w, best;
    while (in >> w)                              // one word per round
        if (w.size() > best.size()) best = w;
    return best;
}
```

To give the words back in another order, you must keep them: `push_back` each one into a `vector<string>`. Then walk the vector from the last index down to 0 and append with `+=`. Put a space **between** words, not after the last one. That is `reverseWords` in the lab. Cost: O(n) time and O(n) space for the words.

### 6. Run-length compression
"aaaabbc" becomes "a4b2c1": each run of equal characters becomes the character plus the run length.

1. Start a run at index i.
2. Move j forward while `s[j] == s[i]`. The run length is `j - i`.
3. Append `s[i]` and `std::to_string(j - i)` to the result with `+=`.
4. Set i = j and repeat until i reaches the end.
5. If the result is not strictly shorter than s, keep s ("abc" would become "a1b1c1").

Each character is visited once by j, so it is O(n) time. Lengths like 12 become two digits ("a12"), which `to_string` handles.

### 7. Building strings: the hidden O(n^2)
`s += t` appends in place: amortized O(len(t)), like `push_back`. But `s = s + t` first builds a brand new string (a full copy of s), so doing it in a loop is O(n^2) total. Prefer `+=`, `push_back(c)`, or `reserve` first.

| Operation | Time |
|---|---|
| `s[i]`, `s.size()` | O(1) |
| `s += t`, `s.push_back(c)` | amortized O(len(t)), amortized O(1) |
| `s = s + t` | O(len(s) + len(t)), copies everything |
| `s.substr(pos, len)` | O(len), makes a copy |
| `a == b`, `a < b` | O(min length), compares char by char |
| `s.find(t)` | O(n * m) worst case |

### 8. Reading input
`cin >> s` reads one word and stops at whitespace. `getline(cin, line)` reads the whole line including spaces. Mixing them: after `cin >> n`, the newline is still waiting, so the next `getline` returns an empty line. Call `cin.ignore()` or read everything with `getline`.

### Edge cases
- Empty string: anagram of another empty string is true; palindrome is true; there are no words to reverse.
- One character: always a palindrome; "a" compresses to "a1", which is longer, so you keep "a".
- Different lengths: anagram returns false before counting.
- Mixed case and punctuation: palindrome skips non-alphanumeric chars and compares in lowercase.
- Digits: `isalnum` keeps them, so "12321" is a palindrome and "1a2" is not.
- Many spaces: `>>` skips any number of spaces, so "   hello   world  " reverses to "world hello".
- Uppercase in a 26-box tally: out of range. Normalise with `tolower` first, or use 256 boxes.

### Common mistakes
- `cnt[c - 'a']` with an uppercase or non-letter c: the index goes out of range.
- `s = s + c` in a loop: O(n^2). Use `s += c`.
- Calling `substr` inside a loop and calling the loop O(n).
- Forgetting the leftover newline when mixing `cin >>` and `getline`.
- Comparing with `'A'` vs `'a'` without normalising case.
- Calling `isalnum(c)` with a plain negative `char` instead of `(unsigned char)c`.
- Returning the compressed form even when it is not shorter.

### Cheat sheet

```
s[i], s.size()               O(1)
c - 'a'                      letter -> 0..25        '7' - '0' -> 7
int cnt[26]                  count letters O(n) time, O(1) space
anagram                      same size, count up a, count down b, never below 0
palindrome                   i = 0, j = n - 1, skip non-alnum, compare tolower, O(n), O(1)
split words                  istringstream + >>      O(n)
s += t / push_back           amortized O(len(t)) / O(1)
s = s + t in a loop          O(n^2) total: avoid
substr(pos, len)             O(len) copy
```

## Do it
Lab: **String toolkit**. A command-driven program: `anagram`, `palindrome` (ignores non-alphanumeric chars and case), `compress` (run-length, keep the original if not shorter) and `reverse_words`.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 6-question quiz. Aim for 5/6 before moving on.

## Interview angle
- Valid anagram, valid palindrome and string compression are common first questions in OAs and phone screens.
- Interviewers listen for the counting array idea and O(1) extra space for 26 letters.
- They test edge cases: empty string, one character, mixed case, punctuation, multiple spaces.
- AI-pair angle: AI code often builds strings with `s = s + ...` or uses `substr` in loops, hiding O(n^2).
- The interview questions of this lesson have model answers.
