cmake_minimum_required(VERSION 3.25)
project(kv LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 23)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)
enable_testing()

# Lint is part of the build: with KV_LINT on, every file goes through clang-tidy (.clang-tidy) and a finding fails it.
option(KV_LINT "Run clang-tidy as part of the build" OFF)
if(KV_LINT)
    find_program(KV_CLANG_TIDY NAMES clang-tidy-20 clang-tidy REQUIRED)
    set(CMAKE_CXX_CLANG_TIDY ${KV_CLANG_TIDY})
endif()

# One target per layer, each with its own include root, linking only the layers below it.
# An #include of a higher layer, or of a sibling not linked here, fails to compile.
function(kv_layer name)
    file(GLOB sources CONFIGURE_DEPENDS ${name}/src/*.cpp)
    file(GLOB headers CONFIGURE_DEPENDS ${name}/include/${name}/*.hpp)
    add_library(${name} ${sources})
    target_sources(${name} PUBLIC FILE_SET HEADERS BASE_DIRS ${name}/include FILES ${headers})
    set_target_properties(${name} PROPERTIES VERIFY_INTERFACE_HEADER_SETS ON)
    target_compile_options(${name} PRIVATE -Wall -Wextra -Wpedantic -Werror)
endfunction()

function(kv_test name)
    add_executable(${name}_test ${name}/test/${name}_test.cpp)
    target_link_libraries(${name}_test PRIVATE ${name})
    target_compile_options(${name}_test PRIVATE -Wall -Wextra -Wpedantic -Werror)
    add_test(NAME ${name} COMMAND ${name}_test)
endfunction()

kv_layer(codec)                                        # protocol text; depends on nothing
kv_layer(store)                                        # bounded table; depends on nothing
kv_layer(session)                                      # joins them; translates store errors
target_link_libraries(session PUBLIC codec store)

add_executable(kv app/main.cpp)                        # the only layer that does I/O
target_link_libraries(kv PRIVATE session)
target_compile_options(kv PRIVATE -Wall -Wextra -Wpedantic -Werror)

kv_test(codec)
kv_test(store)
kv_test(session)

# The program end to end: one reply per line, and the line limit (65536 bytes answered, one more ends the session).
add_test(NAME kv_replies COMMAND sh -c "printf 'SET a 1\\nGET a\\nDEL b\\n' | $<TARGET_FILE:kv>")
set_tests_properties(kv_replies PROPERTIES PASS_REGULAR_EXPRESSION "^OK\nOK 1\nNOT_FOUND\n$")
add_test(NAME kv_longest_line COMMAND sh -c "{ head -c 65536 /dev/zero | tr '\\\\0' a; echo; } | $<TARGET_FILE:kv>")
set_tests_properties(kv_longest_line PROPERTIES PASS_REGULAR_EXPRESSION "^BAD_REQUEST\n$")
add_test(NAME kv_longer_line COMMAND sh -c "{ head -c 65537 /dev/zero | tr '\\\\0' a; echo; } | $<TARGET_FILE:kv>")
set_tests_properties(kv_longer_line PROPERTIES WILL_FAIL TRUE)
