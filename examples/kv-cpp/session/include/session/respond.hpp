#pragma once

#include <codec/reply.hpp>
#include <store/table.hpp>

#include <string_view>

namespace session {

// Answers one line of protocol text against the table. Store failures arrive as protocol statuses.
[[nodiscard]] auto respond(store::table& table, std::string_view line) -> codec::reply;

}  // namespace session
