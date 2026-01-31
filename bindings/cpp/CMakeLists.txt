cmake_minimum_required(VERSION 3.10)
project(ZenithMQ_Cpp_Binding)

set(CMAKE_CXX_STANDARD 17)

# Path to Rust library
# Assuming we build release
set(RUST_LIB_DIR "${CMAKE_SOURCE_DIR}/../../target/release")

include_directories(${CMAKE_SOURCE_DIR})

add_library(zenith_mq_cpp INTERFACE)
target_include_directories(zenith_mq_cpp INTERFACE ${CMAKE_SOURCE_DIR})

# Example usage / test executable
add_executable(cpp_test test_main.cpp)
target_link_libraries(cpp_test zenith_mq_cpp)

# Link against Rust library
# Windows: zenith_core.dll.lib (import lib)
# Linux: libzenith_core.so
if(WIN32)
    target_link_libraries(cpp_test "${RUST_LIB_DIR}/zenith_core.dll.lib")
    # Ensure DLL is next to executable
    add_custom_command(TARGET cpp_test POST_BUILD
        COMMAND ${CMAKE_COMMAND} -E copy_if_different
        "${RUST_LIB_DIR}/zenith_core.dll"
        $<TARGET_FILE_DIR:cpp_test>)
else()
    target_link_libraries(cpp_test "${RUST_LIB_DIR}/libzenith_core.so")
endif()
