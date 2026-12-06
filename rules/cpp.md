# C++ Library Design Guide

## Core goals

How to design a C++ library so that every function and type can be verified on its own. Loosely based on Sean Parent's work.

The goal is **local reasoning**: verify a unit of code without knowing every context it is used in or every
implementation it relies on. Everything below serves it, and reduces to four sentences:

1. Interfaces make the scope of each operation clear.
2. Implementors provide value semantics; clients uphold exclusivity (no aliasing of mutable arguments).
3. Push responsibility to the caller through preconditions.
4. As relationships multiply, look for a general (algorithmic, encapsulated) solution.

## Use the language you have

Name the standard in the build (`-std=c++20`), say in the README why that one, and then **write in it**. Code
that spells out what the compiler can deduce, or hand-rolls what the library provides, is not conservative —
it is longer, and every extra token is somewhere to be wrong. But each feature below has a trap that the
"Not" column never had; the trap is part of the rule.

Gate anything newer than your baseline on the feature-test macro, never on a compiler version, and include
`<version>` first — without it `#if __cpp_lib_expected >= 202211` is silently false. Library support lags the
standard: on g++ 13, `std::expected`, `std::to_underlying` and `std::move_only_function` are there while
`std::print`, `std::ranges::to`, `std::flat_map` and `std::out_ptr` are not; deducing `this` compiles on
clang 20 but not on g++ 13.

**C++17**

| Write | Not |
| --- | --- |
| `std::array a{1, 2, 3}` | `std::array<int, 3> a{1, 2, 3}` |
| `std::lock_guard lk{m}` for one mutex, `std::scoped_lock lk{m1, m2}` for several | two guards taken in some order |
| `m.try_emplace(k, v)` to insert if absent, `m.insert_or_assign(k, v)` to overwrite | `find`, then `m[k] = v` — two lookups, and `[]` default-constructs |
| `if (auto it = m.find(k); it != m.end())` | `it` declared a scope too wide |
| `std::optional<T>` return for "maybe absent" | a bool out-parameter, or a sentinel value |
| `std::string_view` for a read-only parameter that is not stored and not passed to a C API | `const char*` + length |
| `std::string` by value, then `std::move`, for a parameter you keep | `const std::string&`, then a copy |
| `std::filesystem::path` | string concatenation with separators |
| `std::byte` for opaque storage; `unsigned char` where a C API demands it | plain `char` — its signedness is implementation-defined |
| `if constexpr`, fold expressions | tag dispatch, recursive templates |
| `[[maybe_unused]]` | `(void)param;` or a `/*unused*/` comment |
| `namespace a::b {}`, `inline constexpr` | nested blocks, header `extern` constants |

Deduction traps: `std::pair p{"a", 1}` is `pair<const char*, int>`, not `pair<std::string, int>`;
`std::vector v{v1}` copies `v1` while `std::vector v{v1, v1}` is a vector of vectors; and braces are not parens
(`std::vector v(3, 5)` is three fives, `{3, 5}` is two elements). Spell the type when deduction would pick the
wrong one. A guard must be named: `std::scoped_lock{m};` locks and unlocks on the same line, and
`std::scoped_lock lk;` with no mutex compiles and guards nothing — `bugprone-unused-raii` catches the first.

**C++20**

| Write | Not |
| --- | --- |
| a standard concept in the signature (`std::integral auto`, `std::ranges::range`) | `enable_if`, SFINAE |
| `std::ranges::sort(v)`, with a projection: `std::ranges::sort(v, {}, &employee::name)` | `std::sort(v.begin(), v.end(), lambda)` |
| `std::span<const T>` | pointer + length parameters |
| `std::format`, or `std::format_to` into a buffer on a hot path | `ostringstream`, `sprintf` |
| `= default` for `==` and `<=>` when every member is essential | six hand-written comparison operators |
| `m.contains(k)`, `s.starts_with(p)`, `s.ends_with(p)` | `count(k) > 0`, `rfind(p, 0) == 0` |
| `std::erase_if(c, pred)` | the erase–remove idiom |
| `std::cmp_less(i, v.size())` and the other `std::cmp_*` | `i < v.size()` with a signed `i` — `-1 < 3u` is false |
| `config c{.port = 443, .timeout = 3s}` | positional aggregate initialisation |
| `std::source_location` | `__FILE__` / `__LINE__` macros |
| `std::to_array`, `using enum` | C-array decay, repeated enum scopes |
| `<bit>`: `std::popcount`, `std::bit_width`, `std::bit_cast` | shift loops, `reinterpret_cast` punning |
| `std::jthread` + `std::stop_token`, if you must own a thread at all | `std::thread` with a bool flag and a manual `join` |

Traps: a view is lazy and owns nothing, so a view over a local returned from a function dangles. `span::operator[]`
is unchecked (`.at()` is C++26). Defaulted `<=>` compares members in declaration order and gives
`partial_ordering` if any member is floating-point; defaulted `==` compares *every* member, so it is wrong for a
type with a cache. `std::format` is locale-independent unless you use the `L` option. Designated initializers
must follow declaration order — g++ rejects anything else, clang only warns and reorders, so it is not portable.

**C++23**, where the toolchain has it

| Write | Not |
| --- | --- |
| `std::expected<T, E>` for a fallible return, chained with `and_then` / `transform` / `or_else` | a variant, a pair with a bool, an out-parameter, or `if (!r) return std::unexpected(r.error());` on every line |
| deducing `this` for one body serving `const` and non-`const` | two copies of the same member function |
| `std::move_only_function` for a stored callable that owns a resource | `std::function`, which demands copyability |
| `std::to_underlying(e)` | `static_cast<int>(e)`, which truncates a wider underlying type |
| `std::out_ptr(p)` for a C function that returns through a `T**` | a raw pointer, then a manual `reset` |
| `std::print`, `std::println` | `std::cout <<` chains |
| `std::flat_map` for a table built once and looked up often | `std::map` and a node per entry |

Traps: `*r` on an `expected` that holds an error is undefined behaviour; `.value()` throws
`bad_expected_access`. Most C libraries' constructors *return* the pointer, so `out_ptr` doesn't apply there —
that is a `std::unique_ptr` with a deleter. `flat_map` insertion is linear and invalidates iterators. And don't
reach for `std::unreachable()` after an exhaustive `switch`: reaching it is undefined behaviour. Leave the
`default:` label out, so `-Wswitch` flags a new enumerator, and terminate *after* the `switch` (`std::abort()`).

Everything not listed: the [C++ Core Guidelines](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines),
enforced in practice by clang-tidy's `cppcoreguidelines-*`, `modernize-*` and `bugprone-*` checks.

<!-- core:3 -->
## Value semantics and regular types

A type that represents a value is regular: it behaves like `int`, so it can be stored in containers, copied, compared and reasoned about without knowing how it is built. A type that owns a unique resource (a file, a socket, a thread) is move-only: copy deleted, move `noexcept`. Nothing in between.

<!-- core:17 -->
### `class` or `struct`

Answer this before writing the members. It is the difference between a library and a pile of C.

- **`struct` with public members**: only when the members can vary independently and no combination of them is
  invalid — a point, a parsed wire message, a config bundle. No invariant, no accessors, no constructor games.
- **`class` with private members**: the moment one member constrains another, a value must stay in range, a
  resource must be released, a cache must track its source, or a secret must not escape.
  "The use of `class` alerts the programmer to the need for an invariant"
  ([C.2](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-struct)); use `class` if any member
  is non-public at all ([C.8](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-class)), and
  minimize what is exposed ([C.9](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-private)).
- **The public surface is operations, not fields.** `account.withdraw(n)`, not `set_balance(get_balance() - n)`
  with the arithmetic and the overdraft check copied to every call site. Inside, `withdraw` may well call a
  private `set_balance` that checks the invariant — one checkpoint instead of one per caller. A read that is part
  of the abstraction (`size()`, `balance()`) is fine; a public setter for each field is the struct again.
- **Member or free function?** A member only if it needs direct access to the representation
  ([C.4](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-member)) — that keeps the class small
  and the rest of the facility in the same namespace ([C.5](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-helper)).
  "Free functions in a namespace" is the right shape for *algorithms over a type*, never a substitute for the
  type itself.
- **Establish the invariant in the constructor and never let it break.** No two-phase `init()`, no
  default-constructed-then-filled object as the normal path. If construction can fail, throw from the
  constructor ([C.42](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-throw)) — or, in an API
  that never throws, make the constructor private and expose `static auto create(...) -> std::expected<T, E>`.
- **Single-argument constructors are `explicit`** unless the conversion *is* the point
  ([C.46](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-explicit)) — an implicit
  `account(int)` turns every stray integer into an account. The type-erased value below is the deliberate exception.
- **Operators as hidden friends**: define `friend bool operator==(const T&, const T&)` inside the class. Found
  only by argument-dependent lookup, so it never pollutes overload sets for other types.
- A regular value type is still encapsulated: `std::string` copies, compares and owns its buffer, and every
  mutation goes through an operation that keeps size, capacity and terminator consistent — `data()` hands out a
  view, never the right to break that. That is the model, not a struct of public fields passed to free
  functions.

### Vocabulary

Three terms the rules below lean on. **Regular type**: has copy, assignment, equality and destruction, so it
can be stored in and moved between containers. This is the weaker sense: `std::regular` also requires default
construction, so a type with no meaningful default (rule 7) is `std::copyable` and
`std::equality_comparable`, not `std::regular` — say which when you constrain on it. **Essential part**: a part that contributes to the *value*
rather than only to the representation — equality and copy are defined over essential parts, a cached hash or
a capacity field is not one. **Partially formed**: the moved-from state, which may be assigned to or
destroyed and nothing else.

### Rules

1. **Copies are equal and logically disjoint.** After `b = a`, `b == a`, and changing one never changes the other. The copy constructor must really copy, because the compiler may elide copies.
2. **Equality is part-wise over essential parts.** It is reflexive, symmetric and transitive. Use representational equality when the representation is unique; it is cheaper.
3. **Let the compiler write copy, move, assignment and `==`** (`= default`) whenever members are themselves regular ([C.20](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-zero)). Defaulted `==` compares *every* member, so write it by hand when a member is not essential (a cache, a mutex).
4. **Manage remote parts with an existing class** (`vector`; `std::indirect` from C++26) rather than raw pointers. If a member is a `unique_ptr`, you must write copy yourself and must not default `operator==`.
5. **Assignment matches copy.** Defaulted assignment gives the basic guarantee, and that is the right default: a hand-written copy-and-swap `operator=` always allocates, which pessimises any type that could reuse its capacity. A caller who needs the strong guarantee writes `a = T(b);` — copy, then a `noexcept` move. Self-assignment must be safe, by construction rather than by an `if (this == &x)` branch ([C.62](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-copy-self)).
6. **Move is value-preserving, cheap (O(sizeof(T))) and `noexcept`** — a move that may throw makes `vector` copy on growth instead ([C.66](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-move-noexcept)). For your own types, require only that a moved-from
   object can be assigned to and destroyed — Parent's
   [argument for relaxing the requirement](https://sean-parent.stlab.cc/2021/03/31/relaxing-requirements-of-moved-from-objects.html)
   (**P2345 was never adopted**). For *standard-library* types the standard is stricter: `[lib.types.movedfrom]`
   leaves them in a valid but unspecified state, so their full interface stays usable. Don't assume the
   relaxed rule for a type you did not write.
7. **Omit a default constructor unless there is a meaningful default value.** This departs from Core Guidelines [C.43](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-default0) on purpose: a meaningless default is an object nobody checked. The price is that `resize`, `map::operator[]` and `std::regular` are unavailable — use `std::optional<T>` where absence is a real state.
8. **Pass sink arguments by value and move them into place** — constructors and one-shot sinks. For a setter called repeatedly on a hot path, overload `const T&` and `T&&` instead: by-value defeats reusing the member's existing capacity.
9. **Pimpl (handle–body) is a trade, not a default.** It cuts compile-time coupling and keeps ABI stable
   across implementation changes, at the cost of an allocation, an indirection on every access, and copy and
   equality you now write yourself. Use it on a widely included header or a type whose ABI must hold; skip it
   for a small value type, where it costs more than it buys.
10. **A caller never releases what you handed out.** No owning raw pointer in a return type; ownership crosses the boundary as a value or a `unique_ptr`.
11. **Achieve independence** by one of three means: no mutation, no sharing, or copy-on-write (unique owner mutates in place; shared owner copies first).

### Composite members

C++26's `std::indirect<T>` and `std::polymorphic<T>` ([P3019](https://isocpp.org/files/papers/P3019R13.html)) are value types owning a heap object: deep copy, `const` propagated. Gate on `__cpp_lib_indirect` — neither g++ 13 nor clang 20 ships them. Until then, a `unique_ptr` member with hand-written copy and `==` (rule 4). `std::variant` when the alternatives are a closed set.

## Algorithms and functions: no raw loops

A library exposes named algorithms, not loops. A raw loop is any loop inside a function whose purpose is larger than the algorithm the loop implements. Raw loops are hard to reason about, hide performance problems and make postconditions hard to prove.

### Instead of a raw loop

1. Use an existing algorithm: the standard library's first (`find_if`, `lower_bound`, `rotate`,
   `stable_partition`, `nth_element` + `partial_sort`), then one from a library the codebase already uses.
2. If none fits, compose one from standard algorithms and **give it a name**, as a general function separate
   from the code that called for it. For example, Sean Parent's `slide` (move a range to a position: one
   `rotate`) and `gather` (collect selected items around a point: two `stable_partition`s) — examples of the
   idea, not a list to memorise.
3. Range-`for` is fine for a for-each or a simple transform; a longer body becomes a named function.

<!-- core:16 -->
### One job per function

Say the function's job in one sentence with no "and" before you write it
([F.2](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rf-logical)). The body then says what
happens at one level of abstraction, and the level below has names. Large functions "are hard to read, more
likely to contain complex code, and more likely to have variables in larger than minimal scopes"
([F.3](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rf-single)).

- **Guard clauses first, happy path at one indent.** Check preconditions and the empty cases, return, then
  write the real work unnested. Three levels of nesting is a smell, four is a defect.
- **Name the condition**: `if (is_expired(t))`, not `if (t.exp < clock::now() - 300s)`.
- **The top-level body is actions only**: `auto order = parse(request); validate(order); charge(order);` —
  each step a call whose name says what it does, the mechanics one level down.
- **`const` on every local you do not reassign**, and declare it where it is first used, not at the top —
  except a local you return or move from: a `const` object cannot be moved, so it is copied. A local alive for
  forty lines is a function waiting to be extracted.
- **No output-only parameters** — return the value, a `struct`, a `std::optional`, or `std::expected` ([F.20](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rf-out)). An in-out `T&` is fine. No flag
  parameter and no mode argument: those are separate functions.
- **No manual resource steps in a body that also does work.** Acquire in a type (see Resources below), so the
  body reads as logic and not as bookkeeping.
- If extracting a step needs five captured locals, the locals are a type you have not written yet.
- Extract even a one-line function when its name replaces a comment at the call site.

<!-- core:4 -->
### Where work belongs

Work that is not the job of the function you are in gets a name, and the name decides where it lives. Promote one rung at a time, and only on evidence.

- **A named step in the same function**: a distinct step of this job that needs the function's locals.
- **A private function beside its caller**: a separate job with one caller, whose contract fits in one line.
- **A module named for what it provides**: several callers in different modules; the name says what it provides.
- **A library of its own**: a layer with its own invariant, contract, tests and version.

- **Extract on a name, not on length.** If you can name the step, it can be a function; if you cannot name it without "and", it is two steps. A raw loop is the most common unnamed step.
- **Don't promote on speculation.** One caller means it stays private, next to that caller. Promote when a second module actually needs it, or when the thing carries an invariant of its own. A little copying beats a little dependency.
- **Never name a destination after what it contains.** `util`, `common`, `misc`, `helper`, `base`, `shared` name the pile, not the service, and tell a caller nothing. Name what it provides: `retry`, `keyfmt`, `ratelimit`. A grab-bag module is a symptom — usually of helpers shared to dodge an import cycle — so move each helper to the code that uses it, or split the bag into named pieces.
- **Once it is a library, library rules apply** — the rest of this guide: one job, a contract per operation, a small surface, its own tests, a compatibility promise.
- **Extraction is not free.** A unit too small to hide anything has a shallow interface and stays entangled with its caller. The test is whether it hides more than it exposes: if a caller must read the body to use it correctly, put it back or give it a real contract.

```cpp
namespace { auto normalize_key(std::string_view) -> std::string; }  // one caller: internal linkage
namespace keyfmt { /* … */ }                                     // several callers: named for what it provides
#include <keyfmt/format.hpp>                                       // a layer of its own: own contract, tests, version
```

In C++ the grab-bag arrives as a type rather than a directory: a `Utils`, `Helper` or `Manager` class is a pile with a name, and its call sites say nothing. Free functions in a namespace named for what it provides are the equivalent of a well-named module.

<!-- core:18 -->
### The tree is the architecture

- **A component is a header, its source file and its test**: `http/request.hpp`, `http/request.cpp`,
  `http/request_test.cpp`, holding one main type and the functions that belong with it. The `.cpp` includes its
  own header first, which proves the header stands alone.
- **Directory, namespace and include path agree**: `http::request` is declared in `<http/request.hpp>`. Private
  pieces of a layer sit in its source directory or a `detail` namespace, never in the public include tree.
- **One CMake target per layer, each with its own include root**, linking only the layers below it:

  ```cmake
  add_library(transport transport/src/conn.cpp)
  target_sources(transport PUBLIC FILE_SET HEADERS BASE_DIRS transport/include
                 FILES transport/include/transport/conn.hpp)

  add_library(http http/src/request.cpp)
  target_sources(http PUBLIC FILE_SET HEADERS BASE_DIRS http/include
                 FILES http/include/http/request.hpp)
  target_link_libraries(http PUBLIC transport)   # PRIVATE if no transport type appears in http's headers
  ```

  An `#include <http/request.hpp>` inside `transport` then fails to compile. **The include roots must be
  separate**: with one shared `include/` for every layer, the targets still build and the upward include goes
  through unnoticed (both checked with CMake 3.28).
- **Headers stand alone**: set `VERIFY_INTERFACE_HEADER_SETS ON` (CMake ≥ 3.24) and build
  `all_verify_interface_header_sets`; it compiles each public header by itself, so a header that leans on
  whatever was included before it fails.
- **The build draws the diagram**: `cmake --graphviz=deps.dot` writes the target graph. Review that picture,
  not a hand-drawn one that drifts.
- **Export on purpose** for a shared library: `CXX_VISIBILITY_PRESET hidden`, `VISIBILITY_INLINES_HIDDEN ON`,
  and an export macro from `GenerateExportHeader` on exactly the public API, so the ABI surface is what you
  marked, not everything that happened to be non-static.
- `misc-include-cleaner` keeps each file's includes to what it uses, so a stray lower-layer header stands out.

<!-- core:15 -->
### Wrapper and implementation

The function a caller wants and the function a test needs are rarely the same shape. Write both: a public
wrapper that names one meaningful combination, and an implementation that takes its dependencies explicitly.

```cpp
namespace detail {
[[nodiscard]] auto overwrite(file& f, std::int64_t size, int passes) -> std::error_code;  // general, testable
[[nodiscard]] auto truncate(file& f) -> std::error_code;
}

// Named instances are the interface; each fixes a combination and documents it.
[[nodiscard]] auto shred(const std::filesystem::path&) -> std::error_code;      // overwrite, truncate, remove
[[nodiscard]] auto overwrite(const std::filesystem::path&) -> std::error_code;  // contents only

// Bad: shred(p, /*truncate=*/false, /*remove=*/false);
// A comment is not a parameter name, and nothing stops the arguments being swapped.
```

- **If only a test ever passes `false`, the parameter is a seam in the wrong place.** Decompose until the test
  can call the step by name. Where a dial really is for callers, use a named enum or a parameter struct, never
  positional `bool`s.
- Fixing arguments and naming the result is *remove flag argument*. Prefer two named functions, or an overload
  set, to one function with a switch; keep default arguments for genuine defaults, not for modes.
- Inject what the operation acts on — a file handle, a stream, a clock, a filesystem abstraction — so a test
  substitutes a double instead of touching the real resource, and the irreversible part stays small enough to
  read at a glance.

<!-- core:5 -->
### A call site is predictable without opening the body

Write the call site before the declaration. Reading it aloud as a statement of fact is the test; the goal is
that a reader can predict what the call does without opening the body. A term of art beats a sentence when it
is more precise.

- **The name states the postcondition**, not the steps: what is true after the call. The same semantics get
  the same name everywhere; different semantics never share one.
- **Established vocabulary outranks plain English.** `lower_bound`, `rotate`, `stable_partition` are terms of
  art — keep them even though nobody says them at breakfast. Invent a name only where no term exists.
- **Don't encode types or restate the receiver**: `users.find(id)`, not `users.find_user_by_id(id)`
  (Core Guidelines NL.5 — names that reflect types make the types hard to change).
- **No filler verbs** — `calculate_`, `perform_`, `handle_`, `process_`, `do_` add length and no information.
  A pure computation is named for its result: `intersection(a, b)`.
- **Name length tracks scope.** A loop index is `i`; an exported function carries its full name
  (Core Guidelines NL.7). Avoid names that are easily misread (NL.19).
- **A boolean parameter destroys the call site**: `manage(d, 2, true)` says nothing. Take a named enum, or
  split the function.

<!-- core:6 -->
### Every line states its intent

If a line's effect is not visible at the line, make it visible. The usual case is a result you ignore on purpose.

```cpp
(void)seen.insert(id);   // deliberate: already present is fine
(void)std::fclose(in);   // deliberate: opened read-only, nothing to lose

seen.insert(id);         // bug or intent? a reader cannot tell
```

- Mark a deliberate ignore with `(void)`. A bare discarded result is indistinguishable from a forgotten check. clang-tidy's `bugprone-unused-return-value` flags `(void)` too unless you set its `AllowCastToVoid` option to `true` (default `false`, clang-tidy 20) — set it, or the lint and this rule fight.
- A file opened for *writing* is never an unactionable `fclose`: closing flushes, and that failure is lost data.
- Mark your own side with `[[nodiscard]]` on every function whose result must be used — pure computations, factories, and anything reporting failure by return value. `[[nodiscard]]` and `(void)` are two halves of one rule: the author says the result matters, the caller says where it deliberately does not.
- Give a reason where it is not obvious: `[[nodiscard("call sites must handle the error")]]`.
- Same rule for other silent effects: an empty `catch` carries a comment saying why swallowing is correct; an unused parameter is `[[maybe_unused]]` or unnamed.
- Compilers do not warn consistently on discarded non-`[[nodiscard]]` results, so the cast is the only portable signal.

### Strings and literals

- **Raw string literals for anything with backslashes or quotes**, always with the `~~~` delimiter:
  `R"~~~(C:\logs\app.txt)~~~"`, `R"~~~(^\d{4}-\d{2}-\d{2}$)~~~"`, `R"~~~({"k": ")"})~~~"`. One form
  everywhere: it stands out, and the text may contain `)"` without a second thought. An escaped string is
  unreadable and silently wrong the first time someone miscounts a backslash.
- **Nothing inside a raw string is an escape**, so a `\n` in one is a backslash and an `n`. Two consequences:
  a line break in the source is a line break in the string, which is what you want for embedded test data and
  a trap if you wrapped a long line for readability; and the only sequence you cannot write is `)~~~"`.
- **`std::string_view` for a parameter you only read**; never store or return one that outlives its source.
  Use a `""sv` literal when the literal holds a NUL (`"a\0b"sv` has size 3; `std::string_view("a\0b")` has
  size 1) or when `auto` must deduce a view (`auto sep = ", "sv;`, not `const char*`).
- **No macro constants.** A named `constexpr` of the right type, with units in the name
  (`constexpr auto handshake_timeout = 3s;`), and digit separators in long numbers (`1'000'000`).
- A magic number or a protocol string gets a name; a message or a format string can stay where it is used.

### Parameters and returns

- **In**: `const T&`, or `T` when cheap to copy — about two or three words ([F.16](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rf-in)). `string_view`, `span`, iterators and function objects by value.
- **In-out**: `T&`. Consider taking `T` and returning it instead (below).
- **Consumed**: `T` by value, or `T&&` where the extra move matters; the caller may only assign to or destroy it afterwards.
- **Ranges**: a `span`, a range, or a half-open iterator pair `[f, l)`.
- **Result**: return by value. A returned reference is a projection into an argument, valid until that argument changes or dies.
- **A pointer parameter means optional and non-owning** ([F.60](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rf-ptr-ref)); a reference when it cannot be null, a `span` for an array.
- **Prefer transformations** (`T f(T x)`) over actions (`void f(T& x)`) unless the in-place form is more efficient. They are duals: write one, derive the other, and provide both when each has a better implementation (sort is better in place).
- **Keep interfaces symmetric** and offer many variants of common algorithms, including ones that take projections such as `&employee::last`.

### Specify the domain, not just the types

The domain of an operation is the set of values for which it is defined. It is not the same as its argument types and is usually limited by values reachable through the arguments. For example, `find` over `double` needs the precondition that no NaN appears, because `nan == nan` is false.

- A concept bundles syntax with semantic, contractual and complexity requirements. Document the semantic part, since the language cannot check it.
- Choose the contract deliberately: by Hyrum's Law every observable behaviour will eventually be depended on.

## Runtime polymorphism: prefer value types to public inheritance

When code must hold "any type that can do X", prefer a regular value type that erases the concrete type
inside (below) over a base class that clients derive from. `virtual` is still how it is implemented — it just
stays private.

### When public inheritance costs more than it gives

A public base class is fine for a closed hierarchy you own, for exception types, and where a framework
requires it. Then its destructor is public and virtual, or protected and non-virtual
([C.35](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rc-dtor-virtual)), and copying is
deleted, so a derived object cannot be sliced into a base. It gets expensive when it becomes the way *others* plug in: every participant must derive from
your base (an `int` cannot), objects live on the heap behind pointers, and ownership tends to drift into
`shared_ptr`, which brings aliasing and synchronization with it.

### The concept–model pattern

```cpp
template <class T>
concept drawable = requires (const T& x, std::ostream& out) { draw(x, out, std::size_t{}); };

class object_t {
 public:
  template <class T>
    requires drawable<T>
  object_t(T x) : self_(std::make_unique<model<T>>(std::move(x))) {}

  object_t(const object_t& x) : self_(x.self_->copy_()) {}
  object_t(object_t&&) noexcept = default;
  object_t& operator=(object_t x) noexcept { self_ = std::move(x.self_); return *this; }

  friend void draw(const object_t& x, std::ostream& out, std::size_t pos) {
    x.self_->draw_(out, pos);
  }

 private:
  struct concept_t {
    virtual ~concept_t() = default;
    virtual std::unique_ptr<concept_t> copy_() const = 0;
    virtual void draw_(std::ostream&, std::size_t) const = 0;
  };
  template <class T>
  struct model final : concept_t {
    explicit model(T x) : data_(std::move(x)) {}
    std::unique_ptr<concept_t> copy_() const override { return std::make_unique<model>(*this); }
    void draw_(std::ostream& out, std::size_t pos) const override { draw(data_, out, pos); }
    T data_;
  };
  std::unique_ptr<concept_t> self_;
};

using document_t = std::vector<object_t>;
```

- Any `T` with a free `draw(const T&, ostream&, size_t)` works with no base class and no changes to `T`.
  The `drawable` constraint turns a missing `draw` into one error at the call site instead of a page from
  inside `model<T>`. The lookup inside the concept is fixed where the concept is defined, so a `draw` for a
  type without a namespace (`int`) must be declared before it; a type in its own namespace is found by
  argument-dependent lookup. Copying an `object_t` still picks the copy constructor, not the template.
- Inheritance exists, but it is a private detail of `object_t`.
- The by-value `operator=` is copy-and-swap, which value rule 5 warns against — here it costs nothing extra,
  because copying an erased object allocates anyway.
- Copies are deep and independent, so you can hand a copy of a `document_t` to a background save task safely.

## Data structures and relationships

Every relationship between objects forms a data structure, whether or not you meant one. The library's job is to make each one intentional: owned by a single object that keeps its invariants.

### Definitions

- **Data structure**: uses value, representational and physical relationships to encode semantic relationships between objects. The encoding largely decides how fast each operation is.
- **Incidental data structure**: arises from relationships alone, with no object representing the structure as a whole. Avoid these.
- **Witness**: an object that represents a relationship, such as a `next` pointer, an index or a key. Copying or mutating anything in the relationship either **maintains**, **severs** or **invalidates** the witness. Decide which, and document it.
- **Whole–part (composite)**: the parts are connected, non-circular, logically disjoint and owned. Standard containers are composites. Class members are the simplest whole–part relationship.
- **Extrinsic relationship**: anything that is not whole–part, such as non-owning pointers, keys, indices, globals or synchronisation primitives.

### Rules

1. **Prefer whole–part over every other relationship.** Well-behaved parts compose into a well-behaved whole: copy and `==` stay part-wise.
2. **Encapsulate extrinsic relationships in a class.** The class maintains them, controls access to the related parts and uses `private` to protect its invariants. A class invariant is an extrinsic relationship that always holds.
3. **Intrusive witnesses are touched only by the owning class.** When an object is copied or moved outside the whole, sever them explicitly with a null pointer, an empty `optional` or a sentinel index.
4. **The whole must not hand out projections that alias its parts.** It may grant mutation through non-overlapping projections.
5. **Values in interfaces first; a pointer only where it says something a value cannot.** `std::unique_ptr<T>` by value is the honest signature when ownership of a non-copyable or polymorphic object really moves ([R.32](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rr-uniqueptrparam)); a raw `T*` means optional and non-owning, nothing else ([F.60](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines#rf-ptr-ref)). Never `shared_ptr` for ordinary data: shared ownership is a relationship, and an unencapsulated one.
6. **Keep extrinsic relationships few.** A dozen heterogeneous acyclic relationships are manageable; two may already be too many if they are cyclic. Beyond that, make them homogeneous and solve them algorithmically, for example with a graph or forest container.
7. **Shape matters.** Hierarchies and trees are safe. Isolate polytrees inside a class and make joins explicit; "last one in wins" is almost always a bad join. Factor cycles into a single node.
8. **Monotonic state can be shared without coordination**: values that are immutable, or that only grow.

### Choosing representations

- **Off the hot path, choose the structure that says what the data is** — `std::map` for an ordered lookup,
  `std::set` for uniqueness — even if a flatter one would be faster. Few elements or few operations make the
  difference unmeasurable; measure before replacing it.
- **On the hot path, locality dominates.** Orders of magnitude (the commonly cited ~2012 figures): L1 0.5 ns, L2 7 ns, main memory 100 ns. Default to `vector` or arrays.
- Consider parallel arrays, static lookup tables and closed hash maps before node-based containers.
- `deque` when you push at the front, or need references to stay valid while it grows at either end; `list`
  only when you need iterators to survive insertion and erasure, or `splice`.
- Do only the work required: `nth_element` + `partial_sort` instead of a full `sort` when you need the top k.
- For hierarchies use a tree container (from a library the codebase already uses, such as `stlab::forest`) rather than parent/child pointers spread across objects.

### Working in existing code

- Be conservative: if you don't know whether data is shared, treat it as immutable.
- Do not create new sharing; don't hold a member by shared reference unless you created it.
- Make clear whether a function returns a new object or a reference to an existing one.

<!-- core:8 -->
## Concurrency: no raw synchronization primitives

Library code exposes tasks, futures with continuations, serial queues and channels. It never asks clients to coordinate through mutexes, atomics, condition variables, semaphores or fences. The goal of concurrent code is software that doesn't wait.

### Why

You will get primitives wrong — Parent's own copy-on-write example raced between checking and decrementing a
reference count. Amdahl's law means every lock flattens scaling as cores grow, and the costs are steep: an
atomic 15–30 cycles, a contended mutex 1,000–1,500, a context switch 10,000–1,000,000.

### Rules

1. **Model work as tasks** run by a task system (thread pool, per-thread queues, work stealing). Communicate through arguments and results, not shared state. The standard's own model is `std::execution` (senders and receivers, C++26; gate on `__cpp_lib_senders`); until your toolchain has it, use a task library the codebase already has. `std::async` and `std::future` are not one: no continuations, and the future from `std::async` blocks in its destructor, so a discarded one runs synchronously.
2. **Never block a pool thread.** `get()` or a condition wait inside a task can starve or deadlock the pool. Blocking waits also spread through callers (the "function colour" problem) and break local reasoning.
3. **Use continuations** (`.then`) and joins (`when_all`, `when_any`). A future lets you attach the continuation after the work has started, which a completion handler cannot.
4. **Split** a result to feed several continuations.
5. **Cancel by destruction.** When the last future for a result is destroyed, tasks contributing only to it should not run and should release their resources.
6. **Serialise through a queue, not a mutex.** Guard a resource by giving it a serial executor.
7. **Use channels (CSP)** for processing graphs that run many times. Futures describe one-shot graphs.
8. **Pass values into tasks.** Value semantics makes a copied document safe to save on a background thread.
9. **Keep continuation overhead in mind.** Each step costs allocations and atomics, so don't use futures as an expensive form of function composition.
10. **Separate where code runs from what it computes.** Chains attach an execution context (an applicator such as `on(executor)`) to a segment of plain functions, and handle errors and cancellation per segment rather than at every step.

### When you must touch a primitive

The rule above is about the *interface*. Inside the one component that implements a task system, a serial queue or an adapter, primitives are unavoidable. Then:

- **Hold one lock at a time.** If you genuinely need two, take them in a single `std::scoped_lock` so the ordering is the library's, not the caller's. A documented global lock order is the fallback, not the plan.
- **Never call unknown code while holding a lock** — no callback, no virtual, no erased adapter, no allocation you don't control, no I/O. That is how a library deadlocks in someone else's code.
- **Never block in a destructor or on any teardown path**, and never wait on work that could be scheduled behind you on the same queue.
- **Default to `std::memory_order_seq_cst`.** Relaxed and acquire/release orderings need the happens-before argument written down next to them; "it's faster" is not one. The costs in the table above dwarf the difference for all but the hottest counters.
- **Document the thread safety of every type** in its header: safe for concurrent use, safe for concurrent reads only, or not safe. An undocumented type will be assumed thread-safe by someone.
- **A moved-from or partially constructed object must never be visible to another thread.** Publish only after the commit step.

### Testing concurrency

- Run every test that starts a thread under **ThreadSanitizer**, in a build of its own — it cannot be combined with ASan. TSan finds data races that no amount of reading will.
- Make the scheduling explicit where you can: an immediate executor and a single-threaded executor turn most concurrency tests into deterministic ones. Keep the genuinely concurrent tests few, and make them stress loops with a bounded time budget rather than one-shot.
- Assert the *contract*, not the timing. A test that depends on which task finishes first is testing the scheduler.

### Reference implementation: stlab

[stlab](https://stlab.cc/) (Boost Software License) is the library behind these talks: `future`/`async` with
`.then`, `when_all`/`when_any` and cancellation on destruction; `channel` for CSP sender/receiver graphs;
`serial_queue`; executors (`default_executor`, `main_executor`, `immediate_executor`); `await` as the only
blocking wait; `forest`; and `test/model`, instrumented types that count copies and moves. Use it, or copy its
shape. Conventions worth copying: consuming operations are rvalue-qualified
(`std::move(f).detach()`) so the sink is visible at the call site, polling is explicit and non-consuming
(`f.get_try()`), blocking is named loudly (`await`) rather than hidden in `get()`, and errors are recovered
with `recover()` rather than a separate error query.

<!-- core:9 -->
### Scope and size

- **Anything called from outside its module gets a contract and its own tests.** Whether it also becomes a
  library is decided by "Where work belongs" above. A program's entry point, wiring and one-off glue are not
  libraries and gain nothing from being dressed as one.
- One header, one facility, named for what it provides. If you cannot say what it is for in a sentence
  without "and", split it.
- Every public name is a promise that outlives the next release: export the smallest set that lets a caller do
  the job, keep the rest in `detail` or an unnamed namespace, and remember ABI is part of the promise.
- When you need a task wrapper, a serial queue or a forest: the standard library first, then a library the
  codebase already depends on, and only then a small focused one of your own — not a large new dependency.
- Depend on concepts you state, not on other people's concrete types.

<!-- core:9 -->
### Compatibility

A C++ library makes two promises, and they break differently.

- **API**: source compatibility. A new name in a new header is safe. Almost nothing else is: a new overload
  can make an existing call ambiguous, silently change which function it picks, or break `&f`; a new parameter,
  even with a default, changes the function's type and its ABI. Add a new name beside the old one. What a user
  may and may not rely on is spelled out for the standard library in WG21's
  [SD-8](https://isocpp.org/std/standing-documents/sd-8-standard-library-compatibility) — the same list is a
  good one to publish for yours.
- **ABI**: binary compatibility, broken by things that do not look like changes — adding or reordering a data
  member, adding a virtual function, changing a base class, a changed inline function body in a header, the
  size or alignment of any type that crosses the boundary, and a different standard library (libstdc++ against
  libc++, or libstdc++'s old and new `std::string` ABI). If callers link against you without recompiling, every
  one of those is a break.
- Keep the ABI surface narrow on purpose: opaque handles or Pimpl (value rule 9) at the boundary, and no
  standard-library types in an exported signature if the boundary must survive a toolchain change.
- Mark removals with `[[deprecated("use X")]]` so the compiler carries the message, and keep the old name for
  at least one release.
- When meaning or layout changes, version with an inline namespace — `namespace lib { inline namespace v2 { … } }`
  — so callers still write `lib::f` while the mangled name changes and old binaries fail to link instead of
  misbehaving. Never reuse a name with new semantics.

<!-- core:7 -->
## Resources and side effects

A side effect that can be observed half-done is a bug with a schedule. Make the window where one is incomplete, or an invariant is broken, as short and as local as you can.

- **Acquisition names its release in the same place.** Never leave the release to a later branch, a later line, or the caller. One owner, one release, written next to the acquisition.
- **Do all the fallible work first, then commit.** Build the new state in a temporary, validate it, then install it with a step that cannot fail. A function that fails halfway through mutating its argument has no usable contract.
- **The commit step must not fail.** Rollback is only honest if it cannot fail either, so move and swap; don't copy or allocate while unwinding.
- **Break an invariant only in private code, and close the window before you return or call out.** Never call unknown code — a callback, a virtual, an interface method — while the invariant is broken.
- **One owner per resource.** Two owners means two releases or none.
- **Make externally visible effects idempotent or keyed**, so a retry after a crash in the window is safe.

```cpp
// Check first; each step that can fail either leaves everything untouched or is undone by a step that cannot.
auto registry::add(entry e) -> std::expected<void, error> {
    if (index_.contains(e.key)) return std::unexpected(error::duplicate);  // nothing changed yet
    entries_.push_back(std::move(e));                    // strong: vector undoes its own failure
    try {
        index_.emplace(entries_.back().key, entries_.size() - 1);
    } catch (...) {
        entries_.pop_back();                             // the rollback cannot fail
        throw;
    }
    return {};
}
```

- RAII is the rule, not a technique: every resource lives in an object whose destructor releases it. No bare `new`, `fopen`, `lock()`, or manual `unlock()`. Use `unique_ptr` — with a deleter type for a C handle (`struct file_close { void operator()(std::FILE* f) const noexcept { (void)std::fclose(f); } };` then `std::unique_ptr<std::FILE, file_close>`; not `decltype(&std::fclose)`, since taking the address of a standard-library function is unspecified) — and `lock_guard`. `scope_exit` is not standard (Library Fundamentals TS v3 only); write a small guard type if you need one.
- Destructors, `swap` and move operations are `noexcept`, or the strong guarantee is unreachable.
- State the guarantee per operation (nothrow / strong / basic) and test it; "basic" still means invariants hold and nothing leaks.
- Keep the window where an object is in a moved-from or partially built state inside the class, never visible to a caller.

## Contracts, safety and errors

Every public operation has a written contract: what the caller must ensure, and what the operation then guarantees. Without contracts nothing can be verified locally, and nobody can tell whose bug a failure is.

<!-- core:2 -->
### Contract basics

- **Hoare triple {P} C {Q}**: if precondition P holds, running C establishes postcondition Q. Class invariants are part of every operation's contract.
- **Blame**: a violated precondition is a bug in the caller. A normal return with a false postcondition is a bug in the operation. If you cannot assign blame, a contract is missing.
- **Choose strengths deliberately**:
  - Use the strongest preconditions that are reasonable. They give the implementation room and keep reasoning simple.
  - Use the weakest postconditions that are still useful. Each guarantee you add is one you can never take back.
  - Use stronger invariants when you want easier reasoning, at the cost of representational freedom.
- **A complex contract signals a poor API.** Simplify the operation rather than documenting around it.
- **Evolution**: strengthening a guarantee or weakening a requirement is safe. Weakening a guarantee or strengthening a requirement breaks callers, so give that operation a new name.

### Abstract and concrete contracts

A contract belongs to an abstraction, not to one implementation. Write it twice, at two levels, and keep them in step.

- **The abstract contract** is stated once, on the *concept* (or on the type-erased value type that stands for it): what every model must require and guarantee, in terms of the concept's own operations and its semantic axioms. This is the contract callers read and code against.
- **The concrete contract** belongs to a model — a specific type, adapter or algorithm — and may differ only in the safe direction: it may **require less and guarantee more**, never the reverse. Standard behavioural subtyping, and in C++ it is what makes a template or an erased adapter substitutable at all.
- A concrete type may add complexity guarantees the concept does not promise (`vector::push_back` is amortised constant; the concept only says it works), but it may not add a precondition the concept does not have. A model that needs a precondition the concept lacks does not model the concept — fix the concept or drop the model.
- **Narrow vs wide**: a narrow contract has preconditions and is undefined outside its domain; a wide contract is defined for every input. Choose per operation and say which, because the choice decides whether a bad call is a bug or an error.
- **One contract, many models, one test table.** Since the contract lives on the abstraction, the tests do too: a single table that every model is run against, plus per-model rows for the extra guarantees it makes. If two models need different tables, the abstract contract is wrong.
- Document the abstract contract where the concept is declared, and in each model only what it *strengthens* — never a restatement, which drifts.

### Checking contracts in code

Contract assertions ([P2900](https://isocpp.org/files/papers/P2900R14.pdf), adopted into the C++26 working draft in 2025). Neither g++ 13 nor clang 20 defines `__cpp_contracts`, so gate on it:

```cpp
void pop() pre(!empty());                                   // precondition
auto take(std::size_t n) -> buffer post(r: r.size() <= n);  // postcondition, result named
void rebalance() { contract_assert(invariant()); }          // assertion anywhere in a body
```

- Preconditions and postconditions are part of the declaration, so they are visible to callers and to tooling — unlike an `assert` buried in the body, which documents nothing.
- **`pre` and `post` cannot be written on a virtual function in C++26.** WG21 could not settle how contracts inherit, and shipped without it ([P2900R14](https://isocpp.org/files/papers/P2900R14.pdf)); the extension is proposed for a later standard ([P3097](https://www.open-std.org/jtc1/sc22/wg21/docs/papers/2026/p3097r3.pdf)). Check your toolchain before relying on any of this syntax.
- So for an abstraction, the contract is enforced *outside* the type system: state it on the concept or the erased value type in comments, and check it with the shared test table that every model runs, plus `contract_assert` inside each model's own body.
- `assert` vanishes in release builds. Never use it for a check that must hold in production — use a real check and a defined outcome.

### Documenting

State per operation, in the header: what it requires, what it guarantees, which exception guarantee it gives,
and whether it is safe for concurrent use. An undocumented type is assumed unsafe. Narrow or wide is part of
the contract, because it decides whether a bad call is a bug or an error.

<!-- core:10 -->
### Tests

- Table-driven, with the rows in the test. Use the test framework the codebase already has; with none, a
  small runner returning non-zero is enough.
- Test through the public interface. No test-only exports, no friend declarations for tests.
- A test per exception guarantee: inject a throw at each step and check the invariant and that nothing leaked.
- Run the suite under ASan + UBSan, optimised, and — in a separate build — ThreadSanitizer for anything that
  starts a thread.
- Fuzz every parser and decoder. Instrumented types (stlab's `test/model`) to count copies and moves where
  value semantics matter.

### Errors are not bugs

- **A violated precondition is a bug in the caller.** Terminate through an always-on check (`pre` /
  `contract_assert` where available; never a bare `assert`, which `NDEBUG` removes). Never "recover": you
  cannot know where it came from.
- **A correct call that cannot meet its postcondition is an error.** Report it: an exception or `std::expected`.

Typical errors are resource exhaustion, I/O failure, invalid external data, cancellation, and implementation or representation limits. Validate external data at the boundary and convert it into values whose preconditions hold.

### Guarantees on error

| Guarantee | Meaning | Composes? |
| --- | --- | --- |
| Nothrow | Always succeeds; failure is impossible, not hidden | Yes |
| Strong | On error, no effect | No |
| Basic | On error, invariants hold and nothing leaks; the value is unspecified | Yes |
| Minimal | On error, the object can still be destroyed or assigned, and nothing leaks | Yes |

- **Default to basic**; document anything stronger.
- **Break invariants only inside private members**, and keep that window small.
- After `x = g(std::move(x))` throws, `x` is moved-from. Discard partial work: assign to it, `clear()` it, or destroy it.
- Use `try`/`catch` only to clean up unmanaged resources, to report and recover, to keep objects destructible, or to give the strong guarantee. Design around contracts and invariants, not control flow.

<!-- core:14 -->
### Recovery strategies

1. **Report and terminate**: for failures during initialisation, close to `main`.
2. **Retry**: with the same or a different approach, close to the failure point, discarding incomplete work.
3. **Report and continue**: for independent or optional operations, usually transactional with the strong guarantee.

<!-- core:1 -->
### Safety and local reasoning

- **A safe operation cannot cause undefined behaviour, even when its preconditions are violated.** No safety property holds in the presence of UB.
- **Only safe operations are public.** Make unsafe ones private, or give them names that warn the caller. After an unsafe operation, restore a fully formed state before using the object again.
- **Law of exclusivity**: while a mutable reference to an object exists, no other reference to it may exist. C++ does not enforce this, so make it a documented general precondition.
  - Non-const reference arguments are not accessed by other threads during the call.
  - Const reference arguments are not written by anyone during the call.
  - Don't pass overlapping projections where one is mutable. For example, `erase(v, v[0])` aliases; copy the element first.
- **Projections** (returned references, iterators, spans, views) follow the argument rules. A projection is invalidated by any change to its owner made other than through it, and by the end of the owner's lifetime.
- **The interfaces most open to attack** are those whose preconditions cannot be verified. Prefer preconditions that a caller can check.
- **Testing**: test inside the domain, at boundary values; test every postcondition and nothing else; run an invariant-check helper after each mutating operation; test self-assignment and aliased arguments; verify the stated exception guarantee.

## Reproducible output and untrusted input

<!-- core:12 -->
### Ambient state is an input

Where output must be reproducible (core rule 12 says when):

- **Don't rely on the order of `unordered_map`/`unordered_set`** (or of a directory listing): copy into a `vector` and sort, or use `std::map` when ordered iteration is the design.
- **Never persist, transmit or compare a `std::hash` value across processes or runs**; use a named, specified hash for anything that leaves the process.
- **Text a machine reads back**: `std::format` without `L`, or `std::to_chars` — not `printf`/iostreams, whose decimal point follows the locale. No fast-math.

<!-- core:13 -->
### Untrusted input and limits

- Validate at the boundary and parse into a type that cannot hold an invalid value; the rest of the code then states its assumption in the type instead of re-checking.
- **Check the size before you allocate or reserve**, and check the multiplication first. `reserve(n)` with an attacker's `n` is a denial of service.
- **Signed overflow is undefined behaviour, unsigned wraps silently.** Use fixed-width types on the wire, check ranges *before* arithmetic, and make the bound part of the type where you can. `__builtin_add_overflow` and its siblings (GCC and Clang) do the check and the arithmetic in one step; mixed signed/unsigned comparisons go through `std::cmp_less` and friends.
- **A path from input never goes through `operator/` unchecked**: `std::filesystem::path("/srv/data") / "/etc/passwd"` is `/etc/passwd`, because an absolute right-hand side replaces the base. Reject absolute paths and `..` components, then confirm the `lexically_normal()` result still starts with the base.
- Every index into untrusted data is checked. `assert` disappears in release builds, so it is not a check.
- Bounded queues, a deadline on every wait, a cap and a backoff on every retry. Limits are named constants with documented defaults.
- **Secrets** live in one owning type with no `to_string` or `operator<<`, whose destructor wipes the buffer with a call the optimiser cannot remove — the crypto library's own if you already use one, otherwise `explicit_bzero` (glibc, BSD) or `SecureZeroMemory` (Windows); C23's `memset_explicit` where the C library has it (glibc 2.39 does not). Never plain `memset` (CWE-14).

### Diagnostics in library code

Applies to code other programs link against; the application owns logging. A library does not choose where
its diagnostics go. Return the outcome; if a caller wants a trace, take a sink (a callback, or a small
interface) in the constructor and default it to doing nothing. No logging to `stderr`
from library code, no global logger, and nothing printed from a destructor.

### What a linter can enforce

Rules in this guide that `clang-tidy` decides for you, so they never need a reviewer's attention. Check names
verified against clang-tidy 20.1.2; confirm them in your own version before putting them in CI.
Some checks are aliases of others (`cppcoreguidelines-narrowing-conversions` and
`bugprone-narrowing-conversions`; `cppcoreguidelines-explicit-virtual-functions` and `modernize-use-override`)
— enable one of each pair, or every warning appears twice.

- **Results that must be used** — `modernize-use-nodiscard`, `bugprone-unused-return-value` with `AllowCastToVoid: true`
- **No owning raw pointers, no `new`/`delete`** — `cppcoreguidelines-owning-memory`, `cppcoreguidelines-no-malloc`, `cppcoreguidelines-pro-bounds-pointer-arithmetic`
- **Value semantics: the full set of special members** — `cppcoreguidelines-special-member-functions`, `cppcoreguidelines-prefer-member-initializer`
- **No implicit narrowing on the wire** — `bugprone-narrowing-conversions`, `bugprone-signed-char-misuse`, `modernize-use-integer-sign-comparison`
- **Predictable call sites** — `bugprone-easily-swappable-parameters`, `readability-implicit-bool-conversion`
- **One job per function** — `readability-function-size`, `readability-function-cognitive-complexity`, `readability-else-after-return`
- **Hidden representation** — `misc-non-private-member-variables-in-classes`
- **Written in the standard you have** — `modernize-*`: `loop-convert`, `use-ranges`, `use-starts-ends-with`, `use-designated-initializers`, `use-std-print`, `avoid-c-arrays`. Nothing checks deduction (CTAD); that one is review
- **Named guards** — `bugprone-unused-raii`
- **Uninitialised reads** — `cppcoreguidelines-init-variables`
- **Moved-from state never observed** — `bugprone-use-after-move`
- **Polymorphism done deliberately** — `modernize-use-override`, `bugprone-virtual-near-miss`, `clang-analyzer-optin.cplusplus.VirtualCall`
- **Destructors and callbacks that must not throw** — `bugprone-exception-escape`
- **No global mutable state** — `cppcoreguidelines-avoid-non-const-global-variables`
- **Functions unsafe in a threaded program** — `concurrency-mt-unsafe`

What no linter decides: whether the contract is right, where the boundary belongs, whether the name is the
right word, and whether the failure outcome is the one you want. That list is short on purpose — everything
above it should be a wall, not a review comment.

## Sources

Sean Parent's [papers and presentations](https://sean-parent.stlab.cc/papers-and-presentations/), the
[C++ Core Guidelines](https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines), and
[stlab](https://stlab.cc/) as the reference implementation.
