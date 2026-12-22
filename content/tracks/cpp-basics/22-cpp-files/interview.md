# Interview: Files

### Q: Which file modes do you know, and what do they do?
**Mode:** no-ai

| Mode | Meaning |
|---|---|
| `ios::in` | read, the default of `ifstream` |
| `ios::out` | write, the default of `ofstream`, erases the old content |
| `ios::app` | write always at the end |
| `ios::trunc` | empty the file when opening |
| `ios::ate` | open and go to the end, but you may move |
| `ios::binary` | no changes of line ends, raw bytes |

You combine them with a bar: `fstream f("a.txt", ios::in | ios::out);`.

**Follow-ups:**
- What is the difference between `app` and `ate`? (`app` writes at the end every time. `ate` only starts at the end, and you can move away from there.)

### Q: Why should you not write while (!in.eof())?
**Mode:** no-ai

`eof()` becomes true only after a read has hit the end. After the last good value, `eof()` is often still false. So the loop starts one more round, the read fails, and the old values are used again. The last line then appears twice. If the file has bad data, `eof()` may never become true, and the loop never ends.

The right form puts the read into the condition: `while (in >> x)` or `while (getline(in, line))`.

**Follow-ups:**
- How do you find out why reading stopped? (After the loop, `in.eof()` means the normal end. If only `in.fail()` is true, there was data of the wrong kind.)

### Q: Count the words and lines of a file.
**Mode:** no-ai

```cpp
ifstream in("text.txt");
if (!in) { cerr << "cannot open\n"; return 1; }
string line, word;
int lines = 0, words = 0;
while (getline(in, line)) {
    lines++;
    stringstream ss(line);
    while (ss >> word) words++;
}
```

I read line by line, so the memory stays small even for a very large file. `>>` skips extra spaces, so they do not count as words.

**Follow-ups:**
- What does `return 1` in `main` mean? (It tells the system that something went wrong. 0 means success.)

### Q: An assistant wrote this to raise all marks in a file by 5. After the run, the file is empty. Why?
**Mode:** ai-pair

```cpp
ifstream in("marks.txt");
ofstream out("marks.txt");
string name; int m;
while (in >> name >> m) {
    out << name << " " << m + 5 << "\n";
}
```

Opening `ofstream` with the same name erases the file at once. Then `in` finds nothing to read. The data is gone.

Fix: read everything into a vector, close `in`, and only then open for writing. A safer way for important data: write to a new file `marks.tmp`, check that it worked, and rename it to `marks.txt`. Then a crash in the middle cannot destroy the old file.

I would test file code only with a copy of the real data.

**Follow-ups:**
- Which function renames a file? (`std::filesystem::rename` in modern C++, or `rename` from the header `cstdio`.)
