---
id: go-structs-methods
title: Structs, pointers and methods
track: go-backend
level: 0
minutes: 45
prerequisites: [go-types-control-flow, go-slices-maps]
skills: [go-structs, go-pointers, go-methods, go-pointer-receivers, go-constructors, go-embedding]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every backend program is full of records: an `Order`, a `User`, a `Config`, an
HTTP `Request`. In Go these are **structs**, and the behaviour attached to them
are **methods**. Go has no classes and no inheritance, so two choices carry the
whole design: does a method get a **copy** of the struct or a **pointer** to it,
and do you reuse code by **embedding** one struct in another. Get the first one
wrong and your `cart.Add(...)` silently does nothing; this exact bug shows up in
code reviews and in "what is wrong with this code?" interview rounds.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi keeps one **printed card** per product in a
**filing cabinet**. Every card has the same **boxes**: Name, Price, Stock. A
**photocopy** of a card is a separate card: scribbling on the photocopy does
not touch the original. A **slip of paper** that says "drawer 3, card 7" is not
a card at all, it tells you **where** the original card is; anyone holding the
slip can walk to the cabinet and change the real card. A **clerk** can be given
either a photocopy (they can read it, but their changes are thrown away) or a
slip (their changes stick). A shop's **address card can be stapled** onto the
shop card, so you read "City" straight off the stapled pair.

- struct type = the card design (which boxes exist: `Name string`, `Price int`)
- struct value = one filled-in card (`Product{Name: "Rice", Price: 4500}`)
- field = one box on the card (`rice.Price`)
- zero value struct = a blank card (every box at its zero value)
- `b := a` = a photocopy (all boxes copied, two separate cards)
- pointer `*Product` = the slip with the card's location (an address in memory)
- `&rice` = write a slip for the rice card (take its address)
- `*p` / `p.Stock` = walk to the cabinet using the slip (Go adds the `*` for you on fields)
- method = a job a clerk does with a card (`func (c *Cart) Add(...)`)
- value receiver `(c Cart)` = the clerk gets a photocopy (changes are lost)
- pointer receiver `(c *Cart)` = the clerk gets a slip (changes stick)
- `NewCart(...)` = the counter that hands you a ready, filled-in card
- embedding = stapling one card onto another (its boxes and jobs are reachable from the top card)

Which receiver to choose:

```
receiver            the method gets           can change the caller?    use it when
------------------  ------------------------  ------------------------  ---------------------------------
(c Cart)  value     a COPY of the struct      no (copy is thrown away)  small, read-only (Total, String)
(c *Cart) pointer   the ADDRESS of the struct yes                       it changes fields (Add, Remove),
                                                                        the struct is big, or it has a
                                                                        mutex inside
mixing both         allowed, but confusing    -                         rule: if ONE method needs a
                                                                        pointer, make them ALL pointers
```

🎬 **What the program does, step by step.** Memory after every line. Addresses
are made up but stay the same for one card.

```
line                                       memory after it
-----------------------------------------  ------------------------------------------------------
a := Product{Name: "Rice", Stock: 10}      card A @0xA0 {Name:"Rice" Stock:10}
b := a                                     card A @0xA0 {Rice 10}
                                           card B @0xB0 {Rice 10}   <- full photocopy
b.Stock = 1                                card A {Rice 10}   card B {Rice 1}   (A untouched)
sellCopy(a)        // func(p Product)      inside: p is card P @0xC0 {Rice 10}
  p.Stock--                                card P {Rice 9}  ...function returns, P is thrown away
                                           card A {Rice 10}   <- unchanged
sellPointer(&a)    // func(p *Product)     inside: p = 0xA0 (a slip pointing at card A)
  p.Stock--                                card A {Rice 9}    <- the real card changed
p := &a                                    p = 0xA0
q := p                                     q = 0xA0   (the slip was copied, not the card)
q.Stock = 0                                card A {Rice 0};  p == q is true

cart := NewCart("Ravi")                    cart = 0xD0 -> Cart{Owner:"Ravi" Items:[]}
cart.AddBroken("Rice", 4500, 2)            // func (c Cart): c = COPY @0xE0
  c.Items = append(c.Items, Rice x2)       copy @0xE0 has 1 item; copy thrown away
                                           cart @0xD0 Items: []   len 0, Total 0  <- the bug
cart.Add("Rice", 4500, 2)                  // func (c *Cart): c = 0xD0
  c.Items = append(c.Items, Rice x2)       cart @0xD0 Items: [Rice x2]
cart.Add("Dal", 12000, 1)                  cart @0xD0 Items: [Rice x2, Dal x1]
cart.Total()  // value receiver, reads     loop over the copy's items:
  round 1: Rice 4500*2 = 9000                sum = 9000
  round 2: Dal 12000*1 = 12000               sum = 21000
  round 3: no items left                     loop stops, returns 21000
```

What if `Add` has a value receiver? Every call appends to a **copy** that is
thrown away when the method returns: the program compiles, runs, prints no
error, and Ravi's cart stays empty (`len 0, Total 0`).

## Learn

### 1. Defining a struct and making values
```go
type Product struct {
	Name  string
	Price int // paise
	Stock int
}

func main() {
	rice := Product{Name: "Rice", Price: 4500, Stock: 20}
	dal := Product{"Dal", 12000, 5} // positional: every field, in order
	var empty Product               // zero value: every field zero
	fmt.Println(rice)
	fmt.Printf("%+v\n", dal)
	fmt.Printf("%+v\n", empty)
	rice.Stock -= 3
	fmt.Println(rice.Name, rice.Stock)
	p := &rice
	p.Stock = 99 // Go writes (*p).Stock for you
	fmt.Println(rice.Stock)
}
```

```
{Rice 4500 20}
{Name:Dal Price:12000 Stock:5}
{Name: Price:0 Stock:0}
Rice 17
99
```

Step by step:
1. `type Product struct {...}` defines a new type. Fields with a capital first
   letter (`Name`) are **exported**: other packages can see them. Lower-case
   fields are private to the package.
2. Prefer **named** literals `Product{Name: "Rice"}`: missing fields get zero
   values and adding a field later does not break callers. Positional literals
   must list every field in order.
3. `%+v` prints field names, very handy in logs and tests.
4. `p := &rice` takes the address. `p.Stock` means `(*p).Stock`: Go follows the
   pointer for you. There is no `->` like in C++.

### 2. Pointers: & and *, and no arithmetic
```go
func sellCopy(p Product)     { p.Stock-- }
func sellPointer(p *Product) { p.Stock-- }

a := Product{Name: "Rice", Stock: 10}
b := a // copies every field
b.Stock = 1
fmt.Println(a.Stock, b.Stock)
sellCopy(a)
fmt.Println("after sellCopy:", a.Stock)
sellPointer(&a)
fmt.Println("after sellPointer:", a.Stock)
p := &a
q := p // copies the address, not the product
q.Stock = 0
fmt.Println(a.Stock, p == q)
fmt.Printf("%p %p\n", p, q)
```

```
10 1
after sellCopy: 10
after sellPointer: 9
0 true
0x1a04b93fc048 0x1a04b93fc048
```

1. Assigning a struct or passing it to a function **copies** it, like C++
   without references.
2. `&a` is "the address of a", `*Product` is "pointer to a Product", `*p` is
   "the thing p points to".
3. Go has **no pointer arithmetic** (`p++` on a pointer does not compile) and a
   garbage collector, so returning `&local` from a function is safe: Go moves
   the value to the heap ("escape analysis"). In C++ that would be a dangling
   pointer.
4. A pointer's zero value is `nil`. Reading a field through a nil pointer
   panics: `invalid memory address or nil pointer dereference`.

### 3. Methods, and value vs pointer receivers
A method is a function with a **receiver** written before its name.

```go
type Cart struct {
	Owner string
	Items []Item
}

func NewCart(owner string) *Cart { return &Cart{Owner: owner} }

// Value receiver: c is a COPY of the cart.
func (c Cart) AddBroken(name string, price, qty int) {
	c.Items = append(c.Items, Item{name, price, qty})
}

// Pointer receiver: c points at the caller's cart.
func (c *Cart) Add(name string, price, qty int) {
	c.Items = append(c.Items, Item{name, price, qty})
}

// Value receiver is fine for reading.
func (c Cart) Total() int {
	sum := 0
	for _, it := range c.Items {
		sum += it.Price * it.Qty
	}
	return sum
}
```

With `cart := NewCart("Ravi")`, calling `AddBroken`, printing
`len(cart.Items), cart.Total()`, then two `Add` calls and the same print, then
`var c2 Cart; c2.Add("Salt", 2000, 1)`:

```
0 0
2 21000
2000
```

1. `AddBroken` changed a copy: the cart is still empty. No error, no warning.
2. `Add` has `*Cart`, so it changes the real cart.
3. `c2` is a plain value, yet `c2.Add(...)` works: when the variable is
   **addressable**, Go rewrites it as `(&c2).Add(...)`.
4. **Rule of thumb:** if any method needs a pointer, give every method of that
   type a pointer receiver. Also use pointers for big structs (no copy) and for
   structs holding a `sync.Mutex` (copying a lock is a bug `go vet` reports).

### 4. Method sets: when Go cannot take the address
```go
type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

func main() {
	m := map[string]Counter{"ravi": {}}
	m["ravi"].Inc()
	Counter{}.Inc()
}
```

```
./main.go:9:12: cannot call pointer method Inc on Counter
./main.go:10:12: cannot call pointer method Inc on Counter
```

A map element and a temporary value have no stable address, so Go cannot make
the `&`. The **method set** of `Counter` holds only value-receiver methods; the
method set of `*Counter` holds both kinds. This matters a lot in the next
lesson: only types whose method set has all of an interface's methods satisfy
it. Fix: store pointers in the map (`map[string]*Counter`) or copy out, change,
and store back.

### 5. Constructors: NewX
Go has no constructor keyword. By convention a function `NewCart` (or
`cart.New` inside package `cart`) builds a ready-to-use value, checks inputs,
fills defaults, and usually returns a pointer:

```go
func NewCart(owner string) *Cart {
	return &Cart{Owner: owner, Items: []Item{}}
}
```

Returning `*Cart` means every caller shares one cart and methods with pointer
receivers can change it. Returning `&Cart{...}` from a function is safe in Go.

### 6. Embedding: composition instead of inheritance
```go
type Address struct {
	City string
	Pin  string
}

func (a Address) Label() string { return a.City + " " + a.Pin }

type Shop struct {
	Address // embedded: no field name, just the type
	Name    string
}

type Warehouse struct {
	Address
	City string // shadows Address.City
}
```

```go
s := Shop{Address: Address{City: "Chennai", Pin: "600001"}, Name: "Ravi Stores"}
fmt.Println(s.City, s.Pin)  // promoted fields
fmt.Println(s.Label())      // promoted method
fmt.Println(s.Address.City) // the long way still works
fmt.Printf("%+v\n", s)
w := Warehouse{Address: Address{City: "Salem", Pin: "636001"}, City: "Namakkal"}
fmt.Println(w.City, w.Address.City, w.Label())
```

```
Chennai 600001
Chennai 600001
Chennai
{Address:{City:Chennai Pin:600001} Name:Ravi Stores}
Namakkal Salem Salem 636001
```

1. Writing a type with **no field name** embeds it. The field is still there
   and is named after its type (`s.Address`).
2. Its fields and methods are **promoted**: `s.City` and `s.Label()` work.
3. This is not inheritance: `Label` still receives only the `Address` part and
   knows nothing about `Shop`. A `Shop` is not an `Address` and you cannot pass
   a `Shop` where an `Address` is required.
4. A field on the outer struct **shadows** the promoted one (`w.City` is
   Namakkal), while `w.Label()` still uses `w.Address.City`.

### 7. Comparing structs
```go
type Point struct{ X, Y int }

a := Point{1, 2}
b := Point{1, 2}
fmt.Println(a == b, a != Point{2, 1})
seen := map[Point]bool{a: true} // comparable structs can be map keys
fmt.Println(seen[b])
```

```
true true
true
```

`==` compares every field. It only compiles if every field is comparable; add a
slice field and you get:
`invalid operation: o1 == o2 (struct containing []string cannot be compared)`.
Use `reflect.DeepEqual` in tests or write an `Equal` method.

### 8. Make the zero value useful
```go
// Tally is useful at its zero value: no constructor needed.
type Tally struct {
	mu     sync.Mutex
	counts map[string]int
}

func (t *Tally) Add(name string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.counts == nil {
		t.counts = map[string]int{} // make the map on first use
	}
	t.counts[name]++
}
```

`var t Tally; t.Add("Ravi"); t.Add("Anu"); t.Add("Ravi")` prints
`map[Anu:1 Ravi:2]`. Standard library types follow this idea: a zero
`sync.Mutex` is unlocked, a zero `strings.Builder` or `bytes.Buffer` is empty
and ready. Design your types so `var x T` works, or make the constructor the
only way in.

## Do it
The lab builds Ravi's shop `Cart`: a `NewCart` constructor, `AddItem` and
`Total` with pointer receivers, `Remove` that keeps the order, a
`SetDiscount` bug where the method has a value receiver and the discount
vanishes, and a `Customer` that embeds an `Address` so `Label()` is promoted.

## Check yourself
The quiz covers struct copies, `&` and `*`, value vs pointer receivers, why a
map element cannot call a pointer method, embedding and shadowing, and which
structs can be compared with `==`.

## Interview angle
The classic questions: "value or pointer receiver, how do you decide?", "is Go
object-oriented?", "what does embedding give you compared to inheritance?",
and a snippet whose method silently changes a copy. A strong answer explains
copies in memory, says "if one method needs a pointer, all get one", mentions
`go vet` catching copied mutexes, and describes embedding as composition with
promotion, not an is-a relationship.
