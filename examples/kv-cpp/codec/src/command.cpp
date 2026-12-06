#include <codec/command.hpp>

#include <expected>
#include <string>
#include <string_view>

#include <ranges>
#include <span>
#include <vector>

namespace codec {
namespace {

using words_t = std::vector<std::string_view>;
using args_t = std::span<const std::string_view>;

auto words(std::string_view line) -> words_t {
    auto out = words_t{};
    for (const auto word : line | std::views::split(' ')) {
        if (!word.empty()) out.emplace_back(word.begin(), word.end());
    }
    return out;
}

template <class Command>
auto key_only(args_t args) -> std::expected<command, parse_error> {
    if (args.size() != 1) return std::unexpected(parse_error::wrong_arity);
    return Command{std::string(args[0])};
}

auto key_and_value(args_t args) -> std::expected<command, parse_error> {
    if (args.size() != 2) return std::unexpected(parse_error::wrong_arity);
    return set{.key = std::string(args[0]), .value = std::string(args[1])};
}

}  // namespace

auto parse(std::string_view line) -> std::expected<command, parse_error> {
    const auto all = words(line);
    if (all.empty()) return std::unexpected(parse_error::empty);

    const auto verb = all.front();
    const auto args = args_t(all).subspan(1);

    if (verb == "GET") return key_only<get>(args);
    if (verb == "DEL") return key_only<erase>(args);
    if (verb == "SET") return key_and_value(args);
    return std::unexpected(parse_error::unknown_verb);
}

}  // namespace codec
