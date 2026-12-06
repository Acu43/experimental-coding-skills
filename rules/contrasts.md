# Median code and what we write instead

Each pair is a pattern an agent produces by default, next to what these rules ask for. They exist because a
model copies contrast more reliably than it follows prose: when you are about to write the left side, write the
right one. The "after" code compiles (g++ 13, clang 20, Go 1.27). The full shape is in
[`examples/kv-cpp`](../examples/kv-cpp/ARCHITECTURE.md) and [`examples/kv-go`](../examples/kv-go/ARCHITECTURE.md).

## C with namespaces → a type that owns its invariant (core rule 17)

```cpp
// Median: a struct whose rule lives in a comment, and free functions that each re-check it — or don't.
struct account {
    std::string owner;
    std::int64_t balance;  // must never go negative
};
bool withdraw(account& a, std::int64_t amount);
// anywhere else: a.balance -= fee;  nothing stops it
```

```cpp
// Ours: the invariant has exactly one guardian, and the caller asks for an operation.
class account {
public:
    account(std::string owner, std::int64_t opening_balance);  // throws std::invalid_argument if < 0

    [[nodiscard]] auto withdraw(std::int64_t amount) -> std::expected<void, refusal>;
    [[nodiscard]] auto balance() const -> std::int64_t { return balance_; }

private:
    std::string owner_;
    std::int64_t balance_;  // invariant: never negative
};
```

A record with no invariant (a point, a parsed message) stays a `struct` with public fields. In Go the same
split is unexported fields with methods versus exported fields.

## One long function → a body of named actions (core rule 16)

```cpp
// Median: file handling, parsing, sorting and printing interleaved at four levels of detail.
int process(const char* path) {
    FILE* f = fopen(path, "r");
    if (!f) return -1;
    char buf[256];
    std::vector<std::pair<std::string, int>> rows;
    while (fgets(buf, sizeof buf, f)) {
        char* comma = strchr(buf, ',');
        if (!comma) continue;
        *comma = 0;
        int n = atoi(comma + 1);
        if (n > 0) rows.push_back({buf, n});
    }
    fclose(f);
    std::sort(rows.begin(), rows.end(), [](auto& a, auto& b) { return a.second > b.second; });
    for (int i = 0; i < 3 && i < (int)rows.size(); i++) printf("%s %d\n", rows[i].first.c_str(), rows[i].second);
    return 0;
}
```

```cpp
// Ours: the top level reads as what happens; each step is a named function one level down.
auto print_top_scores(const std::filesystem::path& file, std::ostream& out) -> std::expected<void, read_error> {
    const auto lines = read_lines(file);
    if (!lines) return std::unexpected(lines.error());

    auto scores = parse_scores(*lines);
    keep_top(scores, 3);
    print(scores, out);
    return {};
}
```

## A flat folder → a tree that shows the layers (core rule 18)

```
Median                              Ours
src/                                transport/    bytes in and out
  main.cpp                          http/         requests and responses; never says "socket"
  utils.cpp    sockets, strings,    app/          routes and main
               config parsing       ARCHITECTURE.md
  handler.cpp  parses HTTP and
               calls recv() itself
  common.h
```

Each folder on the right is a build unit with its own include or import root, so `http` reaching into
anything it does not link fails the build.

## Errors that leak upward → errors translated at each layer (core rule 18)

```cpp
// Median: HTTP callers now depend on sockets.
auto fetch(const url& u) -> std::expected<response, int>;  // the int is errno from connect()
if (r.error() == ECONNREFUSED) { /* ... */ }
```

```cpp
// Ours: the layer speaks its own words; one function inside http translates transport errors.
namespace http {
enum class fetch_error { unreachable, timed_out, bad_response };
auto fetch(const url& u) -> std::expected<response, fetch_error>;
}
```

In Go, `fmt.Errorf("...: %w", err)` makes the lower error part of your API — callers can `errors.Is` it. Wrap
with `%w` only when that is the promise; at a layer boundary, return your own sentinel or type instead.

## Assertion spaghetti → a table of cases (core rule 10)

```cpp
// Median: each case is code; a new case is a copy-paste; the first failure hides the rest.
void test_parse() {
    auto r = parse("GET a");
    assert(r.has_value());
    assert(std::get<get>(*r).key == "a");
    auto r2 = parse("");
    assert(!r2);
}
```

```cpp
// Ours: each case is a row; a new case is one line; every failing row reports itself.
const auto rows = std::array{
    row{"GET a", get{"a"}},
    row{"",      std::unexpected(parse_error::empty)},
    row{"GET",   std::unexpected(parse_error::wrong_arity)},
};
```

## Spelled-out old C++ → the standard you have (cpp.md, "Use the language you have")

```cpp
// Median
std::array<int, 3> limits = {1, 2, 3};
std::map<std::string, int>::const_iterator it = m.find("k");
if (it != m.end()) { /* ... */ }
for (size_t i = 0; i < v.size(); ++i) if (v[i] == 42) return true;
```

```cpp
// Ours
const std::array limits{1, 2, 3};
if (const auto it = m.find("k"); it != m.end()) { /* ... */ }
return std::ranges::contains(v, 42);
```
