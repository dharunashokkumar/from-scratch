### Q: Value receiver or pointer receiver: how do you decide?
**Mode:** no-ai

Use a **pointer receiver** when the method changes the struct (`Add`,
`Remove`, `SetDiscount`), when the struct is large (copying 2 KB on every call
is waste), or when it contains something that must not be copied, like a
`sync.Mutex` or a `bytes.Buffer` in use. Use a **value receiver** for small,
immutable-feeling types where a copy is cheap and natural: `time.Time`, a
`Point`, a `Money` value. Then keep it **consistent**: if any method of a type
needs a pointer, give them all pointer receivers, so the method set is
predictable and nobody calls a value method on a copy by accident. A value
receiver that assigns to a field compiles fine and silently loses the change,
which is why reviewers look at receivers first.

**Follow-ups:**
- Can you call a pointer method on a plain variable `var c Cart; c.Add(...)`? (Yes, Go takes `&c` because c is addressable. Not on a map element or a temporary.)
- What is in the method set of `T` vs `*T`? (T: value-receiver methods only. *T: both. This decides which one satisfies an interface.)

### Q: Is Go object-oriented? How do you reuse code without inheritance?
**Mode:** no-ai

Go has types with methods, encapsulation by package (capital letter = exported)
and polymorphism through interfaces, but **no classes and no inheritance**.
Reuse comes from **composition**: you embed one struct in another and its
fields and methods are **promoted**, so `shop.City` and `shop.Label()` work.
The embedded value is still a separate field (`shop.Address`); its methods only
see the `Address` part, there is no virtual dispatch to the outer type and no
`super`. A `Shop` is not an `Address`, so you cannot pass it where an `Address`
is expected; you pass an interface instead. This avoids deep class trees and
the fragile base class problem.

**Follow-ups:**
- What happens when the outer struct has a field with the same name as a promoted one? (The outer one shadows it; the inner one is still reachable as `s.Address.City`.)
- Two embedded types both have `Label()`. What happens? (Calling `s.Label()` is an "ambiguous selector" compile error, unless the outer type defines its own.)

### Q: What does this print and why? `b := a; b.Stock = 1; fmt.Println(a.Stock)` (a is a struct with Stock 10)
**Mode:** no-ai

It prints `10`. Assigning a struct copies every field, so `b` is a separate
value. The same happens when you pass a struct to a function or range over a
slice of structs (`for _, it := range items` gives copies). The surprise is
**reference-like fields** inside the struct: a slice, map, pointer or channel
field is copied as a small header, so both copies still point at the same
backing array or map. Changing `b.Items[0].Qty` would change `a`'s item too,
while `b.Items = append(...)` might or might not, depending on capacity. That
is why a "copy" of a struct with a map inside is not a deep copy.

**Follow-ups:**
- How would you deep-copy a struct with a slice field? (Make a new slice and `copy`, or `slices.Clone`; for nested data write a Clone method.)
- When can you compare two structs with `==`? (When every field is comparable: no slices, maps or funcs.)

### Q: Why can returning `&Cart{}` from a function be safe in Go but a bug in C++?
**Mode:** no-ai

In C++ a local object lives on the stack frame of the function, so a pointer to
it dangles after the return. Go's compiler runs **escape analysis**: if the
address of a local can outlive the function, the value is allocated on the
**heap** instead, and the garbage collector frees it only when nothing points to
it any more. So `func NewCart() *Cart { return &Cart{} }` is the normal
constructor pattern. You can see the decision with
`go build -gcflags=-m`, which prints lines like "&Cart{...} escapes to heap".
The cost is a heap allocation, which matters only in hot paths.

**Follow-ups:**
- Does Go have pointer arithmetic? (No, except through the `unsafe` package.)
- What happens on `var c *Cart; c.Owner`? (A nil pointer dereference panic.)

### Q: An AI assistant wrote this "concurrency-safe" stock counter. Review it.
**Mode:** ai-pair

```go
type Stock struct {
	mu     sync.Mutex
	counts map[string]int
}

func NewStock() Stock { return Stock{counts: map[string]int{}} }

func (s Stock) Add(name string, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counts[name] += n
}

func (s Stock) Get(name string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.counts[name]
}
```

The receivers are **values**, so every call works on a **copy** of `Stock`,
including a copy of the mutex. Each goroutine locks its own private mutex, so
the lock protects nothing. The map, however, is shared (the copy holds the same
map pointer), so 50 goroutines write the same map with no real lock. When I ran
it in Go 1.26:

- `go vet` reports `Add passes lock by value: example.com/lock.Stock contains
  sync.Mutex` (and the same for `Get`);
- a test that runs `s.Add("rice", 1)` from 50 goroutines with
  `sync.WaitGroup.Go`, under `go test -race`, prints `WARNING: DATA RACE` with
  `mapassign_faststr` in `Stock.Add`. Without `-race` it can crash with
  "concurrent map writes".

Fix: pointer receivers everywhere and a constructor that returns a pointer:
`func NewStock() *Stock` and `func (s *Stock) Add(...)`,
`func (s *Stock) Get(...)`. Then the same race test passes and `go vet` is
clean. I would keep that test in the suite and run `go test -race ./...` in CI,
because the bug compiles and usually "works" in a quick manual try.

**Follow-ups:**
- Would `sync.RWMutex` help here? (Only for read-heavy loads; it does not fix the copy bug.)
- How else could you avoid the problem? (Make the zero value useful and never copy: document "must not be copied after first use", add a `noCopy` field so vet catches copies.)
