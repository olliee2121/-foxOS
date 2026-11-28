#include "ofox/manager.hpp"

#include <cassert>
#include <string>

int main() {
  ofox::WindowManager manager(1280, 800);
  std::string error;

  const auto id = manager.open_window(4100, "org.olfox.settings", "Settings",
                                      760, 520, 0, &error);
  assert(id.has_value());
  auto state = manager.state();
  assert(state.windows.size() == 1);
  assert(state.focused_id == *id);
  assert(state.windows.front().corner_radius == 16);

  error.clear();
  assert(!manager.close_window(4200, *id, false, &error));
  assert(error.find("another") != std::string::npos);

  error.clear();
  assert(!manager.focus_window(4200, *id, false, &error));
  assert(!manager.switch_workspace(4, &error));

  error.clear();
  assert(manager.switch_workspace(2, &error));
  state = manager.state();
  assert(state.workspace == 2);

  error.clear();
  assert(!manager.open_window(4100, "../escape", "Invalid", 640, 480, 0, &error));
  assert(!manager.open_window(4100, "org.olfox.bad", "Too small", 10, 10, 0, &error));
  assert(!manager.open_window(0, "org.olfox.bad", "Invalid pid", 640, 480, 0, &error));

  error.clear();
  assert(manager.close_window(4100, *id, false, &error));
  assert(manager.state().windows.empty());
  assert(!manager.close_window(4100, *id, false, &error));

  assert(ofox::valid_app_id("org.example.notes"));
  assert(!ofox::valid_app_id("/usr/bin/notes"));
  assert(ofox::safe_title("Hello\nWorld") == "HelloWorld");
  return 0;
}
