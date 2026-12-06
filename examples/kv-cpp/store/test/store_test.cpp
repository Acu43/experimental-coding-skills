// Table-driven: each row fills a table of capacity 2, runs one operation, and states the outcome.
// The invariant size() <= capacity() is checked after every row.
#include <store/table.hpp>

#include <algorithm>
#include <array>
#include <cstdlib>
#include <iostream>
#include <optional>
#include <string>
#include <string_view>
#include <vector>

namespace {

enum class op { find, put, erase };

struct row {
    std::string_view name;
    std::vector<std::string> filled;  // keys present before the operation
    op operation;
    std::string key;
    std::optional<store::error> want_error;
    std::size_t want_size;
};

const auto rows = std::array{
    row{"find missing",           {},         op::find,  "a", store::error::not_found, 0},
    row{"find present",           {"a"},      op::find,  "a", std::nullopt,            1},
    row{"put new",                {},         op::put,   "a", std::nullopt,            1},
    row{"overwrite keeps size",   {"a"},      op::put,   "a", std::nullopt,            1},
    row{"full rejects a new key", {"a", "b"}, op::put,   "c", store::error::full,      2},
    row{"full still overwrites",  {"a", "b"}, op::put,   "a", std::nullopt,            2},
    row{"erase missing",          {},         op::erase, "a", store::error::not_found, 0},
    row{"erase frees a slot",     {"a"},      op::erase, "a", std::nullopt,            0},
};

auto filled_table(const row& r) -> store::table {
    auto table = store::table(2);
    for (const auto& key : r.filled) (void)table.put(key, "x");
    return table;
}

auto error_of(const auto& result) -> std::optional<store::error> {
    if (result) return std::nullopt;
    return result.error();
}

auto run(store::table& table, const row& r) -> std::optional<store::error> {
    switch (r.operation) {
    case op::find: return error_of(table.find(r.key));
    case op::put: return error_of(table.put(r.key, "y"));
    case op::erase: return error_of(table.erase(r.key));
    }
    std::abort();
}

auto fails(const row& r) -> bool {
    auto table = filled_table(r);
    const auto error = run(table, r);
    const auto held = error == r.want_error && table.size() == r.want_size && table.size() <= table.capacity();
    if (!held) std::cerr << "failed: " << r.name << '\n';
    return !held;
}

}  // namespace

int main() {
    return static_cast<int>(std::ranges::count_if(rows, fails));
}
