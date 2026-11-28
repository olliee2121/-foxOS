#include "ofox/manager.hpp"

#include <algorithm>
#include <cctype>
#include <cerrno>
#include <fcntl.h>
#include <sys/mman.h>
#include <sys/stat.h>
#include <unistd.h>

namespace ofox {
namespace {
constexpr std::size_t kMaxWindows = 48;
constexpr std::uint32_t kMinWidth = 280;
constexpr std::uint32_t kMinHeight = 180;
constexpr std::uint32_t kMaxWidth = 8192;
constexpr std::uint32_t kMaxHeight = 8192;
}

WindowManager::WindowManager(std::uint32_t screen_width,
                             std::uint32_t screen_height)
    : screen_width_(std::max(640u, screen_width)),
      screen_height_(std::max(480u, screen_height)) {}

WindowManager::~WindowManager() {
  for (auto& window : windows_) {
    if (window.surface_pixels && window.surface_bytes)
      munmap(const_cast<std::uint32_t*>(window.surface_pixels), window.surface_bytes);
  }
}

bool valid_app_id(const std::string& app_id) {
  if (app_id.empty() || app_id.size() > 63) return false;
  for (unsigned char c : app_id) {
    if (!(std::isalnum(c) || c == '.' || c == '_' || c == '-')) return false;
  }
  return std::isalnum(static_cast<unsigned char>(app_id.front()));
}

std::string safe_title(const std::string& title) {
  std::string out;
  out.reserve(std::min<std::size_t>(title.size(), 120));
  for (unsigned char c : title) {
    if (out.size() >= 120) break;
    if (c >= 32 && c != 127) out.push_back(static_cast<char>(c));
  }
  return out.empty() ? std::string("Application") : out;
}

void WindowManager::focus(std::uint32_t id) {
  for (auto& window : windows_) window.focused = window.id == id;
}

std::optional<std::uint32_t> WindowManager::open_window(
    std::int32_t pid, const std::string& app_id, const std::string& title,
    std::uint32_t width, std::uint32_t height, std::uint8_t workspace,
    std::string* error) {
  if (pid <= 0) { if (error) *error = "invalid process identity"; return {}; }
  if (!valid_app_id(app_id)) { if (error) *error = "invalid application id"; return {}; }
  if (workspace > 3) { if (error) *error = "workspace must be between 0 and 3"; return {}; }
  if (width < kMinWidth || height < kMinHeight || width > kMaxWidth || height > kMaxHeight) {
    if (error) *error = "window dimensions are outside the permitted range";
    return {};
  }
  if (windows_.size() >= kMaxWindows) { if (error) *error = "window limit reached"; return {}; }
  width = std::min(width, screen_width_ - 32);
  height = std::min(height, screen_height_ - 96);
  const std::uint32_t id = next_id_++;
  const auto cascade = static_cast<std::int32_t>((id - 1) % 8) * 28;
  Window window{};
  window.id = id;
  window.owner_pid = pid;
  window.app_id = app_id;
  window.title = safe_title(title);
  window.width = width;
  window.height = height;
  window.x = std::max(16, static_cast<int>((screen_width_ - width) / 2) + cascade - 90);
  window.y = std::max(52, static_cast<int>((screen_height_ - height) / 2) + cascade - 90);
  window.workspace = workspace;
  window.corner_radius = 16; // Enforced by the compositor, not app-controlled.
  windows_.push_back(window);
  focus(id);
  workspace_ = workspace;
  return id;
}

bool WindowManager::close_window(std::int32_t pid, std::uint32_t id,
                                 bool administrator, std::string* error) {
  const auto it = std::find_if(windows_.begin(), windows_.end(),
      [id](const Window& w) { return w.id == id; });
  if (it == windows_.end()) { if (error) *error = "window not found"; return false; }
  if (!administrator && it->owner_pid != pid) {
    if (error) *error = "application cannot close another application's window";
    return false;
  }
  const bool was_focused = it->focused;
  if (it->surface_pixels && it->surface_bytes)
    munmap(const_cast<std::uint32_t*>(it->surface_pixels), it->surface_bytes);
  windows_.erase(it);
  if (was_focused && !windows_.empty()) focus(windows_.back().id);
  return true;
}

bool WindowManager::focus_window(std::int32_t pid, std::uint32_t id,
                                 bool administrator, std::string* error) {
  auto it = std::find_if(windows_.begin(), windows_.end(),
      [id](const Window& w) { return w.id == id; });
  if (it == windows_.end()) { if (error) *error = "window not found"; return false; }
  if (!administrator && it->owner_pid != pid) {
    if (error) *error = "application cannot focus another application's window";
    return false;
  }
  workspace_ = it->workspace;
  focus(id);
  return true;
}

bool WindowManager::switch_workspace(std::uint8_t workspace, std::string* error) {
  if (workspace > 3) { if (error) *error = "workspace must be between 0 and 3"; return false; }
  workspace_ = workspace;
  auto it = std::find_if(windows_.rbegin(), windows_.rend(),
      [workspace](const Window& w) { return w.workspace == workspace; });
  if (it != windows_.rend()) focus(it->id);
  else focus(0);
  return true;
}

bool WindowManager::attach_surface(std::int32_t pid, std::uint32_t id, int fd,
                                   std::uint32_t width, std::uint32_t height,
                                   std::string* error) {
  auto it = std::find_if(windows_.begin(), windows_.end(),
      [id](const Window& w) { return w.id == id; });
  if (it == windows_.end()) { if (error) *error = "window not found"; return false; }
  if (it->owner_pid != pid) { if (error) *error = "only the owning application may attach its surface"; return false; }
  if (width < 1 || height < 1 || width > 8192 || height > 8192) {
    if (error) *error = "surface dimensions are outside the permitted range";
    return false;
  }
  const std::uint64_t bytes64 = static_cast<std::uint64_t>(width) * height * sizeof(std::uint32_t);
  constexpr std::uint64_t kMaxSurfaceBytes = 64ull * 1024ull * 1024ull;
  if (bytes64 > kMaxSurfaceBytes) { if (error) *error = "surface exceeds 64 MiB limit"; return false; }
  struct stat st{};
  if (fstat(fd, &st) != 0 || !S_ISREG(st.st_mode) || static_cast<std::uint64_t>(st.st_size) < bytes64) {
    if (error) *error = "surface descriptor is not a sufficiently large regular shared-memory file";
    return false;
  }
  // Seal the size before mapping to prevent a client truncating the backing
  // object and causing SIGBUS in the compositor. Writable pixel updates remain allowed.
  const int seals = F_SEAL_SHRINK | F_SEAL_GROW | F_SEAL_SEAL;
  if (fcntl(fd, F_ADD_SEALS, seals) != 0) {
    if (error) *error = "surface must be a sealable memfd with fixed size";
    return false;
  }
  void* mapped = mmap(nullptr, static_cast<std::size_t>(bytes64), PROT_READ, MAP_SHARED, fd, 0);
  if (mapped == MAP_FAILED) { if (error) *error = "cannot map application surface"; return false; }
  if (it->surface_pixels && it->surface_bytes)
    munmap(const_cast<std::uint32_t*>(it->surface_pixels), it->surface_bytes);
  it->surface_pixels = static_cast<const std::uint32_t*>(mapped);
  it->surface_width = width;
  it->surface_height = height;
  it->surface_bytes = static_cast<std::size_t>(bytes64);
  return true;
}

bool WindowManager::commit_surface(std::int32_t pid, std::uint32_t id,
                                   std::string* error) const {
  const auto it = std::find_if(windows_.begin(), windows_.end(),
      [id](const Window& w) { return w.id == id; });
  if (it == windows_.end()) { if (error) *error = "window not found"; return false; }
  if (it->owner_pid != pid) { if (error) *error = "only the owning application may update its surface"; return false; }
  if (!it->surface_pixels) { if (error) *error = "no shared surface is attached"; return false; }
  return true;
}

ManagerState WindowManager::state() const {
  ManagerState result;
  result.workspace = workspace_;
  result.windows = windows_;
  for (const auto& w : windows_) if (w.focused) result.focused_id = w.id;
  return result;
}

void WindowManager::resize(std::uint32_t width, std::uint32_t height) {
  screen_width_ = std::max(640u, width);
  screen_height_ = std::max(480u, height);
  for (auto& w : windows_) {
    w.width = std::min(w.width, screen_width_ - 32);
    w.height = std::min(w.height, screen_height_ - 96);
    w.x = std::clamp(w.x, 0, static_cast<int>(screen_width_ - w.width));
    w.y = std::clamp(w.y, 36, static_cast<int>(screen_height_ - w.height - 48));
  }
}
} // namespace ofox
