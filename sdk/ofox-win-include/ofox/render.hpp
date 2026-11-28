#ifndef OFOX_RENDER_HPP
#define OFOX_RENDER_HPP
#include "ofox/manager.hpp"
#include <cstdint>
namespace ofox {
void render_desktop(std::uint32_t* pixels, std::uint32_t width,
                    std::uint32_t height, std::uint32_t pitch_pixels,
                    const ManagerState& state);
}
#endif
