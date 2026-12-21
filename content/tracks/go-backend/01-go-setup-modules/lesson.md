---
id: go-setup-modules
title: Go setup, modules and your first binary
track: go-backend
level: 0
minutes: 35
prerequisites: []
skills: [go-toolchain, go-modules, go-run-build, cross-compile, gofmt-vet]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Docker, Kubernetes, Prometheus, Terraform, etcd, Caddy and most of the tools a
backend or DevOps engineer touches every day are written in Go. Teams pick Go
for servers because one `go build` gives you **one file** that runs on a server
with nothing else installed: no runtime to install, no `node_modules`, no
missing `.so` libraries. Before you can write any of that, you need to know what
the `go` command does to your folder: what a module is, what `go run` and
`go build` leave behind, and how to build a Linux ARM binary from a laptop.
Interviewers for DevOps roles ask exactly these questions ("how do you ship a Go
service in a 10 MB container?").

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of Ravi's shop kitchen. Every `.go` file is a
**recipe card**. All the cards for one dish live in one **recipe box**, and the
box has a **label** on the lid with the box's name and which edition of the
cookbook it follows. The **oven** reads every card in the box and bakes one
sealed **lunchbox**. You can hand that lunchbox to anyone, anywhere: they do not
need your kitchen, your oven or your cards to eat it. That is the big idea of Go:
the kitchen stays with you, only the lunchbox travels.

- `.go` file = a recipe card (source code you write)
- package = a stack of cards that belong together in one folder (all say `package main` at the top)
- module = the recipe box (one project folder and everything under it)
- `go.mod` = the label on the box lid (the module's name, like `example.com/hello`, and the Go version)
- `package main` + `func main()` = the card that says "START HERE" (where the program begins)
- compiler (`go build`) = the oven (turns every card into one lunchbox)
- binary = the sealed lunchbox (one file that runs on its own)
- `go run` = bake, eat right now, throw the lunchbox away (nothing left in your folder)
- `GOOS` / `GOARCH` = which customer's plate the lunchbox must fit (Linux or Windows, Intel or ARM)
- `go fmt` = the head chef who rewrites every card in the same neat handwriting
- `go vet` = the food inspector who reads the cards for silly mistakes before baking

The `go` commands you will use every day, and what each leaves in your folder:

```
command                       what it does                               what changes in the folder
----------------------------  -----------------------------------------  ---------------------------------
go mod init example.com/hello make the recipe box label                  new file go.mod
go run .                      bake all cards here, run, throw away       nothing (binary goes to a temp dir)
go build                      bake and KEEP the lunchbox                 new binary named after the folder
go build -o hello             bake, keep it, name it "hello"             new binary "hello"
GOOS=linux GOARCH=arm64       bake for another machine (ARM Linux)       new binary that will NOT run here
  go build -o hello-arm64
go fmt ./...                  rewrite cards in standard style            .go files re-indented (tabs)
go vet ./...                  look for likely bugs, do not bake          nothing (prints problems, exit 1)
go version                    which oven do I have                       nothing
go env GOPATH GOROOT          where is the oven, where is the pantry     nothing
```

🎬 **What the program does, step by step.** Ravi makes a brand-new folder and
builds his first program. Watch the folder after every command.

```
command / event                          folder /lab/hello after it
---------------------------------------  ------------------------------------------------------
mkdir -p /lab/hello && cd /lab/hello     (empty)
go mod init example.com/hello            go.mod:  module example.com/hello
                                                  go 1.26.12
(write main.go)                          go.mod, main.go
  package main                             main.go says: I am the START HERE package
  import "fmt"                             I use the fmt (format/print) package from the std library
  func main() {                            the program starts on this line
      fmt.Println("Hello, Ravi")           print one line
  }
go run .                                 1. go reads go.mod -> module example.com/hello
                                         2. finds every .go file in "." -> [main.go]
                                         3. compiles them + fmt + runtime into a temp binary
                                         4. runs it -> prints: Hello, Ravi
                                         5. deletes the temp binary
                                         folder still: go.mod, main.go   (nothing new)
go build -o hello                        same steps 1-3, but the binary is KEPT
                                         folder: go.mod, main.go, hello (2.3 MB, -rwxr-xr-x)
./hello                                  prints: Hello, Ravi   (no go command needed now)
(add greet.go, package main,             folder: go.mod, main.go, greet.go, hello (old!)
 func greet(name string) string)
(change main.go to                       ./hello still prints the OLD build: binary is a
 fmt.Println(greet("Ravi")))             snapshot, it does not see source changes
go run main.go                           only main.go is compiled -> "undefined: greet" -> exit 1
go run .                                 both files compiled -> Hello, Ravi
go build -o hello                        hello rebuilt from main.go + greet.go
GOOS=linux GOARCH=arm64                  folder: ..., hello, hello-arm64
  go build -o hello-arm64                  byte 18 of hello       = 3e  (x86-64)
                                           byte 18 of hello-arm64 = b7  (ARM64)
./hello-arm64                            "cannot execute binary file: Exec format error"
                                         (it is a lunchbox for another plate: copy it to a
                                          Raspberry Pi or a Graviton server and it runs there)
```

What if you run `go run main.go` in a folder with two files? Go only compiles
the one file you named, so every function in the other file is "undefined": use
`go run .` to mean "this whole package".

## Learn

### 1. What Go is, in one minute
Go is a **compiled** language made at Google in 2009 for big server software.
Compiled means a program called the **compiler** turns your text into machine
code before the program runs, like C++ (and unlike Python, which reads your
text while it runs). Four things make Go popular for backend work:
1. **One static binary.** The output is one file with everything inside, even
   the Go runtime (the garbage collector and the scheduler). Copy it to a server
   and run it.
2. **Fast builds.** Big projects compile in seconds, not minutes.
3. **Goroutines.** Cheap threads for handling thousands of requests at once
   (lessons 08-11).
4. **Small language.** 25 keywords, one way to format code, one build tool. A
   new teammate can read anyone's Go on day one.

Compared with C++: no header files, no Makefile, no linker flags, no
`#include` order problems. You write `.go` files and run `go build`.

### 2. Check your install
The `go` command is the whole toolchain (compiler, test runner, formatter,
package manager). In the lab image:

```
$ go version
go version go1.26.12 linux/amd64
$ go env GOPATH GOROOT GOOS GOARCH
/go
/usr/local/go
linux
amd64
```

Read it line by line:
1. `go1.26.12` is the Go version; `linux/amd64` is the machine it builds for by default.
2. `GOROOT` (`/usr/local/go`) is where Go itself lives: the compiler and the
   standard library (`fmt`, `net/http`, ...). You never edit it.
3. `GOPATH` (`/go`) is Go's pantry: downloaded modules go to `$GOPATH/pkg/mod`
   and `go install` puts tools in `$GOPATH/bin`. Your code does **not** have to
   live there (that was the old, pre-2018 way).
4. `GOOS`/`GOARCH` are the target system and CPU.

To install on your own Linux machine you download the tarball from go.dev,
unpack it to `/usr/local/go` and add `/usr/local/go/bin` to `PATH`.

### 3. Make a module with `go mod init`
A **module** is a folder of Go code with a `go.mod` file at the top. Every
project starts with one:

```
$ mkdir -p shop && cd shop
$ go mod init example.com/shop
go: creating new go.mod: module example.com/shop
$ ls
go.mod
```

`go.mod` has two lines at first:
1. `module example.com/shop` is the **module path**: the name other code uses to
   import your packages. For real projects it is usually the repo URL, like
   `github.com/dharunashokkumar/from-scratch`. It does not have to exist online.
2. `go 1.26.12` (or `go 1.26`) is the minimum Go version this code needs.

Later, when you add a library, `go.mod` gets `require` lines and a second file,
`go.sum`, stores checksums of what was downloaded.

### 4. The smallest program, and Go's strict rules
```go
package main

import (
	"fmt"
	"os"
)

func main() {
	owner := "Ravi"
	stock := 12
	fmt.Println(owner + "'s shop is open")
}
```

Real output:

```
$ go run .
# example.com/shop
./main.go:5:2: "os" imported and not used
./main.go:10:2: declared and not used: stock
```

Walk through it:
1. `package main` says this folder builds a **program**, not a library.
2. `import` lists packages you use. `fmt` prints text.
3. `func main()` is where the program starts. It takes no arguments and returns
   nothing (use `os.Args` and `os.Exit` for those).
4. Go **refuses to compile** an unused import or an unused local variable. In
   C++ this is a warning you can ignore; in Go it is an error. It keeps code clean.

Delete the `os` import and the `stock` line and it runs:
`Ravi's shop is open`. That fixed 8-line file is the one used below.

### 5. `go run` vs `go build`
- `go run .` compiles into a temporary folder, runs the result, then throws it
  away. Use it while you are writing code.
- `go build` compiles and **keeps** the binary. Use it to ship.

```
$ go build -o shop
$ ls -lh
total 2.3M
-rw-r--r-- 1 root root   33 Dec 21 15:29 go.mod
-rw-r--r-- 1 root root  101 Dec 21 15:29 main.go
-rwxr-xr-x 1 root root 2.3M Dec 21 15:29 shop
$ ./shop
Ravi's shop is open
$ ldd ./shop
	not a dynamic executable
```

`ldd` lists the shared libraries a program needs. "not a dynamic executable"
means the binary needs **none**: it is **static**. That is why a Go service fits
in a tiny `FROM scratch` Docker image. (If you import `net` or `os/user`, Go may
link the C library; build with `CGO_ENABLED=0` to force a fully static file.)

### 6. Many files, one package
Split code into files freely. Every file in the folder says `package main` and
they all see each other's functions, with no `#include`:

```go
// greet.go
package main

// greet builds the welcome line for one customer.
func greet(name string) string {
	return "Hello, " + name
}
```

```go
// main.go
package main

import "fmt"

func main() {
	fmt.Println(greet("Ravi"))
	fmt.Println(greet("Anu"))
}
```

```
$ go run main.go
# command-line-arguments
./main.go:6:14: undefined: greet
./main.go:7:14: undefined: greet
$ go run .
Hello, Ravi
Hello, Anu
```

`go run main.go` compiles only that one file. `.` means "the package in this
folder", so always use `go run .` and `go build`.

### 7. Cross-compiling: build for another machine
Set two environment variables and the same laptop builds for any target. Go has
47 targets; the common ones are `linux/amd64`, `linux/arm64`, `darwin/arm64`
(Apple silicon Macs) and `windows/amd64`.

```
$ CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o shop-arm64
$ ./shop-arm64
bash: line 1: ./shop-arm64: cannot execute binary file: Exec format error
$ go version -m shop-arm64 | grep -E "path|GOOS|GOARCH"
	path	example.com/shop
	build	GOARCH=arm64
	build	GOOS=linux
$ od -A d -t x1 -j 18 -N 1 shop
0000018 3e
$ od -A d -t x1 -j 18 -N 1 shop-arm64
0000018 b7
```

Step by step:
1. The ARM binary cannot run on this Intel machine: "Exec format error". That is
   expected. It runs on an AWS Graviton server or a Raspberry Pi.
2. `go version -m` reads the build info Go stores inside every binary: module
   path, Go version, GOOS, GOARCH.
3. Every Linux binary is an **ELF** file. It starts with the bytes `7f 45 4c 46`
   ("\x7fELF"), and byte 18 names the CPU: `3e` = x86-64, `b7` = ARM64.
   `od` (octal dump) shows raw bytes; `-j 18 -N 1` means "skip 18, show 1".
   A Windows build (`GOOS=windows`) starts with `MZ` instead.

### 8. `go fmt` and `go vet`
Go has one official style. Nobody argues about tabs or braces. Here is a
messy file with a bug in it (line 6 is not indented, line 7 prints a string
with `%d`, the "integer" verb):

```go
package main

import "fmt"

func main() {
fmt.Println("Ravi's shop is open")
	fmt.Printf("%d items in stock\n", "twelve")
}
```

```
$ go run .
Ravi's shop is open
%!d(string=twelve) items in stock
$ go vet .
main.go:7:14: fmt.Printf format %d has arg "twelve" of wrong type string
$ gofmt -l .
main.go
$ go fmt ./...
main.go
```

1. The program compiled and ran but printed garbage: `%d` wants a number, it
   got the string `"twelve"`.
2. `go vet` found it **without running the program**. It checks Printf formats,
   unreachable code, copied locks and more. Run it before every commit; CI does.
3. `gofmt -l` lists files that are not formatted; `go fmt ./...` fixes them in
   place (`./...` means "this folder and every folder below"). After it,
   line 6 starts with a tab like every other line. Formatting never changes
   what the program does, only how it looks.

### 9. How a build works
When you type `go build`:
1. Read `go.mod` to learn the module path and Go version.
2. Find the packages: your folder plus every import (`fmt`, and what `fmt`
   imports, down to `runtime`).
3. **Compile** each package once into an object file and cache it
   (`go env GOCACHE`). That is why the second build is instant.
4. **Link** all object files plus the runtime into **one** executable.
5. Write it with `rwx` permission bits so you can run it.

## Do it
The lab has you build a real module from nothing: `go mod init`, a `main.go`
that prints exactly `Hello, Ravi`, a kept binary, a second file with a `greet`
function, and an ARM64 cross-compiled binary that you inspect byte by byte.

## Check yourself
The quiz covers what `go.mod` holds, `go run` vs `go build`, why
`go run main.go` fails with two files, what `GOOS`/`GOARCH` do, what `go vet`
catches, and the order of a build.

## Interview angle
DevOps and backend interviewers use this as a warm-up: "how do you build a Go
service for an ARM server?", "why is the Docker image for a Go app so small?",
"what is go.mod / go.sum?". A strong answer names static linking,
`CGO_ENABLED=0`, cross-compiling with `GOOS`/`GOARCH`, a multi-stage Dockerfile
that copies one binary into a tiny image, and `go vet` plus `gofmt` in CI.
