#ifndef OFOX_CLIENT_HPP
#define OFOX_CLIENT_HPP
#include "ofox/protocol.h"
#include <cstdint>
#include <string>
namespace ofox {
class ClientWindow {
 public:
  ClientWindow() = default;
  ~ClientWindow();
  ClientWindow(const ClientWindow&) = delete;
  ClientWindow& operator=(const ClientWindow&) = delete;
  bool open(const std::string& app_id, const std::string& title,
            std::uint32_t window_width, std::uint32_t window_height,
            std::uint8_t workspace, std::string* error);
  bool present(std::string* error);
  void clear(std::uint32_t color);
  void fill_rect(int x, int y, int width, int height, std::uint32_t color);
  void rounded_rect(int x, int y, int width, int height, int radius,
                    std::uint32_t color);
  void line(int x1, int y1, int x2, int y2, std::uint32_t color);
  void text(int x, int y, const std::string& value,
            std::uint32_t color, int scale = 2);
  bool blit_ppm(const std::string& path, int x, int y, int max_width, int max_height,
                bool treat_white_as_transparent = true);
  std::uint32_t width() const { return width_; }
  std::uint32_t height() const { return height_; }
  std::uint32_t id() const { return id_; }
 private:
  std::uint32_t width_{}, height_{}, id_{};
  int memfd_{-1};
  std::uint32_t* pixels_{};
  std::string socket_path_;
  bool request(const protocol::Packet& packet, protocol::Packet* reply,
               int descriptor, std::string* error);
  void set_pixel(int x, int y, std::uint32_t color);
};
}
#endif
