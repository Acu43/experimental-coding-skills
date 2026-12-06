# Go Library Design Guide

Dec 5, 2026 · @Hamit

<!-- core:1 -->
## Principles

A Go library is small, plain and stable: a focused package with a short API that works on its zero value,
returns concrete types and errors, and never breaks its importers. Loosely based on the Go team's own guidance
(Effective Go, Code Review Comments, the Go blog) and Google's Go style guide. Current to Go 1.27.

The Go Proverbs (Pike, 2015) that decide library questions:

- Clear is better than clever.
- The bigger the interface, the weaker the abstraction — 1–3 methods, like `io.Reader`.
- Make the zero value useful: `var b bytes.Buffer` works without a constructor.
- Don't communicate by sharing memory; share memory by communicating.
- Channels orchestrate; mutexes serialize. Keep both internal.

## Packages, layout and naming

A package is the unit of API in Go. Give it one clear purpose and a short noun name that reads well before each exported identifier ([Code Review Comments](https://go.dev/wiki/CodeReviewComments); [Google Go style: best practices](https://google.github.io/styleguide/go/best-practices)).

### Layout

Start with one package at the module root. Add `internal/` when you have code you don't want other modules to import; it is enforced by the compiler. Add `cmd/` only when the module ships commands ([Organizing a Go module](https://go.dev/doc/modules/layout)).

```
modname/
  go.mod            module github.com/someuser/modname
  modname.go        package modname: the public API
  modname_test.go
  example_test.go   runnable examples shown on pkg.go.dev
  auth/             a second public package, only if it is a distinct concept
  internal/         helpers other modules cannot import
  cmd/modtool/      main package, only if you ship a command
```

- Keep packages focused. Put tightly coupled types together and split out conceptually distinct pieces. Avoid tiny packages: needing interfaces just to break import cycles is a sign the split is wrong.
- `pkg/`, `configs/` and similar directory names carry no meaning to the toolchain. Only `internal` and `cmd` do.

<!-- core:18 -->
### The tree is the architecture

- **A package per layer, a directory per package**, and the import path is the layer's name:
  `example.com/app/http` imports `example.com/app/transport`, never the reverse. Go rejects import cycles, so
  the direction is enforced for free; `internal/` keeps a layer's private packages out of reach.
- **Inside a package, a file per type or concern**: `request.go`, `response.go`, `router.go`, each with its
  `_test.go` beside it. A file that holds unrelated types is a package that has not been split yet.
- The package name is the vocabulary (`http.Request`, `transport.Conn`); a layer's exported identifiers never
  mention a lower layer's types unless the layer exists to adapt them.
- Cycles are already compile errors; a *skip* (`server` importing `transport` directly, past `http`) is not.
  Forbid the imports a layer must not use with golangci-lint's `depguard` deny lists, and read the real
  graph with `go list -deps ./...` rather than a drawing.

<!-- core:9 -->
### Scope and dependencies

- One package does one thing. If you cannot say what it is for in a sentence without "and", split it.
- Every export is a promise you cannot withdraw before a major version. Export the smallest set that lets a
  caller do the job; keep the rest unexported.
- A little copying is better than a little dependency: write the small focused package rather than import a
  large one. Each new module in `go.mod` is a supply-chain and compatibility commitment, not a convenience.
- Depend on interfaces you declare (`io.Writer`, a two-method store), not on the concrete types of others.

<!-- core:4 -->
### Where work belongs

Work that is not the job of the function you are in gets a name, and the name decides where it lives. Promote one rung at a time, and only on evidence.

- **A named step in the same function** — use it when: it is this function's job, just a distinct step; test that you are on the right rung: the step needs the function's local state
- **A private function beside its caller** — use it when: it is a separate job, one caller; test that you are on the right rung: you can state its contract in one line
- **A module named for what it provides** — use it when: several callers, in different modules, need it; test that you are on the right rung: the name says what it provides, in one word
- **A library of its own** — use it when: it is a layer in its own right, with its own invariant; test that you are on the right rung: it has its own contract, tests and version

- **Extract on a name, not on length.** If you can name the step, it can be a function; if you cannot name it without "and", it is two steps. A raw loop is the most common unnamed step.
- **Don't promote on speculation.** One caller means it stays private, next to that caller. Promote when a second module actually needs it, or when the thing carries an invariant of its own. A little copying beats a little dependency.
- **Never name a destination after what it contains.** `util`, `common`, `misc`, `helper`, `base`, `shared` name the pile, not the service, and tell a caller nothing. Name what it provides: `retry`, `keyfmt`, `ratelimit`. A grab-bag module is a symptom — usually of helpers shared to dodge an import cycle — so move each helper to the code that uses it, or split the bag into named pieces.
- **Once it is a library, library rules apply** — the rest of this guide: one job, a contract per operation, a small surface, its own tests, a compatibility promise.
- **Extraction is not free.** A unit too small to hide anything has a shallow interface and stays entangled with its caller. The test is whether it hides more than it exposes: if a caller must read the body to use it correctly, put it back or give it a real contract.

```go
func normalizeKey(s string) string {.. }   // one caller: unexported, same package
package keyfmt                               // several callers: named for what it provides, not `util`
module github.com/someuser/keyfmt            // a layer in its own right: own contract, tests, version
```

Go's canon is blunt here: `util`, `utility`, `common`, `helper` and `model` are named in the style guide as uninformative. If you want a narrow helper package anyway, give it a concept and a suffix (`emailutil`, `randutil`), never one catch-all.

<!-- core:15 -->
### Wrapper and implementation

The function a caller wants and the function a test needs are rarely the same shape. Write both: an exported
wrapper that names one meaningful combination, and an unexported implementation that takes its dependencies
and decisions as parameters.

```go
// The general steps: unexported, each with its own contract, no flags.
func overwrite(f *os.File, size int64, passes int) error
func truncate(f *os.File) error

// Named instances are the API. Each fixes a combination and documents it.

// Shred overwrites the file's contents, truncates it and removes it.
func Shred(path string) error

// Overwrite replaces the file's contents in place; the file keeps its name and size.
func Overwrite(path string) error
```

```go
// Bad: one entry point and a dial the caller has to decode.
func shredFileWithOptions(path string, truncateAfter, deleteAfter bool) error

shredFileWithOptions(p, false, false)   // what does this do? you must read the signature
```

- **If only a test ever passes `false`, that parameter is a seam in the wrong place.** Split the operation
  until the test can call the step it wants by name; don't add a switch that disables behaviour.
- Fixing arguments and giving the result a name is the refactoring *remove flag argument*. Two named functions
  beat one boolean, and Go's convention is to make the common case the short name (`os.ReadFile` over
  `os.OpenFile` + loop).
- Keep the decisions pure and the effects thin — compute what to do from values, then do it in a short
  function. The pure part gets table tests; the effectful part gets a few end-to-end tests.
- Inject the dependency rather than the flag: take an `*os.File`, an `io.Writer`, a `fs.FS` or a clock, so a
  test can substitute one without touching the real resource.

### Names

- **Short, lower-case package names; no `util`, `common`, `misc`, `helper`, `types`, `api`** — good: `chubby`, `tar`, `slog`; bad: `utils`, `commonlib`
- **Don't repeat the package name** — good: `chubby.File`; bad: `chubby.ChubbyFile`
- **Constructor for the package's main type** — good: `ring.New`, `list.New`; bad: `ring.NewRing`
- **MixedCaps, never underscores** — good: `maxLength`, `MaxLength`; bad: `MAX_LENGTH`, `max_length`
- **Initialisms keep one case** — good: `URL`, `ServeHTTP`, `appID`; bad: `Url`, `ServeHttp`, `appId`
- **Getters have no `Get`** — good: `Owner()`, `SetOwner()`; bad: `GetOwner()`
- **One-method interfaces end in `-er`** — good: `Reader`, `Stringer`; bad: `IReader`, `ReadInterface`
- **Short, consistent receiver names** — good: `func (c *Client)`; bad: `func (this *Client)`, `self`
- **Iterators are named for the sequence** — good: `All()`, `Backward()`, `Keys()`; bad: `Iter()`, `GetIterator()`

Also avoid repeating information from the receiver, parameters or result type in a function name: `user.Load(id)`, not `user.LoadUserByID(id)`.

<!-- core:16 -->
### One job per function

Say the function's job in one sentence with no "and" before you write it. Then:

- **Guard clauses first.** `if err != nil { return err }` early and often; keep the happy path at one indent.
  Go's canon is explicit about this: handle the error and return, don't wrap the rest in an `else`.
- **Name the condition**: `if isExpired(t)`, not `if t.Exp.Before(time.Now().Add(-5*time.Minute))`.
- **Three levels of nesting is a smell, four is a defect.** Extract the inner block, or invert the condition.
- **Return values, not out-parameters.** No `func f(out *Result)`; no boolean or mode parameter — those are
  separate exported functions (rule 15's named wrappers).
- **A local alive for forty lines is a function waiting to be extracted**; if extracting it needs five
  captured locals, those locals are a struct you have not written yet.
- **`defer` the cleanup on the line after the acquisition** so the body reads as logic, not bookkeeping.
- **Backquoted strings for anything with backslashes**: `` regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`) ``,
  not a double-quoted string with doubled escapes. Named constants with units in the name, never magic
  numbers at a call site.

<!-- core:5 -->
### A call site is predictable without opening the body

Write the call site before the declaration. Reading it aloud as a statement of fact is the test; the goal is
that a reader can predict what the call does without opening the body. A term of art beats a sentence when it
is more precise.

- **One logical operation per function.** If the honest name needs "and", it is two functions
  (Core Guidelines [F.2](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rf-logical): "A
  function that performs a single operation is simpler to understand, test, and reuse").
- **The name states the postcondition**, not the steps: what is true after the call. The same semantics get
  the same name everywhere; different semantics never share one.
- **Established vocabulary outranks plain English.** `Seek`, `Cut`, `Walk` are terms of art — keep them even though nobody says them at breakfast. Invent a name only where no term exists.
- **Don't encode types or restate the receiver**: `user.Load(id)`, not `user.LoadUserByID(id)`; `kv.Get`, not `kv.KVGet`.
- **No filler verbs** — `calculate_`, `perform_`, `handle_`, `process_`, `do_` add length and no information.
  A pure computation is named for its result: `intersection(a, b)`.
- **Name length tracks scope.** a loop index is `i`, an exported function carries its full name.
- **A boolean parameter destroys the call site**: `Open(path, true, false)` says nothing. Take a named enum, or
  split the function.

<!-- core:6 -->
### Every line states its intent

If a line's effect is not visible at the line, make it visible. In Go the usual case is an error you ignore on purpose.

```go
_ = resp.Body.Close()                   // deliberate: read already succeeded
defer func() { _ = f.Close() }()        // deliberate: close error on a read path
_, _ = fmt.Fprintf(w, "%s\n", name)     // deliberate: writer records its own errors

resp.Body.Close()                       // bug or intent? a reader cannot tell
```

- Assign to `_` explicitly for a deliberately ignored error or result; a bare call that drops an `error` is indistinguishable from a forgotten check.
- Go has no `[[nodiscard]]`. The equivalent is tooling: run `errcheck` (or `staticcheck`'s `SA` checks) in CI so an unmarked ignore fails the build, which is what makes the explicit `_ =` meaningful.
- Where the ignore is not self-evident, add the half-line of why, as above — not what, why.
- Same rule for other silent effects: a bare `recover()` carries a comment saying why swallowing is correct; an unused parameter is named `_`.
- Returning a value nobody can act on is the other half of the problem: if callers cannot use a result, don't return it.

## Use the language you have

Set the `go` directive in `go.mod` to the oldest release you support, then write in it. The things most often
written the old way:

| Write | Not | Since |
| --- | --- | --- |
| `any` | `interface{}` | 1.18 |
| a type parameter with `cmp.Ordered` | one copy per type, or `interface{}` + type switch | 1.18 / 1.21 |
| `slices.Sort`, `slices.Contains`, `slices.Index`, `maps.Keys` | a hand-written loop | 1.21 |
| `min(a, b)`, `max(a, b)`, `clear(m)` | an `if` for each, a delete loop | 1.21 |
| `sync.OnceValue(f)` | a `sync.Once` plus a package variable | 1.21 |
| `log/slog` | `log.Printf` with hand-formatted key=value | 1.21 |
| `for i := range n` | `for i := 0; i < n; i++` | 1.22 |
| `slices.Sorted(maps.Keys(m))` | collect keys, then sort, in two statements | 1.23 |
| `iter.Seq[V]` from a collection | a callback, or a slice built only to be ranged | 1.23 |
| `t.Context()` in a test | `context.Background()` | 1.24 |
| `os.OpenRoot(dir)` for paths from input | `filepath.Join` + a prefix check | 1.24 |
| `testing/synctest` for time and goroutines | `time.Sleep` in a test | 1.25 |
| `errors.AsType[*E](err)` | `var e *E; errors.As(err, &e)` | 1.26 |

`go fix` applies the mechanical ones; run it when you raise the `go` directive. Everything not listed here:
[Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and the release notes are the reference.

## Types, interfaces, generics and iterators

Export concrete types that work on their zero value. Accept small interfaces, and add type parameters only when you would otherwise write the same code for several types.

<!-- core:17 -->
### Exported fields or methods

Go has no `private`, so the decision is which identifiers start with a capital letter — and it is the same
decision as `class` versus `struct` elsewhere.

- **Exported fields**: only when the fields can vary independently and no combination is invalid — a config
  struct, a parsed message, a `Point`. Then export them and skip the accessors: `GetX()`/`SetX()` is not Go.
- **Unexported fields with methods**: the moment one field constrains another, a value must stay in range, a
  goroutine or file must be cleaned up, or a secret must not escape. Callers change state only through
  methods that cannot leave the value invalid.
- **An exported `Set` on an unexported field is an exported field with extra lines.** Export the operation
  instead: `acct.Withdraw(n)`, not `acct.SetBalance(acct.Balance() - n)`. Inside, `Withdraw` may call an
  unexported `setBalance` that enforces the invariant — one checkpoint instead of one per caller. A read that
  is part of the abstraction (`Balance()`, `Len()`) is fine.
- **An exported field is a promise about every value it may hold**, and you cannot add validation to it later
  without breaking callers (rule 9). A method you can change; a field you cannot.
- **Establish the invariant in `New`.** If the zero value cannot be valid, say so in the doc comment and make
  `New` the only way in — but prefer a design where the zero value *is* valid (see above).
- **Keep the representation out of the signature.** Returning `map[string][]*entry` exports your data
  structure; return a type with methods, or a copy.

<!-- core:3 -->
### Types and zero values

- **Make the zero value useful.** `sync.Mutex`, `bytes.Buffer` and `strings.Builder` need no constructor. Where that's impossible, provide `New` and document that the zero value is not usable.
- **Don't embed interfaces or pointers in exported structs** if that breaks the zero value; embedding also exports the embedded type's whole method set.
- **Don't mix value and pointer receivers** on one type. When in doubt use a pointer, and always use one when the type holds a mutex or other no-copy state.
- **Don't copy a `T` whose methods are on `*T`.** Copying a `bytes.Buffer` aliases its storage.
- **Pass values, not pointers to save bytes.** Use pointers for large structs or structs expected to grow.
- **Enums**: a named integer type with `iota` constants; start at 1, or make 0 a meaningful "unknown".
- **Slices**: return `nil` for empty, test with `len(s) == 0`, and say in the doc whether the caller may keep or modify a slice you return or pass in.

### Interfaces

| Do | Don't |
| --- | --- |
| Accept interfaces, return concrete types | Return an interface from a constructor without a reason |
| Define the interface in the consumer's package | Export an interface next to its only implementation "for mocking" |
| Keep it to 1–3 methods | Mirror a struct's whole method set |
| Reuse standard ones: `io.Reader`, `io.Writer`, `fmt.Stringer`, `iter.Seq` | Invent a parallel `Reader` |
| Export an interface when it is the product (a protocol such as `io.Writer`) | Add methods to an exported interface after release |

Returning an interface is justified when it limits the API surface, when the concrete type is chosen at runtime, or when it breaks an import cycle ([Google best practices](https://google.github.io/styleguide/go/best-practices)).

### Generics

Write code first and add type parameters only when you notice the same code repeated for different types ([When To Use Generics](https://go.dev/blog/when-generics)).

- **Functions over slices, maps or channels with any element type (`slices.Sort`, `maps.Keys`)** — Calling methods on a value: use an interface such as `io.Reader`
- **General-purpose containers: trees, sets, caches** — Types whose method implementations differ
- **Methods identical across types** — Operations on types without methods that differ per type (`encoding/json` uses reflection)
- **Taking behaviour as a function, such as `cmp func(a, b T) int`** — 

Go 1.27 lets a method declare its own type parameters, for example `(*Rand) N[Int intType](Int) Int`. Interface methods still cannot, and generic methods cannot satisfy interfaces ([Go 1.27 release notes](https://go.dev/doc/go1.27)). Use them for helpers on a concrete type, not to design polymorphic APIs.

### Iterators

Since Go 1.23, collections expose sequences as `iter.Seq[V]` or `iter.Seq2[K, V]`, so callers can range over them with `for v := range s.All()` ([Range Over Function Types](https://go.dev/blog/range-functions); [package iter](https://pkg.go.dev/iter)).

```go
// All returns an iterator over the elements of s in insertion order.
func (s *Set[V]) All() iter.Seq[V] {
	return func(yield func(V) bool) {
		for _, v := range s.items {
			if !yield(v) {
				return
			}
		}
	}
}
```

- Use the standard `Seq` / `Seq2` types in signatures, never a custom function type.
- Name iterators for the sequence: `All`, `Keys`, `Values`, `Backward`.
- Stop as soon as `yield` returns false.
- Document a single-use iterator, such as one that reads a stream, with "It returns a single-use iterator."
- Prefer an iterator over returning a freshly allocated slice when callers usually stop early or the sequence is large.

<!-- core:14 -->
## Errors

Return an `error` as the last result, give it structure only when callers need to tell cases apart, and document which errors each function can return. Never make callers parse error strings.

### Rules

1. **No in-band errors.** Don't return `-1`, `""` or `nil` to mean failure; add an `error` or an `ok bool` result.
2. **Don't panic in library code**, and never call `log.Fatal` or `os.Exit`. Panic only for programmer bugs (a broken invariant, an impossible state) or in `Must` helpers used during initialisation.
3. **Error strings**: lower case, no trailing punctuation, no "failed to". They get wrapped: `open config: permission denied`.
4. **Wrap with context the error lacks**: `fmt.Errorf("load %s: %w", name, err)`. Don't repeat what the underlying error already says.
5. **`%w` vs `%v`**: `%w` makes the wrapped error part of your API, because callers can match it. Use `%v` to hide an implementation detail you may change. Put `%w` at the end of the message.
6. **Don't both log and return an error.** The caller decides what to do with it.
7. **Translate at boundaries.** At RPC and storage edges, map internal errors into the domain's error space.
8. **Every failure mode has a named outcome.** Enumerate what can fail, give each case a documented result, and test it — including the path that runs when cleanup itself fails. Decide per operation whether failure must be *safe* (stop, deny, degrade) or *available* (retry, continue, approximate), and say which in the doc comment. "It shouldn't happen" is not an outcome. On partial failure, document which effects already happened and what the caller may retry.
9. **Document the contract**: which sentinel errors or error types are returned, and whether the types are pointers.

### Making errors inspectable

- **Only to know it failed** — provide: `errors.New` / `fmt.Errorf`; caller checks with: `err != nil`
- **To tell one condition apart** — provide: A sentinel: `var ErrNotFound = errors.New("modname: not found")`; caller checks with: `errors.Is(err, modname.ErrNotFound)`
- **Details (path, code, retry-after)** — provide: A type: `type QueryError struct{ Query string; Err error }` with `Unwrap() error`; caller checks with: `errors.AsType[*modname.QueryError](err)` (Go 1.26+)
- **Several failures at once** — provide: `errors.Join(errs...)`; caller checks with: `errors.Is` / `errors.AsType` search the whole tree
- **A standard condition** — provide: Wrap the standard sentinel (`fs.ErrNotExist`, `errors.ErrUnsupported`, `context.Canceled`); caller checks with: `errors.Is`

```go
// Sentinel and typed errors returned by Get.
var ErrNotFound = errors.New("kv: not found")

// A ConflictError reports a write that lost a compare-and-swap.
type ConflictError struct {
	Key     string
	Version int64
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("kv: conflict on %q at version %d", e.Key, e.Version)
}

// caller
if ce, ok := errors.AsType[*kv.ConflictError](err); ok {
	retry(ce.Version)
}
```

Prefer `errors.AsType` (Go 1.26) over `errors.As`. It is type-safe, needs no pre-declared variable and is faster, and `go fix` rewrites old uses ([package errors](https://pkg.go.dev/errors@go1.26.11)).

<!-- core:8 -->
## Concurrency and context

Export synchronous functions and let callers add concurrency. When the library must run goroutines itself, it owns them: it says when they start and stop, and it stops them on `Close` or on context cancellation ([Code Review Comments](https://go.dev/wiki/CodeReviewComments)). This is Go's form of Sean Parent's "no raw synchronization": keep mutexes and channels inside the package.

### Rules

1. **Prefer synchronous APIs.** `func Fetch(ctx, url) (*Page, error)`, not a function that returns a channel. Callers can always add a goroutine; they can't remove one you started.
2. **`ctx context.Context` is the first parameter** of anything that blocks, does I/O or may be cancelled. Never store a context in a struct or an options struct, and never define a custom context type.
3. **Honour cancellation**: return promptly with `ctx.Err()`, or an error wrapping it, when the context is done. Document any different behaviour.
4. **Every goroutine has an owner and an exit.** Document when it exits. Goroutines blocked on channel sends or receives leak, and the garbage collector won't reclaim them.
5. **Long-lived objects get `Close()`** (or `Stop()`), which stops their goroutines and waits for them. Document that the caller must call it.
6. **Keep locks internal.** Put the `sync.Mutex` in an unexported field and never require callers to lock. Hold one lock at a time, and never hold one across a callback, an interface method, an I/O call or a channel send — that is how a library deadlocks inside someone else's code. If two locks are unavoidable, the package documents the order.
7. **`sync/atomic` synchronises only the value it touches.** Use the typed wrappers (`atomic.Int64`, `atomic.Pointer[T]`) rather than the loose functions, and don't use an atomic flag to publish non-atomic data — that is a data race whatever the ordering. The Go memory model gives you no `relaxed`/`acquire` dial on purpose ([The Go Memory Model](https://go.dev/ref/mem)): if you need a happens-before edge, use a channel, a mutex or `sync.Once`.
8. **Document concurrency safety** on every type: "safe for concurrent use by multiple goroutines", or not.
9. **Channels in an API** are for streams of events or ownership transfer, are directional (`<-chan T`), and have a documented closer, normally the sender. Unbuffered by default; justify any buffer size.
10. **No package-level mutable state.** Callers create instances (`modname.New(...)`) and pass them explicitly. A package-level convenience API is acceptable only in binaries, must be a thin proxy over an instance, and needs a reset for tests.

### Structure for fan-out work

```go
// FetchAll fetches every URL concurrently, at most limit at a time.
// It returns the first error and cancels the remaining fetches.
func FetchAll(ctx context.Context, urls []string, limit int) ([]*Page, error) {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(limit)
	pages := make([]*Page, len(urls))
	for i, u := range urls {
		g.Go(func() error {
			p, err := Fetch(ctx, u)
			pages[i] = p // each goroutine owns one slot: no lock needed
			return err
		})
	}
	return pages, g.Wait()
}
```

Each result slot is owned by exactly one goroutine, so no lock is needed: this is sharing memory by communicating ownership. Use `sync.WaitGroup.Go` for simple fire-and-wait cases.

### Testing concurrency

- Run tests with `-race` in CI.
- Use `testing/synctest` for code that depends on time or goroutine scheduling; Go 1.27 adds `httptest.NewTestServer` to work with it.
- The `goroutineleak` profile in `runtime/pprof` is generally available in Go 1.27; use it to catch goroutine leaks ([Go 1.27 release notes](https://go.dev/doc/go1.27)).

## Constructors and configuration

Required inputs are positional parameters. Optional settings go in an options struct, or in functional options when most callers set none. Pick one style per package and design it so new settings never change a signature ([Keeping Your Modules Compatible](https://go.dev/blog/module-compatibility); [Google best practices](https://google.github.io/styleguide/go/best-practices)).

- **Zero value can work** — use: No constructor at all; example: `var c cache.LRU`
- **A few required inputs, no options** — use: `New(required...)`; example: `ring.New(n)`
- **Many callers set many options** — use: Exported options struct, last argument, `nil` / zero means defaults; example: `tls.Dial(network, addr, *Config)`
- **Configuration that does work** — use: Options struct with methods; example: `net.ListenConfig{...}.Listen(ctx,...)`
- **Most callers set nothing, options are rare or can fail** — use: Variadic functional options; example: `grpc.Dial(addr, grpc.WithBlock())`

### Options struct

```go
// Options configure a Client. The zero value is valid and uses the defaults.
type Options struct {
	// Timeout bounds each request. Zero means 30 seconds.
	Timeout time.Duration
	// Logger receives diagnostics. Nil discards them.
	Logger *slog.Logger
}

// New returns a Client for baseURL. opts may be nil.
func New(baseURL string, opts *Options) (*Client, error)
```

- Every field's zero value means "default", so adding a field later is compatible.
- Document each non-obvious field and its default.
- Never put a `context.Context` in an options struct.

### Functional options

```go
// An Option configures a Client.
type Option interface{ apply(*config) }

type timeoutOption time.Duration

func (t timeoutOption) apply(c *config) { c.timeout = time.Duration(t) }

// WithTimeout bounds each request. The default is 30 seconds.
func WithTimeout(d time.Duration) Option { return timeoutOption(d) }

func New(baseURL string, opts...Option) (*Client, error)
```

- The unexported `apply` method means only this package can define options.
- Options take their value as a parameter (`WithRetries(n)`, `FailFast(true)`), not as presence (`EnableFailFast()`).
- Apply options in order; the last one wins.
- Functional options add code. Use them only when their benefit outweighs that cost; otherwise prefer the struct.

### Logging and dependencies

- Accept a `*slog.Logger` (or an `slog.Handler`) in options; default to discarding. Never log to the global logger from a library.
- Accept interfaces such as `*http.Client` or `io.Writer` so callers can inject dependencies. Don't import a framework to get them.
- Avoid `init()` side effects and registration into global registries.

<!-- core:7 -->
## Resources and side effects

A side effect that can be observed half-done is a bug with a schedule. Make the window where one is incomplete, or an invariant is broken, as short and as local as you can.

- **Acquisition names its release in the same place.** Never leave the release to a later branch, a later line, or the caller. One owner, one release, written next to the acquisition.
- **Do all the fallible work first, then commit.** Build the new state in a temporary, validate it, then install it with a step that cannot fail. A function that fails halfway through mutating its argument has no usable contract.
- **The commit step must not fail.** Rollback is only honest if it cannot fail either, so move and swap; don't copy or allocate while unwinding.
- **Break an invariant only in private code, and close the window before you return or call out.** Never call unknown code — a callback, a virtual, an interface method — while the invariant is broken.
- **One owner per resource.** Two owners means two releases or none.
- **Make externally visible effects idempotent or keyed**, so a retry after a crash in the window is safe.

```go
// Commit last: the rename is the single effect, and it cannot half-apply.
f, err := os.CreateTemp(dir, "cfg-*")
if err != nil { return err }
defer func() { _ = f.Close(); _ = os.Remove(f.Name()) }()   // cleanup if we never commit
if _, err := f.Write(data); err != nil { return err }
if err := f.Sync(); err != nil { return err }
if err := f.Close(); err != nil { return err }
return os.Rename(f.Name(), path)                            // the commit
```

- `defer` is Go's acquisition-names-release: write it on the line after the acquisition, before any early return can skip it.
- A `defer` in a loop releases at function exit, not iteration exit. Put the body in a function.
- Mutate your own state only after every error check has passed; a method that returns an error should leave the receiver as it found it.
- `context` cancellation shortens the window; it does not undo what already happened. Pair it with an idempotent effect.

## Reproducible output and untrusted input

<!-- core:12 -->
### Ambient state is an input

- **Map iteration order is randomised by the language spec.** Ranging over a map is fine for order-free work; where output must be reproducible (core rule 12), never rely on the order: `for _, k := range slices.Sorted(maps.Keys(m))`. `encoding/json` already sorts map keys when marshalling; nothing else does.
- `slices.Sort` and `sort.Slice` are **not stable**. Use `slices.SortStableFunc` or `sort.SliceStable` when equal elements must keep their order, or make the comparison a total order.
- `select` picks randomly among ready cases, and goroutine scheduling is not reproducible. Use `testing/synctest` for anything whose result depends on timing or ordering.
- **Clock, randomness and environment are injected, not read.** A `func(context.Context, …)` that calls `time.Now()` or `rand.Int()` cannot be tested; take a `Clock` interface or a `now func() time.Time` in options. `time.Since` uses the monotonic reading; a serialised `time.Time` does not carry it.
- Directory listings, `filepath.WalkDir` order and `os.Environ()` order are platform-dependent. Sort anything you depend on.
- Don't persist or compare anything derived from `maphash`, a pointer value or a goroutine id.

<!-- core:13 -->
### Untrusted input and limits

- Validate at the boundary and parse into a type that cannot hold an invalid value; don't re-check downstream.
- **Check the length before you allocate.** `make([]T, n)` with an attacker-controlled `n` is a denial of service. Check the multiplication too.
- Every blocking call has a `ctx` deadline, every channel in an API has a justified bound, every retry has a cap and a backoff.
- Limits are named options with documented defaults, never literals.
- `io.LimitReader` for any reader you did not create; `http.MaxBytesReader` at an HTTP edge.
- Keys, tokens and secrets never appear in a log, an error, a `String()` or a `%v`.

<!-- core:9 -->
## Modules, versioning and compatibility

Once you tag v1, the import compatibility rule binds you: a package with the same import path must stay backward compatible ([Go Modules: v2 and Beyond](https://go.dev/blog/v2-go-modules)). Almost every change can be made compatibly; a new major version is the last resort ([Keeping Your Modules Compatible](https://go.dev/blog/module-compatibility)).

### Versions

| Version | Promise |
| --- | --- |
| v0.x.y | No compatibility promise; iterate on the API here |
| v1.x.y | Minor = compatible additions, patch = fixes |
| v2+ | Breaking changes; new module path with a `/v2` suffix, which importers must change |

- Set the `go` directive to the oldest Go release you support, not the newest. Since Go 1.26, `go mod init` defaults to one release behind the toolchain to encourage this ([Go 1.26 release notes](https://go.dev/doc/go1.26)). Use the `toolchain` line for your own development version.
- Tag releases explicitly. Pseudo-versions carry no stability promise.
- Use `retract` in `go.mod` to withdraw a bad release.

### Changing an API compatibly

- **A new parameter** — Add a new function (`QueryContext` alongside `Query`); the old one calls the new one
- **Make a parameter variadic** — Don't; it breaks code that stores the function in a typed variable
- **A new setting** — Add a field to the options struct whose zero value keeps the old behaviour, or add a new `Option`
- **A behaviour change** — Make it opt-in with a method or field (`json.Decoder.DisallowUnknownFields`)
- **A new method on an exported interface** — Define a new interface and type-assert for it (`archive/tar` checks for `io.Seeker`)
- **Room to add methods later** — Return concrete types from constructors
- **Stop users implementing your interface** — Add an unexported method, as `testing.TB` does
- **A new struct field** — Fine, but adding a slice, map or func field makes the struct non-comparable; guard `==` with a test or `gorelease`
- **Prevent `==` from the start** — Embed a zero-size non-comparable field, such as `_ [0]func()`
- **Retire a function** — Mark it `// Deprecated: Use X instead.`; add `//go:fix inline` so `go fix` (Go 1.26+) rewrites callers

Changing unexported fields and functions is always safe. Hyrum's Law still applies: observable behaviour, such as error text or iteration order, will be depended on, so randomise or document what you don't promise.

<!-- core:2,10 -->
## Documentation and tests

**Document.** A package comment (`// Package kv provides...`) in one file. A doc comment on every exported
name, starting with the name, a full sentence. Each function's doc states its contract: what it requires, what
it returns, which sentinel errors or error types it can return, and whether the caller must `Close` or `Stop`.
Each type says whether it is safe for concurrent use and whether its zero value is usable. Slice and map
parameters say whether they are retained, copied or may be modified. Runnable `Example` functions in
`example_test.go` for the main entry points.

**Test.** Table-driven, assertions in the `Test` function, no assertion libraries. `t.Fatal` for setup,
`t.Error` for cases, `t.Helper()` in helpers — never `t.Fatal` from another goroutine. Failure messages give
input, got and want: `Get(%q) = %v, want %v`. Test through the public API; no test-only exports. Hermetic and
parallel-safe, with no reliance on global state. `Fuzz` for every parser and decoder. `b.Loop()` benchmarks on
hot paths.

**Before a release**: `gofmt`, `go vet`, `go test -race./...`, `govulncheck./...`, `staticcheck`, `go fix`
modernizers (1.26+), and for v1+ `gorelease` showing no unintended API break against the previous tag.

## Sources

Go's own canon: [Effective Go](https://go.dev/doc/effective_go),
[Code Review Comments](https://go.dev/wiki/CodeReviewComments),
[Google's style guide](https://google.github.io/styleguide/go/best-practices),
[Go Proverbs](https://go-proverbs.github.io/), [module layout](https://go.dev/doc/modules/layout),
[module compatibility](https://go.dev/blog/module-compatibility),
[when to use generics](https://go.dev/blog/when-generics),
[range over function types](https://go.dev/blog/range-functions),
[Go 1.26](https://go.dev/doc/go1.26) and [Go 1.27](https://go.dev/doc/go1.27) release notes.
