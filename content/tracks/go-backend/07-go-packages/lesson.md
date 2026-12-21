---
id: go-packages
title: Packages and modules - folders, exported names, internal/, cmd/ and go.mod
track: go-backend
level: 1
minutes: 40
prerequisites: [go-setup-modules, go-structs-methods, go-errors]
skills: [go-packages, go-modules, go-exported-names, go-internal-packages, go-project-layout, go-mod-tidy]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A real Go service is never one file. Anu's notes API will have a server, a
store, config, handlers and a command to start it, each in its own package. If
you do not know how Go finds a package from an import line, why a lower-case
name is "undefined" in another package, or why the compiler refuses an import
cycle, you will fight the tool instead of building. Interviewers also look at
your repo layout: `cmd/` for programs, `internal/` for code nobody else may
import, small packages with clear exported APIs. That layout is the first thing
a reviewer sees.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's shop company owns **one building** with a
registered street address. Inside are **rooms**, one department per room:
pricing, carts, and the reception desk where customers come in. Each room has a
**notice board on its door** (things any other department may use) and **desk
drawers** (things only people in that room may touch). One corridor has a sign
**"STAFF ONLY"**: rooms behind it may be used by any department of this
building, but never by visitors from another company. Each department does its
**morning setup** before the shop opens, and a department that needs another one
waits until that one has opened first.

- module = the whole building (one `go.mod` at the top)
- module path (`example.com/shop`) = the building's street address
- package = one room / department (one folder, every file says the same `package` name)
- import path (`example.com/shop/internal/price`) = street address + room = the full postal address
- Exported name (`Format`, capital letter) = on the notice board: any importer may use it
- unexported name (`format`, small letter) = in the desk drawer: only this package sees it
- `internal/` = the STAFF ONLY corridor (only code inside the building may import it)
- `cmd/shop/main.go` = a reception desk: `package main` with `func main()`, one program
- `go.mod` require line = a contract with an outside supplier, at one exact version
- `replace` = "for that supplier, use the warehouse next door instead" (a local folder)
- `go.sum` = the delivery receipts with a fingerprint (hash) of every box received
- `init()` = a room's morning setup, run once before `main()`
- import cycle = two rooms that each refuse to open before the other one is open

Who may use what:

```
what you write                  who can use it                         example
------------------------------  -------------------------------------  ---------------------------------
func Format(...)                every package that imports price       price.Format(1250)
func format(...)                only files of package price            format(1250) inside price only
type Cart struct{ items ... }   Cart: everyone / items: only cart      c.items from main -> compile error
example.com/shop/internal/x     only packages under example.com/shop/  example.com/other -> "not allowed"
example.com/shop/pkg/x          anybody, from any module               a public library
cmd/shop (package main)         nobody imports it: it is a program     go build ./cmd/shop -> binary
price_test.go, package price    only `go test` compiles it             can test unexported names too
price_test.go, package price_test  `go test`, sees exported names only  tests your API like a user does
```

🎬 **What the program does, step by step.** You run `go build ./cmd/shop` in
`/lab`. `cmd/shop/main.go` imports `"fmt"`, `".../internal/cart"` and
`".../internal/price"`; cart itself imports price.

```
step / event                                         state after it
---------------------------------------------------  ------------------------------------------------------
go build ./cmd/shop                                  tool walks UP from /lab/cmd/shop and finds /lab/go.mod
read go.mod                                          module = example.com/shop, go 1.26, no requires
read cmd/shop/*.go                                   package main, 3 imports to resolve
import 1: "fmt"                                      first part has no dot -> standard library: $GOROOT/src/fmt
import 2: "example.com/shop/internal/cart"           starts with module path -> folder /lab/internal/cart
   internal check: importer example.com/shop/cmd/shop
   is inside example.com/shop (parent of internal/)   -> allowed
   read /lab/internal/cart/*.go (skip *_test.go)     all files say `package cart` -> OK
   cart imports "example.com/shop/internal/price"    -> folder /lab/internal/price, same rule, allowed
import 3: "example.com/shop/internal/price"          already loaded in import 2, reused (loaded once)
cycle check                                          main -> cart -> price, price imports only fmt: no cycle
compile order (dependencies first)                   1. fmt (cached)  2. price  3. cart  4. main
link                                                 one binary file: ./shop
./shop starts: initialise packages, deps first
   round 1: price  -> package vars, then init()      price ready
   round 2: cart   -> package vars, then init()      cart ready
   round 3: main   -> package vars, then init()      main ready
   round 4: no packages left -> call main()          the bill is printed
main() returns                                       program exits with code 0

Another module tries the same import (/lab/other, replace example.com/shop => ../):
import "example.com/shop/internal/price"             replace -> folder /lab/internal/price
   internal check: importer example.com/other
   is NOT inside example.com/shop                   -> STOP: "use of internal package ... not allowed"
```

What if you name a function `format` instead of `Format`? Inside package price
everything still works, but the moment `cart` calls `price.format(...)` the
build fails with `undefined: price.format`, because a small first letter keeps
the name in the desk drawer.

## Learn

### 1. Module vs package
- A **package** is one folder of `.go` files that all start with the same
  `package name` line. It is the unit you import.
- A **module** is a tree of packages with one `go.mod` at the top. It is the
  unit you version and download. `go.mod` says the module path and Go version:

```
module example.com/shop

go 1.26
```

`go list -m` prints the module, `go list ./...` prints every package in it.
Real output for the lab's finished shop:

```
$ go list -m
example.com/shop
$ go list ./...
example.com/shop/cmd/shop
example.com/shop/internal/cart
example.com/shop/internal/price
```

Compared with C++: there are no header files and no include paths. The import
path IS the location, and the compiler reads the exported names straight from
the package.

### 2. Folder = package
Rules, one by one:
1. Every `.go` file in a folder must have the same package name (test files may
   use `name_test`, see the table above).
2. By convention the name is the last part of the folder path: folder
   `internal/price` -> `package price`. You call its code as `price.Format`.
3. All files of a package share one namespace: a function in `a.go` can call an
   unexported function in `b.go` of the same folder.
4. `package main` with `func main()` is a program. Every other name makes a
   library package.

### 3. Exported vs unexported: the capital letter
There is no `public` or `private` keyword. A name that starts with an upper-case
letter is exported. This applies to functions, types, struct fields, methods,
constants and variables. Here `cmd/demo` tries to call the lower-case helper:

```go
package price

func rupees(paise int) int { return paise / 100 }

func Format(paise int) string { return "Rs" }
```

```go
package main

import (
	"fmt"

	"example.com/shop/internal/price"
)

func main() {
	fmt.Println(price.Format(1250))
	fmt.Println(price.rupees(1250))
}
```

Real output of `go build ./...`:

```
# example.com/shop/cmd/demo
cmd/demo/main.go:11:20: undefined: price.rupees
```

This is how you protect a type's rules: `type Cart struct { items []Item }`
exports `Cart` but not `items`, so other packages must go through `Add`, which
rejects a quantity of 0.

### 4. Import paths and the standard layout
The import path = module path + folder. A path whose first part has no dot
(`fmt`, `net/http`) is the standard library. A common service layout:

```
/lab
├── go.mod                  module example.com/shop
├── cmd/
│   └── shop/main.go        package main: wires things together, very little logic
└── internal/
    ├── price/price.go      package price
    └── cart/cart.go        package cart (imports internal/price)
```

`cmd/<app>/` holds one folder per program (a server, a migration tool, a CLI),
so `go build ./cmd/shop` and `go install ./cmd/...` work. Real output:

```
$ go build ./... && echo BUILD-OK
BUILD-OK
$ go run ./cmd/shop
skipped: cart: qty must be at least 1, got 0
2 x Rice 1kg = Rs 130.00
1 x Dal 500g = Rs 72.50
3 x Soap = Rs 119.97
total: Rs 322.47
with 10% off: Rs 290.23
```

### 5. internal/ is enforced by the go tool
A package whose path contains an `internal` element can only be imported by
packages rooted at the **parent** of that `internal` folder. For
`example.com/shop/internal/price` the parent is `example.com/shop`, so
`example.com/shop/cmd/shop` may import it and `example.com/other` may not. In
the lab, `/lab/other` is a second module that finds the shop through a
`replace` line, and its build fails. Real output:

```
$ cd other && go build ./...
package example.com/other
	main.go:7:2: use of internal package example.com/shop/internal/price not allowed
```

Use `internal/` for everything that is not a promise to the outside world. You
can then rename and change it freely without breaking anybody.

### 6. Initialization order: package vars, init(), main()
When a program starts, Go initialises packages **dependencies first**. Inside a
package, package-level variables are set first, then every `init()` function
runs (a file may have several, they run in the order written), then the next
package. `main()` runs last:

```go
package config

import "fmt"

var Port = defaultPort()

func defaultPort() int {
	fmt.Println("1. config: package-level var Port is set")
	return 8080
}

func init() {
	fmt.Println("2. config: init() runs, Port =", Port)
}
```

```go
package main

import (
	"fmt"

	"example.com/app/config"
)

var greeting = makeGreeting()

func makeGreeting() string {
	fmt.Println("3. main: package-level var greeting is set")
	return "hello"
}

func init() {
	fmt.Println("4. main: first init()")
}

func init() {
	fmt.Println("5. main: second init() (a file may have many)")
}

func main() {
	fmt.Println("6. main() starts:", greeting, "on port", config.Port)
}
```

Real output of `go run ./cmd/app`:

```
1. config: package-level var Port is set
2. config: init() runs, Port = 8080
3. main: package-level var greeting is set
4. main: first init()
5. main: second init() (a file may have many)
6. main() starts: hello on port 8080
```

Keep `init()` small. Reading files, opening database connections or reading
environment variables in `init()` makes packages hard to test (the test cannot
change anything before it runs). Do that in `main` and pass values down.

### 7. Import cycles are compile errors
If `price` imports `cart` and `cart` imports `price`, Go refuses to build.
Real output:

```
package example.com/shop/internal/cart
	imports example.com/shop/internal/price from cart.go
	imports example.com/shop/internal/cart from price.go: import cycle not allowed
```

Fixes, in the order to try them:
1. Move the shared thing (a constant, a small type) **down** into the package
   that needs nothing, or into a new small package both can import.
2. Make the lower package accept an **interface** it defines itself, and let the
   upper package pass in its concrete type.
3. Merge the two packages if they really are one idea.

### 8. go.mod, go.sum, go mod tidy and go get
A module that uses other modules lists them in `go.mod`:

```
module example.com/other

go 1.26

require example.com/shop v0.0.0

replace example.com/shop => ../
```

1. `require` = "I need this module at least at this version".
2. `replace` = "do not download it, use this folder" (handy for local
   development of two modules at once; the lab uses it so nothing is downloaded).
3. `go get example.com/lib@v1.4.0` (needs network) downloads a module into the
   module cache and writes the `require` line.
4. `go.sum` stores a cryptographic hash of every downloaded module version. On
   the next build the go tool checks the hash, so a changed or tampered download
   fails. Commit `go.sum` with `go.mod`.
5. `go mod tidy` makes `go.mod`/`go.sum` match your imports: it adds what you
   import and removes what you no longer use. Run it before every commit. A
   module that only uses the standard library (like the lab's) has no
   `require` lines, and `go mod tidy` leaves `go.mod` unchanged.

### 9. go doc reads your comments
A comment directly above `package` or an exported name is its documentation.
Start it with the name. Real output in the finished lab:

```
$ go doc ./internal/price
package price // import "example.com/shop/internal/price"

Package price turns amounts in paise into prices people can read and applies
discounts. 100 paise = 1 rupee.

func Discount(paise, percent int) int
func Format(paise int) string
$ go doc ./internal/price Discount
package price // import "example.com/shop/internal/price"

func Discount(paise, percent int) int
    Discount returns paise with percent taken off, rounded down to whole paise.
```

## Do it
The lab gives you Ravi's shop as one big `main.go`. You split it into
`internal/price` and `internal/cart` with exported APIs (the tests are external
`_test` packages, so they only see what you export), move `main` into
`cmd/shop`, prove with a second module that `internal/` cannot be imported from
outside, and document everything so `go doc` shows it.

## Check yourself
The quiz covers exported names, how an import path maps to a folder, who may
import an `internal/` package, initialization order, import cycles, and what
`go.sum` and `go mod tidy` are for.

## Interview angle
Expect "how do you structure a Go service?" and "what is the difference
between a package and a module?". A strong answer shows `cmd/` for binaries,
`internal/` for everything private, small packages named after what they
provide (not `utils`), dependencies pointing one way (handlers -> service ->
store), and `go mod tidy` plus a committed `go.sum` for reproducible builds.
In AI-pair rounds you may get a generated project with an import cycle or a
`utils` package everybody imports: explain how you would untangle it.
