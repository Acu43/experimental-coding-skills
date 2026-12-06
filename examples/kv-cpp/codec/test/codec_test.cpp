// Table-driven: one row per case, a failing row prints itself, the exit status is the failure count.
#include <codec/command.hpp>
#include <codec/reply.hpp>

#include <algorithm>
#include <array>
#include <expected>
#include <iostream>
#include <string_view>

namespace {

struct parse_row {
    std::string_view line;
    std::expected<codec::command, codec::parse_error> want;
};

const auto parse_rows = std::array{
    parse_row{"GET a", codec::get{"a"}},
    parse_row{"  SET  a   1 ", codec::set{"a", "1"}},
    parse_row{"DEL a", codec::erase{"a"}},
    parse_row{"", std::unexpected(codec::parse_error::empty)},
    parse_row{"PUT a 1", std::unexpected(codec::parse_error::unknown_verb)},
    parse_row{"GET", std::unexpected(codec::parse_error::wrong_arity)},
    parse_row{"SET a", std::unexpected(codec::parse_error::wrong_arity)},
    parse_row{"get a", std::unexpected(codec::parse_error::unknown_verb)},
};

struct format_row {
    codec::reply reply;
    std::string_view want;
};

const auto format_rows = std::array{
    format_row{{codec::status::ok, {}}, "OK"},
    format_row{{codec::status::ok, "1"}, "OK 1"},
    format_row{{codec::status::not_found, {}}, "NOT_FOUND"},
    format_row{{codec::status::full, {}}, "FULL"},
    format_row{{codec::status::bad_request, {}}, "BAD_REQUEST"},
};

auto fails(const parse_row& row) -> bool {
    if (codec::parse(row.line) == row.want) return false;
    std::cerr << "parse failed: \"" << row.line << "\"\n";
    return true;
}

auto fails(const format_row& row) -> bool {
    if (codec::format(row.reply) == row.want) return false;
    std::cerr << "format failed: want \"" << row.want << "\"\n";
    return true;
}

}  // namespace

int main() {  // NOLINT(bugprone-exception-escape): an escaping exception ends the test as a failure
    const auto is_failure = [](const auto& row) { return fails(row); };
    return static_cast<int>(std::ranges::count_if(parse_rows, is_failure) +
                            std::ranges::count_if(format_rows, is_failure));
}
