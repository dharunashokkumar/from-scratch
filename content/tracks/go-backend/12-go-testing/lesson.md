---
id: go-testing
title: Testing in Go - table tests, subtests, examples, benchmarks, coverage and fuzzing
track: go-backend
level: 1
minutes: 50
prerequisites: [go-errors, go-packages]
skills: [go-test, go-table-driven-tests, go-subtests, go-test-helpers, go-examples, go-benchmarks, go-coverage, go-fuzzing]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Go ships its test tool in the box: no framework to install, no test runner to
configure. `go test` finds your tests, compiles them with your package, runs
them and prints PASS or FAIL. Every Go team expects table-driven tests with
subtests, and every interviewer who gives you a coding round will ask "how do
you know it works?". In this lesson the tables turn: the code is already
correct, and **you** write the tests. The lab then plants small bugs in the
code and checks that your tests catch them, which is exactly what a good test
suite is for.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's shop has a **quality inspector** at the
packing table. Before any product goes out, the inspector takes a **printed
checklist** (one row per check: input, what it should look like), tries each
row, and marks it. A failed row gets a **red mark**. Some problems are so bad
the inspector **stops inspecting that product** right away. The inspector also
keeps a **stopwatch** for speed checks, a **highlighter** to mark which steps
of the packing manual were actually used today, and sometimes lets a
**mischievous kid** throw random junk at the machine to see if it breaks.

- `go test` = call the inspector: find every `*_test.go` file, build, run, report
- `func TestXxx(t *testing.T)` = one inspection card (name must start with `Test`)
- `t` = the inspector's pen: it writes marks and decides PASS/FAIL
- `t.Errorf` = red mark, **keep going** with the rest of this card
- `t.Fatalf` = red mark, **stop this card now** (later lines are skipped)
- table-driven test = the printed checklist: a slice of structs, one row per case
- `t.Run(name, ...)` = give each row its own small named card (a subtest)
- `t.Helper()` = an assistant who says "the problem is on THAT row", not "on my clipboard"
- `t.Cleanup(f)` / `t.TempDir()` = "put back afterwards" notes / a scratch table that is cleared after
- `t.Parallel()` = several inspectors working at the same time
- `ExampleXxx` + `// Output:` = the sample in the brochure, which is also checked
- `BenchmarkXxx(b *testing.B)` with `b.Loop()` = the stopwatch
- coverage = the highlighter: which lines of the code ran during the tests
- `FuzzXxx(f *testing.F)` = the kid with random junk; any crash or broken rule is saved

The kinds of test functions:

```
signature                          run by                         passes when
---------------------------------  -----------------------------  --------------------------------------
func TestSlug(t *testing.T)        go test                        no t.Error/t.Fatal was called
func ExampleFormatPaise()          go test                        printed text == the // Output: lines
func BenchmarkSlug(b *testing.B)   go test -bench .               (measures ns/op, B/op, allocs/op)
func FuzzSlug(f *testing.F)        go test (seeds only)           every seed passes
                                   go test -fuzz FuzzSlug         no generated input fails, until -fuzztime
t.Errorf / t.Error                 inside any test                marks FAIL, continues
t.Fatalf / t.Fatal                 inside any test                marks FAIL, stops this test (or subtest)
t.Skip("why")                      inside any test                stops it, reported as SKIP, not FAIL
```

🎬 **What the program does, step by step.** `slug.go` has a bug: two spaces
become `--`. We run `go test -v` on a table with three rows (real output is in
Learn section 2).

```
line / event                                  state after it
--------------------------------------------  --------------------------------------------------------
go test -v                                    go tool compiles slug.go + slug_test.go into one test binary
TestSlug starts                               t = card "TestSlug", status PASS so far
tests := []struct{name, in, want string}{...} tests has 3 rows (len 3)
for _, tc := range tests  (round 1)           tc = {"mixed case", "Rice 1KG", "rice-1kg"}
   t.Run("mixed case", ...)                   new card "TestSlug/mixed_case"
   got := Slug("Rice 1KG")                    got = "rice-1kg"
   got != tc.want ?                           false -> no mark -> subtest PASS
for ... (round 2)                             tc = {"edges", "  Ravi's Shop!! ", "ravi-s-shop"}
   t.Run("edges", ...)                        card "TestSlug/edges"
   got := Slug("  Ravi's Shop!! ")            got = "ravi-s-shop"
   got != tc.want ?                           false -> subtest PASS
for ... (round 3)                             tc = {"double space", "dal  500g", "dal-500g"}
   t.Run("double space", ...)                 card "TestSlug/double_space"
   got := Slug("dal  500g")                   got = "dal--500g"   (the bug)
   got != tc.want ?                           true -> t.Errorf(...) -> red mark, line 17 printed
   end of subtest func                        subtest FAIL; Errorf did not stop the loop
for ... (round 4)                             no rows left -> loop stops
TestSlug ends                                 one subtest failed -> parent TestSlug is FAIL too
go test prints                                "--- FAIL: TestSlug", "FAIL", exit status 1
```

Without `t.Run`, the same failure would only say "TestSlug failed at line 17",
and with `t.Fatalf` instead of `t.Errorf` (and no subtests) the first bad row
would hide every row after it.

## Learn

### 1. Your first test
A test lives in a file that ends in `_test.go`, in the same folder as the code.
`go build` ignores these files; `go test` compiles them together with the
package. Each test is `func TestSomething(t *testing.T)`:

```go
package pricing

import "testing"

func TestSlugFirst(t *testing.T) {
	got := Slug("Rice  1kg")
	want := "rice-1kg"
	if got != want {
		t.Errorf("Slug(%q) = %q, want %q", "Rice  1kg", got, want)
	}
}
```

(All tests in sections 1 and 3 live in one `slug_test.go`, run against a Slug
with a planted bug, so the line numbers in the outputs count from the top of
that whole file.) There is no `assert` library in the standard library: you write a plain `if`
and a message that says **input, got, want**. Run against the buggy Slug, real
output:

```
=== RUN   TestSlugFirst
    slug_test.go:12: Slug("Rice  1kg") = "rice--1kg", want "rice-1kg"
--- FAIL: TestSlugFirst (0.00s)
```

`t.Error` vs `t.Fatal`, real output of a test that calls both:

```go
func TestErrorVsFatal(t *testing.T) {
	t.Error("first problem: Error marks the test failed and KEEPS GOING")
	t.Log("this line still runs")
	t.Fatal("second problem: Fatal marks it failed and STOPS this test")
	t.Log("this line never runs")
}
```

```
=== RUN   TestErrorVsFatal
    slug_test.go:17: first problem: Error marks the test failed and KEEPS GOING
    slug_test.go:18: this line still runs
    slug_test.go:19: second problem: Fatal marks it failed and STOPS this test
--- FAIL: TestErrorVsFatal (0.00s)
```

Use `Fatal` when the rest of the test makes no sense (the error was not nil,
so the result is garbage). Use `Error` when the next checks still tell you
something.

### 2. Table-driven tests with subtests
The Go way: a slice of cases, one loop, and `t.Run` for each case so each row
has its own name, its own PASS/FAIL, and can be run alone:

```go
package pricing

import "testing"

func TestSlug(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"mixed case", "Rice 1KG", "rice-1kg"},
		{"edges", "  Ravi's Shop!! ", "ravi-s-shop"},
		{"double space", "dal  500g", "dal-500g"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Slug(tc.in)
			if got != tc.want {
				t.Errorf("Slug(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
```

Real output of `go test -v` against the buggy Slug:

```
=== RUN   TestSlug
=== RUN   TestSlug/mixed_case
=== RUN   TestSlug/edges
=== RUN   TestSlug/double_space
    slug_test.go:17: Slug("dal  500g") = "dal--500g", want "dal-500g"
--- FAIL: TestSlug (0.00s)
    --- PASS: TestSlug/mixed_case (0.00s)
    --- PASS: TestSlug/edges (0.00s)
    --- FAIL: TestSlug/double_space (0.00s)
FAIL
exit status 1
FAIL	example.com/pricing	0.002s
```

Step by step:
1. Spaces in subtest names become `_`: `TestSlug/double_space`.
2. `go test -run 'TestSlug/double'` runs only that row (the `-run` pattern is a
   regular expression, matched per level, split at `/`).
3. Since Go 1.22 each loop round has its own `tc` variable, so a subtest that
   runs later (for example with `t.Parallel()`) still sees its own row.
4. Adding a case = adding one line to the table. That is why reviewers love it.

### 3. Helpers, cleanup, temp dirs, parallel
`t.Helper()` makes a failure point at the **caller's** line. Two identical
helpers, the first without `t.Helper()`, called from lines 37 and 38:

```go
func checkNoHelper(t *testing.T, in, want string) {
	if got := Slug(in); got != want {
		t.Errorf("Slug(%q) = %q, want %q", in, got, want)
	}
}

func checkSlug(t *testing.T, in, want string) {
	t.Helper()
	if got := Slug(in); got != want {
		t.Errorf("Slug(%q) = %q, want %q", in, got, want)
	}
}

func TestHelpers(t *testing.T) {
	checkNoHelper(t, "a  b", "a-b")
	checkSlug(t, "a  b", "a-b")
}
```

```
=== RUN   TestHelpers
    slug_test.go:25: Slug("a  b") = "a--b", want "a-b"
    slug_test.go:38: Slug("a  b") = "a--b", want "a-b"
--- FAIL: TestHelpers (0.00s)
```

Line 25 is inside the helper (useless when ten tests call it); line 38 is the
call that failed. `t.TempDir()` gives a fresh folder that is deleted after the
test, and `t.Cleanup(f)` registers undo work that runs after the test, last
registered first:

```go
func TestCleanupOrder(t *testing.T) {
	dir := t.TempDir()
	t.Logf("temp dir: %s", dir)
	t.Cleanup(func() { t.Log("cleanup 1 (registered first, runs last)") })
	t.Cleanup(func() { t.Log("cleanup 2 (registered last, runs first)") })
	t.Log("test body ends")
}
```

```
=== RUN   TestCleanupOrder
    slug_test.go:43: temp dir: /tmp/TestCleanupOrder451090091/001
    slug_test.go:46: test body ends
    slug_test.go:45: cleanup 2 (registered last, runs first)
    slug_test.go:44: cleanup 1 (registered first, runs last)
--- PASS: TestCleanupOrder (0.00s)
```

`t.Parallel()` at the top of a subtest pauses it and runs it later together
with the other parallel subtests. In `-v` output you see `=== PAUSE` and
`=== CONT` lines. Only use it when the cases share nothing that they change.
Put shared test files in a folder named `testdata/`: the go tool ignores it
when building, and tests read it with a relative path like
`os.ReadFile("testdata/menu.json")`.

### 4. Example tests: documentation that is checked
A function `ExampleFormatPaise()` with an `// Output:` comment is run by
`go test`, its printed text is compared with the comment, and `go doc` shows
it as an example under `FormatPaise`:

```go
func ExampleFormatPaise() {
	fmt.Println(FormatPaise(1250))
	fmt.Println(FormatPaise(1205))
	fmt.Println(FormatPaise(5))
	// Output:
	// Rs 12.50
	// Rs 12.05
	// Rs 0.05
}
```

```
$ go test -run ExampleFormatPaise -v
=== RUN   ExampleFormatPaise
--- PASS: ExampleFormatPaise (0.00s)
```

Without the `// Output:` comment the example is compiled but never run.

### 5. Benchmarks with b.Loop
A benchmark repeats the code many times and reports the time per operation.
Since Go 1.24 the loop is `for b.Loop()`: the framework decides how many rounds
and keeps the compiler from optimising your call away. `-run '^$'` skips the
normal tests, `-bench .` runs all benchmarks, `-benchmem` adds memory numbers:

```go
func BenchmarkSlug(b *testing.B) {
	for b.Loop() {
		Slug("  Ravi's  Shop!! ")
	}
}
```

```
$ go test -run '^$' -bench . -benchmem
goos: linux
goarch: amd64
pkg: example.com/pricing
cpu: Intel(R) Xeon(R) Processor @ 2.10GHz
BenchmarkSlug-4   	 5612172	       211.2 ns/op	      48 B/op	       3 allocs/op
PASS
```

Read it: ran 5,612,172 rounds on 4 CPUs (`-4`), 211 nanoseconds each, 48 bytes
and 3 heap allocations per call. Older code writes `for i := 0; i < b.N; i++`;
it works, but `b.Loop()` is the modern form.

### 6. Coverage
`go test -cover` prints the share of statements your tests ran.
`-coverprofile` saves the detail and `go tool cover -func` lists it per
function. Real output for the finished lab:

```
$ go test -cover
PASS
coverage: 100.0% of statements
$ go test -coverprofile=c.out && go tool cover -func=c.out
example.com/pricing/discount.go:18:	Discount	100.0%
example.com/pricing/format.go:9:	FormatPaise	100.0%
example.com/pricing/receipt.go:16:	SaveReceipt	100.0%
example.com/pricing/slug.go:13:		Slug		100.0%
total:					(statements)	100.0%
```

`go tool cover -html=c.out` colours each line. Coverage tells you what never
ran; it does **not** tell you that your checks are good. A test that calls
every function and checks nothing has 100% coverage and catches nothing. That
is why the lab also plants bugs (mutation testing) and asks your tests to fail.

### 7. Fuzzing
A fuzz test gives Go some seed inputs and a function that must hold for **any**
input. `go test` runs only the seeds; `go test -fuzz` keeps generating new
inputs. Here the rule is "a slug never contains `--`", run against the buggy
Slug:

```go
func FuzzSlug(f *testing.F) {
	f.Add("Rice 1kg")
	f.Fuzz(func(t *testing.T, s string) {
		got := Slug(s)
		if strings.Contains(got, "--") {
			t.Fatalf("Slug(%q) = %q: contains --", s, got)
		}
	})
}
```

```
$ go test -run '^$' -fuzz '^FuzzSlug$' -fuzztime 20s
fuzz: elapsed: 0s, gathering baseline coverage: 0/1 completed
fuzz: elapsed: 0s, gathering baseline coverage: 1/1 completed, now fuzzing with 4 workers
fuzz: minimizing 47-byte failing input file
fuzz: elapsed: 0s, minimizing
--- FAIL: FuzzSlug (0.01s)
    --- FAIL: FuzzSlug (0.00s)
        slug_test.go:54: Slug("0  0") = "0--0": contains --
    
    Failing input written to testdata/fuzz/FuzzSlug/b9993959479256ea
    To re-run:
    go test -run=FuzzSlug/b9993959479256ea
FAIL
```

The fuzzer found a 47-byte input, shrank it to `"0  0"`, and saved it. The
saved file (`go test fuzz v1` / `string("0  0")`) becomes a permanent seed, so
plain `go test` now fails too until you fix the bug. Commit it as a regression
test. Good fuzz checks are **properties**: no `--`, no leading `-`, only
`a-z0-9-`, and `Slug(Slug(s)) == Slug(s)`.

## Do it
In the lab, Ravi's pricing package is finished and correct; you write
`pricing_test.go`. You build a table-driven `TestSlug` and `TestDiscount`
(with `errors.Is`), an `ExampleFormatPaise`, a `TestSaveReceipt` with
`t.TempDir()` that pushes coverage to 90% or more, a `BenchmarkSlug` with
`b.Loop()` and a `FuzzSlug` with real properties. Each check runs your tests on
the real code (they must pass) and on planted bugs (they must fail).

## Check yourself
The quiz covers `t.Error` vs `t.Fatal`, subtest names and `-run` patterns,
`t.Helper`, cleanup order, what makes an example run, reading benchmark
output, what coverage does not tell you, and what fuzzing saves.

## Interview angle
"How do you test this?" follows almost every Go coding question. A strong
answer names the cases first (normal, edges, errors), writes a table with
`t.Run`, checks errors with `errors.Is`, uses `httptest` for handlers and
`-race` for concurrent code, and knows coverage is a smell detector, not a
goal. In AI-pair rounds you will see generated tests that check nothing, test
the implementation instead of the behaviour, or share state between parallel
subtests: say why they give false confidence and how a planted bug proves it.
