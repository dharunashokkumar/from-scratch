---
id: cpp-pointers
title: "Pointers, the address of a box"
track: cpp-basics
level: 0
minutes: 35
prerequisites: [cpp-structs]
skills: [pointers, null-check, dynamic-memory]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Pointers have a bad name. Most people fear them because nobody showed them a picture. A pointer is only a box that holds an address. You need it to understand what your program does in memory, to build lists and trees, and to pass C++ interviews: there is hardly one without a pointer question.

## Picture
![diagram](diagram.d2)
`marks` is a normal box with the value 60. It lives at some address in memory. `p` is another box, and its value is that address. So `p` points to `marks`.

## 💡 Understand it simply

**🏠 Real-life picture**
Your friend Anu lives in a house. You have a small piece of paper with her address on it. The paper is not the house. You can copy the paper, and both papers lead to the same house. You can cross out the address and write another one. If you follow the address and paint the door red, Anu's door is red, and everyone who comes there sees it. An empty paper leads nowhere, so do not start to walk.

- variable = the house (a place in memory with a value inside)
- address = "12 Lake Road" (the number of the place in memory)
- pointer = the piece of paper (a box that holds an address)
- `&marks` = ask for the address of this house (address of)
- `*p` = go to the house on the paper (the value there)
- `nullptr` = an empty paper (points to nothing)

Two signs, and what they mean in each place:

```
YOU WRITE          READ IT AS                         RESULT
int* p             p is a paper for int houses        a new pointer
p = &marks         write the address of marks on p    p points to marks
*p                 go there and look                  the value, 60
*p = 65            go there and change it             marks is now 65
p = &other         write another address on p         marks is not changed
p = nullptr        make the paper empty               *p is now forbidden
```

**🎬 What the program does, step by step**

The addresses 1000 and 1004 are made up. Real ones are long.

```
LINE                  marks (at 1000)   other (at 1004)   p         SCREEN
int marks = 60;       60
int other = 10;       60                10
int* p = &marks;      60                10                1000
cout << *p;           60                10                1000      60
*p = 65;              65                10                1000      60
p = &other;           65                10                1004      60
*p = *p + 1;          65                11                1004      60
cout << marks;        65                11                1004      60 65
```

If you write `p = 65` in place of `*p = 65`, you try to write a number on the paper where an address belongs, and the compiler refuses.

## Learn

### 1. Every box has an address
Memory is a long row of numbered bytes. Each variable lives somewhere in this row. The sign `&` in front of a variable gives you its address.

```cpp
#include <iostream>
using namespace std;

int main() {
    int marks = 60;
    int other = 10;
    cout << marks << "\n";
    cout << &marks << "\n";
    cout << &other << "\n";
    return 0;
}
```

The numbers will be different on your computer, and at each start:

Output:

```text
60
0x7ffd3a1c5a48
0x7ffd3a1c5a4c
```

The addresses begin with `0x`. That means they are written in **hexadecimal**, a way of counting with 16 digits, 0 to 9 and then a to f. You do not need to calculate with them. Only one thing is important: an address is a number that says where something is.

Do not mix this up with `int& m` in a parameter. After a type, `&` makes a reference. In front of a variable in an expression, it means "address of".

### 2. A pointer holds an address
Write a star after the type to make a pointer. `int*` means "address of an int".

```cpp
#include <iostream>
using namespace std;

int main() {
    int marks = 60;
    int* p = &marks;
    cout << *p << "\n";
    *p = 65;
    cout << marks << "\n";
    marks = 90;
    cout << *p << "\n";
    return 0;
}
```

Output:

```text
60
65
90
```

The star has two jobs, and that confuses everybody at first:

- In `int* p` it belongs to the type: "p is a pointer".
- In `*p = 65` it is an action: "go to the address in p". This is called **dereferencing**.

`p` alone is the address. `*p` is the box at that address. There is only one box with a number here. You reach it by its own name, or by the address on the paper.

### 3. Pointers as parameters
You know that `int&` lets a function change your variable. Before C++ had references, people used addresses for this. C programs do it to this day.

```cpp
#include <iostream>
using namespace std;

void addBonus(int* m, int bonus) {
    *m = *m + bonus;
}

int main() {
    int marks = 60;
    addBonus(&marks, 5);
    cout << marks << "\n";
}
```

Output:

```text
65
```

The caller gives the address with `&marks`. The function goes there with `*m`.

What is good about it? In the call you see the `&`, so you know that `marks` may change. What is bad? You must write many stars, and somebody could pass an empty paper.

In your own C++ code, take a reference if you can. Take a pointer if "nothing" is a possible value. In the lab you will write `swap` with pointers, a favourite question.

### 4. nullptr: the empty paper
A pointer that points to nothing should be `nullptr`. If you go to that address with `*`, the program crashes. So check first.

```cpp
#include <iostream>
using namespace std;

int* findFirst(int a[], int n, int wanted) {
    for (int i = 0; i < n; i++) {
        if (a[i] == wanted) {
            return &a[i];
        }
    }
    return nullptr;
}

int main() {
    int a[4] = {5, 8, 2, 9};
    int* p = findFirst(a, 4, 2);
    if (p != nullptr) {
        *p = 100;
    }
    cout << a[2] << "\n";
    p = findFirst(a, 4, 77);
    if (p == nullptr) {
        cout << "not found\n";
    }
}
```

Output:

```text
100
not found
```

The function gives back the address of the element, or `nullptr` if there is none. The caller must ask before using it.

A pointer without a start value is even worse than `nullptr`. It holds a junk address, and nobody can check that. So always write `int* p = nullptr;` or give it a real address.

### 5. Pointers and arrays
The name of an array, used alone, turns into the address of its first element. That is why a function sees your original array and not a copy.

```cpp
#include <iostream>
using namespace std;

int main() {
    int a[4] = {10, 20, 30, 40};
    int* p = a;
    cout << *p << "\n";
    p++;
    cout << *p << "\n";
    cout << *(p + 2) << "\n";
    cout << p[1] << "\n";
    cout << p - a << "\n";
    return 0;
}
```

Output:

```text
10
20
40
30
1
```

`p++` moves the pointer to the next element. It does not add 1 byte, but one whole `int`, so 4 bytes. The type of the pointer tells the computer how wide a step is.

`a[i]` is only a short form for `*(a + i)`: start at the beginning, go i steps, look there. This explains why the first index is 0.

Subtracting two pointers into the same array gives the number of steps between them. Going outside of the array is as dangerous as a wrong index.

### 6. Memory that you ask for: new and delete
Local variables vanish at the end of their function. With `new` you ask for a box that stays until you give it back. It lives on the **heap**, a large free area of memory. A pointer is the only way to reach it.

```cpp
#include <iostream>
using namespace std;

int main() {
    int* p = new int(5);
    *p += 1;
    cout << *p << "\n";
    delete p;
    p = nullptr;
    int* list = new int[3]{7, 8, 9};
    cout << list[1] << "\n";
    delete[] list;
    return 0;
}
```

Output:

```text
6
8
```

For every `new` there must be one `delete`, and for `new[]` one `delete[]`. If you forget it, the memory stays taken: a **memory leak**. If you use a box after `delete`, you have a **dangling pointer**: the paper still has the address, but the house is gone.

In modern C++ you rarely write `new`. `vector` and `string` do this work for you and clean up by themselves. For single objects there is `unique_ptr`. But interviews ask about `new` and `delete`, so know the rules.

### 7. Pointer to a struct: the arrow
If `p` points to a struct, `(*p).marks` opens a field. This is so common that there is a short form, the arrow `->`.

```cpp
#include <iostream>
#include <string>
using namespace std;

struct Student {
    string name = "";
    int marks = 0;
    Student* next = nullptr;
};

int main() {
    Student anu = {"Anu", 92, nullptr};
    Student ravi = {"Ravi", 85, &anu};
    Student* p = &ravi;
    p->marks += 5;
    cout << ravi.marks << "\n";
    while (p != nullptr) {
        cout << p->name << " ";
        p = p->next;
    }
    cout << "\n";
}
```

Output:

```text
90
Ravi Anu
```

Use the dot for an object, and the arrow for a pointer to an object.

Look at `next`: each student holds the address of the next one. The loop follows the papers from house to house until it finds an empty one. You have just seen your first **linked list**, a chain of boxes. It is the base of the data structures track.

## Do it
Lab: **Follow the address**. You write four small functions with pointers: swap two numbers, find the largest element and return its address, count values between two pointers, and change a struct safely.
Edit `main.cpp`, then run the tests. Do not forget to check for `nullptr`.

## Check yourself
Take the 7-question quiz. For each question, draw the houses and the papers.

## Interview angle
- "Pointer or reference?" A reference must have a target, never changes it, and needs no star. A pointer can be empty and can be moved.
- Know the words: null pointer, dangling pointer, memory leak. Give a one-line example for each.
- For every pointer in your code, say who gives the memory back.
- The interview part of this unit has the full answers.
