#include <codec/reply.hpp>

#include <string>

#include <cstdlib>

namespace codec {
namespace {

auto status_word(status s) -> std::string {
    switch (s) {
    case status::ok: return "OK";
    case status::not_found: return "NOT_FOUND";
    case status::full: return "FULL";
    case status::bad_request: return "BAD_REQUEST";
    }
    std::abort();  // no default label, so -Wswitch flags a new status
}

}  // namespace

auto format(const reply& r) -> std::string {
    if (r.body.empty()) return status_word(r.code);
    return status_word(r.code) + ' ' + r.body;
}

}  // namespace codec
