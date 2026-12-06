// Table-driven: each row feeds lines to a fresh table of capacity 1 and checks every reply.
#include <codec/reply.hpp>
#include <session/respond.hpp>
#include <store/table.hpp>

#include <algorithm>
#include <array>
#include <iostream>
#include <iterator>
#include <string_view>
#include <vector>

namespace {

using codec::status;

struct row {
    std::string_view name;
    std::vector<std::string_view> lines;
    std::vector<codec::reply> want;
};

const auto rows = std::array{
    row{"set then get", {"SET a 1", "GET a"}, {{status::ok, {}}, {status::ok, "1"}}},
    row{"missing key", {"GET a"}, {{status::not_found, {}}}},
    row{"store full becomes FULL", {"SET a 1", "SET b 2"}, {{status::ok, {}}, {status::full, {}}}},
    row{"delete then get", {"SET a 1", "DEL a", "GET a"},
        {{status::ok, {}}, {status::ok, {}}, {status::not_found, {}}}},
    row{"unparsable line", {"HELLO"}, {{status::bad_request, {}}}},
};

auto replies(const row& r) -> std::vector<codec::reply> {
    auto table = store::table(1);
    auto out = std::vector<codec::reply>{};
    std::ranges::transform(r.lines, std::back_inserter(out),
                           [&](std::string_view line) { return session::respond(table, line); });
    return out;
}

auto fails(const row& r) -> bool {
    if (replies(r) == r.want) return false;
    std::cerr << "failed: " << r.name << '\n';
    return true;
}

}  // namespace

int main() {
    return static_cast<int>(std::ranges::count_if(rows, fails));
}
