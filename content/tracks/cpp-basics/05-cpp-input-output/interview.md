# Interview: Input and output

### Q: What is the difference between cin >> and getline?
**Mode:** no-ai

`cin >> x` first skips white space (spaces, tabs, Enters). Then it reads one piece and stops at the next white space. It can fill any basic type. `getline(cin, s)` reads a whole line into a `string`, with its spaces, and removes the Enter at the end.

| Input `Anu Kumar` | Result |
|---|---|
| `cin >> s` | `Anu` |
| `getline(cin, s)` | `Anu Kumar` |

**Follow-ups:**
- Can `getline` stop at another sign? (Yes: `getline(cin, s, ',')` stops at a comma.)
- Does `>>` remove the Enter after the value? (No, it leaves it in the buffer.)

### Q: Why does getline give an empty string after cin >> n?
**Mode:** no-ai

The user typed a number and Enter. `cin >> n` took the digits and left the Enter in the input buffer. `getline` reads up to the next Enter, finds it at once, and returns an empty line.

The clean fix is `getline(cin >> ws, s);`, which skips white space first. Another common fix is `cin.ignore();`, which throws away one character. That one breaks if there is a space before the Enter.

**Follow-ups:**
- When is `ws` a bad idea? (When an empty line or spaces at the start are part of the data, because `ws` removes them.)

### Q: What is the difference between "\n" and endl?
**Mode:** no-ai

Both start a new line. `endl` also **flushes**: it forces the waiting output to the screen immediately. Doing that thousands of times is slow. So I use `"\n"` in normal code.

**Follow-ups:**
- What do people add to make `cin` and `cout` fast? (`ios::sync_with_stdio(false); cin.tie(nullptr);` at the start of `main`.)

### Q: An assistant wrote this for the task "read a name and a price, print the price with 2 decimals". Review it.
**Mode:** ai-pair

```cpp
string name;
double price;
cout << "Enter name and price: ";
cin >> name >> price;
cout << setprecision(2) << price << "\n";
```

I see three problems:

1. The prompt is extra output. An automatic checker will reject it.
2. `cin >> name` takes one word. For `Anu Kumar 49.5` it then tries to read "Kumar" as the price and fails.
3. `fixed` is missing. Without it, `setprecision(2)` means two digits in total, so 49.5 is shown as 50, not as 49.50.

I would first ask how the input looks: is the name one word, and is it on its own line? Then I would test with a full name and with a price such as 120.

**Follow-ups:**
- How would you read the name if it has its own line? (`getline(cin >> ws, name);`, then `cin >> price;`.)
