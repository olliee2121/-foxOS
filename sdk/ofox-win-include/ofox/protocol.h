#ifndef OFOX_PROTOCOL_H
#define OFOX_PROTOCOL_H

#include <cstdint>

namespace ofox::protocol {
inline constexpr std::uint32_t kMagic = 0x58464F4Fu; // "OFOX" on little-endian hosts
inline constexpr std::uint16_t kVersion = 1;
inline constexpr std::uint32_t kMaxPacket = 4096;

enum class Type : std::uint16_t {
  Ping = 1,
  Open = 2,
  Close = 3,
  Focus = 4,
  SwitchWorkspace = 5,
  Query = 6,
  AttachBuffer = 7,
  Commit = 8,
  Reply = 0x8000,
  Error = 0x8001,
};

#pragma pack(push, 1)
struct Packet {
  std::uint32_t magic;
  std::uint16_t version;
  std::uint16_t type;
  std::uint32_t size;
  std::uint32_t id;
  std::int32_t x;
  std::int32_t y;
  std::uint32_t width;
  std::uint32_t height;
  std::uint8_t workspace;
  std::uint8_t flags;
  std::uint16_t reserved;
  char app_id[64];
  char title[128];
};
#pragma pack(pop)

static_assert(sizeof(Packet) == 228, "OFDP/1 packet layout changed");

inline Packet make(Type type) {
  Packet packet{};
  packet.magic = kMagic;
  packet.version = kVersion;
  packet.type = static_cast<std::uint16_t>(type);
  packet.size = sizeof(Packet);
  return packet;
}
} // namespace ofox::protocol
#endif
