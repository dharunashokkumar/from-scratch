### Q: What is the difference between a package and a module in Go?
**Mode:** no-ai

A package is one folder of `.go` files that share a `package` name; it is the
unit of compilation and of import, and it decides visibility (exported names
start with a capital letter). A module is a tree of packages with a `go.mod`
at its root; it is the unit of versioning and distribution. `go.mod` gives the
module path (the prefix of every import path inside it), the Go version, and
the other modules it requires at exact minimum versions. `go.sum` holds hashes
of those dependencies so builds are reproducible and tamper-evident.

Example: module `example.com/shop` contains packages
`example.com/shop/internal/price`, `example.com/shop/internal/cart` and
`example.com/shop/cmd/shop`.

**Follow-ups:**
- Can one repository hold several modules? (Yes, each folder with its own go.mod is a separate module; go work can tie them together for local development.)
- How does Go pick dependency versions? (Minimal version selection: the highest of the minimum versions required anywhere in the build, never "latest" automatically.)

### Q: How would you lay out a Go HTTP service repository, and why?
**Mode:** no-ai

```
go.mod
cmd/notesd/main.go         wiring only: config, logger, DB, server, signals
internal/config            load and validate config
internal/notes             domain types and the service (business rules)
internal/store/postgres    database code
internal/httpapi           handlers, routing, middleware
migrations/                SQL files
```

`cmd/<name>` holds one folder per binary, so a migrate tool or worker can live
beside the server. Everything else goes under `internal/`, so no other module
can depend on it and I can refactor freely. Dependencies point one way:
`httpapi -> notes -> store`, and the lower packages define small interfaces
they need instead of importing upward. I avoid `utils`/`common` packages:
names should say what the package provides (`price`, `auth`), and grab-bag
packages become import-cycle magnets. I keep `main` thin so most code is
testable without starting the program.

**Follow-ups:**
- When would you use a top-level pkg/ folder? (Only for code you truly want other modules to import; many teams skip it.)
- Where do the tests go? (Next to the code: foo_test.go in the same folder, package foo or foo_test.)

### Q: Who can import a package under internal/, and how is that enforced?
**Mode:** no-ai

A package whose import path contains an `internal` element can only be imported
by packages whose path starts with the parent of that `internal` element. For
`example.com/shop/internal/price` that parent is `example.com/shop`, so
`example.com/shop/cmd/shop` and `example.com/shop/internal/cart` may import it,
but `example.com/other` cannot, even with a `replace` pointing at the code on
disk. It is enforced by the go command at build time with the error
`use of internal package ... not allowed`, not just by convention. Nested
`internal` folders work the same way at their level, e.g.
`.../store/internal/sqlgen` is only importable from under `.../store/`.

**Follow-ups:**
- Why is this useful for a library author? (Everything under internal/ can change in any release without breaking users, because nobody can depend on it.)
- Does unexported vs exported still matter inside internal packages? (Yes: it controls access between packages of your own module.)

### Q: You get "import cycle not allowed" between handlers and store. How do you fix it?
**Mode:** no-ai

First find the edge that points the wrong way, usually with the error's
"imports X from file.go" lines. Typical cause: `store` imports `handlers` to
reuse a type or a helper. Fixes:
1. Move the shared type down into the lower package (or a small `notes`
   domain package both import), so the arrows point one way: handlers -> store.
2. Dependency inversion: the lower package declares the interface it needs
   (`type Clock interface{ Now() time.Time }`), and the upper package passes in
   a concrete value. The lower package never imports the upper one.
3. If two packages cannot work without each other, they are one package: merge them.

Go forbids cycles on purpose: it keeps builds fast, makes initialization order
well defined, and forces a layering you can explain.

**Follow-ups:**
- Can an _test.go file create a cycle? (An internal test can; an external package foo_test may import packages that import foo, which is the escape hatch.)
- How do you see the import graph? (go list -deps ./..., or go list -f '{{.ImportPath}}: {{.Imports}}' ./...)

### Q: An AI assistant generated this layout and the build fails. What is wrong and how do you fix it?
**Mode:** ai-pair

```
go.mod                        module github.com/anu/notes
main.go                       package main; import "github.com/anu/notes/utils"
utils/utils.go                package utils; import "github.com/anu/notes/db"
                              func formatTitle(s string) string {...}
db/db.go                      package db; import "github.com/anu/notes/utils"
                              var Conn = mustOpen(os.Getenv("DB_URL"))   // runs at import
api/handlers.go               package handlers; calls utils.formatTitle(t)
```

Problems:
1. `utils` imports `db` and `db` imports `utils`: an import cycle. A `utils`
   grab-bag invites this. Move `formatTitle` into the package that owns titles
   (e.g. `internal/notes`) and let `db` import nothing upward.
2. `formatTitle` is lower-case, so `handlers` gets `undefined: utils.formatTitle`.
   Export it (`FormatTitle`) only if another package really needs it.
3. Folder `api` declares `package handlers`: legal, but confusing; the import
   path ends in `api` while code says `handlers.X`. Make folder and name match.
4. `db.Conn` opens a database in a package-level variable, which runs during
   initialization of every program and test that imports `db`, reads the
   environment at import time and makes tests need a live database. Open it in
   `main` and pass it down.
5. Nothing is under `internal/`, so the whole tree is public API of
   `github.com/anu/notes`. Move it to `internal/` and `main.go` to `cmd/notesd/`.

How I prove it: `go build ./...` and `go vet ./...` pass, `go list -deps ./...`
shows no cycle, and the store tests run without a database because nothing
connects during init.

**Follow-ups:**
- Why is "folder name = package name" a convention and not a rule? (The compiler uses the package clause; mismatches are legal but surprise readers and tools.)
- How would you keep generated code from growing a utils package again? (Review rule: package names say what they provide; a linter or architecture test that checks allowed imports.)
