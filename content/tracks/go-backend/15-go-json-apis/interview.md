### Q: How do you safely decode a JSON request body in a Go handler?
**Mode:** no-ai

1. Limit the size first: `r.Body = http.MaxBytesReader(w, r.Body, 1<<20)`.
   Otherwise a client can stream gigabytes into your process.
2. `dec := json.NewDecoder(r.Body)` and `dec.DisallowUnknownFields()` so typos
   and unexpected fields are errors, not silent data loss.
3. `dec.Decode(&in)` into a **struct made for this endpoint** (not your DB
   model, so clients cannot set fields like `id` or `is_admin`).
4. Decode once more and require `io.EOF`, rejecting `{"a":1}{"a":2}`.
5. Map errors with `errors.Is`/`errors.As`: `io.EOF` (empty),
   `io.ErrUnexpectedEOF` and `*json.SyntaxError` (broken),
   `*json.UnmarshalTypeError` (wrong type, `.Field`), `*http.MaxBytesError`
   (too large), unknown field (string prefix). Reply 400 with a clean message.
6. Then validate values (required, lengths, ranges) and reply 422 (or 400).

**Follow-ups:**
- Why not io.ReadAll then json.Unmarshal? (Works, but without a limit it reads everything into memory; the decoder streams and stops early.)
- Should you require Content-Type: application/json? (Often yes, 415 Unsupported Media Type otherwise; it also blocks some cross-site form posts.)

### Q: Which status codes should a JSON API return, and what goes wrong when teams get them wrong?
**Mode:** no-ai

200 for reads and updates, 201 + `Location` for creation, 204 for a delete
with no body, 400 for an unreadable body or bad parameters, 401 for missing
or bad credentials, 403 for "authenticated but not allowed", 404 for a
missing resource, 409 for a conflict with current state (duplicate title,
version mismatch), 422 for well-formed input that breaks a rule, 429 for rate
limits, 500 only for the server's own failures, 503 when it is temporarily
unavailable. Getting it wrong hurts in real ways: a 500 for bad input pages
the on-call engineer and pollutes error-rate SLOs; a 200 with an error in the
body breaks client retries and monitoring; returning 404 vs 403 inconsistently
leaks which resources exist.

**Follow-ups:**
- Which of these are safe for a client to retry automatically? (5xx and 429 with backoff, for idempotent requests; never blindly retry a POST that may have succeeded.)
- Why have one error body shape? (Clients and logs parse one format; you can add a machine-readable code field later.)

### Q: What are the classic encoding/json surprises in Go?
**Mode:** no-ai

- Only exported fields are encoded; a lower-case field disappears silently.
- A nil slice encodes as `null`, an empty slice as `[]`; nil maps become `null`.
- Numbers decoded into `any` are `float64` (precision loss above 2^53); use
  structs or `UseNumber`.
- `omitempty` drops `false`, `0` and `""`, so it is wrong for fields where
  those values matter; it does nothing for struct values like `time.Time`
  (Go 1.24 added `omitzero` for that).
- Field matching on decode is case-insensitive.
- Unknown fields are ignored unless you call `DisallowUnknownFields`.
- `time.Time` uses RFC 3339; send UTC.

**Follow-ups:**
- How would you send a big int64 ID to a JavaScript client? (As a string, using the `,string` tag option, because JS numbers are float64.)
- How do you customise encoding for one type? (Implement json.Marshaler / json.Unmarshaler, or encoding.TextMarshaler.)

### Q: An AI assistant wrote this create handler for Anu's notes API. Review it.
**Mode:** ai-pair

```go
type Note struct {
	ID      int
	Title   string
	EditKey string
	Tags    []string
}

func (s *Store) create(w http.ResponseWriter, r *http.Request) {
	var n Note
	body, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(body, &n); err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}
	s.notes = append(s.notes, n)
	w.WriteHeader(201)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(n)
}
```

Problems:
1. Decodes straight into the model: the client chooses `ID` and `EditKey`
   (mass assignment). Use an input struct with only `title`/`body`.
2. No size limit (`io.ReadAll` of an unbounded body) and the read error is
   ignored.
3. Bad JSON returns **500** with a raw Go error: it is the client's fault, so
   400 with `{"error": "..."}`; raw errors also leak internals.
4. No validation (blank title, length) and no duplicate check (409).
5. `s.notes = append(...)` from concurrent handlers is a data race; no ID is
   assigned.
6. `Content-Type` is set after `WriteHeader`, so it is lost; no `Location`.
7. No tags: the JSON uses `ID`/`EditKey` names and **leaks `EditKey`** in the
   response; `Tags` comes back as `null`.

Fix: input struct + `readJSON` (MaxBytesReader, DisallowUnknownFields, single
value) -> validate -> `store.Create` under a mutex -> `Location` +
`writeJSON(w, 201, n)` with tags (`json:"-"` on EditKey). Prove it with table
tests on `httptest.NewRecorder` for every status, a test that the response
never contains the edit key, and a `-race` test with concurrent POSTs against
`httptest.NewServer`.

**Follow-ups:**
- How do you keep API structs and DB structs from drifting apart? (Separate types with explicit mapping functions; tests on the JSON shape.)
- How would you version this API when a field changes meaning? (Add new fields instead of changing old ones, or /v2 routes; never reuse a field name for a new meaning.)

### Q: How would you implement PATCH for partial updates?
**Mode:** no-ai

Decode into a struct whose fields are pointers (`Title *string`, `Done
*bool`). A nil pointer means "not sent, leave it"; a non-nil pointer means
"set to this", even when the value is `false` or `""`. Validate only the
fields that are present, apply them inside one locked update (or one SQL
`UPDATE ... SET col = COALESCE($1, col)`), and return 200 with the full
updated resource, 404 if it does not exist, 409 on conflicts. An alternative
is JSON Merge Patch (RFC 7386) where `null` means "delete this field", which
needs a custom type to tell null from absent.

**Follow-ups:**
- What is the difference between PUT and PATCH? (PUT replaces the whole resource and is idempotent; PATCH changes part of it.)
- How do you stop two clients from overwriting each other's PATCH? (Optimistic locking: an ETag or version field and If-Match, 412 or 409 on mismatch.)
