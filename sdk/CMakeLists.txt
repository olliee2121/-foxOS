cmake_minimum_required(VERSION 3.24)
project(ofox_win VERSION 1.5.0 LANGUAGES CXX)

if(NOT CMAKE_SYSTEM_NAME STREQUAL "Linux")
  message(FATAL_ERROR "ofox-win currently requires Linux (Unix-domain sockets, memfd and DRM APIs).")
endif()

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)
option(OFOX_WITH_LIBDRM "Build native Linux DRM/KMS display output" ON)
option(OFOX_BUILD_TESTS "Build the native window-manager tests" ON)

# These paths match the source layout tracked in the repository.
set(OFOX_INCLUDE_DIR "${CMAKE_CURRENT_SOURCE_DIR}/ofox-win-include")
set(OFOX_SOURCE_DIR "${CMAKE_CURRENT_SOURCE_DIR}/ofox-win-source")

add_library(ofox_window_core
  "${OFOX_SOURCE_DIR}/manager.cpp"
  "${OFOX_SOURCE_DIR}/render.cpp"
)
target_include_directories(ofox_window_core PUBLIC "${OFOX_INCLUDE_DIR}")
target_compile_options(ofox_window_core PRIVATE -Wall -Wextra -Wpedantic -Wconversion -Wshadow)

add_library(ofox_ui_client STATIC "${OFOX_SOURCE_DIR}/client.cpp")
target_include_directories(ofox_ui_client PUBLIC "${OFOX_INCLUDE_DIR}")
target_compile_options(ofox_ui_client PRIVATE -Wall -Wextra -Wpedantic -Wconversion -Wshadow)

add_executable(ofox-win
  "${OFOX_SOURCE_DIR}/main.cpp"
  "${OFOX_SOURCE_DIR}/kms_backend.cpp"
)
target_link_libraries(ofox-win PRIVATE ofox_window_core)
target_include_directories(ofox-win PRIVATE "${OFOX_INCLUDE_DIR}")
target_compile_definitions(ofox-win PRIVATE _GNU_SOURCE)
target_compile_options(ofox-win PRIVATE -Wall -Wextra -Wpedantic -Wconversion -Wshadow)

if(OFOX_WITH_LIBDRM)
  find_package(PkgConfig QUIET)
  if(PkgConfig_FOUND)
    pkg_check_modules(LIBDRM QUIET IMPORTED_TARGET libdrm)
    if(LIBDRM_FOUND)
      target_compile_definitions(ofox-win PRIVATE OFOX_WITH_LIBDRM=1)
      target_link_libraries(ofox-win PRIVATE PkgConfig::LIBDRM)
      message(STATUS "ofox-win: DRM/KMS backend enabled")
    else()
      message(STATUS "ofox-win: libdrm not found; building headless backend")
    endif()
  else()
    message(STATUS "ofox-win: pkg-config not found; building headless backend")
  endif()
endif()

if(OFOX_BUILD_TESTS)
  enable_testing()
  add_executable(ofox-window-tests tests/manager_test.cpp)
  target_link_libraries(ofox-window-tests PRIVATE ofox_window_core)
  target_compile_options(ofox-window-tests PRIVATE -Wall -Wextra -Wpedantic -Wconversion -Wshadow)
  add_test(NAME ofox-window-core COMMAND ofox-window-tests)

  add_executable(ofox-client-smoke tests/client_smoke.cpp)
  target_link_libraries(ofox-client-smoke PRIVATE ofox_ui_client)
  target_compile_options(ofox-client-smoke PRIVATE -Wall -Wextra -Wpedantic -Wconversion -Wshadow)
  add_test(NAME ofox-client-ipc-smoke
    COMMAND bash "${CMAKE_CURRENT_SOURCE_DIR}/tests/client-smoke.sh"
      "$<TARGET_FILE:ofox-win>" "$<TARGET_FILE:ofox-client-smoke>")
endif()

install(TARGETS ofox-win RUNTIME DESTINATION bin)
install(TARGETS ofox_ui_client ARCHIVE DESTINATION lib)
install(DIRECTORY "${OFOX_INCLUDE_DIR}/ofox" DESTINATION include)
