# Interview: Strings

### Q: Check whether two lowercase strings are anagrams.
**Mode:** no-ai

If the lengths differ, return false. Otherwise count letters of the first string in `int cnt[26]`, then subtract for each letter of the second. If any count goes below zero, return false; with equal lengths that is enough to prove a mismatch. Time O(n), extra space O(1) because the alphabet size is fixed. Sorting both strings and comparing also works but costs O(n log n).

```cpp
bool isAnagram(const std::string& a, const std::string& b) {
    if (a.size() != b.size()) return false;
    int cnt[26] = {0};
    for (char c : a) cnt[c - 'a']++;
    for (char c : b) if (--cnt[c - 'a'] < 0) return false;
    return true;
}
```

**Follow-ups:**
- What if the strings can contain any Unicode text? (Use `unordered_map<char32_t, int>` after decoding, or compare normalised forms.)
- Group a list of words into anagram groups. (Key a hash map by the sorted word or by the 26 counts.)

### Q: Valid palindrome, ignoring case and anything that is not a letter or digit.
**Mode:** no-ai

Use two indices: `i` from the left, `j` from the right. Move `i` forward past characters that are not alphanumeric, move `j` backward the same way, then compare `tolower` of both. If they differ, return false; otherwise step both inwards. Stop when `i >= j`. Time O(n), extra space O(1). Building a cleaned copy first is simpler but uses O(n) extra space; mention the trade-off.

```cpp
bool isPalindrome(const std::string& s) {
    int i = 0, j = (int)s.size() - 1;
    while (i < j) {
        if (!isalnum((unsigned char)s[i])) { i++; continue; }
        if (!isalnum((unsigned char)s[j])) { j--; continue; }
        if (tolower((unsigned char)s[i]) != tolower((unsigned char)s[j])) return false;
        i++; j--;
    }
    return true;
}
```

**Follow-ups:**
- Allow deleting at most one character. (On the first mismatch, check both s[i+1..j] and s[i..j-1].)
- Why cast to `unsigned char` before `isalnum`?

### Q: Reverse the order of words in a sentence, with extra spaces removed.
**Mode:** no-ai

Split the line into words with `istringstream` and `>>`, which skips any run of spaces. Then join the words from last to first with single spaces. Time O(n), space O(n) for the words.

In-place version (O(1) extra space, asked in C/C++ rounds): reverse the whole string, then reverse each word, then squeeze out extra spaces with a write index.

```cpp
std::string reverseWords(const std::string& line) {
    std::istringstream in(line);
    std::vector<std::string> words;
    std::string w;
    while (in >> w) words.push_back(w);
    std::string out;
    for (int k = (int)words.size() - 1; k >= 0; k--) {
        out += words[k];
        if (k > 0) out += ' ';
    }
    return out;
}
```

**Follow-ups:**
- Walk through the in-place version on "  hi  there ".
- How would you split on commas instead? (`getline(in, part, ',')`.)

### Q: An AI assistant wrote this string compression. Review it.
**Mode:** ai-pair

```cpp
std::string compress(const std::string& s) {
    std::string out = "";
    int count = 1;
    for (size_t i = 1; i < s.size(); i++) {
        if (s[i] == s[i - 1]) count++;
        else { out = out + s[i - 1] + std::to_string(count); count = 1; }
    }
    return out.size() < s.size() ? out : s;
}
```

How to verify: trace "aab". The loop writes "a2" when it sees 'b', then ends; the last run "b1" is never added, so the result is "a2", which is wrong (and shorter, so it is returned). Also try "" (works by luck) and a single char.

Bugs and fixes:
1. The final run is never flushed. After the loop, append `s.back()` and `count` (when s is not empty).
2. `out = out + ...` copies the whole result each time: O(n^2) on long inputs. Use `out += s[i - 1]; out += std::to_string(count);`.

Prompt to the AI: "The last run is dropped and out = out + ... is quadratic. Fix both, keep the strictly-shorter rule, and add tests for 'aab', 'a', '' and a run of 12."

**Follow-ups:**
- Write the decompress function and test that decompress(compress(s)) == s when compression happens.
- What goes wrong if s contains digits? How would you fix the format?

### Q: An AI wrote this to count how often a word appears in a log line. It is slow on long lines. Why?
**Mode:** ai-pair

```cpp
int countWord(const std::string& text, const std::string& w) {
    int count = 0;
    for (size_t i = 0; i + w.size() <= text.size(); i++)
        if (text.substr(i, w.size()) == w) count++;
    return count;
}
```

Each `substr` allocates and copies `w.size()` chars, so the loop is O(n * m) time and does n heap allocations. It is correct (it counts overlapping matches), but slow and allocation-heavy. How to verify: time it on a 10 MB log line, or count allocations with a profiler.

Fix: compare in place with `text.compare(i, w.size(), w) == 0`, or use `std::string_view` slices, which removes the allocations. For many patterns or huge inputs, use `text.find(w, pos)` in a loop or a linear-time algorithm such as KMP.

**Follow-ups:**
- Should "aaa" contain "aa" once or twice? Make the AI state which it does.
- How would you count whole words only?
