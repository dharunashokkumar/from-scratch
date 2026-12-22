---
id: cpp-arrays
title: "Arrays, a row of boxes"
track: cpp-basics
level: 0
minutes: 30
prerequisites: [cpp-scope-memory]
skills: [arrays, indexing, array-functions]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Marks of 60 students in 60 variables? Nobody wants to type that. An **array** is one name for a whole row of boxes, and a loop can walk through it. Largest, second largest, reverse, search: about half of all coding questions for freshers are about arrays. Take your time with this lesson.

## Picture
![diagram](diagram.d2)
Five boxes in a row with one name, `marks`. The small number under each box is its position. It starts at 0, so the last one is 4 and not 5.

## 💡 Understand it simply

**🏠 Real-life picture**
Think of a row of lockers in a school corridor. The whole row has one name: "lockers of class 7". Each locker has a number, and the first one has the number 0. You say "class 7, locker 3", and you go straight to it. You do not open the others on the way. The row is built into the wall: it cannot grow. And if you ask for locker 9 in a row of 5, you break into somebody else's wall.

- array = the row of lockers (many boxes, one name, one type)
- element = one locker (keeps one value)
- index = the number on the door (starts at 0)
- `marks[3]` = "class 7, locker 3" (the fourth element)
- size = how many lockers there are (fixed when the row is built)
- out of range = a locker number that does not exist (wrong values or a crash)

How to make an array:

```
YOU WRITE                    WHAT IS IN THE BOXES         NOTE
int a[4] = {5, 8, 2, 9};     5 8 2 9                      all given
int a[4] = {5, 8};           5 8 0 0                      the rest becomes 0
int a[4] = {};               0 0 0 0                      all zero
int a[4];                    unknown junk                 dangerous
int a[] = {5, 8, 2};         5 8 2                        size is counted: 3
```

**🎬 What the program does, step by step**

```
int a[4] = {5, 8, 2, 9};
int best = a[0];
for (int i = 1; i < 4; i++) {
    if (a[i] > best) { best = a[i]; }
}
cout << best;

STEP        i     a[i]    a[i] > best ?     best
start       -     -       -                 5     (a[0])
round 1     1     8       8 > 5  yes        8
round 2     2     2       2 > 8  no         8
round 3     3     9       9 > 8  yes        9
stop        4     -       4 < 4 is no       9
cout                                        screen: 9
```

If you write `i <= 4`, the loop reads `a[4]`, a box that does not exist, and the result can be any number.

## Learn

### 1. One name, many boxes
You write the type, the name and the size in square brackets. With the same brackets you open one box.

```cpp
#include <iostream>
using namespace std;

int main() {
    int marks[5] = {62, 85, 47, 91, 70};
    cout << marks[0] << "\n";
    cout << marks[4] << "\n";
    marks[2] = 50;
    cout << marks[2] + 1 << "\n";
    return 0;
}
```

Output:

```text
62
70
51
```

The number in the brackets is the **index**. The first box has the index 0. So an array with 5 boxes has the indexes 0, 1, 2, 3, 4. There is no `marks[5]`.

Why 0? The index says how many boxes you must go past to reach yours. For the first one, you go past none.

`marks[2]` is a normal `int` variable. You can read it, change it, and use it in calculations.

### 2. Walk through it with a loop
The index can be a variable. This is what makes arrays strong: one loop handles 5 or 5000 values.

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 0;
    cin >> n;
    int a[100] = {};
    for (int i = 0; i < n; i++) {
        cin >> a[i];
    }
    for (int i = n - 1; i >= 0; i--) {
        cout << a[i] << " ";
    }
    cout << "\n";
    return 0;
}
```

When you type `4` `10 20 30 40`, you get:

```text
40 30 20 10
```

The size of a plain array must be a fixed number in the code. Therefore we build a row of 100 and use only the first `n` boxes. The task tells you the largest `n`.

Learn this line by heart: `for (int i = 0; i < n; i++)`. Start at 0, stop before `n`.

This program prints the numbers backwards. Without an array that is not possible, because you must remember all of them.

### 3. Outside the row: the silent mistake
C++ does not check your index. Look at this:

```cpp
int a[3] = {1, 2, 3};
cout << a[3] << "\n";
a[10] = 99;
```

Both lines compile. The first shows a number from the memory next to the array. Nobody knows which one. The second writes into memory that belongs to something else. The program may go on, may show wrong values in another variable, or may crash with the message "segmentation fault".

This is **undefined behaviour**: the language promises nothing. It is the most common crash for beginners.

To find it at home, compile with `-fsanitize=address`, which you know from the debugging lesson. In your head, check the first and the last value of `i` in every loop.

### 4. Search: where is it?
To search, look at the boxes one by one, and stop when you find the value.

```cpp
#include <iostream>
using namespace std;

int findFirst(int a[], int n, int wanted) {
    for (int i = 0; i < n; i++) {
        if (a[i] == wanted) {
            return i;
        }
    }
    return -1;
}

int main() {
    int rolls[5] = {104, 87, 112, 95, 87};
    cout << findFirst(rolls, 5, 87) << "\n";
    cout << findFirst(rolls, 5, 200) << "\n";
}
```

Output:

```text
1
-1
```

The function gives back the index, and -1 means "not there". No index can be -1, so there is no confusion.

`return` leaves the loop and the function at once. The line `return -1;` must stand after the loop. If you put it in an `else` inside the loop, the function gives up after the very first box. This is called a **linear search**.

### 5. Arrays and functions
In the last example the parameter was `int a[]`, with empty brackets. The size must come as a second parameter, because the function cannot see how long the row is.

```cpp
#include <iostream>
using namespace std;

void addFive(int a[], int n) {
    for (int i = 0; i < n; i++) {
        a[i] += 5;
    }
}

int main() {
    int marks[3] = {60, 70, 80};
    addFive(marks, 3);
    cout << marks[0] << " " << marks[1] << " " << marks[2] << "\n";
}
```

Output:

```text
65 75 85
```

Surprise: the array in `main` changed, although there is no `&`. An array is never copied into a function. The function only learns where the row begins, and works on the original.

If a function should only read, write `const int a[]`. Then the compiler refuses every change.

### 6. Turn it around in place
Reversing an array is a classic. The idea: swap the first with the last, then the second with the second last, and stop in the middle.

```cpp
#include <iostream>
using namespace std;

int main() {
    int a[5] = {1, 2, 3, 4, 5};
    int left = 0;
    int right = 4;
    while (left < right) {
        int temp = a[left];
        a[left] = a[right];
        a[right] = temp;
        left++;
        right--;
    }
    for (int i = 0; i < 5; i++) {
        cout << a[i] << " ";
    }
    cout << "\n";
    return 0;
}
```

Output:

```text
5 4 3 2 1
```

Two counters walk towards each other. This way of thinking is called **two pointers**, and it solves many test questions.

Why stop in the middle? If you go on to the end, you swap every pair twice, and the array looks as before. The box in the middle needs no swap.

### 7. Count with an array
How often does each value appear? Use a second array, in which the index is the value itself.

```cpp
#include <iostream>
using namespace std;

int main() {
    int stars[7] = {5, 3, 5, 1, 5, 3, 4};
    int count[6] = {};
    for (int i = 0; i < 7; i++) {
        count[stars[i]]++;
    }
    for (int s = 1; s <= 5; s++) {
        cout << s << " stars: " << count[s] << "\n";
    }
    return 0;
}
```

Output:

```text
1 stars: 1
2 stars: 0
3 stars: 2
4 stars: 1
5 stars: 3
```

Read `count[stars[i]]++` from the inside: `stars[0]` is 5, so `count[5]` goes up by 1. It is like votes: each voter puts a ball into the box with the number.

The counting array needs a box for each possible value. For values from 0 to 5 that is 6 boxes. It must start with zeros, so do not forget `= {}`.

## Do it
Lab: **Lockers**. You write four functions: the sum, the second largest value, reverse, and rotate by one place. The `main` part is ready and calls your functions.
Edit `main.cpp`, then run the tests. For the second largest, think about equal numbers first.

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- "Find the second largest number without sorting" is a top question. Practise it until you can write it in five minutes.
- Say aloud what happens for an empty array and for one element.
- Know why the index starts at 0, and why `a[n]` is wrong.
- The interview part of this unit has the full answers.
