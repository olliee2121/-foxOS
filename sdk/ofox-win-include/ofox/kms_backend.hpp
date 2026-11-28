#ifndef OFOX_KMS_BACKEND_HPP
#define OFOX_KMS_BACKEND_HPP
#include "ofox/manager.hpp"
#include <cstdint>
#include <memory>
#include <string>
namespace ofox {
class KmsBackend {
 public:
  KmsBackend();
  ~KmsBackend();
  bool initialize(const std::string& device, std::string* error);
  void render(const ManagerState& state);
  void shutdown();
  bool active() const;
  std::uint32_t width() const;
  std::uint32_t height() const;
 private:
  struct Impl;
  std::unique_ptr<Impl> impl_;
};
}
#endif
