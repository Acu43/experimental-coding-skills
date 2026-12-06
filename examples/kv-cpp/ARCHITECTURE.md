# kv — architecture

A line-based key-value interpreter: `SET k v`, `GET k`, `DEL k` on stdin, one reply per line on stdout. Small
on purpose; it exists to show the layout the rules ask for.

## Layers

```
codec/     the protocol's words: parse a line into a command, format a reply. Pure.
store/     a bounded table; invariant size() <= capacity(). Pure.
session/   answers a line against a table; the only place store errors become protocol statuses.
app/       main: the only code that reads or writes anything.
```

`codec` and `store` are siblings: neither knows the other, and `session` is where they meet. Dependencies point
down only, and the build enforces it — each layer is its own CMake target with its own include root, so an
include of a layer it does not link fails to compile.

## Invariants across layers

- No layer below `app` does I/O.
- `session` returns a `codec::reply` for every line, including lines that do not parse; nothing throws.
- A line of at most 64 KiB gets a reply; a longer line ends the session with an error (exit 1), and no more
  than 64 KiB of it is ever held.
- A store failure reaches the caller as a protocol status (`NOT_FOUND`, `FULL`), never as a `store::error`.

## Decisions

- **`codec` and `store` as siblings, not a stack.** Stacking them would make the table depend on the
  protocol's words; as siblings either can change alone.
- **`std::expected`, no exceptions.** Every failure is an expected outcome of a request, not a bug.
- **Capacity is a constructor argument**, fixed by `app` as a named constant; the table does not read
  configuration.

## Build and test

```
cmake -S . -B build && cmake --build build && ctest --test-dir build
CXX=clang++ cmake -S . -B build-lint -DKV_LINT=ON && cmake --build build-lint      # lint fails the build
cmake --build build --target all_verify_interface_header_sets   # each public header compiles alone
```
