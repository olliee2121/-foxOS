#include "ofox/kms_backend.hpp"
#include "ofox/manager.hpp"
#include "ofox/protocol.h"
#include "ofox/render.hpp"

#include <algorithm>
#include <cerrno>
#include <cstdio>
#include <cstdlib>
#include <stdexcept>
#include <csignal>
#include <cstring>
#include <filesystem>
#include <fcntl.h>
#include <iostream>
#include <poll.h>
#include <string>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/un.h>
#include <unistd.h>
#include <vector>

namespace fs = std::filesystem;
using ofox::protocol::Packet;
using ofox::protocol::Type;

namespace {
volatile std::sig_atomic_t running = 1;
void stop(int) { running = 0; }

std::string default_socket() {
  const char* runtime = std::getenv("XDG_RUNTIME_DIR");
  if (runtime && *runtime) return std::string(runtime) + "/ofox-win/display.sock";
  return "/tmp/ofox-win-" + std::to_string(getuid()) + ".sock";
}

bool copy_text(const char* from, std::size_t capacity, std::string* out) {
  if (!from || !out) return false;
  const auto len = strnlen(from, capacity);
  if (len == capacity) return false;
  out->assign(from, len);
  return true;
}

bool valid_packet(const Packet& p) {
  return p.magic == ofox::protocol::kMagic &&
         p.version == ofox::protocol::kVersion &&
         p.size == sizeof(Packet);
}

void fill_reply(Packet* reply, Type type, const std::string& message) {
  *reply = ofox::protocol::make(type);
  const auto n = std::min(message.size(), sizeof(reply->title) - 1);
  std::memcpy(reply->title, message.data(), n);
}

int make_server(const std::string& path, std::string* error) {
  fs::path socket_path(path);
  std::error_code ec;
  fs::create_directories(socket_path.parent_path(), ec);
  if (ec) { *error = "cannot create runtime directory: " + ec.message(); return -1; }
  struct stat existing{};
  if (lstat(path.c_str(), &existing) == 0) {
    if (!S_ISSOCK(existing.st_mode) || existing.st_uid != getuid()) {
      *error = "refusing to remove a non-socket or another user's path";
      return -1;
    }
    if (unlink(path.c_str()) != 0) { *error = "cannot remove stale socket"; return -1; }
  } else if (errno != ENOENT) {
    *error = "cannot inspect socket path";
    return -1;
  }
  int fd = socket(AF_UNIX, SOCK_SEQPACKET | SOCK_CLOEXEC | SOCK_NONBLOCK, 0);
  if (fd < 0) { *error = std::string("socket: ") + std::strerror(errno); return -1; }
  sockaddr_un address{};
  address.sun_family = AF_UNIX;
  if (path.size() >= sizeof(address.sun_path)) { *error = "socket path is too long"; close(fd); return -1; }
  std::memcpy(address.sun_path, path.c_str(), path.size() + 1);
  if (bind(fd, reinterpret_cast<sockaddr*>(&address), sizeof(address)) != 0) {
    *error = std::string("bind: ") + std::strerror(errno); close(fd); return -1;
  }
  if (chmod(path.c_str(), 0600) != 0 || listen(fd, 32) != 0) {
    *error = std::string("socket permissions/listen: ") + std::strerror(errno);
    close(fd); unlink(path.c_str()); return -1;
  }
  return fd;
}

void draw_ppm(const std::string& path, const ofox::ManagerState& state) {
  constexpr std::uint32_t width = 1280, height = 800;
  std::vector<std::uint32_t> pixels(width * height);
  ofox::render_desktop(pixels.data(), width, height, width, state);
  FILE* f = std::fopen(path.c_str(), "wb");
  if (!f) throw std::runtime_error("cannot create PPM render output");
  std::fprintf(f, "P6\n%u %u\n255\n", width, height);
  for (auto v : pixels) {
    const unsigned char rgb[3] = {static_cast<unsigned char>((v >> 16) & 255),
      static_cast<unsigned char>((v >> 8) & 255), static_cast<unsigned char>(v & 255)};
    if (std::fwrite(rgb, 1, 3, f) != 3) { std::fclose(f); throw std::runtime_error("write PPM failed"); }
  }
  std::fclose(f);
}

int serve(const std::string& path, const std::string& backend, const std::string& drm_device) {
  std::string error;
  ofox::KmsBackend kms;
  bool use_kms = backend == "kms";
  if (backend == "auto" || use_kms) {
    if (!kms.initialize(drm_device, &error)) {
      if (use_kms) { std::cerr << "ofox-win: KMS: " << error << '\n'; return 2; }
      std::cerr << "ofox-win: KMS unavailable, entering headless service mode: " << error << '\n';
    } else use_kms = true;
  }
  ofox::WindowManager manager(use_kms ? kms.width() : 1280, use_kms ? kms.height() : 800);
  const int server = make_server(path, &error);
  if (server < 0) { std::cerr << "ofox-win: " << error << '\n'; return 2; }
  std::signal(SIGINT, stop);
  std::signal(SIGTERM, stop);
  std::cout << "ofox-win OFDP/1 backend=" << (use_kms ? "drm-kms-cpu" : "headless")
            << " socket=" << path << "\n";
  if (use_kms) kms.render(manager.state());
  const char* headless_frame = std::getenv("OFOX_HEADLESS_PPM");
  if (!use_kms && headless_frame && *headless_frame) draw_ppm(headless_frame, manager.state());

  while (running) {
    pollfd pfd{server, POLLIN, 0};
    const int ready = poll(&pfd, 1, 100);
    if (ready < 0 && errno == EINTR) continue;
    if (ready < 0) { std::cerr << "ofox-win: poll failed\n"; break; }
    if (ready == 0 || !(pfd.revents & POLLIN)) continue;
    int client = accept4(server, nullptr, nullptr, SOCK_CLOEXEC);
    if (client < 0) continue;
    // POSIX does not require accepted sockets to inherit listener flags, but
    // explicitly clear O_NONBLOCK so the one-packet request exchange is safe.
    const int client_flags = fcntl(client, F_GETFL, 0);
    if (client_flags >= 0) (void)fcntl(client, F_SETFL, client_flags & ~O_NONBLOCK);
    ucred credentials{};
    socklen_t cred_len = sizeof(credentials);
    Packet request{};
    Packet reply{};
    std::string message;
    bool ok = false;
    if (getsockopt(client, SOL_SOCKET, SO_PEERCRED, &credentials, &cred_len) != 0 ||
        cred_len != sizeof(credentials) || credentials.uid != getuid()) {
      fill_reply(&reply, Type::Error, "client identity is not part of this user session");
    } else {
      pollfd client_ready{client, POLLIN, 0};
      const int client_poll = poll(&client_ready, 1, 3000);
      char control[CMSG_SPACE(sizeof(int) * 4)]{};
      iovec iov{&request, sizeof(request)};
      msghdr incoming{};
      incoming.msg_iov = &iov;
      incoming.msg_iovlen = 1;
      incoming.msg_control = control;
      incoming.msg_controllen = sizeof(control);
      const auto received = client_poll > 0 ? recvmsg(client, &incoming, MSG_CMSG_CLOEXEC) : -1;
      int passed_fd = -1;
      for (cmsghdr* cmsg = CMSG_FIRSTHDR(&incoming); cmsg; cmsg = CMSG_NXTHDR(&incoming, cmsg)) {
        if (cmsg->cmsg_level == SOL_SOCKET && cmsg->cmsg_type == SCM_RIGHTS && cmsg->cmsg_len >= CMSG_LEN(sizeof(int))) {
          const auto count = (cmsg->cmsg_len - CMSG_LEN(0)) / sizeof(int);
          auto* fds = reinterpret_cast<int*>(CMSG_DATA(cmsg));
          for (std::size_t n = 0; n < count; ++n) {
            if (passed_fd < 0) passed_fd = fds[n]; else close(fds[n]);
          }
        }
      }
      if ((incoming.msg_flags & (MSG_CTRUNC | MSG_TRUNC)) != 0 ||
          received != static_cast<ssize_t>(sizeof(request)) || !valid_packet(request)) {
        if (passed_fd >= 0) close(passed_fd);
        std::cerr << "ofox-win: rejected packet (received=" << received << ", errno=" << errno << ")\n";
        fill_reply(&reply, Type::Error, "invalid OFDP/1 packet");
      } else {
        const auto type = static_cast<Type>(request.type);
        switch (type) {
          case Type::Ping:
            fill_reply(&reply, Type::Reply, "OFDP/1 ready"); ok = true; break;
          case Type::Open: {
            std::string app, title;
            if (!copy_text(request.app_id, sizeof(request.app_id), &app) ||
                !copy_text(request.title, sizeof(request.title), &title)) {
              fill_reply(&reply, Type::Error, "application id or title is not terminated"); break;
            }
            auto id = manager.open_window(credentials.pid, app, title,
              request.width, request.height, request.workspace, &message);
            if (!id) { fill_reply(&reply, Type::Error, message); break; }
            reply = ofox::protocol::make(Type::Reply);
            reply.id = *id;
            std::strncpy(reply.title, "window created; compositor enforces corner radius", sizeof(reply.title)-1);
            ok = true;
            break;
          }
          case Type::Close:
            if (!manager.close_window(credentials.pid, request.id, credentials.uid == 0, &message))
              fill_reply(&reply, Type::Error, message);
            else { fill_reply(&reply, Type::Reply, "window closed"); ok = true; }
            break;
          case Type::Focus:
            if (!manager.focus_window(credentials.pid, request.id, credentials.uid == 0, &message))
              fill_reply(&reply, Type::Error, message);
            else { fill_reply(&reply, Type::Reply, "window focused"); ok = true; }
            break;
          case Type::SwitchWorkspace:
            if (!manager.switch_workspace(request.workspace, &message))
              fill_reply(&reply, Type::Error, message);
            else { fill_reply(&reply, Type::Reply, "workspace switched"); ok = true; }
            break;
          case Type::Query: {
            const auto state = manager.state();
            reply = ofox::protocol::make(Type::Reply);
            reply.workspace = state.workspace;
            reply.id = state.focused_id;
            std::string summary = "windows=" + std::to_string(state.windows.size()) +
              " workspace=" + std::to_string(state.workspace + 1) +
              " focused=" + std::to_string(state.focused_id) +
              " corner-radius=16 enforced=true";
            std::strncpy(reply.title, summary.c_str(), sizeof(reply.title)-1);
            ok = true;
            break;
          }
          case Type::AttachBuffer:
            if (passed_fd < 0) fill_reply(&reply, Type::Error, "ATTACH_BUFFER requires one shared-memory descriptor");
            else if (!manager.attach_surface(credentials.pid, request.id, passed_fd,
                         request.width, request.height, &message)) fill_reply(&reply, Type::Error, message);
            else { fill_reply(&reply, Type::Reply, "shared surface attached"); ok = true; }
            break;
          case Type::Commit:
            if (passed_fd >= 0) fill_reply(&reply, Type::Error, "COMMIT must not include a descriptor");
            else if (!manager.commit_surface(credentials.pid, request.id, &message)) fill_reply(&reply, Type::Error, message);
            else { fill_reply(&reply, Type::Reply, "frame committed"); ok = true; }
            break;
          default:
            fill_reply(&reply, Type::Error, "unsupported OFDP/1 message type");
            break;
        }
        if (passed_fd >= 0) close(passed_fd);
      }
    }
    (void)ok;
    if (send(client, &reply, sizeof(reply), MSG_NOSIGNAL) < 0) {
      std::cerr << "ofox-win: client reply failed: " << std::strerror(errno) << '\n';
    }
    close(client);
    if (use_kms) kms.render(manager.state());
    else if (headless_frame && *headless_frame) draw_ppm(headless_frame, manager.state());
  }
  close(server);
  unlink(path.c_str());
  kms.shutdown();
  return 0;
}
}

int main(int argc, char** argv) {
  std::string backend = "auto";
  std::string socket = default_socket();
  std::string drm_device = "/dev/dri/card0";
  std::string render_test;
  for (int i=1; i<argc; ++i) {
    const std::string arg = argv[i];
    auto take = [&](const char* option) -> std::string {
      if (i + 1 >= argc) { std::cerr << "missing value for " << option << '\n'; std::exit(2); }
      return argv[++i];
    };
    if (arg == "--backend") backend = take("--backend");
    else if (arg == "--socket") socket = take("--socket");
    else if (arg == "--drm-device") drm_device = take("--drm-device");
    else if (arg == "--render-test") render_test = take("--render-test");
    else if (arg == "--help" || arg == "-h") {
      std::cout << "ofox-win 1.4.0 - native OFDP/1 display and window service\n"
        << "  --backend auto|kms|headless\n  --socket PATH\n  --drm-device PATH\n"
        << "  --render-test FILE.ppm (render a reference desktop frame and exit)\n";
      return 0;
    } else { std::cerr << "unknown option: " << arg << '\n'; return 2; }
  }
  if (backend != "auto" && backend != "kms" && backend != "headless") {
    std::cerr << "backend must be auto, kms or headless\n"; return 2;
  }
  if (!render_test.empty()) {
    ofox::WindowManager sample;
    std::string error;
    sample.open_window(getpid(), "olfox.settings", "Settings", 760, 520, 0, &error);
    try { draw_ppm(render_test, sample.state()); }
    catch (const std::exception& e) { std::cerr << "ofox-win: " << e.what() << '\n'; return 1; }
    std::cout << "reference frame written: " << render_test << '\n';
    return 0;
  }
  return serve(socket, backend, drm_device);
}
