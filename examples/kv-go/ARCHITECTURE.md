# kv — architecture (Go)

The same program as [`../kv-cpp`](../kv-cpp/ARCHITECTURE.md), with the same layers, names and test rows:
`SET k v`, `GET k`, `DEL k` on stdin, one reply per line on stdout.

## Layers

```
codec/      the protocol's words: Parse a line into a Command, Format a Reply. Pure.
store/      a bounded Table; invariant Len() <= Cap(). Pure.
session/    Respond: answers a line against a table; the only place store errors become statuses.
cmd/kv/     main: the only package that reads or writes anything.
layers_test.go   the layer rules as a test: allowed imports per package, I/O only in cmd/kv.
```

`codec` and `store` are siblings; `session` is where they meet. Go rejects import cycles by itself;
`layers_test.go` also rejects a skip, a sideways import, I/O below `cmd/kv`, and a new package with no rule.

## Invariants across layers

- No package below `cmd/kv` imports `os`, `io`, `net`, `time` or a random source.
- Every line of at most 64 KiB gets a reply; a longer line ends the session with an error (exit 1). No input
  can reach a panic (see the type-switch decision below).
- A store failure reaches the caller as a protocol status, never as a `store` error.

## Decisions

- **Sentinel errors, translated in one function** (`session.status`). The store's errors are not wrapped
  into the reply, so a caller never depends on them.
- **A type switch where C++ uses `std::visit`.** Go has no closed sum type, so each switch in `session` has a
  `default` that panics. It is reachable only by adding a command or a store error without adding its case.
- **The verb table in `codec`** maps each verb to its arity and constructor: adding a verb is one row.

## Build and test

```
go vet ./... && go test ./...
```
