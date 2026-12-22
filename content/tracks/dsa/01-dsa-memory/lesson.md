---
id: dsa-memory
title: How programs use memory
track: dsa
level: 0
minutes: 30
prerequisites: []
skills: [memory-model, pointers, stack-vs-heap, references]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every data structure in this track is just bytes in memory plus addresses that connect them. A server that leaks memory slowly fills RAM until the OOM killer stops it, and a crash from a dangling pointer is a classic production bug. In interviews, linked lists and trees are pointer questions, so you need a clear picture of what a pointer is before you start.

## Picture
![diagram](diagram.d2)
Look at the two stack frames on the left: `main()` and `fill()`. When `fill()` returns, its frame vanishes. The heap block on the right stays until someone calls `delete[]`, and the pointer `p` lives on the stack but points into the heap.

![pointer and reference](diagram-pointer.d2)
Here `x` sits at address 0x1000. `p` is a separate box that holds the number 0x1000. `r` is not a new box at all, it is a second name for `x`.

## 💡 Understand it simply

**🏠 Real-life picture**
Think of the computer's memory as one very long hostel corridor. Every room has a number painted on the door, and each room holds exactly one byte. An `int` is a bigger guest: it needs 4 rooms side by side. Two areas of this hostel matter to us. The **mess tray stack**: every time a function is called, a new tray is put on top of the pile, and the function writes its local variables on that tray. When the function finishes, its tray is taken off the top and wiped clean. The **storage godown** at the back: you ask the warden for some rooms (`new`), and they stay booked for you until you hand the keys back (`delete`), no matter which function asked.

- memory = the long hostel corridor (one numbered room per byte)
- address = the room number on the door (written in hex, like `0x5000`)
- `sizeof(int)` = how many rooms one guest needs (4 for an `int`, 8 for a pointer)
- stack = the mess tray pile (each call adds a tray on top, each return removes the top tray)
- stack frame = one tray (holds that call's local variables)
- heap = the storage godown (rooms stay booked until you give back the keys)
- `new` = ask the warden to book rooms for you (you get back the first room number)
- `delete` / `delete[]` = hand the keys back (the rooms can be given to someone else)
- pointer = a paper slip with a room number written on it (the slip itself also sits in some room)
- `&x` = ask "which room is x in?" (gives you a slip)
- `*p` = walk to the room written on slip p and look inside (dereference)
- `p + 1` = the next guest's room: move `sizeof(int)` = 4 rooms forward, not 1
- reference = a nickname, like calling Ravi "Ravi bhai" (same person, no new room)
- `nullptr` = a blank slip (walking to "no room" crashes the program)
- memory leak = you lost the slip but never returned the keys (rooms stay booked forever)
- dangling pointer = the slip still says `0x5000`, but the keys were returned (someone else may live there now)

The tools you use on memory:

```
TOOL            WRITTEN AS               PLAIN MEANING                  COST / CONSEQUENCE
address-of      &x                       which room is x in?            O(1)
dereference     *p                       go to the room on the slip     O(1), crash if p is nullptr
pointer step    p + i                    jump i guests forward          O(1), moves i * sizeof(T) bytes
index           arr[i], same as *(arr+i) same jump, easier to read      O(1)
one heap object new int(42) / delete p   book 1 guest / give back       allocator work, leak if no delete
heap array      new int[n] / delete[] a  book n guests in a row         must pair new[] with delete[]
stack local     int y = 5;               write on this call's tray      freed automatically at return
reference       int& r = x;              nickname for x                 no new box, never null or moved
```

**🎬 What the program does, step by step**

The program: `makeMarks` books 3 ints on the heap, fills them with marks, and returns the slip. `main` then walks a pointer over the marks, counts how many are 60 or more, and gives the rooms back. (Addresses are example numbers; your machine prints different ones, but the gaps of 4 bytes are always the same.)

```
int* makeMarks(int n) {                       |  int main() {
    int* block = new int[n];                  |      int n = 3;
    for (int i = 0; i < n; i++)               |      int* p = makeMarks(n);
        block[i] = 40 + 25 * i;               |      int passed = 0;
    return block;                             |      for (int* q = p; q != p + n; ++q)
}                                             |          if (*q >= 60) passed++;
                                              |      delete[] p;  p = nullptr;  }

LINE / EVENT                        STATE AFTER IT
int n = 3;                          stack: [main: n=3 @0x7ff0]
call makeMarks(n)                   stack: [main: n=3, p=?] [makeMarks: n=3 (a copy)]
int* block = new int[n];            heap 0x5000: [ ?  |  ?  |  ? ]   block = 0x5000
round i=0: block[0] = 40            heap 0x5000: [40  |  ?  |  ? ]
round i=1: block[1] = 65            heap 0x5000: [40  | 65  |  ? ]   (block[1] is at 0x5004)
round i=2: block[2] = 90            heap 0x5000: [40  | 65  | 90 ]   (block[2] is at 0x5008)
round i=3: 3 < 3 is false           -> loop stops
return block;                       the number 0x5000 is copied out, then the makeMarks tray
                                    is removed: block, i, n of makeMarks are gone
p = 0x5000                          stack: [main: n=3, p=0x5000 @0x7ff8]
                                    heap 0x5000: [40 | 65 | 90]  (still booked: nobody deleted it)
int passed = 0;                     passed = 0
q = p, end = p + n                  q = 0x5000, end = 0x500C (one past the last int)
round 1: q=0x5000, *q=40            40 >= 60? no   passed = 0
round 2: q=0x5004, *q=65            65 >= 60? yes  passed = 1
round 3: q=0x5008, *q=90            90 >= 60? yes  passed = 2
round 4: q=0x500C == end            -> loop stops (never read *q here)
delete[] p;                         heap 0x5000..0x500B handed back; p STILL holds 0x5000 (dangling)
p = nullptr;                        p = blank slip, safe: no one can follow it by mistake
end of main                         main tray removed, stack empty, heap empty: no leak
```

A second, tiny trace: pointer vs reference.

```
LINE              x (room 0x1000)   p (room 0x2000)   r
int x = 7;        7                 -                 -
int* p = &x;      7                 0x1000            -
*p = 9;           9                 0x1000            -
int& r = x;       9                 0x1000            another name for x (no room of its own)
r = 11;           11                0x1000            *p now also reads 11
```

What if you forget `delete[] p`? The three rooms at 0x5000 stay booked until the program ends: in a server that calls `makeMarks` once per request, memory grows on every request until the OOM killer stops it (a leak).
What if `makeMarks` used a local array `int block[3]` and returned it? The tray holding `block` is wiped at return, so `p` would point into a dead tray and print garbage (a dangling pointer).
What if you use `*p` after `delete[] p` without setting `p = nullptr`? The read may "work" today and crash tomorrow: that room may already belong to someone else (undefined behaviour).

## Learn
We build the picture from zero, one step at a time. Every data structure later in this track (vectors, linked lists, trees, graphs) is made only of the pieces below.

### 1. Bytes and addresses
Memory is one long row of bytes. Each byte has a number called its **address**. We write addresses in hex (base 16), like `0x1000`; `0x100C` is 12 bytes after `0x1000` because C means 12. `sizeof(T)` tells you how many bytes a type uses. On a typical 64-bit Linux machine:

| Type | `sizeof` |
|---|---|
| `char` | 1 |
| `int` | 4 |
| `long long`, `double` | 8 |
| any pointer (`int*`, `Node*`) | 8 |

A variable is a name for a few bytes at some address. `int x = 7;` reserves 4 bytes, say 0x1000 to 0x1003, and writes 7 into them.

### 2. The stack: automatic and fast
Where should variables live? Some are needed only while one function runs (a loop counter). Others must outlive the function that made them (a node of a linked list that many functions use later). C++ gives two places for these two needs: the stack and the heap. First, the stack.

1. When you call a function, the program pushes a **frame** (a block of memory for that call) on top of the stack.
2. The function's parameters and local variables live in its frame.
3. When the function returns, its frame is popped. Its variables are gone, and the space is reused by the next call.

Pushing and popping a frame is O(1): it only moves one marker. The stack is small (often 8 MB on Linux, see `ulimit -s`), so a huge local array like `int big[10000000];` (40 MB) or very deep recursion causes a **stack overflow** crash.

### 3. The heap: you decide when it dies
Memory you ask for with `new` lives on the heap. It stays alive until you `delete` it, no matter which function made it. `new` returns the address of the first byte it booked.

```cpp
int* p = new int(42);        // one int on the heap, value 42
int* arr = new int[5];       // five ints on the heap, side by side
delete p;                    // free one object
delete[] arr;                // free an array: use delete[]
```

Cost: `new` and `delete` ask the **allocator** (the library code that tracks free heap space) to find or return a block. Treat each call as O(1) on average for this course, but much slower than a stack variable. `new int[n]` does not set the values (they are garbage); `new int[n]()` sets them all to 0, which costs O(n).

### 4. Pointers: a variable that holds an address
A **pointer** is a variable whose value is an address. It has its own 8 bytes somewhere.

- `&x` means "address of x". It is O(1).
- `*p` means "the value at the address in p". This is called **dereferencing**. It is O(1).
- `nullptr` means "points to nothing". Dereferencing `nullptr` crashes the program (segmentation fault).

```cpp
int x = 7;
int* p = &x;    // p holds 0x1000
*p = 9;         // x is now 9
int& r = x;     // r is another name for x
r = 11;         // x is now 11, and *p reads 11
```

Watch out: `int* a, b;` makes only `a` a pointer; `b` is a plain int. Write one declaration per line.

### 5. References: a second name
A **reference** (`int& r = x`) is an alias: a second name for an existing variable. It must be set when created, it cannot be null, and it cannot be moved to another variable later. Use references for function parameters you want to change, or to avoid copying big objects:

```cpp
void addBonus(int& marks) { marks += 5; }          // changes the caller's variable
long long total(const std::vector<int>& v) {       // no copy, and cannot change v
    long long s = 0;
    for (int x : v) s += x;
    return s;
}
```

| | Pointer `int* p` | Reference `int& r` |
|---|---|---|
| Can be null | yes (`nullptr`) | no |
| Can point somewhere else later | yes (`p = &y;`) | no |
| Syntax to read the value | `*p` | just `r` |
| Has its own memory | yes, 8 bytes | usually not (an alias) |

### 6. Arrays are contiguous, so indexing is O(1)
The elements of an array sit next to each other. So the address of `arr[i]` is `base + i * sizeof(int)`. That one multiply and add is why indexing is O(1), however large i is. Pointer arithmetic uses the same rule: `p + 1` moves forward by `sizeof(*p)` bytes, not by 1 byte, and `*(arr + i)` is exactly `arr[i]`.

Walking a pointer over an array (the usual way uses an index; this way uses the address directly):

```cpp
int countPassed(const int* arr, int n) {
    int passed = 0;
    for (const int* q = arr; q != arr + n; ++q)   // arr + n = one past the last
        if (*q >= 60) passed++;
    return passed;                                 // O(n) time, O(1) space
}
```

Dry run on marks [40, 65, 90] at 0x5000: q = 0x5000 (passed 0), 0x5004 (1), 0x5008 (2), then q = 0x500C equals `arr + n` and the loop stops. `arr + n` may be computed and compared, but never dereferenced. In the lab you use the same walk to add the values up.

Two pointers moving towards each other can reverse an array in place in O(n) time and O(1) extra space: `left = arr`, `right = arr + n - 1`, swap `*left` and `*right`, then `++left`, `--right`, while `left < right`. Only build `right` when n > 0, because `arr - 1` is not a valid pointer.

### 7. Who owns heap memory?
The function or object that must call `delete` is the **owner**. If a function returns `new int[n]`, the caller becomes the owner and must call `delete[]`.

```cpp
int* firstSquares(int n) {
    if (n == 0) return nullptr;
    int* out = new int[n];
    for (int i = 0; i < n; i++) out[i] = i * i;   // O(n) time, O(n) extra space
    return out;                                   // caller must delete[] it
}
```

In the lab you write a function that returns a fresh **copy** of an array. The shape is the same: book n rooms, fill each one from the matching room of the original, return the new address. The copy is independent: changing the original later does not change it, because they are different rooms. (`int* copy = original;` copies only the slip, not the rooms.)

In real C++ you mostly use `std::vector` or `std::unique_ptr`, which call `delete` for you (this idea is called RAII: the object frees its memory when it goes out of scope). We use raw `new` here so you see what they do.

### 8. Why a vector can move its elements
A `std::vector` keeps its elements in one heap block. When the block is full and you `push_back`, it allocates a bigger block (usually about double), copies or moves everything, and frees the old block. Any pointer, reference or iterator into the old block now points at freed memory.

```cpp
std::vector<int> v = {1, 2, 3};
int* first = &v[0];
v.push_back(4);       // may reallocate
// *first is now undefined behaviour if it did
```

### 9. The two classic bugs
1. **Dangling pointer**: a pointer to memory that is no longer valid (freed heap, a returned function's local, an old vector block). Reading it is **undefined behaviour**: it may print garbage, crash, or seem to work until it does not.
2. **Memory leak**: heap memory you never `delete`, and you lost the pointer, so nobody can free it. Tools like `valgrind` or `-fsanitize=address` find both.

| | Stack | Heap |
|---|---|---|
| Who frees it | Automatic at function return | You, with `delete` / `delete[]` |
| Size | Small (MB) | Large (most of RAM) |
| Speed | Very fast | Slower (allocator does work) |
| Typical bugs | Overflow, returning address of a local | Leaks, double delete, dangling |

### Edge cases
- n = 0: `new int[0]` is legal but useless; returning `nullptr` is clearer. A loop `q != arr + 0` never runs, so nothing is dereferenced.
- n = 1: two-pointer reverse has `left == right`, so the loop does not run and nothing breaks.
- Equal values: swapping two equal ints through pointers still works (tmp holds the old value).
- Negative values and `INT_MIN`: pointers do not care about the values they point to; swapping `0` and `-2147483648` is fine.
- Overflow: three ints of 2 * 10^9 sum to 6 * 10^9, which does not fit in `int` (max about 2.1 * 10^9). Keep sums in `long long`.

**Costs.** Reading `arr[i]` or `*p`: O(1). Taking an address `&x`: O(1). Pointer step `p + i`: O(1). Copying an array of n items: O(n) time and O(n) extra space. Pushing or popping a stack frame: O(1).

### Common mistakes
- Using `delete` on memory from `new[]` (must be `delete[]`), or `delete[]` on memory from `new`.
- Deleting the same pointer twice (double delete): the allocator's records get corrupted.
- Returning `&local` from a function: the frame is gone after return.
- Keeping a pointer into a vector, then calling `push_back`.
- Forgetting that `int* a, b;` makes only `a` a pointer.
- Dereferencing a pointer before checking it is not `nullptr`.
- Thinking `p + 1` moves 1 byte: it moves `sizeof(*p)` bytes.
- Returning the input pointer instead of a fresh copy: then "the copy" changes when the original changes.

### Cheat sheet

```
&x            address of x                    O(1)
*p            value at address p              O(1)   crash if p == nullptr
p + i         address i elements later        O(1)   moves i * sizeof(*p) bytes
arr[i]        same as *(arr + i)              O(1)
new T / delete p          one heap object     allocator call, must delete once
new T[n] / delete[] p     heap array          allocator call, pair [] with []
int& r = x    alias, never null, never moves  no copy
copy n items  O(n) time, O(n) extra space
stack: freed at return (small, fast)   heap: freed by you (big, slower)
bugs: dangling pointer (use after free), leak (lost pointer, no delete)
```

## Do it
Lab: **Pointer warm-up**. An implement-it-yourself drill: write `swapByPointer`, `sumWithPointer` (pointer arithmetic, no `[]`), `reverseInPlace` (two pointers) and `makeCopyOnHeap` (returns `new int[]`, and `main` frees it).
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz. Aim for 6/7 before moving on.

## Interview angle
- "What is the difference between a pointer and a reference?" is a common warm-up in Indian campus technical rounds.
- Interviewers listen for stack vs heap, who frees what, and the words "dangling" and "leak".
- Expect "what does this print" questions with `*p`, `&x` and pointer arithmetic.
- In AI-pair rounds you may get code with a pointer kept across `push_back`, or a missing `delete[]`; you must spot it and explain why.
- The interview questions of this lesson have model answers.
