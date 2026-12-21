---
id: go-errors
title: Errors are values - wrapping, errors.Is, errors.As, panic and recover
track: go-backend
level: 1
minutes: 45
prerequisites: [go-structs-methods, go-interfaces]
skills: [go-error-values, go-error-wrapping, go-errors-is-as, go-sentinel-errors, go-custom-error-types, go-panic-recover]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In C++ a failing function often throws an exception and the error flies up the
stack until some `catch` grabs it, or the program dies. Go has no exceptions
for normal failures. A Go function that can fail **returns** its error as an
ordinary value, and the caller must look at it right there:
`if err != nil { ... }`. Half of the lines in a real Go backend are about
errors: where they come from, what context they carry, and how the edge of the
service turns them into an HTTP status code. Interviewers read your error
handling to see if you write production code or toy code: do you wrap with
`%w`, do you check with `errors.Is` instead of comparing strings, do you know
when a `panic` is the right tool (almost never)?

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Anu's notes service is a company with three offices
in a row: the **store room** (it keeps the notes), the **service desk** (it
knows the rules) and the **front counter** (it talks to the customer). When the
store room cannot find note 7, it does not shout and it does not stop the
company. It fills in a **failure slip** and hands it back to the desk. The desk
does not throw the slip away: it puts it inside a **bigger envelope** and writes
on the outside what it was doing ("load title"). The front counter gets the
envelope, opens envelope after envelope until it finds the slip, and then
decides what to tell the customer ("404, note not found").

- error = a failure slip (any value with an `Error() string` method)
- nil error = no slip at all: everything went fine
- `if err != nil` = "did I get a slip back?" (you check after EVERY call)
- sentinel error (`ErrNotFound`) = one official stamped card, printed once, that everyone recognises by sight
- `fmt.Errorf("load title: %w", err)` = put the slip in a new envelope and write a note on the outside (the slip stays whole)
- `fmt.Errorf("load title: %v", err)` = copy the slip's TEXT onto a new sheet and throw the slip away (the card is gone)
- error chain = the stack of envelopes, outermost first
- `errors.Is(err, ErrNotFound)` = open envelopes one by one, asking "is this THE official card?"
- custom error type (`*ValidationError`) = a printed form with boxes (Field, Reason) you can read
- `errors.As(err, &ve)` = open envelopes until you find a form of that kind, and take it out to read its boxes
- `errors.Join(a, b)` = staple two slips together into one envelope
- panic = the fire alarm: everybody stops what they are doing and walks out of every office
- `recover()` in a `defer` = a fire marshal standing at the door who catches the alarm and writes a report instead

The ways to make and inspect slips:

```
way                              what you get                       errors.Is finds ErrNotFound?
-------------------------------  ---------------------------------  ----------------------------
return ErrNotFound               the card itself                    yes (it IS the card)
fmt.Errorf("...: %w", err)       new envelope, slip kept inside     yes (it opens the envelope)
fmt.Errorf("...: %v", err)       new sheet, only the text copied    NO  (the card was thrown away)
errors.New("note not found")     a NEW card that only LOOKS same    NO  (different card, same words)
errors.Join(e1, e2)              two slips stapled together         yes if either one matches
err.Error() == "note not found"  reading the words, not the card    breaks as soon as a layer adds context
panic("boom")                    fire alarm, not a slip             -  (only recover() can catch it)
```

🎬 **What the program does, step by step.** Note 1 exists, note 7 does not.
The front counter asks for note 7. Layers: `storeGet` -> `serviceTitle` ->
`handler` (the program in Learn section 3, output copied from a real run).

```
line / event                                  state after it
--------------------------------------------  ------------------------------------------------------------
notes = map[int]string{1: "Buy milk"}         notes has 1 entry; ErrNotFound = card "note not found"
handler(7) -> serviceTitle(7) -> storeGet(7)  3 calls on the stack, nobody has an error yet
n, ok := notes[7]                             n = "", ok = false (comma-ok: the key is missing)
return "", fmt.Errorf("get note %d: %w"...)   err1 = "get note 7: note not found"   inside: ErrNotFound
back in serviceTitle: err != nil -> true      the desk got a slip
return "", fmt.Errorf("load title: %w", err)  err2 = "load title: get note 7: note not found"   inside: err1
back in handler: err != nil -> true           the counter got an envelope
err = fmt.Errorf("GET /notes/%d: %w", ...)    err3 = "GET /notes/7: load title: get note 7: note not found"
fmt.Println("log:", err)                      ONE log line with the whole story, written once, at the top

errors.Is(err3, ErrNotFound) opens envelopes:
   round 1: look at err3  == ErrNotFound? no  -> Unwrap -> err2
   round 2: look at err2  == ErrNotFound? no  -> Unwrap -> err1
   round 3: look at err1  == ErrNotFound? no  -> Unwrap -> ErrNotFound
   round 4: look at ErrNotFound == ErrNotFound? YES -> return true, stop
status: 404                                   the customer sees "note not found", not our internal story

Same request, but serviceTitle used %v instead of %w:
   err2' = "load title: get note 7: note not found"   (same words!)   inside: nothing
   round 1: err3' == ErrNotFound? no  -> Unwrap -> err2'
   round 2: err2' == ErrNotFound? no  -> Unwrap -> nil
   round 3: nothing left -> return false, stop
status: 500                                   a missing note now looks like a server crash
```

What if a middle layer wraps with `%v` instead of `%w`? The log line looks
exactly the same, but `errors.Is` can no longer find `ErrNotFound`, so every
"not found" turns into a 500 Internal Server Error and wakes someone at 3 am.

## Learn

### 1. An error is just a value returned last
In Go, a function that can fail returns two things: the result and an `error`.
`error` is a tiny built-in interface:

```go
type error interface {
    Error() string
}
```

Any type with an `Error() string` method is an error. A `nil` error means
"no problem". The rule is: check it immediately, before you use the result.

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	for _, s := range []string{"85", "9x2", ""} {
		n, err := strconv.Atoi(s)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println("number:", n)
	}
}
```

Real output (Go 1.26):

```
number: 85
error: strconv.Atoi: parsing "9x2": invalid syntax
error: strconv.Atoi: parsing "": invalid syntax
```

Step by step:
1. `strconv.Atoi("85")` returns `85, nil`. `err != nil` is false, we print the number.
2. `strconv.Atoi("9x2")` returns `0, <an error>`. The number is the zero value, do not use it.
3. We print the error and `continue` to the next string.

Compared with C++: no hidden jumps. You can see every place where an error can
come from, because every one of them is an `if err != nil` line.

### 2. Sentinel errors and wrapping with %w
A **sentinel** is one error value created once at package level and compared by
identity: `var ErrNotFound = errors.New("note not found")`. Callers check it
with `errors.Is`. When you pass an error up, add context with `fmt.Errorf`.
The verb decides whether the original stays inside:

```go
package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("note not found")

func main() {
	withW := fmt.Errorf("get note 7: %w", ErrNotFound)
	withV := fmt.Errorf("get note 7: %v", ErrNotFound)

	fmt.Println(withW)
	fmt.Println(withV)
	fmt.Println("Is (with %w):", errors.Is(withW, ErrNotFound))
	fmt.Println("Is (with %v):", errors.Is(withV, ErrNotFound))
	fmt.Println("Unwrap (with %w):", errors.Unwrap(withW))
	fmt.Println("Unwrap (with %v):", errors.Unwrap(withV))
	fmt.Println("== on the wrapped one:", withW == ErrNotFound)
}
```

Real output:

```
get note 7: note not found
get note 7: note not found
Is (with %w): true
Is (with %v): false
Unwrap (with %w): note not found
Unwrap (with %v): <nil>
== on the wrapped one: false
```

Read it line by line:
1. Both messages print the same text. You cannot see the difference in a log.
2. `%w` keeps the original error inside, so `errors.Is` finds it and `errors.Unwrap` returns it.
3. `%v` only copies the text. The chain is broken: `Unwrap` gives `<nil>`.
4. `==` fails on the wrapped error, because it is a new value. Use `errors.Is`, never `==`, once anyone may wrap.

Rule: wrap with `%w` when callers may need to know the cause. Use `%v` only on
purpose, at a boundary where you want to hide the cause (for example, you do
not want callers to depend on your database driver's errors).

### 3. The chain through three layers
Each layer adds what it knows. The store knows the id, the service knows the
task, the handler knows the request:

```go
package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("note not found")

var notes = map[int]string{1: "Buy milk"}

// layer 1: the store knows WHICH id.
func storeGet(id int) (string, error) {
	n, ok := notes[id]
	if !ok {
		return "", fmt.Errorf("get note %d: %w", id, ErrNotFound)
	}
	return n, nil
}

// layer 2: the service knows WHAT it was doing.
func serviceTitle(id int) (string, error) {
	t, err := storeGet(id)
	if err != nil {
		return "", fmt.Errorf("load title: %w", err)
	}
	return t, nil
}

// layer 3: the handler decides the status code.
func handler(id int) {
	t, err := serviceTitle(id)
	if err != nil {
		err = fmt.Errorf("GET /notes/%d: %w", id, err)
		fmt.Println("log:", err)
		for e := err; e != nil; e = errors.Unwrap(e) {
			fmt.Printf("  link: %q\n", e.Error())
		}
		if errors.Is(err, ErrNotFound) {
			fmt.Println("status: 404")
			return
		}
		fmt.Println("status: 500")
		return
	}
	fmt.Println("status: 200 body:", t)
}

func main() {
	handler(1)
	handler(7)
}
```

Real output:

```
status: 200 body: Buy milk
log: GET /notes/7: load title: get note 7: note not found
  link: "GET /notes/7: load title: get note 7: note not found"
  link: "load title: get note 7: note not found"
  link: "get note 7: note not found"
  link: "note not found"
status: 404
```

The `for` loop shows exactly what `errors.Is` does inside: four links, from
outside to inside. Message style: lower case, no full stop, `"what I was doing: cause"`,
so the joined line reads like a sentence.

### 4. Custom error types and errors.As
A sentinel only says "this happened". When the caller needs **details**, make a
struct type with an `Error()` method. `errors.As` walks the chain and, when it
finds a value of that type, copies it into your variable:

```go
package main

import (
	"errors"
	"fmt"
)

type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return "invalid " + e.Field + ": " + e.Reason
}

func validate(title, body string) error {
	var errs []error
	if title == "" {
		errs = append(errs, &ValidationError{"title", "is empty"})
	}
	if len(body) > 10 {
		errs = append(errs, &ValidationError{"body", "is too long"})
	}
	return errors.Join(errs...)
}

func main() {
	fmt.Println("good:", validate("Shop", "milk"))

	err := fmt.Errorf("create note: %w", validate("", "milk"))
	fmt.Println(err)
	var ve *ValidationError
	if errors.As(err, &ve) {
		fmt.Println("As found it -> field:", ve.Field, "| reason:", ve.Reason)
	}

	both := validate("", "a very long body")
	fmt.Printf("joined:\n%v\n", both)
	fmt.Println("As on joined -> first match:", errors.As(both, &ve), ve.Field)
}
```

Real output:

```
good: <nil>
create note: invalid title: is empty
As found it -> field: title | reason: is empty
joined:
invalid title: is empty
invalid body: is too long
As on joined -> first match: true title
```

Step by step:
1. `errors.Join()` with no errors returns `nil`, so a good note gives `<nil>`.
2. `errors.As(err, &ve)` needs a **pointer to** your variable (`&ve`). It found the `*ValidationError` one envelope deep and filled `ve`.
3. `errors.Join` prints one error per line and `errors.Is`/`errors.As` search every joined branch, first one first.
4. The method has a pointer receiver, so the error value is `*ValidationError` and you declare `var ve *ValidationError`. Mixing up pointer and value here is the most common `As` bug.

### 5. Don't log and return
Each error should be **handled once**: either you deal with it (log it, turn
it into a status code, retry) or you return it with context. If every layer
logs and returns, one failure prints three log lines and nobody can tell if it
was one problem or three. In section 3 only the handler logs. The store and the
service only wrap and return.

### 6. panic and recover
`panic` is not for "note not found". It is for "this program is broken":
an index out of range, writing to a nil map, an impossible state. A panic
unwinds the goroutine, runs its deferred calls, and if nothing recovers, kills
the whole process. `recover()` stops a panic, but only when called **directly
inside a deferred function**:

```go
package main

import (
	"errors"
	"fmt"
	"runtime"
)

func safe(f func() int) (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = fmt.Errorf("recovered: %w", e)
			} else {
				err = fmt.Errorf("recovered: %v", r)
			}
		}
	}()
	return f(), nil
}

func main() {
	fmt.Println(safe(func() int { return 42 }))
	fmt.Println(safe(func() int { panic("boom") }))
	_, err := safe(func() int {
		var m map[string]int
		m["ravi"] = 85
		return 1
	})
	fmt.Println(err)
	var re runtime.Error
	fmt.Println("is a runtime.Error:", errors.As(err, &re))

	var m map[string]int
	m["anu"] = 92 // no recover here: the program dies
	fmt.Println("never printed")
}
```

Real output (the last part is what a crash looks like; exit status 2):

```
42 <nil>
0 recovered: boom
recovered: assignment to entry in nil map
is a runtime.Error: true
panic: assignment to entry in nil map

goroutine 1 [running]:
main.main()
	/w/main.go:35 +0x226
exit status 2
```

Three things to notice:
1. The results are **named** (`n int, err error`). The deferred func runs after
   `return` and can only change named results. That is how `err` gets set.
2. The value from `recover()` is `any`. If it is an `error`, wrap with `%w` so
   `errors.As` can still find the `runtime.Error`.
3. A recover only protects its own goroutine. `net/http` recovers panics in each
   handler for you (and logs them), but a goroutine you start yourself with `go`
   has no such guard: a panic there kills the whole server.

When to panic: during startup for programmer mistakes (`regexp.MustCompile` with
a bad pattern), or when a state is truly impossible. Everything a user, a file
or a network can cause is an `error`.

## Do it
The lab builds Anu's notes store in three layers: a `Store.Get` that returns an
error wrapping the `ErrNotFound` sentinel, a `ValidationError` type and a
`Validate` that joins several problems, a `Service` that wraps with context, a
`StatusFor` function that maps any error chain to 200/400/404/500 with
`errors.Is` and `errors.As`, a `HandleTitle` edge that never leaks internals,
and a `Safe` function that turns a panic into an error with `recover`.

## Check yourself
The quiz checks `%w` vs `%v`, sentinel errors, `errors.As` with pointer types,
what `errors.Join` prints, when a deferred `recover` works, and the order in
which `errors.Is` walks a chain.

## Interview angle
Expect "how do you handle errors in Go?" and a follow-up with real code: a
repository returns `sql.ErrNoRows`, how does the HTTP layer return 404? A strong
answer wraps with `%w` at each layer, checks with `errors.Is`/`errors.As` only
at the edge, logs once, never matches strings, and keeps `panic` for programmer
bugs. In AI-pair rounds you will be handed code that wraps with `%v`, compares
`err == ErrX` after wrapping, or logs and returns at every layer: name the bug,
fix it, and prove it with a table test.
