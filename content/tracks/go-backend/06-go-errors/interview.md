### Q: How does error handling in Go differ from exceptions in C++ or Java, and why did Go choose it?
**Mode:** no-ai

In Go an error is an ordinary value. A function that can fail returns it as
its last result, `(T, error)`, and the caller checks `if err != nil` right
away. There is no hidden control flow: every place a failure can enter the
function is visible as an `if`. With exceptions, any call might throw, and the
error can fly past many frames before something catches it, so it is easy to
leave an object half-updated or a lock held.

The trade-off is more lines, but you get explicit decisions at every step:
return it with context, handle it, or deliberately ignore it (`_ =`). Go still
has `panic`/`recover`, but they are for programmer bugs and impossible states,
not for "file not found" or "bad input".

**Follow-ups:**
- What does the zero value of the result mean when err != nil? (Nothing: do not use it unless the docs say so, like io.Reader returning n > 0 with io.EOF.)
- Can a nil pointer of a custom error type be a non-nil error? (Yes: returning a typed nil *MyErr as error gives a non-nil interface. Return a literal nil.)

### Q: What is the difference between %w and %v in fmt.Errorf, and when would you use each?
**Mode:** no-ai

Both produce the same text. `%w` also stores the original error inside the new
one, so `errors.Unwrap`, `errors.Is` and `errors.As` can find it. `%v` only
copies the message, so the chain ends there.

Use `%w` by default inside your own code so the edge can decide based on the
cause (for example `ErrNotFound` -> 404). Use `%v` on purpose at an API
boundary when you do not want callers to depend on an implementation detail,
for example hiding which database driver error caused the failure, because a
wrapped error becomes part of your package's contract.

**Follow-ups:**
- How many %w verbs can one fmt.Errorf have? (Several since Go 1.20; the result unwraps to a list, like errors.Join.)
- How would you write a test that proves a layer wraps correctly? (Call it with a failing dependency and assert errors.Is(err, ErrX) and the exact message.)

### Q: Sentinel errors vs custom error types: when do you use which?
**Mode:** no-ai

A sentinel (`var ErrNotFound = errors.New("note not found")`) is enough when
the caller only needs to know WHICH kind of failure happened. Check it with
`errors.Is`. Examples: `io.EOF`, `sql.ErrNoRows`, `context.Canceled`.

A custom type (`type ValidationError struct{ Field, Reason string }` with an
`Error()` method) is for when the caller needs details: which field, which
status code, which retry delay. Check it with `errors.As(err, &ve)`, which
finds the first error in the chain of that type and fills `ve`.

Both are part of your API: once callers check for them you cannot rename or
remove them freely. Keep them few, document them, and prefer wrapping over
inventing a new sentinel per call site.

**Follow-ups:**
- Why is var ve *ValidationError with &ve needed, not var ve ValidationError? (The method has a pointer receiver, so the dynamic type in the chain is *ValidationError.)
- How would a custom type make errors.Is match by a field? (Implement an Is(target error) bool method.)

### Q: An HTTP handler gets an error from three layers down. How do you choose the status code, and what do you log?
**Mode:** no-ai

Each lower layer wraps with context and returns: the store says
`get note 7: %w`, the service says `load title: %w`. Nobody logs on the way up.
At the edge one function maps the error to a status: `errors.Is(err, ErrNotFound)`
-> 404, `errors.As(err, &ve)` -> 400 with the validation message,
`context.DeadlineExceeded` -> 504 if you want, everything else -> 500. The
handler logs once, with the full wrapped message (that is the debugging
story), and sends the client a safe body: "note not found", the field error,
or just "internal error". Internal details like SQL or IP addresses never go
to the client.

**Follow-ups:**
- Why not log at every layer? (Duplicate lines for one failure; impossible to count incidents.)
- Where do request ids fit? (Log them at the edge with the error, ideally from a logger stored in the request context.)

### Q: This AI-written code is supposed to return 404 for a missing note but users get 500. Find the bugs, fix them, and show how you would prove it.
**Mode:** ai-pair

```go
var ErrNotFound = errors.New("not found")

func (s *Store) Get(id int) (Note, error) {
	n, ok := s.notes[id]
	if !ok {
		log.Printf("note %d missing", id)
		return Note{}, errors.New("not found")
	}
	return n, nil
}

func (sv *Service) Title(id int) (string, error) {
	n, err := sv.store.Get(id)
	if err != nil {
		log.Printf("title failed: %v", err)
		return "", fmt.Errorf("load title: %v", err)
	}
	return n.Title, nil
}

func status(err error) int {
	if err == ErrNotFound {
		return 404
	}
	return 500
}
```

Bugs:
1. `Get` returns `errors.New("not found")`, a NEW error with the same text, not
   the sentinel. `errors.Is` compares identity, so it never matches. Return
   `fmt.Errorf("get note %d: %w", id, ErrNotFound)`.
2. `Title` wraps with `%v`, which breaks the chain even if bug 1 is fixed. Use `%w`.
3. `status` uses `==`, which fails as soon as any layer wraps. Use
   `errors.Is(err, ErrNotFound)`.
4. Both layers log and return, so one miss prints two lines. Remove the logs;
   the handler logs once.

Proof: a table test for `status(sv.Title(99))` expecting 404 that fails on the
old code and passes on the new one, plus a test that `err.Error()` equals
`"load title: get note 99: not found"` to lock the message format. No race
detector needed here: it is a logic bug, not a concurrency bug.

**Follow-ups:**
- The AI suggests strings.Contains(err.Error(), "not found"). Why is that worse? (Any message change or unrelated error with those words breaks it.)
- How would you stop this regressing? (Keep the table test; add a linter like errorlint that flags == on errors and %v wrapping.)

### Q: When is panic acceptable in a Go service, and what does recover really protect?
**Mode:** no-ai

Panic is for programmer errors: an impossible state, a broken constant at
startup (`regexp.MustCompile`, `template.Must`), a violated invariant that
means the code is wrong. Input, files, networks and databases produce errors,
never panics.

`recover` only works when called directly in a deferred function, and only for
the goroutine that is panicking. `net/http` recovers a panic in each handler so
one bad request does not kill the server, but a goroutine you start with `go`
inside the handler is not covered: its panic crashes the process. So background
goroutines need their own `defer func() { if r := recover(); r != nil { ... } }()`,
which turns the panic into a logged error. Recovering hides bugs, so you still
log the stack (`debug.Stack()`) and fix the cause.

**Follow-ups:**
- Why must the result be named for recover to turn a panic into a returned error? (The deferred func can only change named results after the return statement ran.)
- Does a panic run deferred functions? (Yes, all deferred calls in the panicking goroutine run while it unwinds; that is how mutexes get unlocked with defer.)
