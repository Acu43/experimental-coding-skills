#include <session/respond.hpp>

#include <codec/command.hpp>
#include <codec/reply.hpp>
#include <store/table.hpp>

#include <cstdlib>
#include <string_view>
#include <utility>
#include <variant>

namespace session {
namespace {

// The one place a store error becomes protocol vocabulary.
auto to_status(store::error e) -> codec::status {
    switch (e) {
    case store::error::not_found: return codec::status::not_found;
    case store::error::full: return codec::status::full;
    }
    std::abort();
}

auto failed(store::error e) -> codec::reply { return {to_status(e), {}}; }

auto run(store::table& table, const codec::get& c) -> codec::reply {
    auto found = table.find(c.key);
    if (!found) return failed(found.error());
    return {codec::status::ok, *std::move(found)};
}

auto run(store::table& table, const codec::set& c) -> codec::reply {
    const auto stored = table.put(c.key, c.value);
    if (!stored) return failed(stored.error());
    return {};
}

auto run(store::table& table, const codec::erase& c) -> codec::reply {
    const auto erased = table.erase(c.key);
    if (!erased) return failed(erased.error());
    return {};
}

}  // namespace

auto respond(store::table& table, std::string_view line) -> codec::reply {
    const auto command = codec::parse(line);
    if (!command) return {codec::status::bad_request, {}};

    return std::visit([&](const auto& c) { return run(table, c); }, *command);
}

}  // namespace session
