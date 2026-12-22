# Interview: Strings

### Q: Check if a string is a palindrome, without a library function.
**Mode:** no-ai

```cpp
bool isPalindrome(const string& s) {
    int left = 0, right = (int)s.size() - 1;
    while (left < right) {
        if (s[left] != s[right]) return false;
        left++;
        right--;
    }
    return true;
}
```

Two positions walk towards the middle. The first difference ends the check. It needs at most half a walk through the text and no second string.

Before I write, I ask if capital letters and spaces matter. An empty string and a single letter count as palindromes.

**Follow-ups:**
- Why `(int)` in front of `s.size()`? (The size has a type without negative numbers. For an empty string, `size() - 1` would be a gigantic number.)

### Q: How do you check if two words are anagrams?
**Mode:** no-ai

Way one: sort both words and compare them. It is short, `sort(a.begin(), a.end())`, and costs about n log n steps. Way two: count the letters in an array with 26 boxes, plus for the first word, minus for the second. All boxes must be 0 at the end. That is one walk through each word, so it is faster.

If the lengths are different, I can say no at once.

**Follow-ups:**
- What if all Unicode letters are allowed? (Then 26 boxes are not enough. I would count in a `map`, and I must first agree on what one character is.)

### Q: What is the difference between a C string and std::string?
**Mode:** no-ai

A C string is a `char` array with a zero character `'\0'` at the end. It does not know its length. `strlen` must walk to the end to count, `==` compares addresses and not the text, and a copy into a too small array damages memory.

`std::string` knows its size, grows by itself, and can be compared and joined with `==` and `+`. I use `std::string`, and `s.c_str()` when an old function wants a C string.

**Follow-ups:**
- How many bytes does `"hi"` need as a C string? (3, because of the `'\0'`.)

### Q: An assistant wrote a function that removes spaces. It is slow for a text with a million letters. Why?
**Mode:** ai-pair

```cpp
string removeSpaces(string s) {
    string result = "";
    for (int i = 0; i < (int)s.size(); i++) {
        if (s[i] != ' ') {
            result = result + s[i];
        }
    }
    return result;
}
```

The answer is right. But `result = result + s[i]` makes a new string in every round and copies all letters so far. For a million letters that is about 500 billion copied letters.

`result += s[i];` adds to the existing string and is cheap. Also, the parameter should be `const string&`, so that the text is not copied at the start.

I would ask for the running time with a large input, and not only for a correct result with "a b c".

**Follow-ups:**
- Is there a shorter way? (In C++20: `erase(s, ' ');`.)
