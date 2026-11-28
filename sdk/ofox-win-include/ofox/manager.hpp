#ifndef OFOX_MANAGER_HPP
#define OFOX_MANAGER_HPP

#include <cstddef>
#include <cstdint>
#include <optional>
#include <string>
#include <vector>

namespace ofox {
struct Window {
  std::uint32_t id{};
  std::int32_t owner_pid{};
  std::string app_id;
  std::string title;
  std::int32_t x{};
  std::int32_t y{};
  std::uint32_t width{};
  std::uint32_t height{};
  std::uint8_t workspace{};
  bool focused{};
  std::uint8_t corner_radius{16};
  const std::uint32_t* surface_pixels{};
  std::uint32_t surface_width{};
  std::uint32_t surface_height{};
  std::size_t surface_bytes{};
};

struct ManagerState {
  std::uint8_t workspace{};
  std::uint32_t focused_id{};
  std::vector<Window> windows;
};

class WindowManager {
 public:
  explicit WindowManager(std::uint32_t screen_width = 1280,
                         std::uint32_t screen_height = 800);
  ~WindowManager();
  WindowManager(const WindowManager&) = delete;
  WindowManager& operator=(const WindowManager&) = delete;
  std::optional<std::uint32_t> open_window(std::int32_t pid,
      const std::string& app_id, const std::string& title,
      std::uint32_t width, std::uint32_t height,
      std::uint8_t workspace, std::string* error);
  bool close_window(std::int32_t pid, std::uint32_t id, bool administrator,
                    std::string* error);
  bool focus_window(std::int32_t pid, std::uint32_t id, bool administrator,
                    std::string* error);
  bool switch_workspace(std::uint8_t workspace, std::string* error);
  bool attach_surface(std::int32_t pid, std::uint32_t id, int fd,
                      std::uint32_t width, std::uint32_t height,
                      std::string* error);
  bool commit_surface(std::int32_t pid, std::uint32_t id, std::string* error) const;
  ManagerState state() const;
  void resize(std::uint32_t width, std::uint32_t height);
 private:
  std::uint32_t screen_width_;
  std::uint32_t screen_height_;
  std::uint32_t next_id_{1};
  std::uint8_t workspace_{0};
  std::vector<Window> windows_;
  void focus(std::uint32_t id);
};

bool valid_app_id(const std::string& app_id);
std::string safe_title(const std::string& title);
} // namespace ofox
#endif
