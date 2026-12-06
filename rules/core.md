# Core rules (language-neutral)

The subset of the two guides that does not depend on a language. Loosely based on Sean Parent's *Better Code*
corpus, Go's own canon (Proverbs, Effective Go, Code Review Comments, the Google style guide), Kent Beck's
Composed Method, and Ousterhout's *A Philosophy of Software Design*. Per-language detail lives in
`go.md` and `cpp.md`, beside this file.

## How to use these rules

Each rule is marked. **[default]** is judgement: apply it where it makes the code easier to read or harder to
get wrong, skip it where it earns nothing, and say why in one line — "kept inline: one caller, four lines, no
invariant" is a complete justification. Three plain lines beat a correctly layered abstraction over three
plain lines. **[gate]** means the cost of being wrong is not yours to absorb — destroyed data, a leaked
secret, a crossed trust boundary, anything irreversible. A gate is not
weighed against convenience.

Simplicity wins ties in small, reversible code. Never apply a rule to satisfy a reviewer, a linter or this
document: a rule that produces worse code here has told you something about the place.

Give every rule a tool can check to the tool. Prose raises the average and leaves a tail; only a mechanical
gate fires every time — so when a review finds the same thing twice, the output is a check, not a third
comment.

## 1. Local reasoning first  `[default]`
A reader must be able to understand a function from its own text, its arguments, and the contracts of what it
calls. Anything that forces a reader to look elsewhere — shared mutable state, aliasing, action at a distance,
inheritance used for reuse — is a defect in the design, not a style preference.

## 2. Every operation has a contract  `[default · gate on a trust or process boundary]`
Precondition, postcondition, complexity, and what it costs on failure. No contract means no way to use it
correctly and nothing to test. A violated precondition is a **bug** (the caller's fault, not recoverable);
a failed operation inside its domain is an **error** (reportable, recoverable). Never conflate them: bugs are abandoned, errors are returned.

A type's contract has two halves that are easy to leave unwritten. The **representation invariant** says which
concrete states are legal — a sorted buffer is sorted, a length matches its storage, a handle is open or null
and never dangling. The **abstraction function** says what a legal concrete state *means* as an abstract value,
which is how you know two different representations are the same value. Write both for any type with a
non-trivial representation: the invariant is what you assert after every mutation, and the abstraction function
is what tells you whether equality, printing and serialisation agree.

A contract belongs to the **abstraction**, not to one implementation. State it once, on the interface or concept;
each implementation may then **require less and guarantee more**, never the reverse. One that needs a
precondition the abstraction lacks does not implement it. Say per operation whether the contract is **narrow**
(preconditions, undefined outside its domain) or **wide** (defined for every input): that is what decides
whether a bad call is a bug or an error. Since the contract lives on the abstraction, so does its test table —
every implementation runs the same one, plus rows for what it strengthens.

## 3. Values, not references  `[default]`
Prefer types that copy, compare and are independent of each other. Share only where you must, and say who owns
what. Uncontrolled aliasing is the root of most concurrency and lifetime bugs.

This is about *copy semantics, not about exposure*. A value type still hides its representation (rule 17): a
type can behave like `int` and have no public data at all. "Value semantics" never means a bag of public
fields moved around by free functions.

## 4. Where work belongs  `[default]`
**First, don't write it.** If the standard library has it, use that; failing that, a library the codebase
already depends on; only then write your own. Adding a new dependency for it is a separate decision, not a
shortcut.

When you do write it, promote one rung at a time, on evidence, never on speculation:
a named step in the function → a private function beside its caller → a module named for what it provides →
a library with its own contract, tests and version (rule 11 decides whether it is also a *layer*). Extract on a
*name*: length is not the trigger, but it is the symptom — a long function is long because steps in it were
never named (rule 16). Never name a
destination after what it contains (`util`, `common`, `misc`, `helper`, `base`, `shared`). Extraction is not
free: if a caller must read the body to use it right, it hides nothing — put it back or give it a contract.

## 5. A call site is predictable without opening the body  `[default]`
Read it aloud as a statement of fact; that is the test, not the goal. `stable_partition(f, l, p)` is not
English and is better than any sentence — a term of art is more predictable than a paraphrase, so keep it and
don't invent synonyms. One logical operation per function: if the honest name needs "and", it is two. Name for
the postcondition, not the steps. No filler verbs (`process`, `handle`, `manage`), no boolean parameters at
the call site, no stutter with the module name, and no type names in identifiers.

## 6. Every line states its intent  `[default]`
If a result is deliberately unused, say so in the code with whatever that language spells it — silence
reads as a bug. Mark your own functions so the compiler enforces the other half (`[[nodiscard]]`, linters).

## 7. Resources and side effects: commit last  `[gate]`
Acquisition names its release in the same place, one owner per resource. Do all fallible work first, then
install the result with a step that cannot fail. Keep the window where an invariant is broken or an effect is
half-applied short, private, and free of calls into unknown code. Make externally visible effects idempotent
or keyed, so a retry after a crash in that window is safe.

## 8. No raw loops, no raw synchronization  `[default]`
Name the operation instead: an algorithm over a range, or a task/queue/channel abstraction. How far the loop
half goes is the language's call — in C++ a hand-rolled loop is a defect, in Go a plain `for` is idiomatic and
the rule reduces to naming the step. The synchronization half holds everywhere. Mutexes, atomics
and condition variables are implementation details of a library, never part of its interface. Where the one
component that implements them must: hold one lock at a time, never call unknown code (a callback, a virtual,
an interface method, an I/O call) while holding a lock or while an invariant is open, never block in a
destructor or teardown path, and document the thread safety of every type — an undocumented type gets assumed
safe. Model work as tasks that communicate by value; don't share mutable state and then protect it. Run every
test that starts a thread under a race detector, and assert the contract, never the timing.

## 9. Small surface, promises you can keep  `[default]`
One job per module. A little copying beats a little dependency. Anything exported is a promise, and anything
observable will be depended on whether you promised it or not (Hyrum's Law) — so keep the surface small
enough that you can keep the promise. Every export is maintenance for as long as the module lives.

Evolving it:

- **Add beside; don't change in place.** A new named operation next to the old one beats a new parameter on
  it. A new parameter changes every call site; a new name changes none.
- **Widen what you accept, narrow what you promise — never the reverse.** Accepting more and guaranteeing
  less is the only direction that cannot break a caller.
- **A silent behaviour change is worse than a compile error.** If the meaning changes, the identity changes:
  a new name, a new major version, a new path. Callers must be able to find out by being told, not by
  debugging.
- **Deprecate with a replacement and a deadline**, in a form the toolchain surfaces — not a comment nobody
  reads.
- **Don't expose what you cannot hold still**: internal layout, iteration order, error message text, the
  concrete type of a dependency, timing. If it is visible, it is part of the contract (rule 12).

## 10. Tests follow the contract  `[default]`
Test every postcondition at boundary values, the invariant after each mutation, aliased and self-referential
arguments, and the stated failure guarantee. An operation whose contract has no test is not done.

Examples check cases; **properties check the contract**. Where an operation has a law — round-trips
(`decode(encode(x)) == x`), idempotence, commutativity, order independence, a postcondition that holds for
every legal input — state it as a property and let a generator attack it. Where there is no oracle for the
right answer, a **metamorphic relation** often still holds: the same input in a different order, at a
different scale, or through a different path must agree. Keep the representation invariant as an assertable
helper and run it after every generated operation; that turns a property run into a rep-invariant fuzz test.

<!-- core-only:11 Layering constrains dependencies between modules, not how a language is written. -->
## 11. Layering  `[default]`

A layer is defined by **what it may depend on**, not by what it does. Four libraries are not four layers.

**Name a layer after the decision it hides, never after the technology that implements it today.** "Message
encoding", not "the <format> layer"; "session", not "the <protocol> layer". A layer you would have to rename
when you swap the vendor is a layer the vendor has already leaked into.

**A pipeline is not a layering.** Data flowing A → B → C does not mean A depends on B depends on C. Things that
only hand data to each other are usually *siblings at the same level*, and the layer above is where they meet.
Stack siblings and you weld them: the moment one sibling's type appears in another's signature, neither can be
replaced alone.

Three things get mistaken for layers:

- a **driving adapter** — a CLI, an HTTP handler, a timer: calls inward, owns no rules;
- a **driven adapter** — a transport, a store, a clock: called outward through a port the core owns;
- a **codec or pure transformation** — sideways to everything, depends on nothing, so it is not a rung at all.

Only a thing with its own invariant is a layer. The rest are modules (rule 4).

### Evaluating a layering

Mechanical, run on the dependency graph:

1. **Direction** — acyclic and one-way, at every granularity: between layers, between modules, and between
   the individual files or components inside one module, where cycles hide most often. Enforce it in the
   build, not in review.
2. **Leak** — no type from layer N in the public signature of layer N+2. Grep the signatures; this is the test that catches a welded pipeline.
3. **Isolation** — each layer is testable with every other layer absent, fakes only. If a unit test needs a live dependency, that boundary does not exist.
4. **Depth** — interface size against hidden work. A layer whose interface is nearly as large as its body is a pass-through: delete it. A layer must *remove* vocabulary, not add it.
5. **Substitution** — name the plausible replacement. If swapping it changes callers, the boundary is in the wrong place. One implementation and no test fake means the port is speculation.
6. **Change locality** — list the next five changes you expect and count the layers each touches. Repeatedly more than one means the decomposition is wrong. This is the original criterion for decomposing a system, and the only one that measures the thing you actually care about.
7. **Blast radius** — what a bug or a compromise in this layer reaches, now and after the next two features.

Proxies worth computing, none of them verdicts: fan-in / fan-out per module; instability `I = Ce/(Ca+Ce)` and
distance from the main sequence `|A + I − 1|`; propagation cost, the share of the system reachable through the
dependency graph. Treat a bad number as a question.

Every boundary costs a translation. Count the translations that buy something, not the layers.

## 12. Ambient state is an input  `[default · gate where output is signed, compared or replayed]`

A function that reads the clock, a random source or the environment behind the caller's back cannot be
tested: pass them in, or take them from one injected source.

**Reproducible output is a requirement only where something depends on it** — the output is signed or hashed,
compared against a golden file, replayed, or cached by content. There it is a gate:

- **Never rely on the order of an unordered container.** Iterating one is fine for order-free work (a sum, a
  lookup); anything order-sensitive sorts first, with a total order.
- **Same input, same bytes**, on any run and machine. What cannot hold (a timestamp, a nonce) is an explicit
  parameter so a test can pin it.
- Text and numbers that a machine reads back are formatted independent of the locale.

## 13. Untrusted input and limits  `[gate]`

Every boundary is an attack surface: the network, a file, an argument, an environment variable, another
process's output.

- **Parse, don't validate.** At the boundary, parse into a type that cannot hold an invalid value, so the check
  happens once and everything inside states its assumption in the type instead of re-checking it.
- **Check the length before you allocate**, and before you multiply. Integer overflow before a bounds check is
  the classic hole.
- **Every queue is bounded, every wait has a deadline, every retry has a cap and a backoff.** An unbounded
  queue is a memory leak with a schedule; a retry without a cap is an outage amplifier. Where a dependency can
  fail, give it a bulkhead and a circuit breaker rather than an ever-growing queue of hope.
- Size limits, timeouts and retry counts are named parameters with stated defaults, never literals in the code.
- **Secrets** (keys, passwords, tokens): never in a log, an error message or a string conversion. Wipe the
  buffer when done with a call the compiler may not remove — a plain `memset` before `free` is legally deleted
  as a dead store ([CWE-14](https://cwe.mitre.org/data/definitions/14.html)); the language guide names the
  call. Best effort only: copies, swap and core dumps are out of reach, so keep a secret in one owning type.

## 14. Every failure has a named outcome  `[gate]`

Enumerate what can go wrong and give each case a defined, documented result — then test that result. "It
shouldn't happen" is not an outcome, and a crash is only acceptable if it is the *chosen* outcome and safe.

- Decide and write down, per operation, whether failure must be **safe** (stop, degrade, deny) or **available**
  (continue, retry, approximate). You cannot have both; pick per operation and say which.
- Partial failure gets a defined result too: which effects happened, what the caller can retry, what it must not.
- A failure path is code. It gets a test, including the path that runs when cleanup itself fails.

## 15. Wrappers, implementations and seams  `[default]`

The function a caller wants and the function a test needs are rarely the same shape. Where they differ, write
both, deliberately — and where they don't, write one function and stop. A four-line operation with a single
caller needs no wrapper, no implementation and no seam; this rule earns its keep when the call site reads
better for it, when a test cannot otherwise observe the behaviour, or when the general form is dangerous to
expose.

- **The exported function is the sentence**: one job, no knobs, defaults supplied. It is thin, and it is what
  the documentation is about.
- **Behind it sits the implementation**, which takes its dependencies and its decisions as parameters instead
  of reaching for them. That is what makes it reachable, observable and fast to test.
- **A seam is a place where behaviour can be varied without editing the code.** Put seams where a test — or a
  second caller — genuinely needs one, and nowhere else.

**If only a test ever passes `false`, that parameter is not a parameter: it is a seam in the wrong place.**
Test-only flags leak into the production signature, multiply with each other, and make every call site a
puzzle. Four ways out, best first:

1. **Name the combination.** A function whose body is a call to a more general function with certain
   arguments fixed is not boilerplate — it is the API. `Shred(path)` names one meaningful binding of
   *overwrite, truncate, remove*; the general form stays private. Two named functions beat one boolean
   parameter, which is the refactoring catalogued as *remove flag argument* (earlier, *replace parameter with
   explicit method*). Each named instance gets its own contract and its own doc comment — that is what makes
   it a function rather than an alias. Mint a name only for a combination that means something in the domain:
   past three or so, the knobs are real and belong in an options value, not in more names.
2. **Decompose into named operations that the wrapper composes.** The test calls the step by its real name.
   Each step gets its own contract, and no flag is invented.
3. **Inject the dependency rather than a switch** — the open file, the writer, the clock, the filesystem. The
   test substitutes a double; the irreversible part shrinks to something you can read in one screen.
4. **An options value**, and only when several knobs are genuinely for callers. Never positional booleans:
   `do(path, true, false)` cannot be read, and the compiler will not stop you swapping them.

**Keep the decisions pure and the effects thin** — functional core, imperative shell. What to do is computed by
code that takes values and returns values, and gets exhaustive table tests; the doing is a short, obvious
wrapper that gets a few end-to-end tests. A function that both decides and destroys is the one you cannot test
without destroying something.

Name what you inject. A **fake** is a working implementation with a shortcut (an in-memory store); a **stub**
returns canned answers; a **spy** records how it was called; a **mock** asserts how it was called and fails if
the calls differ. Prefer fakes and stubs: they test the behaviour you care about, while a mock pins the
sequence of calls and so breaks on every refactor that keeps the behaviour and changes the route.

A unit is testable when it takes what it needs, touches nothing ambient (rule 12), lets you observe its
outcome without privilege, and performs the smallest irreversible step it can. If a test has to disable part
of the behaviour to observe the rest, the decomposition is wrong — not the test.

## 16. One job, at one level  `[default]`
Before writing a function or a type, say its job in one sentence with no "and". If you cannot, it is two
things. This is the oldest rule in the trade: functional cohesion (Constantine and Yourdon, 1979), "make each
program do one thing well" (Unix), Beck's *Composed Method* (one identifiable task, all operations at the same
level of abstraction, a few lines long), Martin's single responsibility ("one reason to change"), and
Core Guidelines [F.2](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rf-logical): "A function
that performs a single operation is simpler to understand, test, and reuse."

- **A function's job is one sentence; a type's job is one noun.** `ChargeCard` and `SendReceipt`, not
  `ProcessOrder`. `Session`, not `SessionManagerHelper`.
- **One level of abstraction per body.** Policy ("charge, then notify") and mechanics (byte fiddling, retry
  arithmetic) in the same function force the reader to change gears mid-read. Call down a level; don't inline
  it.
- **A body is a sequence of named actions.** Read top to bottom, each statement is a step whose name says what
  it does — `validate(order); charge(card, total); send_receipt(customer);` — and nothing else: no index
  arithmetic, flag juggling or bookkeeping between the steps. How a step works lives one level down, under its
  name. Mechanics appear only at the bottom level, where the function's whole job is that mechanic.
- **Guard clauses, not nesting.** Reject invalid and empty cases at the top and return; keep the happy path at
  one indent. Three levels of nesting is a smell, four is a defect.
- **Name the condition, not just the branch.** `if (is_expired(t))` over `if (t.exp < now() - 300)`.
- **A local alive for forty lines is a function waiting to be extracted.** If extracting it needs five
  captured locals, those locals are a type you have not written yet.
- **No flag parameters, no out-parameters, no mode arguments.** Each is a separate function (rule 15).
- Length is the symptom, not the rule: large functions "are hard to read, more likely to contain complex code,
  and more likely to have variables in larger than minimal scopes"
  ([F.3](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rf-single)). If a body does not fit on
  a screen, steps in it were never named — fix the naming, don't chop at a line count.

## 17. A type with an invariant hides its representation  `[gate]`
Decide, for every type, whether its fields can vary independently.

- **No invariant** — a plain record (a point, a config, a wire message): public fields are correct and a
  getter-setter pair for each one is noise.
- **Any invariant** — anything where one field constrains another, where a field must stay in range, where a
  resource must be released, where a secret must not leak: the representation is private and every change goes
  through an operation that cannot leave the type invalid. "The use of `class` alerts the programmer to the
  need for an invariant" (Core Guidelines
  [C.2](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-struct)); minimize exposure of members
  for "encapsulation, information hiding, minimize the chance of unintended access"
  ([C.9](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-private)).
- **Public data is a contract you cannot change.** A field is a promise about layout and about every value it
  may hold; a function is a promise about behaviour. Prefer the one you can keep (rule 9).
- **Don't answer this with public accessors.** A private field with a public getter and setter is a public
  field with extra lines. Expose the *operation* the caller needs — `account.withdraw(n)`, not
  `set_balance(get_balance() - n)` with the arithmetic and the check repeated at every call site. Inside,
  `withdraw` may call a private setter that enforces the invariant: one checkpoint instead of one per caller.
  A read that is part of the abstraction (`size()`, `balance()`) is fine.
- It is a gate because this is where invariants, resource release and secrets live: a type that lets a caller
  put it in an invalid state has no contract to verify (rule 2).

## 18. The tree is the architecture  `[default]`
Code is written once and read for years, mostly by people who start from the directory tree. Make the tree
show the design: a reader who sees only the folders and file names can say what the layers are, what each
provides, and which way they depend. The physical structure — directories, files, build targets — mirrors the
logical one (rule 11), so the layering is visible before a single file is opened.

```
transport/        bytes in and out: listen, accept, read, write, timeouts
http/             requests and responses over a transport; no socket call in here
  request         one component: the request type and its parser
  response
  router
server/           this program: routes, configuration, main
```

- **Each layer speaks only its own vocabulary.** HTTP code says *request*, *header*, *status*; it never says
  *socket*, *select*, *listen*, or appends raw bytes off the wire. A lower layer's word in an upper layer's
  file is a leak, and a search finds it — this is rule 11's "a layer removes vocabulary" made checkable.
- **A file is one component**: one main type, or one cohesive set of functions, and the file is named after
  it. Its test sits beside it. A file whose honest name needs "and" is two files; a directory whose honest
  name needs "and" is two directories.
- **Each layer is its own build unit, and dependencies point down.** The build lists what each unit may use,
  so an upward or circular dependency fails the build instead of waiting for a reviewer (rule 11, test 1).
- **The same thing has the same name everywhere** — directory, namespace or package, file and type. A reader
  who learns the name once can find it in any tree, including a second implementation in another language.
- **Errors are vocabulary too.** Each layer translates the failures of the layer below into its own terms; an
  `errno` or a socket error surfacing in HTTP code is the same leak as a socket call there.
- **The core does no I/O.** One outer layer touches files, sockets, the clock and randomness; the layers
  inside compute and return values (functional core, imperative shell — rule 15). The core's deny list
  includes the I/O headers and packages, so a stray `fopen` or `net.Dial` fails the check.
- **One page maps the tree.** `ARCHITECTURE.md` at the root: the purpose, one line per layer, the invariants
  that hold across layers, where effects live, the decisions. It names, it does not explain code, and it is
  updated in the same change as the tree it describes.
- **Every structural rule has a mechanical check.** The build forbids upward dependencies (separate build
  units with separate include or import roots); each public header or module compiles on its own; the
  dependency graph is generated from the build, not drawn by hand; a deny list per layer forbids the
  dependencies and words it must not use. Most ecosystems have a layer checker: ArchUnit (Java), import-linter's *layers* contract (Python),
  dependency-cruiser (JavaScript).
- **Grow the tree with the code, not ahead of it.** One directory is right for a small program; a layer gets
  its own directory when it has its own invariant and a second user. No empty scaffolding (`domain/`,
  `infrastructure/`, `application/`) waiting for code that may never come.

## How the rules land per language

Only the two languages this library has a reviewed guide for. For any other language, apply the rules directly
and follow that language's own canon for the idiom.

| Rule | Go | C++ |
| --- | --- | --- |
| Values (3) | structs, copy by default | value semantics, regular types |
| Intent (6) | `_ =` + `errcheck` | `(void)` + `[[nodiscard]]` |
| Commit last (7) | `defer`, temp-file + rename | RAII, check then commit, `noexcept` move |
| No raw loops (8) | name the step; `slices`/`maps` where they fit — a plain `for` stays idiomatic | `<algorithm>`/`<ranges>`; a hand-rolled loop is a defect |
| No raw sync (8) | channels, `errgroup`, synchronous exported API | tasks, futures, channels |
| Reproducible output (12) | sorted keys where output must be reproducible | ordered containers, `std::to_chars` |
| Limits (13) | `ctx` deadline, bounded channels | bounded queues, checked indexing |
| Module naming (4) | package = one word of service | namespace, header per facility |
| Shape (16) | guard clauses, early return, no flag params | guard clauses, `const` locals, no mode arguments |
| Tree (18) | package per layer, file per type or concern, `internal/` | component = `.hpp` + `.cpp` + test, one build target per layer |
| Encapsulation (17) | unexported fields + methods, or a plain record | `class` with an invariant, `struct` without (C.2) |
