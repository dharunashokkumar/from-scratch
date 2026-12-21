---
id: go-interfaces
title: Interfaces
track: go-backend
level: 1
minutes: 50
prerequisites: [go-structs-methods]
skills: [go-interfaces, go-implicit-satisfaction, go-type-assertion, go-type-switch, go-nil-interface, go-interfaces-for-testing]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Interfaces are how Go code stays loosely connected. `net/http` hands your
handler an `http.ResponseWriter`; `json.NewEncoder` takes any `io.Writer`;
your notes service should take a `Store`, so tests can pass an in-memory fake
and production can pass Postgres. Go's interfaces are **implicit**: a type never
says "I implement X", it just has the methods. That makes them light, but it
also hides two traps interviewers love: a pointer method that makes a value
type not fit, and an interface that is **not nil** even though the pointer
inside it is nil. Both compile and both break in production.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's shop has a **wall socket**. The socket does
not care what you plug in: a kettle, a phone charger, a billing machine. It
only cares about the **shape of the pins**. Any appliance whose plug has that
shape fits, and nobody had to register the appliance with the socket company
first. When something is plugged in, the socket box shows two things: a
**label** saying what the appliance is ("Email notifier", "SMS notifier") and
**the appliance itself**. You can **read the label** before using it ("is this
the kettle?"). A socket with **no pins at all** accepts every plug, but you
cannot do anything useful until you check the label. For practice, Ravi plugs
in a **test lamp** instead of the real billing machine.

- interface type = the socket shape (a list of method names and signatures)
- `Notifier interface { Notify(to, msg string) error }` = "pins: one Notify pin"
- concrete type = an appliance (`Email`, `SMS`, `*MemStore`)
- implicit satisfaction = if the plug fits, it works (no `implements` keyword)
- interface value = what is plugged in right now: (label = dynamic type, appliance = dynamic value)
- nil interface = nothing plugged in: no label, no appliance (`n == nil` is true)
- typed nil in an interface = a label stuck on the socket with no appliance behind it (`n == nil` is FALSE)
- type assertion `v.(string)` = read the label: "is it a string?" (with `, ok` you get a yes/no instead of a crash)
- type switch = check the label against a list of possibilities
- `any` (= `interface{}`) = a socket with no pins: everything fits, you must check the label to use it
- fake = the test lamp (a tiny implementation used in tests instead of the real database or SMS gateway)

The kinds of interface you will meet:

```
interface              pins (methods)                       who has them
---------------------  -----------------------------------  -----------------------------------------
fmt.Stringer           String() string                      anything that wants a nice %v print
error                  Error() string                       every error value in Go
io.Writer              Write(p []byte) (int, error)         os.Stdout, files, sockets, strings.Builder,
                                                            http.ResponseWriter, gzip writers
io.Reader              Read(p []byte) (int, error)          files, request bodies, strings.NewReader
Notifier (yours)       Notify(to, msg string) error         Email, SMS, a fake in tests
Store (yours)          Save(...) error; Load(...) (...)     *MemStore now, a Postgres store later
any / interface{}      none                                 every type (use sparingly)
```

🎬 **What the program does, step by step.** One interface variable, many
assignments. The right column shows the (type, value) pair inside it.

```
line                                       interface n holds (type, value)       n == nil?
-----------------------------------------  ------------------------------------  ---------
var n Notifier                             (nil, nil)                            true
n = Email{From: "shop@ravi.in"}            (Email, {From:"shop@ravi.in"})        false
n.Notify("Anu", "ready")                   Go reads the label Email ->
                                           calls Email.Notify -> prints
                                           "email from shop@ravi.in to Anu: ready"
n = SMS{Limit: 10}                         (SMS, {Limit:10})                     false
n.Notify("Anu", "your order is ready")     label SMS -> SMS.Notify: len 19 > 10
                                           -> returns error "sms: message too long"
for _, n := range []Notifier{e, s}         slice holds 2 pairs: (Email,..) (SMS,..)
  round 1: n = (Email, ...)                  OrderReady -> email sent, err nil
  round 2: n = (SMS, ...)                    OrderReady -> err "message too long"
  round 3: no more items                     loop stops

var p *Push                                p = nil pointer (a *Push with no Push)
n = p                                      (*Push, nil)                          FALSE
                                           the label says *Push even though the
                                           pointer is nil -> the box is not empty
if n != nil { n.Notify(...) }              enters the if! Push.Notify runs with a
                                           nil receiver -> p.sent++ panics:
                                           nil pointer dereference
n = nil                                    (nil, nil)                            true

var v any = "Ravi"                         (string, "Ravi")
s, ok := v.(string)                        s = "Ravi", ok = true
k, ok := v.(int)                           k = 0, ok = false  (no crash)
k := v.(int)                               panic: interface conversion:
                                           interface {} is string, not int
```

What if a function returns a nil `*StockError` as its `error`? The caller's
`if err != nil` is **true** (the box has the label `*StockError`), so a
successful call looks like a failure: always `return nil` literally when there
is no error.

## Learn

### 1. Declaring and satisfying an interface
```go
// Notifier is anything that can send a message to someone.
type Notifier interface {
	Notify(to, msg string) error
}

type Email struct{ From string }

func (e Email) Notify(to, msg string) error {
	fmt.Printf("email from %s to %s: %s\n", e.From, to, msg)
	return nil
}

type SMS struct{ Limit int }

func (s SMS) Notify(to, msg string) error {
	if len(msg) > s.Limit {
		return errors.New("sms: message too long")
	}
	fmt.Printf("sms to %s: %s\n", to, msg)
	return nil
}

// OrderReady does not know or care which kind of Notifier it gets.
func OrderReady(n Notifier, customer string) error {
	return n.Notify(customer, "your order is ready")
}

func main() {
	notifiers := []Notifier{Email{From: "shop@ravi.in"}, SMS{Limit: 10}}
	for _, n := range notifiers {
		if err := OrderReady(n, "Anu"); err != nil {
			fmt.Println("failed:", err)
		}
	}
}
```

```
email from shop@ravi.in to Anu: your order is ready
failed: sms: message too long
```

Step by step:
1. An interface lists methods only: no fields, no code.
2. `Email` and `SMS` never mention `Notifier`. They each have a method
   `Notify(to, msg string) error`, so they **satisfy** it. In C++ you would
   write `class Email : public Notifier` and mark the method `virtual`; in Go
   the match is checked by the compiler at the point of use.
3. `OrderReady` accepts the interface, so it works with today's two types and
   any future one (WhatsApp, push) without changing a line.
4. A call through an interface is a **dynamic dispatch**: at run time Go looks
   at the stored type and calls that type's method.

### 2. Small interfaces from the standard library
```go
type Order struct {
	ID       int
	Customer string
	Total    int // paise
}

// String makes Order a fmt.Stringer: fmt uses it automatically.
func (o Order) String() string {
	return fmt.Sprintf("Order #%d for %s: Rs %d.%02d", o.ID, o.Customer, o.Total/100, o.Total%100)
}

// writeReceipt works with ANY io.Writer: a file, a network socket, a buffer.
func writeReceipt(w io.Writer, o Order) {
	fmt.Fprintf(w, "RECEIPT | %v\n", o)
}

func main() {
	o := Order{ID: 7, Customer: "Ravi", Total: 45050}
	fmt.Println(o)
	writeReceipt(os.Stdout, o) // to the terminal
	var sb strings.Builder
	writeReceipt(&sb, o) // into memory
	fmt.Printf("buffer has %d bytes\n", sb.Len())
	r := strings.NewReader("Rice\nDal\nTea\n") // an io.Reader
	data, _ := io.ReadAll(r)
	fmt.Printf("%q\n", data)
}
```

```
Order #7 for Ravi: Rs 450.50
RECEIPT | Order #7 for Ravi: Rs 450.50
buffer has 39 bytes
"Rice\nDal\nTea\n"
```

1. `fmt.Println` checks whether its argument has `String() string`. Ours does,
   so it prints our format instead of `{7 Ravi 45050}`.
2. `io.Writer` has **one** method, `Write([]byte) (int, error)`. Because it is
   so small, dozens of types satisfy it, and `writeReceipt` works with all of
   them: the terminal, a file, a `strings.Builder` (via `&sb`, since its
   `Write` has a pointer receiver), an HTTP response, a gzip stream.
3. `io.Reader` is the mirror image. Request bodies, files and strings all read
   the same way.
4. Go proverb: **"The bigger the interface, the weaker the abstraction."** One
   or two methods is normal.

### 3. An interface value is a (type, value) pair
```go
var s fmt.Stringer
fmt.Printf("1: type=%T value=%v isNil=%v\n", s, s, s == nil)
s = Order{ID: 7}
fmt.Printf("2: type=%T value=%v isNil=%v\n", s, s, s == nil)
s = &strings.Builder{}
fmt.Printf("3: type=%T value=%q isNil=%v\n", s, s, s == nil)
var o *Order // nil pointer
s = o
fmt.Printf("4: type=%T isNil=%v\n", s, s == nil)
var x any = 42
fmt.Printf("5: type=%T value=%v\n", x, x)
x = "Ravi"
fmt.Printf("6: type=%T value=%v\n", x, x)
```

(Here `Order` has `String()` printing `Order #7`.)

```
1: type=<nil> value=<nil> isNil=true
2: type=main.Order value=Order #7 isNil=false
3: type=*strings.Builder value="" isNil=false
4: type=*main.Order isNil=false
5: type=int value=42
6: type=string value=Ravi
```

Line 4 is the famous gotcha: the pointer is nil, but the interface holds the
pair `(*main.Order, nil)`, and an interface is nil only when **both** halves
are empty.

### 4. Getting the concrete value back: assertions and type switches
```go
func describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d (doubled %d)", x, x*2)
	case string:
		return fmt.Sprintf("string %q (len %d)", x, len(x))
	case error:
		return "error: " + x.Error()
	case fmt.Stringer:
		return "stringer: " + x.String()
	default:
		return fmt.Sprintf("something else: %T", x)
	}
}

func main() {
	var v any = "Anu"
	s, ok := v.(string)
	fmt.Println(s, ok)
	n, ok := v.(int)
	fmt.Println(n, ok)
	for _, x := range []any{nil, 21, "Kumar", errors.New("out of stock"), 4.5} {
		fmt.Println(describe(x))
	}
	_ = v.(int) // no ok: panics if wrong
}
```

```
Anu true
0 false
nil
int 21 (doubled 42)
string "Kumar" (len 5)
error: out of stock
something else: float64
panic: interface conversion: interface {} is string, not int
```

1. `v.(string)` asks "is the label `string`?". With `, ok` you get a zero
   value and `false` instead of a panic. Always use the `ok` form unless a
   wrong type truly is a bug.
2. In a type switch, `x` has the matched type inside each case: in `case int`
   you can do `x*2`.
3. A case can name an **interface** (`error`, `fmt.Stringer`): it matches any
   value that has those methods. Cases are tried top to bottom, so put the more
   specific ones first.
4. `any` is just `interface{}`. Use it at real boundaries (JSON of unknown
   shape, `fmt.Println`), not to avoid choosing a type.

### 5. Pointer receivers and the method set
```go
type Notifier interface{ Notify(to, msg string) error }

type Push struct{ sent int }

func (p *Push) Notify(to, msg string) error { p.sent++; return nil }

func main() {
	var n Notifier = Push{}
	fmt.Println(n)
}
```

```
./main.go:12:19: cannot use Push{} (value of struct type Push) as Notifier value in variable declaration: Push does not implement Notifier (method Notify has pointer receiver)
```

The method set of `Push` (a value) has no `Notify`; only `*Push` has it. The
fix is `var n Notifier = &Push{}`. The compiler message tells you exactly
this, so read it to the end.

### 6. The nil-interface trap with errors
```go
type StockError struct{ Item string }

func (e *StockError) Error() string { return e.Item + " is out of stock" }

// check returns a typed nil pointer as an error: the classic bug.
func check(item string, qty int) error {
	var err *StockError
	if qty == 0 {
		err = &StockError{Item: item}
	}
	return err
}

// checkFixed returns a plain nil when there is no error.
func checkFixed(item string, qty int) error {
	if qty == 0 {
		return &StockError{Item: item}
	}
	return nil
}
```

Calling both with `("Rice", 5)` (in stock, so no error expected):

```
check:      err == nil? false  (type *main.StockError, value <nil>)
checkFixed: err == nil? true  (type <nil>, value <nil>)
```

`check` returns the pair `(*StockError, nil)`, which is not a nil `error`, so
every caller thinks the order failed. Rule: in a function that returns an
interface, write `return nil` for "nothing", never return a typed variable that
happens to be nil.

### 7. Accept interfaces, return structs (and fake them in tests)
```go
var ErrNotFound = errors.New("not found")

// Store is what the service NEEDS: two methods, nothing more.
type Store interface {
	Save(id, note string) error
	Load(id string) (string, error)
}

// MemStore is a real, tiny implementation kept in memory.
type MemStore struct{ data map[string]string }

func NewMemStore() *MemStore { return &MemStore{data: map[string]string{}} }

func (m *MemStore) Save(id, note string) error { m.data[id] = note; return nil }

func (m *MemStore) Load(id string) (string, error) {
	n, ok := m.data[id]
	if !ok {
		return "", ErrNotFound
	}
	return n, nil
}

// Notes accepts an interface, so tests can pass a fake or a MemStore,
// and production can pass a Postgres store later.
type Notes struct{ store Store }

func NewNotes(s Store) *Notes { return &Notes{store: s} }
```

With a `Show(id)` method that prints `(no note ...)` on `ErrNotFound`, saving
`n1` and showing `n1` and `n2` prints:

```
buy rice for Ravi
(no note n2)
```

1. **Accept interfaces**: `NewNotes` takes a `Store`, the smallest set of
   methods it needs. The consumer defines the interface, next to the code that
   uses it, not the database package.
2. **Return structs**: `NewMemStore` returns `*MemStore`, the concrete type,
   so callers get all its methods and docs.
3. `var _ Store = (*MemStore)(nil)` is a compile-time check that `*MemStore`
   still satisfies `Store`; it costs nothing at run time.
4. In tests you pass a fake that records calls or returns canned errors, so you
   can test "what happens when the database is down" without a database. Anu's
   notes API (lessons 13-19) is built exactly this way.

## Do it
The lab builds a notification package: `EmailNotifier` and `SMSNotifier` fakes
that satisfy `Notifier`, a `Broadcast` that sends through any notifiers and
collects errors, a `Stringer` for orders, a `Describe` type switch, an
in-memory `Store`, and a `FindNotifier` that has the nil-interface bug for you
to fix.

## Check yourself
The quiz covers implicit satisfaction, the (type, value) pair, when an
interface is nil, type assertions with and without `ok`, type switch order,
pointer receivers and method sets, and "accept interfaces, return structs".

## Interview angle
Expect "how are Go interfaces different from Java or C++ ones?", "when is an
interface value nil?", "why would you define an interface in the consumer
package?" and a code review where an `error` return is a typed nil. A strong
answer draws the (type, value) pair, shows the `, ok` form, keeps interfaces to
one or two methods, and explains how a small interface makes the code testable
with a fake.
