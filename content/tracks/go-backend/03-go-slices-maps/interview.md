### Q: What is a slice in Go, and how is it different from an array?
**Mode:** no-ai

An array has a fixed length that is part of its type (`[3]int`), and assigning
it copies every element. A slice is a small header with three fields: a pointer
into a backing array, a length and a capacity. Assigning or passing a slice
copies only the header, so both copies see the same elements. Slicing
(`s[1:3]`) makes a new header on the same array, it never copies. Capacity is
how many elements fit from the slice's start to the end of the backing array.
In practice you use slices everywhere and arrays almost never.

**Follow-ups:**
- What are len and cap of `s[2:]` when s has len 5 and cap 8? (len 3, cap 6.)
- How do you make an independent copy? (`slices.Clone(s)` or `make` + `copy`.)

### Q: How does append grow a slice, and why must you write `s = append(s, x)`?
**Mode:** no-ai

If `len < cap`, append writes into the next slot of the same array and returns
a header with len + 1. If `len == cap`, it allocates a larger array (about
double for small slices, about 1.25x for large ones, rounded to memory size
classes), copies the old elements, writes x and returns a header pointing at
the new array. Because the pointer, len and cap can all change, you must keep
the returned header; the old variable still describes the old array. If you
know the final size, `make([]T, 0, n)` avoids repeated copies.

**Follow-ups:**
- Is append O(1)? (Amortised O(1): copies happen rarely because capacity grows geometrically.)
- What happens to the old array after a grow? (Nothing writes to it; the GC frees it when no slice points at it.)

### Q: What does this print, and why? `base := make([]int, 3, 10); a := append(base, 1); b := append(base, 2); fmt.Println(a, b)`
**Mode:** no-ai

`[0 0 0 2] [0 0 0 2]`. base has spare capacity, so neither append allocates.
Both write into index 3 of the same backing array; the second write wins and
both a and b see it. The fix is to make the append copy: either copy into a new
slice first, or use a full slice expression `append(base[:len(base):len(base)], 1)`,
which leaves no spare capacity.

**Follow-ups:**
- Where does this bug show up in real services? (A helper appends defaults to a caller's slice, or two goroutines append to a shared prefix.)
- How would you write a test that catches it? (Create the base with extra capacity, call twice, assert the first result is unchanged.)

### Q: An AI assistant wrote this. What is wrong, and how do you prove it?
**Mode:** ai-pair

```go
type Registry struct {
    users map[string]User
}

func (r *Registry) Add(u User) { r.users[u.ID] = u }

func Load(ids []string) *Registry {
    r := &Registry{}
    for _, id := range ids {
        r.Add(User{ID: id})
    }
    return r
}
```

`Registry{}` leaves `users` as a nil map. The first `Add` panics with
`assignment to entry in nil map`. Fix it in a constructor:
`r := &Registry{users: make(map[string]User, len(ids))}` (the size hint avoids
rehashing). Prove it with a test that calls `Load([]string{"ravi"})` and checks
the user is there: it panics before the fix and passes after. Also mention that
if `Add` is called from several HTTP handlers at once, the map needs a
`sync.Mutex`, and `go test -race` will show the race.

**Follow-ups:**
- Why does reading a nil map not panic? (Reads return the zero value by design; only writes need storage.)
- Would `var r Registry; r.Add(...)` behave differently? (No, same nil map.)

### Q: How would you return the top 3 most frequent words from a map[string]int?
**Mode:** no-ai

A map has no order, so copy the keys into a slice
(`keys := make([]string, 0, len(m))`), sort it with a comparison that puts
higher counts first and breaks ties alphabetically (so the result is
deterministic), then take `keys[:min(3, len(keys))]`. That is O(k log k) for k
distinct words. For very large k and small n, a min-heap of size n gives
O(k log n).

**Follow-ups:**
- Why break ties? (Map iteration order is random, so without a tie rule the result changes between runs and tests flake.)
- How does the answer change if the words arrive as a stream? (Keep counts in the map and a heap of the current top n, or use an approximate structure like Count-Min Sketch.)
