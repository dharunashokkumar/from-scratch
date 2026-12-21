---
id: go-types-control-flow
title: Types, variables, loops and functions
track: go-backend
level: 0
minutes: 45
prerequisites: [go-setup-modules]
skills: [go-variables, go-zero-values, go-type-conversion, go-strings-runes, go-for-loop, go-switch, go-multiple-returns, go-defer]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every Go file you will ever read is built from the same few pieces: variables,
basic types, `if`, `for`, `switch` and functions that return more than one
value. Go keeps this set small on purpose (there is only **one** loop keyword),
but each piece has a rule that surprises people from C++ or Python: variables
are never garbage, numbers never convert by themselves, `len("₹45")` is 5 not 3,
and `defer` runs in reverse order. Interviewers love these because they show
whether you have actually written Go or only read about it.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's shop has a wall of **labelled jars**. Each jar
has a **label** that says what may go inside: whole numbers only, decimal
numbers only, text only, yes/no only. A brand-new jar is never dirty: it comes
with a **default filling** (0, 0.0, empty text, "no"). To move rice from a
"decimal" jar into a "whole number" jar you must **pour it yourself**, and the
broken grains (the decimals) fall off. Text is kept in a **row of tiny boxes**
(bytes); a simple letter like `R` fills one box, but the rupee sign `₹` needs
three boxes side by side. The shop has **one** conveyor belt for repeated work
(the `for` loop), a **sorting counter** that sends each item to the first
matching basket (`switch`), and a **spike for "do later" notes** (`defer`): the
note you push on last is the one you pull off first.

- variable = a jar with a label (holds one value of one type)
- type (`int`, `float64`, `string`, `bool`) = what the label allows inside
- zero value = the default filling of a new jar (0, 0.0, "", false, never garbage)
- `var x int` = take a new jar and write the label yourself
- `x := 12` = take a new jar and let Go write the label from what you put in (int)
- conversion `float64(qty)` = pouring into a different jar on purpose (Go never pours for you)
- byte = one tiny box in the row (a number 0-255)
- rune = one real character (1 to 4 boxes in UTF-8)
- `for` = the one conveyor belt (counter style, while style, forever, or `range`)
- `switch` = the sorting counter (first matching basket wins, no falling into the next)
- `defer` = a note on the "do later" spike (runs when the function ends, last note first)

Ways to make and fill a jar, and how the one loop can run:

```
written as                    meaning                                  result
----------------------------  ---------------------------------------  ---------------------------
var count int                 new jar, label int, default filling      count = 0
var name string               new jar, label string                    name = ""
stock := 12                   new jar, label guessed from 12           stock is int, = 12
rate := 4.5                   label guessed from 4.5                   rate is float64
stock = 15                    put new value in an EXISTING jar         stock = 15
stock := 20  (same scope)     ERROR: no new jar on the left of :=      does not compile
const Paid = 1                a value fixed at compile time            cannot be changed

for i := 0; i < 3; i++ {}     counter belt                             i = 0, 1, 2
for stock > 0 {}              while-style belt                         runs while true
for {}                        forever belt                             needs break or return
for i, v := range names {}    walk a slice                             index + copy of value
for i, r := range "₹45" {}    walk a string by RUNE                    byte index + rune
for i := range 3 {}           walk 0..2 (Go 1.22+)                     i = 0, 1, 2
```

🎬 **What the program does, step by step.** Three small programs, every round
shown.

```
SumDigits(4072): add up the digits         state after the line
-----------------------------------------  --------------------------------------------
n := 4072; sum := 0                        n = 4072, sum = 0
for n > 0 {                                check 4072 > 0 -> true, enter
  round 1: sum += n % 10                     4072 % 10 = 2  -> sum = 2
           n /= 10                           4072 / 10 = 407 (integer division drops .2)
  round 2: sum += 407 % 10 = 7               sum = 9,  n = 40
  round 3: sum += 40 % 10 = 0                sum = 9,  n = 4
  round 4: sum += 4 % 10 = 4                 sum = 13, n = 0
  round 5: check 0 > 0 -> false              loop stops
return sum                                 returns 13

for i, r := range "₹45"                    the string is 5 bytes: e2 82 b9 34 35
  round 1: i = 0, r = '₹' (8377)             '₹' used bytes 0,1,2, so the next index is 3
  round 2: i = 3, r = '4' (52)               one byte
  round 3: i = 4, r = '5' (53)               one byte
  round 4: no bytes left                     loop stops
len("₹45") = 5   runes = 3                 len counts BYTES, not characters

func closeShop() {
  print "open shop"                        output: open shop
  defer print "lock the door"              spike: [lock]
  defer print "switch off lights"          spike: [lock, lights]
  for i := range 3 { defer print i }
    round 1: i = 0                           spike: [lock, lights, 0]
    round 2: i = 1                           spike: [lock, lights, 0, 1]
    round 3: i = 2                           spike: [lock, lights, 0, 1, 2]
    round 4: i would be 3, not < 3           loop stops
  print "serve customers"                  output: serve customers
}  function ends -> empty the spike top first:
                                           2, 1, 0, switch off lights, lock the door
```

What if you write `total := qty * price` with `qty` an `int` and `price` a
`float64`? Go refuses to compile ("mismatched types int and float64"): you
must write `float64(qty) * price` yourself, and that is exactly what stops
silent rounding bugs in money code.

## Learn

### 1. Declaring variables and zero values
```go
package main

import "fmt"

func main() {
	var count int
	var price float64
	var name string
	var open bool
	fmt.Printf("count=%v price=%v name=%q open=%v\n", count, price, name, open)

	stock := 12        // Go infers int
	rate := 4.5        // Go infers float64
	owner := "Ravi"    // Go infers string
	fmt.Printf("%T %T %T\n", stock, rate, owner)

	stock = 15 // = changes an existing variable
	// stock := 20 would fail here: no new variables on left side of :=
	fmt.Println(stock)
}
```

```
count=0 price=0 name="" open=false
int float64 string
15
```

Step by step:
1. `var count int` makes a variable with its **zero value**. In C++ a local
   `int x;` holds garbage; in Go it is always `0`. Strings start as `""`, bools
   as `false`, pointers, slices and maps as `nil`.
2. `:=` declares **and** assigns, and guesses the type. You can use it only
   inside functions. At package level you must write `var`.
3. `=` only assigns to a variable that already exists.
4. `%T` prints a value's type, `%q` prints a string with quotes (so you can see
   an empty one).

### 2. The basic types
| Type | Holds | Example | Zero |
|---|---|---|---|
| `int` | whole numbers, 64-bit on servers | `450` | `0` |
| `float64` | decimals | `49.5` | `0` |
| `string` | read-only bytes, usually UTF-8 text | `"Ravi"` | `""` |
| `bool` | true or false | `true` | `false` |
| `byte` | another name for `uint8`, one byte 0-255 | `'A'` | `0` |
| `rune` | another name for `int32`, one Unicode character | `'₹'` | `0` |

There are also sized types (`int8`, `int32`, `uint64`, `float32`) for files,
network protocols and memory-tight code. For everyday code use `int` and
`float64`. For money, store whole paise as `int` (`45000` for ₹450.00) rather
than `float64`, because decimals in binary are not exact.

### 3. No automatic conversion
```go
qty := 3
price := 49.5
total := qty * price
```

```
./main.go:8:11: invalid operation: qty * price (mismatched types int and float64)
```

C++ would quietly convert `qty` to double. Go makes you say it:

```go
qty := 3
price := 49.5
total := float64(qty) * price // convert the int first
fmt.Println("total:", total)

r := 7.99
fmt.Println("int(r) =", int(r)) // conversion cuts off the decimals

n := 65
fmt.Println(string(rune(n)), strconv.Itoa(n)) // "A" vs "65"

m, err := strconv.Atoi("42x") // text -> int can fail
fmt.Println(m, err)
```

```
total: 148.5
int(r) = 7
A 65
0 strconv.Atoi: parsing "42x": invalid syntax
```

1. `float64(qty)` is a **conversion**: `T(x)` makes a new value of type `T`.
2. `int(7.99)` is `7`: it truncates, it does not round.
3. `string(rune(65))` is the character "A"; to get the text "65" use
   `strconv.Itoa`. Text to number is `strconv.Atoi`, which can fail, so it
   returns an `error` too.

### 4. Constants and iota
```go
const ShopName = "Ravi Stores"

type Status int

const (
	Pending Status = iota // 0
	Paid                  // 1
	Shipped               // 2
	Delivered             // 3
)

const (
	_  = iota             // skip 0
	KB = 1 << (10 * iota) // 1 << 10
	MB                    // 1 << 20
)
```

Printing `ShopName, Pending, Paid, Shipped, Delivered`, then `KB, MB`, then
`Shipped` with `%v %T`:

```
Ravi Stores 0 1 2 3
1024 1048576
2 main.Status
```

`iota` is a counter that starts at 0 in each `const ( ... )` block and goes up
by one per line. A line with no `=` repeats the previous expression with the
new `iota`. This is Go's enum. `type Status int` makes a new named type so you
cannot mix a `Status` with a plain number by accident.

### 5. Strings are bytes, runes are characters
```go
price := "₹45"
fmt.Println(len(price), utf8.RuneCountInString(price))
fmt.Println(price[0], price[1], price[2], price[3])
for i, r := range price {
	fmt.Printf("index %d: %c (rune %d, %d bytes)\n", i, r, r, utf8.RuneLen(r))
}
var b byte = price[3]
var r rune = '₹'
fmt.Printf("%T %T %c %c\n", b, r, b, r)
fmt.Println(len("Go🚀"), utf8.RuneCountInString("Go🚀"), []byte("Go🚀"))
```

```
5 3
226 130 185 52
index 0: ₹ (rune 8377, 3 bytes)
index 3: 4 (rune 52, 1 bytes)
index 4: 5 (rune 53, 1 bytes)
uint8 int32 4 ₹
6 3 [71 111 240 159 154 128]
```

1. `len` counts **bytes**. `₹` takes 3 bytes in UTF-8, so `len("₹45")` is 5.
2. `price[0]` is one **byte** (226), not a character.
3. `range` over a string walks **runes**: the index jumps from 0 to 3.
4. `byte` is `uint8`, `rune` is `int32`. The rocket emoji takes 4 bytes.
5. To reverse or cut text safely by characters, convert to `[]rune` first.

### 6. if with a short statement
```go
if v, err := strconv.Atoi("120"); err == nil {
	fmt.Println("parsed", v)
} else {
	fmt.Println("bad number:", err)
}
// v and err do not exist here: they belong to the if
```

Output: `parsed 120`. The part before `;` runs first, and its variables live
only inside the `if`/`else`. You will write `if err := do(); err != nil {` a
thousand times. No parentheses around the condition; braces are required.

### 7. for is the only loop
```go
for i := 0; i < 3; i++ { fmt.Print(i, " ") }          // 1. classic
stock := 10
for stock > 0 { stock -= 4; fmt.Print(stock, " ") }   // 2. while-style
n := 0
for {                                                   // 3. forever
	n++
	if n%2 == 0 { continue }
	if n > 7 { break }
	fmt.Print(n, " ")
}
names := []string{"Ravi", "Anu", "Kumar"}
for i, name := range names { fmt.Printf("%d:%s ", i, name) } // 4. range
for i := range 3 { fmt.Print(i, " ") }                 // 5. range over int
```

(One line per loop here to save space; `gofmt` puts each body on its own lines,
and the real program printed a newline after each loop.)

```
0 1 2 
6 2 -2 
1 3 5 7 
0:Ravi 1:Anu 2:Kumar 
0 1 2 
```

Notice loop 2 prints `-2`: the check happens **before** each round, and the
round that started at 2 still subtracted 4. Since Go 1.22 each round gets a
**fresh** loop variable, so closures and goroutines that capture `i` see that
round's value.

### 8. switch: no fallthrough by default
```go
func grade(marks int) string {
	switch {
	case marks >= 90:
		return "A"
	case marks >= 75:
		return "B"
	case marks >= 50:
		return "C"
	default:
		return "F"
	}
}
```

`92->A 85->B 78->B 40->F`. A `switch` with no value tests each `case` as a
condition, top to bottom, and stops at the **first** true one. Unlike C++, you
never write `break`; to fall into the next case you must write `fallthrough`
(rare). One case can list several values: `case "sat", "sun":`.

### 9. Functions with several results, and defer
```go
func divmod(a, b int) (int, int) { return a / b, a % b }

func split(rupees int) (notes500, rest int) { // named results
	notes500 = rupees / 500
	rest = rupees % 500
	return // sends notes500 and rest back
}
```

`divmod(17, 5)` gives `3 2`, `split(1730)` gives `3 230`, and
`_, onlyRest := divmod(17, 5)` keeps only `2` (`_` throws a value away). This
is how Go returns errors: `value, err := f()`.

`defer` schedules a call for when the function returns, last-in first-out.
Running `closeShop` from the trace above really prints:

```
open shop
serve customers
deferred loop 2
deferred loop 1
deferred loop 0
deferred 2: switch off lights
deferred 1: lock the door
back in main
```

You will use `defer f.Close()`, `defer mu.Unlock()` and `defer rows.Close()`
right after acquiring something, so the cleanup cannot be forgotten on an early
`return`.

## Do it
The lab is a small package of functions checked by table tests: `Grade` with
`switch`, `FizzBuzz` with a classic loop and `strconv`, `SumDigits` with a
while-style loop, `ByteAndRuneCount` with named results, and `Reverse` that
must not break the rupee sign or an emoji.

## Check yourself
The quiz covers zero values, `:=` vs `=`, conversions, `iota`, bytes vs runes,
the forms of `for`, `switch` without fallthrough, and the order `defer` runs in.

## Interview angle
Expect "what does `len` return for a string with emoji?", "why is there no
while loop?", "in what order do deferred calls run, and when are their
arguments evaluated?", and "why does Go have no implicit conversions?". A strong
answer uses the words byte, rune and UTF-8 correctly, knows that deferred
arguments are evaluated at the `defer` line, and explains how explicit
conversion prevents money and overflow bugs.
