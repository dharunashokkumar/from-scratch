### Q: How do you write tests in Go? Walk me through a table-driven test.
**Mode:** no-ai

Tests live in `_test.go` files next to the code and are plain functions
`func TestX(t *testing.T)`; `go test` builds and runs them. For a function with
many input/output cases I write a table:

```go
tests := []struct {
	name    string
	paise   int
	percent int
	want    int
	wantErr bool
}{
	{"ten percent", 1000, 10, 900, false},
	{"rounds down", 999, 10, 900, false},
	{"hundred", 500, 100, 0, false},
	{"over hundred", 500, 101, 0, true},
}
for _, tc := range tests {
	t.Run(tc.name, func(t *testing.T) {
		got, err := Discount(tc.paise, tc.percent)
		if tc.wantErr {
			if !errors.Is(err, ErrBadPercent) {
				t.Fatalf("err = %v, want ErrBadPercent", err)
			}
			return
		}
		if err != nil || got != tc.want {
			t.Errorf("Discount(%d, %d) = %d, %v; want %d", tc.paise, tc.percent, got, err, tc.want)
		}
	})
}
```

Each row is a named subtest, so the output says which case failed and
`go test -run 'TestDiscount/over'` reruns one. Adding a case is one line. I pick
rows deliberately: normal values, boundaries (0, 100), rounding, and every
error path. Messages always say input, got and want.

**Follow-ups:**
- When do you use t.Fatalf instead of t.Errorf? (When the rest of the test cannot give useful information, e.g. err != nil so the result is meaningless.)
- What changed in Go 1.22 that matters for table tests? (Each loop iteration has a new tc variable, so closures and parallel subtests no longer share one.)

### Q: What does test coverage tell you, and what doesn't it?
**Mode:** no-ai

`go test -cover` reports the share of statements executed by the tests;
`-coverprofile` plus `go tool cover -func` or `-html` show which lines never ran.
That is useful for finding untested branches, typically error paths. It does
not tell you whether any result was checked: a test that calls every function
and asserts nothing has 100% coverage. It also says nothing about inputs that
were never tried, like an empty string or a huge number, or about concurrency.

I treat coverage as a smoke detector: a low number in core logic is a red
flag, but I do not chase 100%. To judge test quality I use mutation testing
(change `>` to `>=` and see if a test fails), review the cases against the
spec, and add fuzzing for parsers and other string-heavy code.

**Follow-ups:**
- How do you measure coverage across packages? (-coverpkg=./... so one package's tests count for code in others.)
- Would you fail CI on a coverage threshold? (Maybe on a floor for critical packages, with the warning that people then write assert-nothing tests to hit the number.)

### Q: How do benchmarks work in Go, and how do you read the output?
**Mode:** no-ai

A benchmark is `func BenchmarkX(b *testing.B)` with the code in
`for b.Loop() { ... }` (Go 1.24+; older code loops `b.N` times). Run it with
`go test -run '^$' -bench X -benchmem`. The framework repeats the loop until
the timing is stable and prints a line like
`BenchmarkSlug-4  5612172  211.2 ns/op  48 B/op  3 allocs/op`: suffix `-4` is
GOMAXPROCS, then the number of rounds, time per call, bytes and heap
allocations per call. Setup before the loop is not timed with `b.Loop()`.

To compare a change I run each version several times (`-count=10`) and use
`benchstat old.txt new.txt`, because one run is noise. Allocations per op are
often the most useful number: fewer allocations usually means less GC work in
a busy server.

**Follow-ups:**
- Why must the result of the call not be optimised away, and how does b.Loop help? (The compiler could delete a call whose result is unused; b.Loop keeps the loop body's calls alive.)
- What is -benchtime=1x for? (Run each benchmark once, e.g. in CI to make sure benchmarks still compile and run.)

### Q: What is fuzzing and when would you use it in a backend?
**Mode:** no-ai

A fuzz test (`func FuzzX(f *testing.F)`) has seed inputs (`f.Add`) and a
function `f.Fuzz(func(t *testing.T, in string) {...})` that checks properties
that must hold for every input: no panic, output only has allowed characters,
`Decode(Encode(x)) == x`, `Slug(Slug(s)) == Slug(s)`. `go test` runs only the
seeds; `go test -fuzz FuzzX -fuzztime 30s` generates new inputs guided by
coverage, minimizes any failing input and saves it in `testdata/fuzz/FuzzX/`,
where it becomes a permanent regression seed.

I use it for code that takes untrusted input: parsers (query strings, headers,
JSON-ish formats), validators, slug/escape functions, anything with string
slicing that could panic on odd UTF-8. In CI I run the seeds every time and do
longer fuzzing runs on a schedule.

**Follow-ups:**
- What argument types can a fuzz function take? (Basic types such as string, []byte, ints, floats, bool.)
- Why are properties better than expected outputs in a fuzz test? (You do not know the right output for a random input, but you know rules every output must follow.)

### Q: An AI assistant wrote these tests for Slug and says coverage is 100%. Review them.
**Mode:** ai-pair

```go
func TestSlug(t *testing.T) {
	inputs := []string{"Rice 1kg", "  Ravi's  Shop!! ", "!!!"}
	for _, in := range inputs {
		t.Run(in, func(t *testing.T) {
			t.Parallel()
			got := Slug(in)
			if got == "" && in != "!!!" {
				t.Log("empty slug")
			}
		})
	}
}

var calls int

func TestSlugCount(t *testing.T) {
	t.Parallel()
	Slug("a")
	calls++
	if calls != 1 {
		t.Fatal("expected one call")
	}
}
```

Problems:
1. No expected values: the table has inputs only. Every branch of Slug runs
   (100% coverage), but a Slug that keeps upper case or writes `--` still
   passes. Coverage is not checking.
2. `t.Log` never fails a test; it should be `t.Errorf` with input, got, want.
3. Subtest names are the raw inputs; `"!!!"` and spaces make awkward `-run`
   patterns. Use short names.
4. `TestSlugCount` tests a package-level counter, not behaviour, and the
   shared `calls` variable is a data race once parallel tests touch it;
   `go test -race` would report it if two parallel tests write it.

Fix: a table `{name, in, want}` with cases for mixed case, leading/trailing
punctuation, double spaces and only-symbols, `t.Errorf` with got/want, and
delete the counter test. Proof: plant each bug (no lower-casing, no trimming,
no collapsing) in a copy of slug.go and show the old tests pass on all three
while the new table fails on each, which is exactly the lab's mutation check.

**Follow-ups:**
- Is t.Parallel in that subtest safe? (With Go 1.22+ loop variables, yes for in; but it adds nothing for microsecond tests and hides shared-state bugs.)
- How would you make the AI produce better tests next time? (Ask for the cases first, then the table, and require a planted-bug run.)
