#pragma once

#include <string>

namespace codec {

enum class status { ok, not_found, full, bad_request };

struct reply {
    status code = status::ok;
    std::string body;
    friend bool operator==(const reply&, const reply&) = default;
};

// The wire text of a reply: "OK", "OK <body>", "NOT_FOUND", "FULL" or "BAD_REQUEST".
[[nodiscard]] auto format(const reply& r) -> std::string;

}  // namespace codec
