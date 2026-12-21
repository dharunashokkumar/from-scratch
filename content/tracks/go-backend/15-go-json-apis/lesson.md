---
id: go-json-apis
title: "JSON APIs: encoding/json, strict input, and the right status codes"
track: go-backend
level: 2
minutes: 55
prerequisites: [go-routing-middleware, go-errors]
skills: [encoding-json, struct-tags, json-decoding, input-validation, http-status-codes, error-responses]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Nearly every backend you will build or debug speaks JSON over HTTP. The bugs
live at the edges: a field that leaks a secret, a list that comes back as
`null` and crashes the mobile app, a body with a typo in a field name that is
silently ignored, a 50 MB body that eats your memory, or a 500 where the
client deserved a clear 400. In this lesson Anu's notes API becomes a real JSON
API: it encodes notes, decodes requests strictly, validates them, and answers
with honest status codes and one error shape, `{"error": "..."}`.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** JSON is a **shipping label** stuck on a parcel. Your
Go struct is the **parcel's contents** in the warehouse. **Marshal** is the
packing clerk who reads the contents and writes the label; **Unmarshal /
Decode** is the receiving clerk who reads an incoming label and fills a box.
**Struct tags** are the clerk's **instruction card**: "write `ID` as `id`",
"skip `Body` if it is empty", "never write `EditKey`, it is secret". The
receiving clerk at Anu's door is **strict**: a label with a word nobody
ordered ("colour") is refused, a parcel heavier than 1 KB is refused at the
scale, and two labels on one parcel are refused.

- `json.Marshal(v)` = packing clerk: Go value -> JSON bytes
- `json.NewDecoder(r.Body).Decode(&v)` = receiving clerk: JSON bytes -> Go value
- struct tag `` `json:"title"` `` = instruction card: the name on the label
- `omitempty` = "leave this line off the label when it is empty"
- `json:"-"` = "never put this on any label" (secrets, internal fields)
- lower-case field (`secret string`) = locked in the back room: the clerk cannot even see it
- `DisallowUnknownFields()` = refuse labels with words we did not order
- `http.MaxBytesReader` = the weighing scale at the door (too heavy -> refused)
- status code = the stamp on the reply: 201 created, 400 your label is broken, 422 label fine but content wrong, 409 clashes with what we have, 404 no such parcel
- `{"error": "..."}` = the one standard complaint form every refusal uses

Status codes Anu's API uses, and when:

```
code  name                   when (notes API)                                 body
----  ---------------------  -----------------------------------------------  ---------------------------------
200   OK                     GET a note, GET the list, PATCH worked           the note / [ ... ]
201   Created                POST /notes made a note (+ Location: /notes/1)   the new note
400   Bad Request            body is not valid JSON, wrong type, unknown      {"error":"body contains ..."}
                             field, too large, empty, id "abc"
404   Not Found              no note with that id                             {"error":"note not found"}
409   Conflict               title already used by another note               {"error":"a note with this ..."}
422   Unprocessable Entity   valid JSON, but title blank or > 100 chars       {"error":"title is required"}
500   Internal Server Error  OUR bug (DB down, panic). Never for client input {"error":"internal server error"}
```

🎬 **What the program does, step by step.** Priya sends
`POST /notes` with `{"title":"  buy milk ","body":"2 litres","colour":"red"}`,
then fixes it and sends `{"title":"buy milk","body":"2 litres"}`.

```
event / Go line                                 state after it
----------------------------------------------  -----------------------------------------------------------
bytes arrive: POST /notes HTTP/1.1              mux matches "POST /notes" -> s.createNote(w, r)
  Content-Length: 56, body {"title":...}
var in struct{Title, Body string}               in = {Title:"" Body:""}
r.Body = http.MaxBytesReader(w, r.Body, 1024)   reading more than 1024 bytes will now fail
dec := json.NewDecoder(r.Body)                  decoder ready, nothing read yet
dec.DisallowUnknownFields()                     unknown keys -> error
dec.Decode(&in)  reads {                        start object
  key "title" -> in.Title                       in.Title = "  buy milk "
  key "body"  -> in.Body                        in.Body  = "2 litres"
  key "colour" -> no such field                 STOP: err = json: unknown field "colour"
readJSON turns it into                          err = body contains unknown field "colour"
errorJSON(w, 400, err.Error())                  w.Header: Content-Type: application/json
                                                sent: 400 / {"error":"body contains unknown field \"colour\""}
return                                          handler ends; store unchanged: {} nextID=1

second request: {"title":"buy milk","body":"2 litres"}
dec.Decode(&in)                                 in = {Title:"buy milk" Body:"2 litres"}, err = nil
dec.Decode(&struct{}{})                         err = io.EOF  -> exactly one JSON value, good
title := strings.TrimSpace(in.Title)            title = "buy milk"
title == "" ? no.  len(title) > 100 ? no        valid
s.Create("buy milk", "2 litres")                store: {1: buy milk} nextID=2
                                                n = Note{ID:1 Title:"buy milk" Body:"2 litres" Done:false
                                                  CreatedAt:2026-12-21 09:30:00 UTC EditKey:"k-secret"}
w.Header().Set("Location", "/notes/1")          headers: Location: /notes/1
writeJSON(w, 201, n)                            headers: Content-Type: application/json
  -> w.WriteHeader(201)                         sent: HTTP/1.1 201 Created + both headers
  -> json.NewEncoder(w).Encode(n)               tags: ID->"id", Body non-empty -> kept,
                                                EditKey `json:"-"` -> skipped
                                                sent body: {"id":1,"title":"buy milk","body":"2 litres",
                                                "done":false,"created_at":"2026-12-21T09:30:00Z"}\n
third request: POST same title again            s.Create -> ErrDuplicateTitle -> 409 {"error":"a note ..."}
GET /notes on a fresh, empty store              s.List() = nil slice -> fixed to []Note{} -> body "[]\n"
```

Without `DisallowUnknownFields`, a client that sends `"titel"` instead of
`"title"` gets a confusing "title is required" (or worse, a silently empty
field) instead of a clear "unknown field" error.

## Learn

### 1. Marshal: Go value to JSON

`json.Marshal(v)` returns `[]byte`. It only sees **exported** fields (capital
first letter) and names them after the field unless a tag says otherwise:

```go
type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body,omitempty"`
	Done      bool      `json:"done"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
	OwnerKey  string    `json:"-"`
	secret    string    // unexported: json cannot see it
}
```

Real output of marshalling a note, then the same note with a body and an
empty (non-nil) tags slice:

```
{"id":1,"title":"buy milk","done":false,"tags":null,"created_at":"2026-12-21T09:30:00Z"} <nil>
{"id":1,"title":"buy milk","body":"2 litres","done":false,"tags":[],"created_at":"2026-12-21T09:30:00Z"}
```

Read it step by step:
1. `body` is missing in line 1: `omitempty` drops it when it is `""`. In line 2
   it is there.
2. `OwnerKey` and `secret` never appear: `-` hides an exported field,
   lower case hides the rest.
3. `time.Time` becomes an RFC 3339 string, always. Store and send UTC.
4. `tags` is `null` for a **nil** slice and `[]` for an **empty** one. For a
   JavaScript client, `null.length` throws. More in section 6.
5. Without tags, Go uses the field name: `struct{ Title string }` printed
   `{"Title":"x"}`. Public APIs almost always use tags.

`omitempty` also drops `0`, `false` and nil pointers, so never put it on a
field like `done` where `false` is real information.

### 2. Unmarshal: JSON to Go value, and the float64 surprise

Decoding into a struct fills only the fields whose names match (matching is
**case-insensitive**: `{"TITLE": ...}` fills `Title`). Unknown keys are
ignored by default, and a `json:"-"` field cannot be set from outside: a
client sending `"OwnerKey":"hack"` changed nothing in our real run.

Decoding into `map[string]any` is the "I don't know the shape" mode. Real run
on `{"id":7,"title":"call Ravi","done":false,"tags":["a"],"price":12.5}`:

```
id     float64 7
title  string call Ravi
done   bool false
tags   []interface {} [a]
price  float64 12.5
```

Every JSON number becomes `float64`, even `7`. So `m["id"] == 7` is false
(an `int` is not a `float64`), and big IDs above 2^53 lose precision. Prefer
real structs; if you must use `any`, call `dec.UseNumber()`.

### 3. Reading request bodies safely

For HTTP, use `json.NewDecoder(r.Body)` (it streams; no need to read the
whole body first) and wrap it in rules:

1. `r.Body = http.MaxBytesReader(w, r.Body, 1024)`: reading past 1 KB fails
   with `*http.MaxBytesError`, and the server closes the connection after the
   reply. Without it, one client can send gigabytes.
2. `dec.DisallowUnknownFields()`: typos and fields from a newer client become
   errors instead of silent data loss.
3. `dec.Decode(&in)` for the value.
4. A second `dec.Decode(&struct{}{})` must return `io.EOF`: otherwise the body
   had extra data like `{"a":1}{"a":2}`.

What `Decode` returns for bad bodies (real run, error type and message):

```
"{\"title\":\"buy milk\"}"         -> <nil>: <nil>
                                      second Decode: EOF
""                                 -> *errors.errorString: EOF
"{\"title\":\"buy milk\""          -> *errors.errorString: unexpected EOF
"{\"title\":\"buy milk\",}"        -> *json.SyntaxError: invalid character '}' looking for beginning of object key string
"{\"title\":42}"                   -> *json.UnmarshalTypeError: json: cannot unmarshal number into Go struct field input.title of type string
"{\"title\":\"x\",\"colour\":\"red\"}" -> *errors.errorString: json: unknown field "colour"
"{\"title\":\"x\"}{\"title\":\"y\"}" -> <nil>: <nil>
                                      second Decode: json: unknown field "title"
"{\"title\":\"aaaaaaaaaaaaaaaaaaaa..." -> *http.MaxBytesError: http: request body too large
```

These raw messages mention Go types (`input.title`), so a `readJSON` helper
turns each kind into a client-friendly message with `errors.Is` /
`errors.As` (lesson 6): `io.EOF` -> "body must not be empty",
`*json.UnmarshalTypeError` -> "wrong type for field "title"" (its `Field`
holds the JSON name), and so on. The lab builds exactly this helper.

### 4. Validate after decoding

Valid JSON can still be a bad request: a blank title, a title of 5,000
characters, a negative quantity. Decode first, then check the values:

```go
title := strings.TrimSpace(in.Title)
switch {
case title == "":
	errorJSON(w, http.StatusUnprocessableEntity, "title is required")
	return
case len(title) > 100:
	errorJSON(w, http.StatusUnprocessableEntity, "title must be at most 100 characters")
	return
}
```

400 vs 422: 400 means "I could not even read your body"; 422 means "I read it,
the values are not acceptable". Many teams use 400 for both; what matters is
being **consistent** and never answering client mistakes with 500.

### 5. Writing JSON responses: one helper, one error shape

```go
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func errorJSON(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
```

The order is the lesson-13 order: header, status, body. `Encode` adds a
newline at the end, which is handy for curl. Here is the finished lab server
(real run):

```
$ curl -s localhost:8080/notes
[]
$ curl -s -i -X POST localhost:8080/notes -d '{"title":"buy milk","body":"2 litres"}'
HTTP/1.1 201 Created
Content-Type: application/json
Location: /notes/1
Date: Mon, 21 Dec 2026 15:39:19 GMT
Content-Length: 105

{"id":1,"title":"buy milk","body":"2 litres","done":false,"created_at":"2026-12-21T15:39:19.610177034Z"}
$ curl -s -w " [%{http_code}]" -X POST localhost:8080/notes -d '{"title":"buy milk"}'
{"error":"a note with this title already exists"}
 [409]
$ curl -s -w " [%{http_code}]" -X POST localhost:8080/notes -d '{"title":"  "}'
{"error":"title is required"}
 [422]
$ curl -s -w " [%{http_code}]" -X POST localhost:8080/notes -d '{"title":42}'
{"error":"body has the wrong type for field \"title\""}
 [400]
$ curl -s -w " [%{http_code}]" -X POST localhost:8080/notes -d '{"title":"x","colour":"red"}'
{"error":"body contains unknown field \"colour\""}
 [400]
$ curl -s -w " [%{http_code}]" -X POST localhost:8080/notes -d ''
{"error":"body must not be empty"}
 [400]
$ curl -s -w " [%{http_code}]" localhost:8080/notes/9
{"error":"note not found"}
 [404]
```

Every error has the same shape, so a client needs one line of code to show
it. A 201 comes with a `Location` header pointing at the new resource. (This
server used the real clock, so `created_at` has nanoseconds; the lab passes a
fixed clock to make tests exact.)

### 6. Pitfall: nil slice becomes null

```go
var nilNotes []Note
json.Marshal(nilNotes)   // null
json.Marshal([]Note{})   // []
```

Real output: `nil slice: null` and `empty slice: []`. A list endpoint built
with `var out []Note` and `append` returns `null` when there is nothing to
append. Fix it at the edge: `if notes == nil { notes = []Note{} }`. The lab's
store returns nil on purpose so you meet this bug in a test, not in production.

### 7. PATCH: telling "not sent" from "sent as false"

A partial update must change only the fields the client sent. With plain
fields you cannot tell `{}` from `{"done":false}`. Pointer fields can (real
run):

```
{}                         plain: title="" done=false   pointer: title=nil (not sent) done=nil (not sent)
{"done":false}             plain: title="" done=false   pointer: title=nil (not sent) done=false
{"title":"","done":true}   plain: title="" done=true   pointer: title="" done=true
```

`nil` means "the key was absent"; a non-nil pointer to `false` or `""` means
"the client really sent that". Validate the pointed-to value only when the
pointer is not nil.

## Do it
Open the lab. You tag the `Note` struct (with a secret field that must never
leak), write `writeJSON` / `errorJSON`, build a strict `readJSON` that turns
every decode error into a clean message, then write `POST /notes` with
validation (400 / 409 / 422 / 201 + Location), `GET /notes` that returns `[]`
not `null`, `GET /notes/{id}`, and a `PATCH` with pointer fields.

## Check yourself
The quiz covers struct tags (`omitempty`, `-`), unexported fields, what a JSON
number becomes in `map[string]any`, nil vs empty slices, choosing 400 / 404 /
409 / 422 / 500, the order of readJSON's safety steps, and why PATCH needs
pointers.

## Interview angle
Expect "design the endpoints for a notes service" or "review this handler".
Interviewers look for: input limits (`MaxBytesReader`), strict decoding,
validation separate from parsing, consistent error bodies, the right status
codes (and never 500 for bad input), no secrets in responses, `[]` instead of
`null`, correct `Content-Type`, and `Location` on 201. Knowing the `float64`
and nil-slice surprises shows real production experience.
