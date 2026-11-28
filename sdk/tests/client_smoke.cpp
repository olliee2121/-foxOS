#include "ofox/client.hpp"

#include <iostream>
#include <string>

int main() {
  ofox::ClientWindow window;
  std::string error;
  if (!window.open("org.olfox.ci-smoke", "OFDP client smoke test", 640, 420, 0, &error)) {
    std::cerr << "client open failed: " << error << '\n';
    return 1;
  }

  window.clear(0xff142238u);
  window.rounded_rect(18, 18, 568, 344, 18, 0xff203a58u);
  window.rounded_rect(36, 36, 532, 54, 14, 0xff28527au);
  window.text(56, 55, "OLFOXOS OFDP CLIENT", 0xfff0f6ffu, 2);
  window.text(42, 122, "WINDOW CREATED", 0xffa7d7f0u, 2);
  window.text(42, 158, "SHARED SURFACE ATTACHED", 0xffa7d7f0u, 1);
  window.fill_rect(42, 208, 240, 6, 0xff36c7e8u);

  if (!window.present(&error)) {
    std::cerr << "client present failed: " << error << '\n';
    return 1;
  }
  if (!window.close(&error)) {
    std::cerr << "client close failed: " << error << '\n';
    return 1;
  }

  std::cout << "OFDP client created a window, attached a surface, committed a frame and closed it.\n";
  return 0;
}
