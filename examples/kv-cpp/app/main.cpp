// The only layer that does I/O: lines in on stdin, replies out on stdout.
#include <codec/reply.hpp>
#include <session/respond.hpp>
#include <store/table.hpp>

#include <cstddef>
#include <iostream>
#include <string>

namespace {

constexpr std::size_t table_capacity = 1024;

}  // namespace

int main() {
    auto table = store::table(table_capacity);
    for (auto line = std::string(); std::getline(std::cin, line);) {
        std::cout << codec::format(session::respond(table, line)) << '\n';
    }
}
