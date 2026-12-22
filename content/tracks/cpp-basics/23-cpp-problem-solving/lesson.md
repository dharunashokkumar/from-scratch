---
id: cpp-problem-solving
title: "From a problem to a program"
track: cpp-basics
level: 0
minutes: 35
prerequisites: [cpp-files]
skills: [problem-solving, test-design, complexity-basics]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
You know loops, arrays and strings. Then you read a test question, and your head is empty. That is normal, and it does not mean that you cannot code. It means that you started with the code. People who are good at this follow the same six steps each time. In interviews, those steps give you points even if the code is not finished.

## Picture
![diagram](diagram.d2)
Six steps from left to right. The code is only step 4. If a test fails, you go back to the example and not to random changes.

## 💡 Understand it simply

**🏠 Real-life picture**
Your aunt calls: "Cook something for the guests tonight." You do not switch on the stove at once. First you ask: how many people, what do they eat, when do they come? Then you remember how the dish is made and do a small portion in your head. You write the steps on a slip of paper. Then you cook. You taste it before you serve it. And you think of the guest who eats no chilli.

- read the problem = ask your aunt (what comes in, what goes out, how much)
- example by hand = the small portion in your head (you see how it really works)
- steps in words = the recipe on paper (no C++ yet)
- code = the cooking (each line of the recipe becomes a few lines)
- test = tasting (compare with the answer that you worked out)
- edge case = the guest who eats no chilli (rare, but he will come)

How long each step takes for a 20-minute question:

```
STEP                    MINUTES    WHAT YOU HAVE AFTER IT
1 read                  2          input, output, limits in your own words
2 example by hand       3          one solved example, with every step
3 steps in words        3          4 to 6 short lines
4 code                  7          a program that compiles
5 test                  3          the sample gives the right answer
6 edge cases            2          the smallest and strangest inputs work
```

**🎬 What the program does, step by step**

The task: "A shop writes down its sales for n days. A good day has sales of at least 50. How many good days in a row were there at most?" By hand, for the days 60 70 20 55 80 90:

```
DAY    SALES    GOOD?    ROW NOW            LONGEST SO FAR
start  -        -        0                  0
1      60       yes      1                  1
2      70       yes      2                  2
3      20       no       0 (row is broken)  2
4      55       yes      1                  2
5      80       yes      2                  2
6      90       yes      3                  3
end                                         answer: 3
```

If you skip this table and start typing, you will probably forget to set the row back to 0 on day 3, and the answer becomes 5.

## Learn

### 1. Read it twice, then say it back
Read the text once for the story. Read it a second time with a pencil and look for three things:

1. **Input**: what comes in, in which order, and of which type?
2. **Output**: what exactly must be printed? One number, a word, a list?
3. **Limits**: how large can the values be?

Then say the task in one sentence without the story. "Given n numbers, find the longest row of neighbours that are at least 50."

Watch out for small words. "At least 50" includes 50, but "more than 50" does not. "In a row" means neighbours. "Different" means that you count equal values once.

In an interview, now ask your questions: can the list be empty? Can numbers be negative? Interviewers often leave something out on purpose, to see if you ask.

### 2. Solve one example by hand
Take a small input, five or six values. Not the easiest one: it should contain something that goes wrong. Our example has a bad day in the middle.

Now find the answer with your finger and a pencil. And then comes the most important question of this lesson: **what did you just do?**

Your eyes are fast, and you see the 3 at once. The computer sees only one number at a time. So cover the list with a paper and uncover one value after the other. What must you remember to go on? Here you need two things: how long the current row is, and the longest row so far.

These two things are your variables. The table that you wrote is your dry run. You have done half of the work, and there is no line of code yet.

### 3. Write the steps in words
Now write the recipe. Short lines, in your own language, without C++.

```
current = 0, longest = 0
for each day:
    if the day is good: current grows by 1
    if not: current goes back to 0
    if current is larger than longest: longest = current
print longest
```

This is called **pseudocode**, "almost code". It has no fixed rules. Everybody should understand it, also your aunt.

Why not write C++ directly? Because then you must think about two hard things at once: the idea, and the semicolons. With the recipe, you separate them.

Check the recipe with your example before you go on. A mistake costs ten seconds here. In the finished code, it costs ten minutes.

### 4. Turn the steps into code
Each line of the recipe becomes one or two lines of C++. First write the frame: read the input, print something. Compile it. Then fill in the middle.

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 0;
    cin >> n;
    int current = 0;
    int longest = 0;
    for (int i = 0; i < n; i++) {
        int sales = 0;
        cin >> sales;
        if (sales >= 50) {
            current++;
        } else {
            current = 0;
        }
        if (current > longest) {
            longest = current;
        }
    }
    cout << longest << "\n";
    return 0;
}
```

When you type `6` `60 70 20 55 80 90`, you get:

```text
3
```

Look: we do not even need an array, because each number is used only once.

Use the names from your recipe. `current` and `longest` explain themselves, `a` and `b` do not. If a part gets long, put it into its own function.

### 5. Test like an enemy
The sample from the task is only the first test. Now try to break your own program. For every input, write down the right answer first.

| Input | Why this one | Answer |
|---|---|---|
| 6 days from the example | the normal case | 3 |
| all days good: 60 60 60 | the row runs to the end | 3 |
| no good day: 10 20 | the answer 0 | 0 |
| one day: 50 | the smallest n, and the border value | 1 |
| no days: n = 0 | empty input | 0 |

The second line is very important here. Many people update `longest` only when a row is broken. Then a row that runs to the last day is never counted. Our program is right, because it checks in each round.

General list: empty, one element, all equal, already sorted, negative, border values, largest values. Two minutes with this list find most of the hidden mistakes.

### 6. Let the limits choose the method
The limits in the text are a hint. A computer does roughly 100 million simple steps in one second. Compare that with your loops:

| Largest n | Loops that you can afford |
|---|---|
| up to 500 | three loops inside each other |
| up to about 10,000 | two loops inside each other |
| up to a few million | one loop, or sorting |
| 1,000,000,000 and more | no loop over n: use digits, halving or a formula |

People write this as **time complexity**: O(n) for one loop, O(n²) for two nested loops. Say "order n" and "order n squared". It tells how the work grows, and not how many seconds it takes.

Look at the values too. If the sum can pass 2 billion, you need `long long`. Read the limits before you choose the types.

First find any method that is right. Then ask if it is fast enough. A slow right answer often gets part of the marks. A fast wrong one gets nothing.

### 7. When you are stuck
Everybody gets stuck. These five questions help you to move again:

1. Can I solve it for n = 1? For n = 2? What changes from 2 to 3?
2. Can I solve an easier task, for example with sorted numbers, or without the special rule?
3. Which task have I seen that looks like this? Counting, searching, two pointers, a counting array?
4. What do I do twice? If I calculate the same thing again and again, I can store it in a box.
5. Would sorting first make it easy?

Say aloud what you are thinking. In an interview, silence is the worst thing. "My first idea is two loops. That is too slow for 200,000 values. So I look for something that I can remember" is a very good sentence, even without a solution.

After 15 minutes without progress in an online test, go to the next question and come back later.

## Do it
Lab: **Four small stories**. You get four problem texts, as in a real test. For each one, do the steps: input and output, an example by hand, the recipe, the code, the edge cases. Do not look for the hints before you have tried for ten minutes.
Edit `main.cpp`, then run the tests.

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- Say the six steps aloud while you work. The interviewer wants to see how you think.
- Always start with a question about the input. It is never wrong, and it gives you time.
- Give the simple method first, name its cost, and only then improve it.
- The interview part of this unit has the full answers.
