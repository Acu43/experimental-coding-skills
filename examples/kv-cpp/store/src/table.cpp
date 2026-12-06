#include <store/table.hpp>

#include <cstddef>
#include <expected>
#include <string>
#include <string_view>
#include <utility>

namespace store {

table::table(std::size_t capacity) : capacity_(capacity) {}

auto table::find(std::string_view key) const -> std::expected<std::string, error> {
    const auto it = entries_.find(key);
    if (it == entries_.end()) return std::unexpected(error::not_found);
    return it->second;
}

auto table::put(std::string key, std::string value) -> std::expected<void, error> {
    const auto it = entries_.find(key);
    if (it != entries_.end()) {
        it->second = std::move(value);
        return {};
    }
    if (size() == capacity_) return std::unexpected(error::full);
    entries_.emplace(std::move(key), std::move(value));
    return {};
}

auto table::erase(std::string_view key) -> std::expected<void, error> {
    const auto it = entries_.find(key);
    if (it == entries_.end()) return std::unexpected(error::not_found);
    entries_.erase(it);
    return {};
}

}  // namespace store
