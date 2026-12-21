### Q: What is the difference between a byte and a rune, and what does len() return for a string?
**Mode:** no-ai

A Go `string` is a read-only sequence of **bytes**; by convention it holds UTF-8
text. `byte` is an alias for `uint8` (one byte). `rune` is an alias for `int32`
and holds one Unicode code point (one character). In UTF-8 a character takes 1
to 4 bytes: `R` is 1 byte, `₹` is 3, the rocket emoji is 4. `len(s)` returns
the number of **bytes**, so `len("₹45")` is 5. Indexing `s[i]` gives a byte.
`for i, r := range s` decodes runes and gives the byte offset where each one
starts (0, 3, 4 for "₹45"). To count characters use
`utf8.RuneCountInString(s)`; to cut or reverse by character convert to
`[]rune` first.

**Follow-ups:**
- What does range give for invalid UTF-8 bytes? (The replacement rune U+FFFD, one byte at a time.)
- Why is `string(65)` flagged by go vet? (It converts to the character "A", which is almost never what you meant; use strconv.Itoa.)
- Is converting `[]byte(s)` free? (No, it copies, because strings are immutable.)

### Q: Go has only one loop keyword. Show the forms of for and when you use each.
**Mode:** no-ai

1. Classic: `for i := 0; i < n; i++ {}` when you need a counter.
2. While-style: `for cond {}` when you loop until something changes, like
   `for n > 0 { n /= 10 }`.
3. Forever: `for {}` with `break` or `return`, used for servers, workers and
   retry loops (`for { conn, err := ln.Accept(); ... }`).
4. `for i, v := range x {}` over slices, arrays, strings (runes), maps (random
   order), channels (until closed), integers (`range 10`, Go 1.22+) and
   iterator functions (Go 1.23+).

Since Go 1.22 each iteration has its **own** loop variable, so a closure or
goroutine started inside the loop sees that iteration's value. Before 1.22 all
iterations shared one variable, a classic bug.

**Follow-ups:**
- In `for i, v := range items`, is `v` the element or a copy? (A copy; change `items[i]` to modify the slice.)
- How do you break out of an outer loop from an inner one? (A label: `outer: for ... { for ... { break outer } }`.)

### Q: In what order do deferred calls run, and when are their arguments evaluated?
**Mode:** no-ai

Deferred calls run when the surrounding function returns (normally, by an early
`return`, or while a panic unwinds), in **last-in, first-out** order, like a
stack. The arguments are evaluated **at the `defer` line**: after
`x := 1; defer fmt.Println(x); x = 2` the deferred call prints 1. To see the
latest value, defer a closure: `defer func() { fmt.Println(x) }()`. Typical
uses: `defer f.Close()`, `defer mu.Unlock()`, `defer cancel()`,
`defer rows.Close()`, placed right after the thing is acquired. A deferred
closure can also change **named results**, which is how you wrap an error on
the way out or turn a panic into an error with `recover()`.

**Follow-ups:**
- Why is `defer f.Close()` inside a loop over 10,000 files a problem? (Nothing closes until the function returns: you can run out of file descriptors. Move the body into its own function.)
- Does defer cost much? (Since Go 1.14 open-coded defers are nearly free in the common case.)

### Q: Why does Go refuse `qty * price` when qty is int and price is float64?
**Mode:** no-ai

Go has no implicit numeric conversions, even between `int` and `int64`. Every
conversion is written as `T(x)`, so every place where a value can be rounded,
truncated or overflow is visible in the code. In C++ `int * double` silently
promotes, and `int` to `short` silently truncates; in money or size calculations
that hides bugs. The cost is a few extra characters. Constants are the
exception: an untyped constant like `3` or `0.5` takes the type it is used with,
so `price * 2` works.

**Follow-ups:**
- What does `int(7.99)` give? (7: conversion truncates toward zero, it does not round.)
- How would you store prices? (Whole paise in an int64, or a decimal library; not float64.)

### Q: An AI assistant wrote this helper to show a short product preview. Review it.
**Mode:** ai-pair

```go
// Preview returns the first 7 characters of a product title.
func Preview(title string) string {
	return title[:7]
}
```

Two bugs, both real when I ran it in Go 1.26:
1. `title[:7]` slices **bytes**, not characters. For `"Rice ₹450 per bag"`
   the result was `"Rice \xe2\x82"`: the rupee sign (3 bytes) was cut in half,
   and `utf8.ValidString` returned false. That garbage reaches the UI or a JSON
   response.
2. For a title shorter than 7 bytes it **panics**:
   `slice bounds out of range [:7] with length 3` for `"Dal"`. In an HTTP
   handler that is a 500 for one product, in a batch job it kills the run.

Fix:

```go
func Preview(title string, n int) string {
	r := []rune(title)
	if len(r) <= n {
		return title
	}
	return string(r[:n])
}
```

How I prove it: a table test with `""`, `"Dal"`, an exact-length title, a title
with `₹` at the cut point and one with an emoji, asserting
`utf8.ValidString(got)` and the expected text. A fuzz test
(`func FuzzPreview(f *testing.F)`) that checks "valid UTF-8 in, valid UTF-8 out,
never panics" finds this class of bug in seconds.

**Follow-ups:**
- Is counting runes enough for what users see as one character? (No: combining marks and emoji sequences are several runes; use a grapheme library for UI.)
- How expensive is `[]rune(title)` for a long string? (It allocates 4 bytes per rune; for previews of short titles it is fine, for big text walk with `utf8.DecodeRuneInString` and stop early.)
