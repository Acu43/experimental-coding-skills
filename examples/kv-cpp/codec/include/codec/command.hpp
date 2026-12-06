#pragma once

#include <expected>
#include <string>
#include <string_view>
#include <variant>

namespace codec {

// Plain records: no invariant, so public fields (core rule 17).
struct get {
    std::string key;
    friend bool operator==(const get&, const get&) = default;
};

struct set {
    std::string key;
    std::string value;
    friend bool operator==(const set&, const set&) = default;
};

struct erase {
    std::string key;
    friend bool operator==(const erase&, const erase&) = default;
};

using command = std::variant<get, set, erase>;

enum class parse_error { empty, unknown_verb, wrong_arity };

// Turns one line of protocol text into a command. Never throws; never touches I/O.
[[nodiscard]] auto parse(std::string_view line) -> std::expected<command, parse_error>;

}  // namespace codec
