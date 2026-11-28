#include "ofox/client.hpp"
#include "ofox/protocol.h"
#include <algorithm>
#include <array>
#include <cerrno>
#include <cctype>
#include <cstring>
#include <fstream>
#include <limits>
#include <vector>
#include <cstdlib>
#include <fcntl.h>
#include <linux/memfd.h>
#include <string>
#include <sys/mman.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/syscall.h>
#include <sys/un.h>
#include <unistd.h>

namespace ofox {
using protocol::Packet;
using protocol::Type;
namespace {
std::string session_socket() {
  const char* explicit_path = std::getenv("OFOX_SOCKET");
  if (explicit_path && *explicit_path) return explicit_path;
  const char* runtime = std::getenv("XDG_RUNTIME_DIR");
  if (runtime && *runtime) return std::string(runtime) + "/ofox-win/display.sock";
  return "/tmp/ofox-win-" + std::to_string(getuid()) + ".sock";
}
std::array<std::uint8_t,7> glyph(char input) {
  const char c=static_cast<char>(std::toupper(static_cast<unsigned char>(input)));
  switch(c) {
    case 'A': return {14,17,17,31,17,17,17}; case 'B': return {30,17,17,30,17,17,30};
    case 'C': return {14,17,16,16,16,17,14}; case 'D': return {30,17,17,17,17,17,30};
    case 'E': return {31,16,16,30,16,16,31}; case 'F': return {31,16,16,30,16,16,16};
    case 'G': return {14,17,16,23,17,17,15}; case 'H': return {17,17,17,31,17,17,17};
    case 'I': return {14,4,4,4,4,4,14}; case 'J': return {7,2,2,2,18,18,12};
    case 'K': return {17,18,20,24,20,18,17}; case 'L': return {16,16,16,16,16,16,31};
    case 'M': return {17,27,21,21,17,17,17}; case 'N': return {17,25,21,19,17,17,17};
    case 'O': return {14,17,17,17,17,17,14}; case 'P': return {30,17,17,30,16,16,16};
    case 'Q': return {14,17,17,17,21,18,13}; case 'R': return {30,17,17,30,20,18,17};
    case 'S': return {15,16,16,14,1,1,30}; case 'T': return {31,4,4,4,4,4,4};
    case 'U': return {17,17,17,17,17,17,14}; case 'V': return {17,17,17,17,17,10,4};
    case 'W': return {17,17,17,21,21,21,10}; case 'X': return {17,17,10,4,10,17,17};
    case 'Y': return {17,17,10,4,4,4,4}; case 'Z': return {31,1,2,4,8,16,31};
    case '0': return {14,17,19,21,25,17,14}; case '1': return {4,12,4,4,4,4,14};
    case '2': return {14,17,1,2,4,8,31}; case '3': return {30,1,1,14,1,1,30};
    case '4': return {2,6,10,18,31,2,2}; case '5': return {31,16,16,30,1,1,30};
    case '6': return {14,16,16,30,17,17,14}; case '7': return {31,1,2,4,8,8,8};
    case '8': return {14,17,17,14,17,17,14}; case '9': return {14,17,17,15,1,1,14};
    case '-': return {0,0,0,31,0,0,0}; case '.': return {0,0,0,0,0,12,12};
    case ':': return {0,12,12,0,12,12,0}; case '/': return {1,2,2,4,8,8,16};
    case ' ': return {0,0,0,0,0,0,0}; default: return {31,17,5,4,4,0,4};
  }
}
}

ClientWindow::~ClientWindow() {
  if (pixels_ && width_ && height_) munmap(pixels_,static_cast<std::size_t>(width_)*height_*4);
  if (memfd_ >= 0) close(memfd_);
}

bool ClientWindow::request(const Packet& packet, Packet* reply, int descriptor,
                           std::string* error) {
  int fd=socket(AF_UNIX,SOCK_SEQPACKET|SOCK_CLOEXEC,0);
  if (fd<0) { if(error)*error=std::string("socket: ")+std::strerror(errno); return false; }
  sockaddr_un address{}; address.sun_family=AF_UNIX;
  if (socket_path_.size()>=sizeof(address.sun_path)) { if(error)*error="OFDP socket path too long"; close(fd); return false; }
  std::memcpy(address.sun_path,socket_path_.c_str(),socket_path_.size()+1);
  if (connect(fd,reinterpret_cast<sockaddr*>(&address),sizeof(address))!=0) {
    if (error) *error=std::string("connect to ofox-win: ")+std::strerror(errno);
    close(fd);
    return false;
  }
  ssize_t sent=-1;
  if (descriptor>=0) {
    char control[CMSG_SPACE(sizeof(int))]{};
    iovec iov{const_cast<Packet*>(&packet),sizeof(packet)};
    msghdr msg{}; msg.msg_iov=&iov; msg.msg_iovlen=1; msg.msg_control=control; msg.msg_controllen=sizeof(control);
    cmsghdr* cmsg=CMSG_FIRSTHDR(&msg); cmsg->cmsg_level=SOL_SOCKET; cmsg->cmsg_type=SCM_RIGHTS; cmsg->cmsg_len=CMSG_LEN(sizeof(int));
    std::memcpy(CMSG_DATA(cmsg),&descriptor,sizeof(int));
    sent=sendmsg(fd,&msg,MSG_NOSIGNAL);
  } else {
    sent=send(fd,&packet,sizeof(packet),MSG_NOSIGNAL);
  }
  if (sent!=static_cast<ssize_t>(sizeof(packet))) {
    if (error) *error=std::string("send OFDP request: ")+std::strerror(errno);
    close(fd);
    return false;
  }
  Packet local{};
  Packet* destination=reply?reply:&local;
  const auto received=recv(fd,destination,sizeof(*destination),0);
  close(fd);
  if (received!=static_cast<ssize_t>(sizeof(*destination)) || destination->magic!=protocol::kMagic || destination->version!=protocol::kVersion) {
    if (error) *error="invalid OFDP response";
    return false;
  }
  if (destination->type==static_cast<std::uint16_t>(Type::Error)) {
    if (error) *error=destination->title;
    return false;
  }
  return true;
}

bool ClientWindow::open(const std::string& app_id, const std::string& title,
                        std::uint32_t window_width, std::uint32_t window_height,
                        std::uint8_t workspace, std::string* error) {
  if (pixels_ || id_) { if(error)*error="window is already open"; return false; }
  if (window_width<320 || window_height<260 || window_width>8192 || window_height>8192 || workspace>3) {
    if (error) *error="requested window geometry is outside supported range";
    return false;
  }
  socket_path_=session_socket();
  Packet request_packet=protocol::make(Type::Open);
  request_packet.width=window_width; request_packet.height=window_height; request_packet.workspace=workspace;
  if(app_id.empty() || app_id.size()>=sizeof(request_packet.app_id) || title.empty() || title.size()>=sizeof(request_packet.title)) {
    if (error) *error="application id or window title is invalid";
    return false;
  }
  std::memcpy(request_packet.app_id,app_id.c_str(),app_id.size()+1);
  std::memcpy(request_packet.title,title.c_str(),title.size()+1);
  Packet reply{};
  if(!this->request(request_packet,&reply,-1,error)) return false;
  id_=reply.id;
  width_=window_width-36;
  height_=window_height-74;
  const auto bytes=static_cast<std::size_t>(width_)*height_*sizeof(std::uint32_t);
  memfd_=static_cast<int>(syscall(SYS_memfd_create,"ofox-surface",MFD_CLOEXEC|MFD_ALLOW_SEALING));
  if(memfd_<0 || ftruncate(memfd_,static_cast<off_t>(bytes))!=0) {
    if (error) *error=std::string("create shared surface: ")+std::strerror(errno);
    return false;
  }
  void* map=mmap(nullptr,bytes,PROT_READ|PROT_WRITE,MAP_SHARED,memfd_,0);
  if(map==MAP_FAILED) { pixels_=nullptr; if(error)*error=std::string("map shared surface: ")+std::strerror(errno); return false; }
  pixels_=static_cast<std::uint32_t*>(map);
  clear(0xff142238);
  Packet attach=protocol::make(Type::AttachBuffer);
  attach.id=id_; attach.width=width_; attach.height=height_;
  if(!this->request(attach,&reply,memfd_,error)) return false;
  return true;
}

bool ClientWindow::present(std::string* error) {
  if(!pixels_ || !id_) { if(error)*error="window has no attached surface"; return false; }
  Packet commit=protocol::make(Type::Commit); commit.id=id_;
  return request(commit,nullptr,-1,error);
}
void ClientWindow::set_pixel(int x,int y,std::uint32_t color) {
  if(x>=0 && y>=0 && static_cast<std::uint32_t>(x)<width_ && static_cast<std::uint32_t>(y)<height_)
    pixels_[static_cast<std::size_t>(y)*width_+static_cast<std::uint32_t>(x)]=color;
}
void ClientWindow::clear(std::uint32_t color) {
  if(pixels_) std::fill(pixels_,pixels_+static_cast<std::size_t>(width_)*height_,color);
}
void ClientWindow::fill_rect(int x,int y,int width,int height,std::uint32_t color) {
  if(!pixels_ || width<=0 || height<=0) return;
  const int x0=std::max(0,x), y0=std::max(0,y);
  const int x1=std::min(static_cast<int>(this->width_),x+width), y1=std::min(static_cast<int>(this->height_),y+height);
  for(int yy=y0;yy<y1;++yy) std::fill(pixels_+static_cast<std::size_t>(yy)*this->width_+x0,
    pixels_+static_cast<std::size_t>(yy)*this->width_+x1,color);
}
void ClientWindow::rounded_rect(int x,int y,int width,int height,int radius,std::uint32_t color) {
  if(width<=0 || height<=0) return;
  radius=std::clamp(radius,0,std::min(width,height)/2);
  for(int yy=0;yy<height;++yy) for(int xx=0;xx<width;++xx) {
    const int cx=xx<radius?radius:(xx>=width-radius?width-radius-1:xx);
    const int cy=yy<radius?radius:(yy>=height-radius?height-radius-1:yy);
    if((xx<radius||xx>=width-radius)&&(yy<radius||yy>=height-radius)) {
      const int dx=xx-cx,dy=yy-cy; if(dx*dx+dy*dy>radius*radius) continue;
    }
    set_pixel(x+xx,y+yy,color);
  }
}
void ClientWindow::line(int x1,int y1,int x2,int y2,std::uint32_t color) {
  int dx=std::abs(x2-x1), sx=x1<x2?1:-1, dy=-std::abs(y2-y1), sy=y1<y2?1:-1, err=dx+dy;
  for(;;) { set_pixel(x1,y1,color); if(x1==x2&&y1==y2) break; int e2=2*err; if(e2>=dy){err+=dy;x1+=sx;} if(e2<=dx){err+=dx;y1+=sy;} }
}
void ClientWindow::text(int x,int y,const std::string& value,std::uint32_t color,int scale) {
  if(!pixels_ || scale<1 || scale>6) return;
  int cursor=x;
  for(char c:value) {
    const auto rows=glyph(c);
    for(int yy=0;yy<7;++yy) for(int xx=0;xx<5;++xx)
      if(rows[yy]&(1u<<(4-xx))) fill_rect(cursor+xx*scale,y+yy*scale,scale,scale,color);
    cursor+=6*scale; if(cursor>static_cast<int>(width_)-8) break;
  }
}
bool ClientWindow::blit_ppm(const std::string& path, int x, int y, int max_width,
                            int max_height, bool treat_white_as_transparent) {
  if (!pixels_ || max_width <= 0 || max_height <= 0) return false;
  std::ifstream input(path, std::ios::binary);
  if (!input) return false;
  std::string magic;
  std::uint32_t source_width = 0, source_height = 0, maximum = 0;
  input >> magic >> source_width >> source_height >> maximum;
  if (!input || magic != "P6" || source_width == 0 || source_height == 0 ||
      source_width > 1024 || source_height > 1024 || maximum != 255) return false;
  char separator = 0;
  input.get(separator);
  if (separator != '\n' && separator != '\r' && separator != ' ' && separator != '\t') return false;
  const std::uint64_t total = static_cast<std::uint64_t>(source_width) * source_height * 3u;
  if (total > 3u * 1024u * 1024u) return false;
  std::vector<std::uint8_t> rgb(static_cast<std::size_t>(total));
  input.read(reinterpret_cast<char*>(rgb.data()), static_cast<std::streamsize>(rgb.size()));
  if (input.gcount() != static_cast<std::streamsize>(rgb.size())) return false;
  const double scale = std::min(static_cast<double>(max_width) / source_width,
                                static_cast<double>(max_height) / source_height);
  const int destination_width = std::max(1, static_cast<int>(source_width * scale));
  const int destination_height = std::max(1, static_cast<int>(source_height * scale));
  for (int dy = 0; dy < destination_height; ++dy) {
    const auto sy = std::min(source_height - 1,
      static_cast<std::uint32_t>(static_cast<double>(dy) / scale));
    for (int dx = 0; dx < destination_width; ++dx) {
      const auto sx = std::min(source_width - 1,
        static_cast<std::uint32_t>(static_cast<double>(dx) / scale));
      const auto offset = (static_cast<std::size_t>(sy) * source_width + sx) * 3u;
      const auto red = rgb[offset], green = rgb[offset + 1], blue = rgb[offset + 2];
      if (treat_white_as_transparent && red > 247 && green > 247 && blue > 247) continue;
      set_pixel(x + dx, y + dy, 0xff000000u |
        (static_cast<std::uint32_t>(red) << 16) |
        (static_cast<std::uint32_t>(green) << 8) | blue);
    }
  }
  return true;
}

}
