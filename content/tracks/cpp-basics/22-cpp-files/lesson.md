---
id: cpp-files
title: "Files, data that stays"
track: cpp-basics
level: 0
minutes: 30
prerequisites: [cpp-pointers]
skills: [file-writing, file-reading, line-parsing]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
When your program ends, all its variables are gone. The high score, the student list, the orders: all lost. A file on the disk stays, also after you switch off the computer. The lab exam in most colleges has a file question, and at work you will read log files, settings and lists all the time.

## Picture
![diagram](diagram.d2)
`ofstream` carries data from the program to the file. `ifstream` carries it back. The file stays when the program is finished.

## 💡 Understand it simply

**🏠 Real-life picture**
A file is a notebook in the cupboard. Your variables are words that you say aloud: gone as soon as you stop talking. What you write in the notebook is still there tomorrow. To use it, you take it out, you write or read, and you put it back. You can start on a clean page, or go to the last page and add something below.

- file = the notebook in the cupboard (stays when the program ends)
- `ofstream` = a pen (writes into the file, o is for output)
- `ifstream` = reading glasses (reads from the file, i is for input)
- open = take the notebook out (you say its name)
- `close` = put it back (now everything is safely written)
- end of file = no more lines on the page (reading fails, and the loop stops)

How you open it decides what happens to the old content:

```
YOU WRITE                               PLAIN MEANING             OLD CONTENT
ofstream out("a.txt");                  write from a clean page   erased
ofstream out("a.txt", ios::app);        add at the end            kept
ifstream in("a.txt");                   only read                 kept
```

**🎬 What the program does, step by step**

```
LINE                                    FILE marks.txt              SCREEN
ofstream out("marks.txt");              (new and empty)
out << "Ravi 85\n";                     Ravi 85
out << "Anu 92\n";                      Ravi 85 / Anu 92
out.close();                            Ravi 85 / Anu 92 (safe)
ofstream more("marks.txt", ios::app);   Ravi 85 / Anu 92
more << "Kumar 78\n";                   Ravi 85 / Anu 92 / Kumar 78
more.close();                           Ravi 85 / Anu 92 / Kumar 78
ifstream in("marks.txt");               read from the start
while (in >> name >> marks)
   round 1: name=Ravi  marks=85         not changed                 Ravi: 85
   round 2: name=Anu   marks=92         not changed                 Anu: 92
   round 3: name=Kumar marks=78         not changed                 Kumar: 78
   round 4: nothing left, stop          not changed
```

Without `ios::app` in the second open, Ravi and Anu would be erased, and only Kumar would be left.

## Learn

### 1. Write into a file
You need the header `fstream`, short for file stream. Then writing works exactly like `cout`.

```cpp
#include <fstream>
#include <iostream>
using namespace std;

int main() {
    ofstream out("marks.txt");
    out << "Ravi " << 85 << "\n";
    out << "Anu " << 92 << "\n";
    out.close();
    cout << "saved\n";
    return 0;
}
```

Output:

```text
saved
```

`out` is a name that you choose. On the screen you see only "saved". The two lines went into the file `marks.txt`. It is in the folder in which the program runs. Open it with any text editor to check.

If the file does not exist, it is created. If it exists, its old content is erased at the moment of opening, even if you then write nothing. So be careful with the name.

`close()` makes sure that everything is really written. At the end of the function it also happens by itself. But close the file yourself if you want to read it again in the same program.

### 2. Read it back
Reading works like `cin`. Run this after the program above, so that `marks.txt` exists.

```cpp
#include <fstream>
#include <iostream>
#include <string>
using namespace std;

int main() {
    ifstream in("marks.txt");
    string name = "";
    int marks = 0;
    int sum = 0;
    while (in >> name >> marks) {
        cout << name << " has " << marks << "\n";
        sum += marks;
    }
    cout << "sum " << sum << "\n";
    return 0;
}
```

Output:

```text
Ravi has 85
Anu has 92
sum 177
```

You know this loop from `while (cin >> x)`. Each round reads one name and one number. When nothing is left, reading fails, the condition is false, and the loop ends.

In old books you find `while (!in.eof())`. Do not copy it. `eof` (end of file) becomes true only after a read has already failed. So that loop often runs one time too many and shows the last line twice.

### 3. Add to the end
With `ios::app` you keep the old content. `app` is short for append, "add at the end".

```cpp
#include <fstream>
#include <iostream>
#include <string>
using namespace std;

int main() {
    ofstream out("marks.txt", ios::app);
    out << "Kumar 78\n";
    out.close();
    ifstream in("marks.txt");
    string line = "";
    int count = 0;
    while (getline(in, line)) {
        count++;
        cout << count << ". " << line << "\n";
    }
    return 0;
}
```

Output:

```text
1. Ravi 85
2. Anu 92
3. Kumar 78
```

`getline(in, line)` reads whole lines, and here too it can be the condition of the loop. Take it when a line may contain spaces, such as a full name or a message.

If you run this program a second time, Kumar appears twice. That is what "append" means. Log files work like this: each event adds one line, and nothing is ever erased.

### 4. Did it really open?
A file can be missing. The name can be wrong. Or you are not allowed to write there. C++ does not stop your program, so you must ask.

```cpp
#include <fstream>
#include <iostream>
using namespace std;

int main() {
    ifstream in("no_such_file.txt");
    if (!in) {
        cout << "Cannot open the file\n";
    } else {
        int x = 0;
        in >> x;
        cout << x << "\n";
    }
    return 0;
}
```

Output:

```text
Cannot open the file
```

The stream itself can be used as a question: `if (!in)` means "if this did not work".

Without the check, the reading loop runs zero times, and your program says "sum 0", as if the file were empty. That is a nasty bug, because nothing looks broken.

The usual reason is the folder. The program looks for the file in the folder in which it was started, and that is not always the folder with your code. On Windows also look at the full name: `marks.txt` is sometimes really `marks.txt.txt`.

### 5. Take a line apart
Many files separate their values with commas. This format is called **CSV**, and every spreadsheet program can write it. `getline` can stop at a comma if you tell it so.

```cpp
#include <fstream>
#include <iostream>
#include <sstream>
#include <string>
using namespace std;

int main() {
    ofstream out("shop.csv");
    out << "blue pen,12,3\n";
    out << "note book,40,2\n";
    out.close();

    ifstream in("shop.csv");
    string line = "";
    while (getline(in, line)) {
        stringstream parts(line);
        string item = "", price = "", count = "";
        getline(parts, item, ',');
        getline(parts, price, ',');
        getline(parts, count, ',');
        cout << item << ": " << stoi(price) * stoi(count) << "\n";
    }
    return 0;
}
```

Output:

```text
blue pen: 36
note book: 80
```

First you take one whole line. Then you put it into a `stringstream`, which you know from the strings lesson, and cut it at the commas.

The parts are texts. `stoi` ("string to int") turns the text `"12"` into the number 12. If the text is not a number, `stoi` stops the program with an error, so use it only for clean data.

The space in "blue pen" is no problem, because we cut at commas and not at spaces.

### 6. Change something in a file
You cannot easily change one word in the middle of a text file. The safe way has three steps: read everything into a vector, change the vector, write everything back.

```cpp
#include <fstream>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

int main() {
    ofstream first("stock.txt");
    first << "pen 5\nbook 2\n";
    first.close();

    vector<string> names;
    vector<int> counts;
    ifstream in("stock.txt");
    string name = "";
    int count = 0;
    while (in >> name >> count) {
        names.push_back(name);
        counts.push_back(count);
    }
    in.close();

    ofstream out("stock.txt");
    int n = names.size();
    for (int i = 0; i < n; i++) {
        if (names[i] == "pen") {
            counts[i] += 10;
        }
        out << names[i] << " " << counts[i] << "\n";
        cout << names[i] << " " << counts[i] << "\n";
    }
    return 0;
}
```

Output:

```text
pen 15
book 2
```

The order is important. If you open the file for writing before you have read it, it is already empty, and your data is lost.

With a `struct` and one `vector` this is even cleaner. You will do that in the lab.

## Do it
Lab: **The marks file**. You write four functions: save a list of students to a file, load it, add one line at the end, and count the lines that contain a word.
Edit `main.cpp`, then run the tests. The program makes its own files in the lab folder, so you do not have to prepare anything. An online compiler may forbid files; then use the compiler on your own computer.

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- Know the three open modes and what happens to the old content.
- "What is wrong with `while (!in.eof())`?" Say: the end is only known after a failed read.
- Always mention the check `if (!in)`. It shows that you think about real life.
- The interview part of this unit has the full answers.
