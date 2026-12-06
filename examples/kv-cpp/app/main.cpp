// The only layer that does I/O: lines in on stdin, replies out on stdout.
#include <codec/reply.hpp>
#include <session/respond.hpp>
#include <store/table.hpp>

#include <cstddef>
#include <iostream>
#include <istream>
#include <string>

namespace {

constexpr std::size_t table_capacity = 1024;
constexpr std::size_t max_line = std::size_t{64} * 1024;  // bytes in one request line; a longer line ends the session

enum class read_result { line, end, too_long };

// Reads the next line into `line` (reused, to keep its capacity), never holding more than max_line bytes.
auto read_line(std::istream& in, std::string& line) -> read_result {
    line.clear();
    for (char c = 0; in.get(c);) {
        if (c == '\n') return read_result::line;
        if (line.size() == max_line) return read_result::too_long;
        line.push_back(c);
    }
    return line.empty() ? read_result::end : read_result::line;
}

}  // namespace

int main() {
    auto table = store::table(table_capacity);
    auto line = std::string();
    for (auto next = read_line(std::cin, line); next != read_result::end; next = read_line(std::cin, line)) {
        if (next == read_result::too_long) {
            std::cerr << "kv: a line is longer than " << max_line << " bytes\n";
            return 1;
        }
        std::cout << codec::format(session::respond(table, line)) << '\n';
    }
}
