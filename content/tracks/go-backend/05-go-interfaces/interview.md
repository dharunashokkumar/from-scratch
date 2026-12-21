### Q: How are Go interfaces different from interfaces in Java or abstract classes in C++?
**Mode:** no-ai

In Java a class must say `implements Notifier`, and in C++ a class must inherit
from an abstract base with `virtual` methods. In Go satisfaction is
**implicit**: any type whose method set contains the interface's methods
satisfies it, checked by the compiler where the value is used. Consequences:
1. The **consumer** can define the interface it needs (a `Store` with two
   methods in the notes service) and existing types, even from other packages
   or the standard library, fit without being changed.
2. Interfaces stay **small**: `io.Reader`, `io.Writer`, `fmt.Stringer`,
   `error` have one method each, and huge numbers of types satisfy them.
3. There is no type hierarchy to design up front.
At run time an interface value is two words: a pointer to type information (and
the method table) and a pointer to the data, so a call is one indirect jump.

**Follow-ups:**
- How do you make sure a type keeps satisfying an interface? (`var _ Store = (*MemStore)(nil)` compile-time assertion.)
- Can an interface embed another? (Yes: `io.ReadWriter` is `Reader` plus `Writer`.)

### Q: When is an interface value nil? Show the classic bug.
**Mode:** no-ai

An interface is nil only when **both** its dynamic type and its dynamic value
are nil. Assigning a nil pointer gives `(type *T, value nil)`, which is not nil.
The classic bug is with `error`:

```go
func check(item string, qty int) error {
	var err *StockError
	if qty == 0 {
		err = &StockError{Item: item}
	}
	return err // returns (*StockError, nil) when there is no error
}
```

The caller's `if err != nil` is true on success. I ran this in Go 1.26:
`err == nil? false (type *main.StockError, value <nil>)`. A related crash: a
`Notifier` holding a nil `*Push` passes `if n != nil` and then panics with a nil
pointer dereference inside `Notify`. Fix: return a literal `nil` on the
success path, and declare error variables as `error`, not as a concrete
pointer type.

**Follow-ups:**
- Can a method be called on a nil pointer receiver at all? (Yes, if the method does not dereference it; some types use that on purpose.)
- How do you check what is inside? (`fmt.Printf("%T %v", err, err)`, or `reflect.ValueOf(err).IsNil()` in a debugger session.)

### Q: What is the difference between a type assertion and a type switch, and when do you use each?
**Mode:** no-ai

A **type assertion** `x.(T)` checks one type. With two results,
`v, ok := x.(T)`, it never panics: on a mismatch `ok` is false and `v` is the
zero value. With one result it panics on a mismatch ("interface conversion:
interface {} is string, not int"). Use it when you expect one type, for example
checking whether a writer also has `Flush()`:
`if f, ok := w.(http.Flusher); ok { f.Flush() }`. A **type switch**
`switch x := v.(type)` checks several types in order and gives `x` the matched
type in each case; cases may be interfaces (`error`, `fmt.Stringer`) and the
first match wins. For errors specifically, use `errors.As` instead of a type
assertion, because it also looks inside wrapped errors.

**Follow-ups:**
- Why is `errors.As(err, &target)` better than `err.(*StockError)`? (It unwraps `fmt.Errorf("...: %w", err)` chains.)
- When is using `any` a smell? (When it replaces a type you know; you lose compile-time checks and need assertions everywhere.)

### Q: Why should the consumer define the interface, and how does that help testing?
**Mode:** no-ai

"Accept interfaces, return structs." The notes service needs only
`Save` and `Load`, so it declares `type Store interface { Save(...); Load(...) }`
next to the code that uses it and takes a `Store` in `NewNotes`. The Postgres
package simply returns `*PGStore`. Benefits:
- the dependency is as small as possible, so any type with those two methods
  fits: Postgres in production, `*MemStore` in local runs, a fake in tests;
- tests can simulate failures (a fake whose `Load` returns "connection
  refused") and check the service's behaviour without a database;
- the database package does not need to know who uses it, so no import cycles.
Defining a big interface in the producer package "just in case" does the
opposite: every implementation and fake must carry methods nobody calls.

**Follow-ups:**
- When is an interface in the producer package fine? (When there are many implementations by design, like `io.Reader` or `sql/driver`.)
- What is a fake vs a mock? (A fake is a working lightweight implementation; a mock records calls and checks expectations.)

### Q: An AI assistant wrote this validation code. Every request, even a valid one, gets HTTP 400. Find the bug.
**Mode:** ai-pair

```go
type ValidationError struct{ Field, Reason string }

func (e *ValidationError) Error() string { return e.Field + ": " + e.Reason }

func validate(o Order) error {
	var verr *ValidationError
	if o.Customer == "" {
		verr = &ValidationError{"customer", "required"}
	} else if o.Total <= 0 {
		verr = &ValidationError{"total", "must be positive"}
	}
	return verr
}

func createOrder(w http.ResponseWriter, r *http.Request) {
	// ... decode o ...
	if err := validate(o); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// ... save ...
}
```

`validate` returns `verr`, a `*ValidationError`. For a valid order `verr` is a
nil pointer, but converting it to the `error` interface gives the pair
`(*ValidationError, nil)`, which is **not** nil. So `err != nil` is true for
every request. It can even get worse: `err.Error()` is then called on a nil
receiver, and `e.Field` dereferences nil, so the handler panics instead of
returning 400 (net/http recovers the panic and drops the connection).

Fix: keep the variable typed as the interface, or return early:

```go
func validate(o Order) error {
	if o.Customer == "" {
		return &ValidationError{"customer", "required"}
	}
	if o.Total <= 0 {
		return &ValidationError{"total", "must be positive"}
	}
	return nil
}
```

How I prove it: a table test with a valid order asserting `validate(o) == nil`
(it fails on the AI version), invalid orders asserting `errors.As(err, &ve)`
and the right `ve.Field`, and an `httptest` request for a valid order expecting
201. Linters such as staticcheck (check SA4023) can also flag comparisons of an
interface with nil that can never be true.

**Follow-ups:**
- Why did the AI write it this way? (A habit from languages where a null pointer and a null interface are the same thing.)
- How would you return several validation errors at once? (Collect them and `errors.Join` them, or return a `ValidationErrors` slice type that implements `error`.)
