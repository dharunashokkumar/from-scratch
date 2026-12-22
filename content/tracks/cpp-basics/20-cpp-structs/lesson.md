---
id: cpp-structs
title: "struct, one record for things that belong together"
track: cpp-basics
level: 0
minutes: 30
prerequisites: [cpp-2d-arrays]
skills: [structs, vector-of-structs, sort-by-field]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A student has a name, a roll number and marks. If you keep them in three separate lists, one wrong sort gives Ravi the marks of Anu. A `struct` keeps everything about one thing together. "Read n students and print the one with the highest marks" is a very common test question. And a struct is the first step to classes, the heart of C++ interviews.

## Picture
![diagram](diagram.d2)
`Student` is the empty form. `a` and `b` are two filled forms. Each has its own name, roll number and marks.

## 💡 Understand it simply

**🏠 Real-life picture**
The school office has an admission form with three fields: name, roll number, marks. The printed empty form is only a plan. Nobody lives in it. For each student, the clerk takes a copy and fills it in. All forms go into one folder. If you sort the folder, each form moves as a whole, so the name and the marks stay together.

- `struct Student` = the design of the form (which fields there are)
- member = one field on the form (it has a type and a name)
- object = one filled form (it has its own values)
- `a.marks` = "on form a, look at the field marks" (the dot opens the form)
- `vector<Student>` = the folder with many forms (each element is one whole form)
- copy with `=` = a photocopy of the whole form (all fields at once)

The ways to work with a form:

```
YOU WRITE                         PLAIN MEANING
struct Student { ... };           design the form (do not forget the ; at the end)
Student s;                        take a new form (with the start values)
Student s = {"Ravi", 7, 85};      take a form and fill all fields in order
s.marks = 90;                     change one field
Student t = s;                    photocopy the whole form
all.push_back(s);                 put a copy of the form into the folder
all[2].name                       third form in the folder, field name
```

**🎬 What the program does, step by step**

```
struct Student { string name = ""; int marks = 0; };

LINE                             a                 b                SCREEN
Student a = {"Ravi", 85};        Ravi, 85          -
Student b = a;                   Ravi, 85          Ravi, 85
b.name = "Anu";                  Ravi, 85          Anu, 85
b.marks += 7;                    Ravi, 85          Anu, 92
if (b.marks > a.marks)           92 > 85 is yes
    cout << b.name;              Ravi, 85          Anu, 92          Anu
```

What if you forget the `;` after the closing brace of the struct? The compiler reports a strange error on the next lines, although they are fine.

## Learn

### 1. Design your own type
You already use types such as `int` and `string`. With `struct` you build a new one from them.

```cpp
#include <iostream>
#include <string>
using namespace std;

struct Student {
    string name = "";
    int roll = 0;
    int marks = 0;
};

int main() {
    Student s;
    s.name = "Ravi";
    s.roll = 7;
    s.marks = 85;
    cout << s.name << " has " << s.marks << "\n";
    s.marks += 5;
    cout << s.name << " has " << s.marks << "\n";
}
```

Output:

```text
Ravi has 85
Ravi has 90
```

The struct stands above `main`, so that all functions can use it. By custom its name starts with a capital letter.

The parts inside are called **members**. The dot takes you from the form to one of its fields. `s.marks` is a normal `int`, with everything an `int` can do.

Give each member a start value, such as `= 0`. Otherwise a fresh form contains junk.

### 2. Fill it in one line
You can give all values at once, in curly braces, in the order of the members.

```cpp
#include <iostream>
using namespace std;

struct Point {
    int x = 0;
    int y = 0;
};

int main() {
    Point a = {3, 4};
    Point b = a;
    b.x = 10;
    cout << a.x << "," << a.y << "\n";
    cout << b.x << "," << b.y << "\n";
}
```

Output:

```text
3,4
10,4
```

`Point b = a;` copies all members. After that, the two are independent, just like two `int` boxes.

You cannot print a whole struct with `cout << a`. The compiler does not know how your form should look on the screen, and it answers with a very long error. Print the members one by one.

You also cannot write `a == b` for your own type yet. Compare the members: `a.x == b.x && a.y == b.y`.

### 3. Many records in a vector
This is where structs become useful: a list in which every element is a full record.

```cpp
#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Student {
    string name = "";
    int marks = 0;
};

int main() {
    int n = 0;
    cin >> n;
    vector<Student> all;
    for (int i = 0; i < n; i++) {
        Student s;
        cin >> s.name >> s.marks;
        all.push_back(s);
    }
    Student best = all[0];
    for (const Student& s : all) {
        if (s.marks > best.marks) {
            best = s;
        }
    }
    cout << best.name << " " << best.marks << "\n";
}
```

When you type `3` `Ravi 85` `Anu 92` `Kumar 78`, you get:

```text
Anu 92
```

You read into a fresh form `s`, then put a copy into the folder.

`best` is a whole student and not only a number. So when you find better marks, the name comes along by itself. That is the difference to two separate lists.

`const Student& s` avoids copying each form in the loop.

### 4. Structs and functions
A struct behaves like any other type. You can pass it, and you can return it. All your rules about copies and references are still true.

```cpp
#include <iostream>
#include <string>
using namespace std;

struct Item {
    string name = "";
    int price = 0;
    int count = 0;
};

int cost(const Item& it) {
    return it.price * it.count;
}

void addOne(Item& it) {
    it.count++;
}

Item makeItem(const string& name, int price) {
    Item it = {name, price, 1};
    return it;
}

int main() {
    Item pen = makeItem("pen", 12);
    addOne(pen);
    addOne(pen);
    cout << pen.name << " " << cost(pen) << "\n";
}
```

Output:

```text
pen 36
```

- Read only: `const Item&`
- Change the original: `Item&`
- Make a new one: return it

Remember "return gives back only one value"? A struct is one value with many parts. So it is a clean way to return the smallest and the largest number together.

### 5. Sort by a field
`sort` knows how to order numbers. For students it needs to be told who comes first. You write a small function that answers: "Does a come before b?"

```cpp
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Student {
    string name = "";
    int marks = 0;
};

bool better(const Student& a, const Student& b) {
    if (a.marks != b.marks) {
        return a.marks > b.marks;
    }
    return a.name < b.name;
}

int main() {
    vector<Student> all = {{"Ravi", 85}, {"Anu", 92}, {"Kumar", 78}, {"Bala", 85}};
    sort(all.begin(), all.end(), better);
    for (const Student& s : all) {
        cout << s.name << " " << s.marks << "\n";
    }
}
```

Output:

```text
Anu 92
Bala 85
Ravi 85
Kumar 78
```

The third part of `sort` is the name of your function, without brackets. `>` puts high marks first. If two students have the same marks, the names decide. `<` between strings means alphabetical order.

For two equal students the answer must be `false`. So never use `>=` or `<=` in such a function: `sort` can crash.

### 6. A form that can do something
A struct can also have functions inside. They work directly on the fields of their own form.

```cpp
#include <iostream>
#include <string>
using namespace std;

struct Account {
    string owner = "";
    int balance = 0;

    bool withdraw(int amount) {
        if (amount > balance) {
            return false;
        }
        balance -= amount;
        return true;
    }
};

int main() {
    Account a = {"Anu", 500};
    cout << a.withdraw(200) << " " << a.balance << "\n";
    cout << a.withdraw(400) << " " << a.balance << "\n";
}
```

Output:

```text
1 300
0 300
```

You call it with the dot, `a.withdraw(200)`, exactly like `v.push_back(5)`. Inside, `balance` means the balance of `a`.

This is the door to **classes**. A `class` is nearly the same as a `struct`. The main difference: in a class, the fields are hidden from the outside until you say `public`. That protects the balance: nobody can change it without going through `withdraw`. The next C++ track is about exactly this.

## Do it
Lab: **The class register**. You write four functions for a list of students: the average, the best student, the change of marks by name, and a sorted list.
Edit `main.cpp`, then run the tests. The `main` part is ready and reads the commands.

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- "What is the difference between struct and class?" Members are public by default in a struct and private in a class. That is all.
- Student records with "highest marks" and "sorted by marks" are standard tasks. Write the comparison function without help.
- Say what happens with equal marks before the interviewer asks.
- The interview part of this unit has the full answers.
