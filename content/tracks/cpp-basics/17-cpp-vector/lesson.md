---
id: cpp-vector
title: "vector, an array that can grow"
track: cpp-basics
level: 0
minutes: 30
prerequisites: [cpp-arrays]
skills: [vector, range-for, sorting]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
With a plain array you must know the size before you start. In real life you do not know how many people will order today. A `vector` grows when you add something, it knows its own size, and it comes with useful tools such as sorting. In modern C++ and in coding tests, `vector` is what people really use.

## Picture
![diagram](diagram.d2)
`push_back` adds a box at the end. `pop_back` takes the last one away. `size()` always tells you how many there are now.

## 💡 Understand it simply

**🏠 Real-life picture**
A plain array is an egg tray with exactly 6 holes. A vector is a train. You start with an empty engine and hang on one wagon after the other, always at the end. At any time you can count the wagons. Each wagon has a number, starting at 0. You can also take off the last wagon. To put a wagon in the middle, all the wagons behind it must be moved, and that is slow.

- `vector<int>` = a train for whole numbers (each wagon holds one `int`)
- element = one wagon (opened with its number, `v[2]`)
- `push_back(x)` = hang a new wagon with x on the end (the train gets longer)
- `pop_back()` = take off the last wagon (the train gets shorter)
- `size()` = count the wagons (always correct)
- `v.begin()`, `v.end()` = the front of the train and the point behind the last wagon (tools need to know where to start and stop)

The tools for every day:

```
YOU WRITE                      PLAIN MEANING              EXAMPLE, v WAS 5 8
vector<int> v;                 empty train                v is empty
vector<int> v(3);              three wagons with 0        0 0 0
vector<int> v = {5, 8};        two wagons                 5 8
v.push_back(2);                add at the end             5 8 2
v.pop_back();                  remove the last            5
v.size()                       how many                   2
v.back()                       the last value             8
v.empty()                      is it empty?               false
```

**🎬 What the program does, step by step**

```
LINE                          v                 v.size()     SCREEN
vector<int> v;                (empty)           0
v.push_back(30);              30                1
v.push_back(10);              30 10             2
v.push_back(20);              30 10 20          3
sort(v.begin(), v.end());     10 20 30          3
v.pop_back();                 10 20             2
v[0] = 99;                    99 20             2
for (int x : v)
   round 1: x = 99            99 20             2            99
   round 2: x = 20            99 20             2            99 20
   no wagon left, stop        99 20             2            99 20
```

If you write `v[2] = 5` at the end, there is no wagon with the number 2: this does not make the train longer, it damages memory.

## Learn

### 1. A list that grows
You need the header `vector`. The type of the elements stands in `< >`.

```cpp
#include <iostream>
#include <vector>
using namespace std;

int main() {
    vector<int> orders;
    orders.push_back(250);
    orders.push_back(90);
    orders.push_back(140);
    cout << orders.size() << " orders\n";
    cout << "first " << orders[0] << ", last " << orders.back() << "\n";
    orders.pop_back();
    cout << orders.size() << " orders left\n";
    return 0;
}
```

Output:

```text
3 orders
first 250, last 140
2 orders left
```

The dot means "do something with this vector". `orders.push_back(250)` tells the vector `orders` to add the value at its end. Such a function, which belongs to a thing, is called a **member function**.

You open a box with `[ ]`, exactly as with an array, and the index starts at 0. `vector<string>` and `vector<double>` work the same way.

`pop_back()` on an empty vector is a serious mistake. Ask `if (!orders.empty())` first.

### 2. The short loop: for each
If you want every element and do not need its index, there is a shorter `for`.

```cpp
#include <iostream>
#include <vector>
using namespace std;

int main() {
    vector<int> marks = {60, 75, 90};
    int sum = 0;
    for (int m : marks) {
        sum += m;
    }
    cout << sum << "\n";
    int n = marks.size();
    for (int i = 0; i < n; i++) {
        cout << i << ": " << marks[i] << "\n";
    }
    return 0;
}
```

Output:

```text
225
0: 60
1: 75
2: 90
```

Read `for (int m : marks)` as "for each m in marks". It is called the **range-based for**. You cannot go out of range with it.

`m` is a copy. If you change `m`, the vector does not change. Write `int& m` with the `&` sign when you want to change the elements themselves.

Use the long form when you need the position. The line `int n = marks.size();` keeps the code simple and avoids a warning about different number types.

### 3. Read n numbers
There are two good ways. Choose one and use it always.

```cpp
#include <iostream>
#include <vector>
using namespace std;

int main() {
    int n = 0;
    cin >> n;
    vector<int> a(n);
    for (int i = 0; i < n; i++) {
        cin >> a[i];
    }
    vector<int> b;
    int x = 0;
    while (cin >> x) {
        b.push_back(x);
    }
    cout << a.size() << " " << b.size() << "\n";
    return 0;
}
```

When you type `3` `10 20 30` `7 8`, you get:

```text
3 2
```

For `a`, the size is known. `vector<int> a(n)` makes `n` boxes with 0, and the loop fills them. For `b`, the size is unknown, so it starts empty and grows.

The mix of both is a common bug: `vector<int> a(n);` and then `push_back`. You get `n` zeros first and your numbers behind them.

Mind the brackets: `a(3)` is three zeros, but `a{3}` is one element with the value 3.

### 4. Vectors and functions
A vector is copied when you pass it by value, like an `int`. For a big one this is slow. So you use what you learned about references.

```cpp
#include <iostream>
#include <vector>
using namespace std;

int countPassed(const vector<int>& marks) {
    int count = 0;
    for (int m : marks) {
        if (m >= 40) {
            count++;
        }
    }
    return count;
}

void addBonus(vector<int>& marks) {
    for (int& m : marks) {
        m += 5;
    }
}

int main() {
    vector<int> marks = {36, 80, 39};
    cout << countPassed(marks) << "\n";
    addBonus(marks);
    cout << countPassed(marks) << "\n";
}
```

Output:

```text
1
3
```

`const vector<int>&` means: no copy, and I only read. `vector<int>&` means: I will change your vector.

You do not need a second parameter for the size, because the vector knows it. That is one more advantage over the plain array.

### 5. Build a new vector as the answer
A function can also return a whole vector. The pattern "go through, keep what fits" solves many tasks.

```cpp
#include <iostream>
#include <vector>
using namespace std;

vector<int> onlyEven(const vector<int>& a) {
    vector<int> result;
    for (int x : a) {
        if (x % 2 == 0) {
            result.push_back(x);
        }
    }
    return result;
}

int main() {
    vector<int> nums = {3, 8, 5, 12, 7};
    for (int x : onlyEven(nums)) {
        cout << x << " ";
    }
    cout << "\n";
}
```

Output:

```text
8 12
```

The result starts empty and grows only when something fits. You do not need to know the final size.

`nums` itself is unchanged. In interviews, ask if you may use a new vector, or if you must work in the old one ("in place"). The new one is easier, but it needs more memory.

### 6. Sort, and other ready tools
The header `algorithm` has tested tools. You tell them where to start and where to stop.

```cpp
#include <algorithm>
#include <iostream>
#include <vector>
using namespace std;

int main() {
    vector<int> a = {40, 10, 30, 20};
    sort(a.begin(), a.end());
    for (int x : a) {
        cout << x << " ";
    }
    cout << "\n";
    reverse(a.begin(), a.end());
    for (int x : a) {
        cout << x << " ";
    }
    cout << "\n";
    return 0;
}
```

Output:

```text
10 20 30 40
40 30 20 10
```

`a.begin()` is the first element. `a.end()` is the point behind the last one. Together they mean "everything".

`sort` puts the values from small to large. After sorting, many questions become easy: the smallest is `a[0]`, the largest is `a.back()`, and equal values stand next to each other.

Sorting is not free, but it is fast: a million numbers take well under a second. Do not write your own sort for a task, unless the task asks for it.

### 7. Safe access with at()
`v[i]` does not check the index, just like an array. `v.at(i)` does.

```cpp
#include <iostream>
#include <vector>
using namespace std;

int main() {
    vector<int> v = {5, 6, 7};
    int i = 1;
    cout << v.at(i) << "\n";
    i = 10;
    if (i < 0 || i >= (int)v.size()) {
        cout << "no box with index " << i << "\n";
    } else {
        cout << v.at(i) << "\n";
    }
    return 0;
}
```

Output:

```text
6
no box with index 10
```

If you call `v.at(10)` here without the check, the program stops with a clear message that contains "out of range". That is much better than a silent wrong number. Use `at` while you learn and when the index comes from a user.

`(int)v.size()` turns the size into an `int`. The size has a type without negative numbers, and comparing the two kinds gives a warning.

One trap: for an empty vector, `v.size() - 1` is not -1 but a gigantic number. Store the size in an `int` first.

## Do it
Lab: **The order list**. You write four functions: remove double values from a sorted list, move all zeros to the end, merge two sorted lists, and find a pair with a given sum.
Edit `main.cpp`, then run the tests. The `main` part is ready.

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- "Array or vector?" Say: the vector can grow, knows its size, and cleans up its memory by itself.
- Know the cost: adding at the end is cheap, inserting at the front moves everything.
- Many array tasks have two answers: with a new vector, and in place. Offer the first, then improve.
- The interview part of this unit has the full answers.
