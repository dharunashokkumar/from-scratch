---
id: go-slices-maps
title: Slices and maps
track: go-backend
level: 0
minutes: 35
prerequisites: [go-types-control-flow]
skills: [go-arrays, go-slices, go-append, go-slice-aliasing, go-maps, go-nil-map]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Almost every Go program you will write for a backend is "take a list, look
things up, build a new list": the rows from a database, the notes a user
owns, the request counts per status code. In Go those are **slices** (lists)
and **maps** (lookup tables). They look simple, and that is the trap: two
slices can quietly share the same memory, `append` sometimes copies and
sometimes does not, and writing to an empty map crashes the program.
Interviewers love these questions ("what does this print?") because the
answer shows whether you know what is really in memory.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **school notice board with numbered
pins** (the backing array) and a **sticky note** that says "my list starts at
pin 2, has 3 names on it, and I may use up to pin 6". The sticky note is the
slice. The board is where the names really live. Many sticky notes can point
at the same board. A **map** is a different thing: a **cupboard with labelled
drawers**. You find a drawer by its label ("pen", "book"), not by its
position, and the drawers have no order.

- array = the notice board itself (fixed number of pins, never grows)
- slice = a sticky note: (start pin, how many names, how many pins I may use)
- len = how many names are on my list right now
- cap = how many pins I may use from my start pin to the end of the board
- append = add a name on the next free pin; if there is no free pin, get a BIGGER board, copy every name across, and write a new sticky note
- s[1:3] = a new sticky note pointing at the SAME board (no copying)
- copy(dst, src) = rewrite names from one board onto another board
- map = a cupboard with labelled drawers
- m["pen"] = open the drawer labelled "pen" (an empty drawer reads as 0)
- delete(m, "pen") = throw the drawer away
- nil map = a cupboard that was never built: you can look (everything reads 0) but you cannot put anything in

Ways to make and use them:

```
[3]int{85, 92, 78}       array: exactly 3 pins, copied whole when assigned   (rare in real code)
[]int{85, 92, 78}        slice: new board of 3, len 3, cap 3
make([]int, 3)           slice: board of 3 zeros, len 3, cap 3
make([]int, 0, 10)       slice: empty list, room for 10 before a new board   (use when you know the size)
var s []int              nil slice: no board yet, len 0, cap 0; append still works
s[1:3]                   same board, from index 1 up to (not incl.) 3        (shares memory!)
s[1:3:3]                 same, but cap is cut to 2: next append must copy    (full slice expression)
append(s, x)             add x; copies to a bigger board only when len == cap
copy(dst, src)           copies min(len(dst), len(src)) items, returns that count

map[string]int{}         empty cupboard, ready to use
make(map[string]int, 100) empty cupboard, room for about 100 drawers
var m map[string]int     nil map: reads give 0, WRITES PANIC
v := m[k]                0 (zero value) if the drawer does not exist
v, ok := m[k]            ok tells you if the drawer exists                  (use this!)
delete(m, k)             remove; deleting a missing key is fine
for k, v := range m      visits every drawer in a RANDOM order, different each run
```

🎬 **What the program does, step by step.** Ravi's class adds five names to
an empty list, then counts words in "ravi anu ravi". The numbers are from a
real run in the lab image (Go 1.26).

```
line                                      state after it
---------------------------------------   -----------------------------------------------------
var names []string                        names: nil   len=0 cap=0   board: none
names = append(names, "Ravi")             no room (0 == 0) -> new board of 1, copy 0 names
                                          names: len=1 cap=1   board A: [Ravi]
names = append(names, "Anu")              no room (1 == 1) -> new board of 2, copy Ravi
                                          names: len=2 cap=2   board B: [Ravi Anu]   (board A is garbage now)
names = append(names, "Kumar")            no room (2 == 2) -> new board of 4, copy 2 names
                                          names: len=3 cap=4   board C: [Ravi Anu Kumar _]
names = append(names, "Priya")            room! (3 < 4) -> write on pin 3, NO copy
                                          names: len=4 cap=4   board C: [Ravi Anu Kumar Priya]
names = append(names, "Meena")            no room (4 == 4) -> new board of 8, copy 4 names
                                          names: len=5 cap=8   board D: [Ravi Anu Kumar Priya Meena _ _ _]

two := names[1:3]                         two: len=2 cap=7   same board D, pins 1-2: [Anu Kumar]
two[0] = "ANU"                            board D: [Ravi ANU Kumar Priya Meena _ _ _]
                                          names[1] is now "ANU" too: one board, two sticky notes

counts := map[string]int{}                counts: {}
for _, w := range Fields("ravi anu ravi")   words: [ravi anu ravi]
   round 1: w="ravi"  counts["ravi"]++    drawer "ravi" missing -> reads 0 -> becomes 1   counts: {ravi:1}
   round 2: w="anu"   counts["anu"]++     drawer "anu" missing -> 0 -> 1                  counts: {ravi:1 anu:1}
   round 3: w="ravi"  counts["ravi"]++    drawer "ravi" has 1 -> 2                         counts: {ravi:2 anu:1}
   round 4: no words left -> loop stops
n, ok := counts["kumar"]                  n=0 ok=false  (no drawer, nothing created)
```

What if you write `var counts map[string]int` instead of `counts :=
map[string]int{}`? Round 1 crashes with `panic: assignment to entry in nil
map`, because you tried to put something in a cupboard that was never built.

## Learn

### 1. Arrays: the fixed board (you will rarely use them directly)
An array has its length in its type: `[3]int` and `[4]int` are different
types. Assigning an array **copies every element**, like `std::array` in C++.

```go
a := [3]int{85, 92, 78}
b := a     // full copy
b[0] = 0
fmt.Println("a:", a, "b:", b)
```
```
a: [85 92 78] b: [0 92 78]
```
Real code uses slices almost everywhere. Arrays matter because **every slice
sits on top of an array**.

### 2. A slice is three numbers
A slice value is a tiny struct: a pointer to an element of an array, a
length and a capacity. Think of it as a view, not a container. Compare with
C++: a `std::vector` owns its memory; a Go slice is closer to a
`std::span` that can also grow.

Walk through it:
1. `marks := []int{85, 92, 78, 60, 99}` makes an array of 5 and a slice
   with len 5, cap 5 pointing at element 0.
2. `top := marks[1:3]` makes a **new slice header** pointing at element 1:
   len = 3 - 1 = 2, cap = 5 - 1 = 4 (from element 1 to the end of the array).
3. `top[0] = 100` writes into the shared array, so `marks` sees it.

```go
marks := []int{85, 92, 78, 60, 99}
top := marks[1:3]
fmt.Println("top:", top, "len", len(top), "cap", cap(top))
top[0] = 100
fmt.Println("marks after top[0]=100:", marks)
```
```
top: [92 78] len 2 cap 4
marks after top[0]=100: [85 100 78 60 99]
```
Rule: **slicing never copies.** If you need an independent copy, make one:
`c := make([]int, len(s)); copy(c, s)`, or `slices.Clone(s)`.

### 3. How `append` grows a slice
`s = append(s, x)` does this, in order:
1. If `len(s) < cap(s)`: write `x` into the next slot of the **same** array,
   return a header with len + 1. No copy, no allocation.
2. Otherwise: allocate a **bigger** array, copy all old elements over, write
   `x`, return a header pointing at the new array. The old array is left
   alone (and freed later by the garbage collector if nobody uses it).
3. You **must** keep the result: `append(s, x)` without `s =` throws the new
   header away. `go vet` does not catch this, but the compiler rejects an
   unused `append` call result.

How much bigger? For small slices the capacity roughly doubles; past about
256 elements it grows by about 1.25x plus a bit, and the runtime rounds up to
its memory size classes. Real numbers from the lab image:

```
append Ravi   len=1 cap=1 [Ravi]
append Anu    len=2 cap=2 [Ravi Anu]
append Kumar  len=3 cap=4 [Ravi Anu Kumar]
append Priya  len=4 cap=4 [Ravi Anu Kumar Priya]
append Meena  len=5 cap=8 [Ravi Anu Kumar Priya Meena]
```
Do not memorise exact capacities: they depend on the Go version and the
element size. Since Go 1.25 a small slice that never leaves its function may
even start with cap 4, because the compiler can put the first small array on
the stack. In the lab you will print the real jumps yourself. What you must
know: **growth happens in jumps, and after a jump the slice points at a
different array.**

If you know the final size, allocate once:
`out := make([]Note, 0, len(rows))` and then `append` never copies.

### 4. The shared-array trap
Because `append` writes into spare capacity when there is some, two appends
to the same base can overwrite each other:

```go
base := make([]int, 3, 10) // [0 0 0], room for 7 more
x := append(base, 1)       // writes 1 into slot 3 of base's array
y := append(base, 2)       // writes 2 into the SAME slot 3
fmt.Println("x:", x, "y:", y)
```
```
x: [0 0 0 2] y: [0 0 0 2]
```
`x` "changed" even though nobody touched `x`. This bites real services when
a helper appends to a slice it was given (for example, adding a default tag to
a caller's tag list). Fixes:
1. Copy first: `out := make([]int, len(base), len(base)+1); copy(out, base); out = append(out, 1)`.
2. Cap the capacity: `append(base[:len(base):len(base)], 1)`. The full slice
   expression `s[low:high:max]` sets cap = max - low, so there is no spare
   room and `append` must allocate.

### 5. Nil slice vs empty slice
`var s []int` is **nil**: len 0, cap 0, no array. `s := []int{}` is empty but
not nil. `len`, `range` and `append` treat them the same, so most code does
not care. Two places do care: `s == nil` checks, and JSON, where a nil slice
encodes as `null` and an empty one as `[]` (lesson 15). For an API that
returns a list, return `[]Note{}` when there is nothing.

### 6. Maps: lookup by key
A map is a hash table: Go hashes the key to find a bucket, so lookups, inserts
and deletes are O(1) on average. Keys must be comparable (`==` works):
strings, numbers, booleans, structs of those. Slices and maps cannot be keys.

```go
stock := map[string]int{"pen": 10, "book": 3}
stock["pen"] -= 2
stock["bag"] = 5
n, ok := stock["lamp"]
fmt.Println("stock:", stock, "lamp:", n, ok, "len:", len(stock))
delete(stock, "book")
fmt.Println("after delete:", stock)
```
```
stock: map[bag:5 book:3 pen:8] lamp: 0 false len: 3
after delete: map[bag:5 pen:8]
```
Step by step:
1. Reading a missing key returns the **zero value** (0 here) and does not
   create the key. That is why `counts[w]++` works on a new word.
2. `v, ok := m[k]` is how you tell "stored 0" from "not there".
3. `fmt.Println` prints maps with sorted keys, but `for k, v := range m`
   visits them in a **random order that changes between runs**. If you need
   an order, copy the keys into a slice and sort it (`slices.Sort` or
   `sort.Slice`). The lab's `TopN` does exactly that.

### 7. The nil map panic
```go
var m map[string]int
fmt.Println("read nil map:", m["x"], len(m))
m["x"] = 1
```
```
read nil map: 0 0
recovered: assignment to entry in nil map
```
(The program used `recover` to print the panic instead of crashing.) Reading
a nil map is safe; writing panics. The usual cause is a struct with a map
field that the constructor forgot to `make`:

```go
type Cache struct{ items map[string]string }
func NewCache() *Cache { return &Cache{items: map[string]string{}} } // without this: panic on first Set
```

### 8. Maps are not safe for concurrent writes
If two goroutines write the same map at the same time, the runtime stops the
whole program with `fatal error: concurrent map writes` (it cannot be
recovered). Lesson 11 fixes this with a mutex. For now: one goroutine per
map, or a lock.

### 9. Handy helpers from the standard library
- `slices.Contains(s, x)`, `slices.Index(s, x)`, `slices.Sort(s)`,
  `slices.SortFunc(s, cmp)`, `slices.Clone(s)`, `slices.Equal(a, b)`
- `maps.Keys(m)` (an iterator: `slices.Sorted(maps.Keys(m))` gives sorted keys),
  `maps.Clone(m)`
- `clear(m)` empties a map; `clear(s)` zeroes a slice's elements.

## Do it
Open the lab. In the `example.com/words` module you will count words with a
map, rank the top words (a map has no order, so you sort a slice of keys),
remove duplicates with a "seen" map, print how `append` really grows a slice,
and fix a helper that corrupts its caller's data through a shared array.
`go test` checks every step.

## Check yourself
Take the quiz: len and cap after slicing, what `append` returns, the
shared-array trap, comma-ok lookups, map order, and nil maps.

## Interview angle
Expect "what does this print?" snippets with slicing and `append`, and "why
did this program panic?" with a nil map. A strong answer draws the slice
header (pointer, len, cap) and the backing array, says when `append` copies
(only when len == cap), and names the fix (copy or a full slice expression).
For maps, mention the zero-value read, comma-ok, random iteration order, and
that concurrent writes need a mutex.
