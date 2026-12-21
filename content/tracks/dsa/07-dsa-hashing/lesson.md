---
id: dsa-hashing
title: Hashing and unordered_map
track: dsa
level: 1
minutes: 35
prerequisites: [dsa-arrays]
skills: [hash-table, unordered-map, frequency-count, prefix-sum-hashing]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Hash tables are everywhere in backend and infra work: caches (Redis is a giant hash table), session stores, deduplicating log lines, counting requests per IP, routing a key to a shard. In interviews, "use a hash map" is the single most common way to turn an O(n^2) pair search into O(n).

## Picture
![diagram](diagram.d2)
Follow a key through the hash function to a bucket index. Two keys that land in the same bucket form a chain (a collision).

![two sum scan](diagram-twosum.d2)
The second picture scans an array once, asking the map "have I already seen target - x?" before storing x.

## 💡 Understand it simply

**🏠 Real-life picture**
Think of the letter rack in a college office. It is a wooden rack with 8 pigeonholes, numbered 0 to 7. When a letter comes for a student, the clerk does not search the whole room. The clerk uses one fixed rule: "take the roll number, divide by 8, the remainder is the pigeonhole". Roll 10 goes to hole 2 (10 % 8 = 2), roll 3 goes to hole 3. When a student asks "any letter for roll 26?", the clerk computes 26 % 8 = 2 and looks only in hole 2. Sometimes two students share a hole (10 and 18 both give 2), so their letters lie in a small pile and the clerk flips through that pile. When the rack gets too crowded, the office buys a rack with 16 holes and re-sorts every letter with the new rule "% 16".

- key = the student's roll number (what you search by)
- value = the letter for that student (what you store with the key)
- hash function = the clerk's rule that turns a key into a big number (here just the roll number itself)
- bucket = one pigeonhole; `bucket = hash(key) % bucketCount`
- bucket count = how many holes the rack has (8, later 16)
- collision = two different roll numbers that land in the same hole
- chain = the small pile of letters inside one hole (a linked list of entries)
- load factor = letters / holes (how crowded the rack is on average)
- rehash = buying the bigger rack and re-sorting every letter (O(n) once, rare)
- find = go straight to one hole and flip through only its pile

The operations, and what each costs:

```
operation           plain meaning                                  average   worst
insert(key, value)  compute hole, add to that pile                 O(1)*     O(n)
find(key)           compute hole, flip through that pile only      O(1)      O(n)
erase(key)          compute hole, take the letter out of the pile  O(1)      O(n)
rehash              new rack with about 2x holes, move every entry O(n)      O(n)
iterate in order    not possible: holes are not sorted by key      -         -
(* amortized: the rare O(n) rehash, spread over many inserts, is O(1) each)
worst O(n) = every key lands in one hole, so one pile holds everything
```

**🎬 What the program does, step by step**

A toy table: 8 buckets, `bucket = key % 8`, new entries go to the back of the chain, rehash when entries > buckets (load factor above 1.0).

```
event               state after it                                      entries  load
start               all 8 buckets empty                                 0        0
insert 10           10 % 8 = 2   [2] -> 10                              1        0.125
insert 18           18 % 8 = 2   [2] -> 10 -> 18        (collision)     2        0.25
insert 3             3 % 8 = 3   [3] -> 3                               3        0.375
insert 26           26 % 8 = 2   [2] -> 10 -> 18 -> 26  (collision)     4        0.5
insert 7             7 % 8 = 7   [7] -> 7                               5        0.625
insert 15           15 % 8 = 7   [7] -> 7 -> 15         (collision)     6        0.75
find 26             go to [2]: compare 10 (no), 18 (no), 26 (yes)       found after 3 compares
find 5              go to [5]: empty chain -> stop                      not found, 0 compares
find 11             go to [3]: compare 3 (no), end of chain -> stop     not found, 1 compare
insert 34           34 % 8 = 2   [2] -> 10 -> 18 -> 26 -> 34            7        0.875
insert 42           42 % 8 = 2   [2] -> 10 -> 18 -> 26 -> 34 -> 42      8        1.0
insert 11           9 entries > 8 buckets -> REHASH to 16 buckets, key % 16:
                      [2] -> 18 -> 34      [3] -> 3        [7] -> 7
                      [10] -> 10 -> 26 -> 42               [15] -> 15
                    then 11 % 16 = 11   [11] -> 11                      9        0.5625
```

Two sum with the map: find `i < j` with `v[i] + v[j] == 10` in `v = [4, 3, 4, 7, 6]`. Map = value -> first index seen.

```
round j = 0: x = 4, need 10 - 4 = 6   6 not in map   store 4 -> 0      map {4:0}
round j = 1: x = 3, need 7            7 not in map   store 3 -> 1      map {4:0, 3:1}
round j = 2: x = 4, need 6            6 not in map   4 already there,
                                                     keep first index map {4:0, 3:1}
round j = 3: x = 7, need 3            3 in map at index 1 -> answer "1 3", return -> loop stops
(j = 4 is never looked at)
```

What if you store before you look? If round j = 0 stored `4 -> 0` first and then asked for 6, nothing breaks here, but with target 8 the value 4 would find itself and answer "0 0": the same element used twice.
What if you test with `m[key]`? Writing `if (m[26] == 0)` on a map that has no 26 quietly inserts `26 -> 0`, so the map grows just because you asked a question.

## Learn
### 1. The problem
You have a list of numbers and a question like "have I seen this value before?", "how many times does each word appear?" or "which two numbers add up to 10?". With a plain array the only way to check "have I seen x?" is to look at every element: O(n) per question. Ask that question for each of n elements and you pay O(n^2). With n = 10^5 that is 10^10 steps, too slow.

A sorted array plus binary search answers in O(log n), but keeping it sorted while inserting costs O(n) per insert. We want O(1) for insert and find.

### 2. The idea: compute where it lives
Arrays have O(1) access by index. So turn the key into an index:
1. A **hash function** turns a key (a number, a string) into a big integer, the **hash**. The same key always gives the same hash.
2. Take it modulo the number of slots: `bucket = hash(key) % bucketCount`. A **bucket** is one slot of the internal array.
3. Store the entry in that bucket. To find the key later, compute the same bucket and look only there.

This structure is a **hash table**. C++ gives you two: `unordered_map<K, V>` (key to value) and `unordered_set<K>` (keys only).

### 3. Collisions and chaining
Two different keys can land in the same bucket (10 and 18 both give 2 with 8 buckets). That is a **collision**. You cannot avoid them: there are far more possible keys than buckets. `std::unordered_map` uses **chaining**: each bucket holds a small linked list (the chain) of entries. A lookup walks that chain and compares keys with `==`. With a good hash, chains are short (about 1 entry on average), so the walk is O(1) on average.

### 4. Load factor and rehashing
The **load factor** is `entries / buckets`, the average chain length. When it goes above `max_load_factor()` (1.0 by default), the table **rehashes**:
1. Allocate a bigger bucket array (roughly double; libstdc++ picks a prime size).
2. Recompute the bucket of every entry with the new bucket count.
3. Move every entry. This one step is O(n).

Because the size about doubles, rehashes are rare. Over n inserts the total rehash work is at most about 2n, so insert is **amortized O(1)** (amortized: the average cost per operation over a long run). If you know the size ahead, call `m.reserve(n)` to skip the rehashes.

### 5. The worst case
If many keys land in one bucket, that chain becomes long and every operation on it is O(n). The trace shows a small version: 10, 18, 26, 34, 42 all end in bucket 2 because they differ by 8. Real hash functions mix the bits to avoid such patterns, but an attacker who knows your hash can still send crafted keys. That is why we always say **O(1) average, O(n) worst case**.

### 6. The API you will use
```cpp
#include <unordered_map>
#include <unordered_set>
unordered_map<string, int> freq;
freq["apple"]++;              // operator[] INSERTS {"apple", 0} if missing, then ++
if (freq.count("pear")) {}    // 1 if present, 0 if not; does not insert
auto it = freq.find("apple"); // it == freq.end() if missing
if (it != freq.end()) cout << it->second;
freq.try_emplace("kiwi", 7);  // inserts only if "kiwi" is missing, never overwrites
freq.erase("apple");          // remove by key
unordered_set<int> seen; seen.insert(5); seen.count(5);
```
Each call above is O(1) average, O(n) worst. Trap: `if (m[key] == 0)` inserts `key` just by asking. Use `count` or `find` to test membership.

`std::map` is different: it keeps keys sorted (it is a balanced tree), so every operation is O(log n) even in the worst case, and you can walk keys in order.

| Operation | unordered_map | map (ordered) |
|---|---|---|
| insert / find / erase | O(1) average, O(n) worst | O(log n) |
| iterate in key order | not possible | yes, sorted |
| memory | buckets + nodes | nodes with 3 pointers |

### 7. Pattern: frequency counting
One line: count how often each value appears, then use the counts.
1. Pass 1: `cnt[c]++` for every character.
2. Pass 2: scan the string again in order; the first index with count 1 is the first unique character.
```cpp
int cnt[26] = {};                       // lowercase letters only: an array is a perfect hash
for (char c : s) cnt[c - 'a']++;
for (int i = 0; i < (int)s.size(); i++)
    if (cnt[s[i] - 'a'] == 1) return i;
return -1;
```
"leetcode" gives 0, "loveleetcode" gives 2. Cost: O(n) time, O(26) space.

### 8. Pattern: two sum in one scan
1. Naive: try every pair `i < j`: O(n^2).
2. Better: scan `j` from left to right. Ask the map "have I already seen `target - v[j]`?". If yes, that earlier index is the partner. If no, store `v[j] -> j` and move on.
3. Look up **before** you store, so an element never pairs with itself.
4. Store only the **first** index of each value (`try_emplace`), which gives the smallest `i` the lab asks for.

The trace above is this algorithm. Cost: O(n) average time, O(n) space for the map.

### 9. Pattern: group anagrams
Two words are **anagrams** if they have the same letters in another order ("eat", "tea", "ate"). Sort each word's letters to get a key ("aet"), then group words by key (or count distinct keys with an `unordered_set<string>`). Cost: O(n * L log L) for n words of length L.

### 10. Pattern: subarray sum = k, negatives allowed
The sliding window fails with negatives (last lesson). Use prefix sums instead. Let `p` be the running sum of everything so far. A subarray ending here has sum k exactly when some earlier running sum equals `p - k`. So keep a map `prefix value -> how many times seen`, starting with `{0: 1}` (the empty prefix before index 0).
```cpp
unordered_map<long long, long long> seen{{0, 1}};
long long p = 0, count = 0;
for (long long x : v) {
    p += x;
    if (auto it = seen.find(p - k); it != seen.end()) count += it->second;
    seen[p]++;
}
```
Dry run, k = 3, `v = [1, 2, -1, 2]`: p = 1 (need -2, none, count 0), p = 3 (need 0, seen once, count 1: [1,2]), p = 2 (need -1, none), p = 4 (need 1, seen once, count 2: [2,-1,2]). Answer 2. Cost: O(n) average time, O(n) space.

### Edge cases
- Empty input (n = 0): two sum prints `-1 -1`, the subarray count is 0, zero words make 0 groups.
- Duplicates: in two sum keep the first index of each value; in counting they simply raise the count.
- A value that pairs with itself (target 8, v = [4, 4]): works only because the second 4 finds the first one, never itself.
- Negative values and negative targets: hashing does not care about sign.
- Big answers: the number of subarrays can be about n^2 / 2, more than `int` can hold. Use `long long`.

### Common mistakes
- Using `m[key]` to check membership: it inserts a default value.
- Forgetting `seen[0] = 1` in the prefix-sum trick (misses subarrays that start at index 0).
- In two sum, storing `v[j]` before looking up `target - v[j]` (same element used twice).
- Overwriting the stored index with a later duplicate, so you no longer return the smallest `i`.
- Assuming `unordered_map` iterates in insertion or sorted order. It does neither.
- Using `int` counts when the answer can exceed 2^31.

### Cheat sheet
```text
bucket = hash(key) % bucketCount      collision -> chain in that bucket
load factor = entries / buckets       > 1.0 -> rehash, about 2x buckets, O(n) once
insert/find/erase: O(1) average, O(n) worst      map (tree): O(log n), sorted keys
membership test:   m.count(k) or m.find(k) != m.end()   NEVER m[k]
first index only:  m.try_emplace(value, index)
two sum:           look up target - x, THEN store x                     O(n)
subarray sum = k:  seen{{0,1}}; p += x; count += seen[p-k]; seen[p]++   O(n)
group anagrams:    key = sorted word                                    O(n L log L)
```

## Do it
Lab "Hash map drills": implement two sum, first unique character, count of subarrays with sum k, and number of anagram groups. The program reads commands, one per line.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz in quiz.yaml. Aim for 6/7 before moving on.

## Interview angle
- When you hear "find a pair", "seen before", "count occurrences", "duplicates", think hash map or set.
- Always say "O(1) average, O(n) worst case" and why (collisions).
- Know when to pick `map` instead: you need sorted keys, range queries, or stable worst-case O(log n).
- Subarray sum = k with negatives is a favourite follow-up after sliding window. Explain the `{0: 1}` start.
- AI-pair: watch for `m[key]` used as a membership test and for using the same index twice. See interview.md.
