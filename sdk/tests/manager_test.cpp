#include "ofox/manager.hpp"

#include <iostream>
#include <string>

namespace {
int failures = 0;

void check(bool condition, const char* expression, int line) {
  if (!condition) {
    std::cerr << "FAIL line " << line << ": " << expression << '\n';
    ++failures;
  }
}

#define CHECK(expression) check(static_cast<bool>(expression), #expression, __LINE__)
}

int main() {
  CHECK(ofox::valid_app_id("org.olfox.settings"));
  CHECK(ofox::valid_app_id("notes_2.client"));
  CHECK(!ofox::valid_app_id("../escape"));
  CHECK(!ofox::valid_app_id("/usr/bin/notes"));
  CHECK(!ofox::valid_app_id(".hidden"));
  CHECK(ofox::safe_title("Hello\nWorld") == "HelloWorld");
  CHECK(ofox::safe_title(std::string(200, 'x')).size() == 120);
  CHECK(ofox::safe_title(std::string("\x01\x7f", 2)) == "Application");

  std::string error;
  ofox::WindowManager manager(1280, 800);
  const auto id = manager.open_window(4100, "org.olfox.settings", "Settings",
                                      760, 520, 0, &error);
  CHECK(id.has_value());
  auto state = manager.state();
  CHECK(state.windows.size() == 1);
  if (id) {
    CHECK(state.focused_id == *id);
    CHECK(state.windows.front().corner_radius == 16);
    CHECK(state.windows.front().owner_pid == 4100);

    error.clear();
    CHECK(!manager.close_window(4200, *id, false, &error));
    CHECK(error.find("another") != std::string::npos);

    error.clear();
    CHECK(!manager.focus_window(4200, *id, false, &error));

    error.clear();
    CHECK(manager.focus_window(4100, *id, false, &error));

    error.clear();
    CHECK(manager.close_window(4200, *id, true, &error));
    CHECK(manager.state().windows.empty());
    error.clear();
    CHECK(!manager.close_window(4100, *id, false, &error));
  }

  error.clear();
  CHECK(!manager.switch_workspace(4, &error));
  error.clear();
  CHECK(manager.switch_workspace(2, &error));
  CHECK(manager.state().workspace == 2);

  error.clear();
  CHECK(!manager.open_window(4100, "../escape", "Invalid", 640, 480, 0, &error));
  error.clear();
  CHECK(!manager.open_window(4100, "org.olfox.bad", "Too small", 10, 10, 0, &error));
  error.clear();
  CHECK(!manager.open_window(0, "org.olfox.bad", "Invalid pid", 640, 480, 0, &error));
  error.clear();
  CHECK(!manager.open_window(4100, "org.olfox.bad", "Invalid workspace", 640, 480, 4, &error));

  // Geometry is clamped to the available display area after validation.
  ofox::WindowManager small_display(640, 480);
  error.clear();
  const auto large_id = small_display.open_window(4100, "org.olfox.large", "Large",
                                                   8192, 8192, 0, &error);
  CHECK(large_id.has_value());
  if (large_id) {
    const auto large_state = small_display.state();
    CHECK(large_state.windows.front().width <= 608);
    CHECK(large_state.windows.front().height <= 384);
  }

  // The documented implementation limit is enforced, not merely advertised.
  ofox::WindowManager capacity(1920, 1080);
  for (int i = 0; i < 48; ++i) {
    error.clear();
    const auto window = capacity.open_window(5000, "org.olfox.test", "Test",
                                              320, 260, 0, &error);
    CHECK(window.has_value());
  }
  error.clear();
  CHECK(!capacity.open_window(5000, "org.olfox.test", "Overflow",
                               320, 260, 0, &error));
  CHECK(capacity.state().windows.size() == 48);

  if (failures != 0) {
    std::cerr << failures << " native window-manager check(s) failed.\n";
    return 1;
  }
  std::cout << "All native window-manager checks passed.\n";
  return 0;
}
