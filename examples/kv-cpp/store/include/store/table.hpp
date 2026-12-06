#pragma once

#include <cstddef>
#include <expected>
#include <functional>
#include <map>
#include <string>
#include <string_view>

namespace store {

enum class error { not_found, full };

// A bounded key-value table. Invariant: size() <= capacity(). No I/O.
class table {
public:
    explicit table(std::size_t capacity);

    [[nodiscard]] auto find(std::string_view key) const -> std::expected<std::string, error>;

    // Overwriting an existing key never fails; a new key fails with `full` at capacity.
    [[nodiscard]] auto put(std::string key, std::string value) -> std::expected<void, error>;

    [[nodiscard]] auto erase(std::string_view key) -> std::expected<void, error>;

    [[nodiscard]] auto size() const -> std::size_t { return entries_.size(); }
    [[nodiscard]] auto capacity() const -> std::size_t { return capacity_; }

private:
    std::size_t capacity_;
    std::map<std::string, std::string, std::less<>> entries_;
};

}  // namespace store
