#include "ofox/render.hpp"
#include <algorithm>
#include <array>
#include <cctype>
#include <string>

namespace ofox {
namespace {
constexpr std::uint32_t rgb(unsigned r, unsigned g, unsigned b) {
  return (r << 16) | (g << 8) | b;
}
void pixel(std::uint32_t* p, std::uint32_t w, std::uint32_t h,
           std::uint32_t pitch, int x, int y, std::uint32_t c) {
  if (x >= 0 && y >= 0 && static_cast<unsigned>(x) < w && static_cast<unsigned>(y) < h)
    p[static_cast<std::size_t>(y) * pitch + static_cast<unsigned>(x)] = c;
}
void rect(std::uint32_t* p, std::uint32_t w, std::uint32_t h,
          std::uint32_t pitch, int x, int y, int rw, int rh, std::uint32_t c) {
  const int x0 = std::max(0, x), y0 = std::max(0, y);
  const int x1 = std::min(static_cast<int>(w), x + rw), y1 = std::min(static_cast<int>(h), y + rh);
  for (int yy = y0; yy < y1; ++yy)
    std::fill(p + static_cast<std::size_t>(yy) * pitch + x0,
              p + static_cast<std::size_t>(yy) * pitch + x1, c);
}
void round_rect(std::uint32_t* p, std::uint32_t w, std::uint32_t h,
                std::uint32_t pitch, int x, int y, int rw, int rh, int r,
                std::uint32_t c) {
  if (rw <= 0 || rh <= 0) return;
  r = std::clamp(r, 0, std::min(rw, rh) / 2);
  for (int yy = 0; yy < rh; ++yy) {
    const int cy = yy < r ? r : (yy >= rh-r ? rh-r-1 : yy);
    for (int xx = 0; xx < rw; ++xx) {
      const int cx = xx < r ? r : (xx >= rw-r ? rw-r-1 : xx);
      if ((xx < r || xx >= rw-r) && (yy < r || yy >= rh-r)) {
        const int dx = xx - cx, dy = yy - cy;
        if (dx*dx + dy*dy > r*r) continue;
      }
      pixel(p, w, h, pitch, x + xx, y + yy, c);
    }
  }
}
std::array<std::uint8_t,7> glyph(char in) {
  const char c = static_cast<char>(std::toupper(static_cast<unsigned char>(in)));
  switch (c) {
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
void text(std::uint32_t* p, std::uint32_t w, std::uint32_t h,
          std::uint32_t pitch, int x, int y, const std::string& s,
          std::uint32_t color, int scale = 2) {
  int cursor = x;
  for (char c : s) {
    auto rows = glyph(c);
    for (int yy=0; yy<7; ++yy)
      for (int xx=0; xx<5; ++xx)
        if (rows[yy] & (1u << (4-xx)))
          rect(p,w,h,pitch,cursor+xx*scale,y+yy*scale,scale,scale,color);
    cursor += 6*scale;
    if (cursor > static_cast<int>(w)-12) break;
  }
}
void blit_rounded(std::uint32_t* dst, std::uint32_t dw, std::uint32_t dh,
                  std::uint32_t dp, int dx, int dy, int out_w, int out_h,
                  int radius, const std::uint32_t* src, std::uint32_t sw,
                  std::uint32_t sh) {
  if (!src || sw == 0 || sh == 0 || out_w <= 0 || out_h <= 0) return;
  radius = std::clamp(radius, 0, std::min(out_w, out_h) / 2);
  for (int y = 0; y < out_h; ++y) {
    const int cy = y < radius ? radius : (y >= out_h-radius ? out_h-radius-1 : y);
    const auto sy = std::min(sh-1, static_cast<std::uint32_t>((static_cast<std::uint64_t>(y) * sh) / static_cast<unsigned>(out_h)));
    for (int x = 0; x < out_w; ++x) {
      const int cx = x < radius ? radius : (x >= out_w-radius ? out_w-radius-1 : x);
      if ((x < radius || x >= out_w-radius) && (y < radius || y >= out_h-radius)) {
        const int ax=x-cx, ay=y-cy; if (ax*ax+ay*ay > radius*radius) continue;
      }
      const auto sx = std::min(sw-1, static_cast<std::uint32_t>((static_cast<std::uint64_t>(x) * sw) / static_cast<unsigned>(out_w)));
      pixel(dst,dw,dh,dp,dx+x,dy+y,src[static_cast<std::size_t>(sy)*sw+sx]);
    }
  }
}

void icon(std::uint32_t* p, std::uint32_t w, std::uint32_t h,
          std::uint32_t pitch, int x, int y, int size, std::uint32_t accent) {
  round_rect(p,w,h,pitch,x,y,size,size,static_cast<int>(size*0.25),rgb(27,39,58));
  round_rect(p,w,h,pitch,x+size/6,y+size/6,size*2/3,size*2/3,static_cast<int>(size*0.22),accent);
  rect(p,w,h,pitch,x+size/2,y+size/6,size/6,size/3,rgb(27,39,58));
  rect(p,w,h,pitch,x+size*2/3,y+size/2,size/6,size/3,rgb(27,39,58));
}
}

void render_desktop(std::uint32_t* p, std::uint32_t width,
                    std::uint32_t height, std::uint32_t pitch,
                    const ManagerState& state) {
  if (!p || width < 320 || height < 240 || pitch < width) return;
  rect(p,width,height,pitch,0,0,static_cast<int>(width),static_cast<int>(height),rgb(9,17,30));
  for (unsigned y=0; y<height; ++y) {
    const unsigned mix = (y * 14u) / std::max(1u,height);
    const auto c = rgb(10+mix/3,20+mix/2,36+mix);
    rect(p,width,height,pitch,0,static_cast<int>(y),static_cast<int>(width),1,c);
  }
  round_rect(p,width,height,pitch,18,14,static_cast<int>(width)-36,44,14,rgb(22,34,52));
  icon(p,width,height,pitch,32,22,28,rgb(20,103,236));
  text(p,width,height,pitch,70,29,"OLFOXOS",rgb(233,241,252),2);
  text(p,width,height,pitch,static_cast<int>(width)-160,29,"WORKSPACE",rgb(139,160,184),1);

  std::vector<Window> visible;
  for (const auto& window : state.windows)
    if (window.workspace == state.workspace) visible.push_back(window);
  for (const auto& win : visible) {
    const auto shadow = rgb(5,9,17);
    round_rect(p,width,height,pitch,win.x+5,win.y+7,static_cast<int>(win.width),static_cast<int>(win.height),win.corner_radius,shadow);
    round_rect(p,width,height,pitch,win.x,win.y,static_cast<int>(win.width),static_cast<int>(win.height),win.corner_radius,
               win.focused ? rgb(32,48,70) : rgb(25,37,56));
    round_rect(p,width,height,pitch,win.x+2,win.y+2,static_cast<int>(win.width)-4,36,13,
               win.focused ? rgb(36,57,84) : rgb(31,43,61));
    icon(p,width,height,pitch,win.x+12,win.y+8,22,win.focused ? rgb(27,133,244) : rgb(93,111,137));
    text(p,width,height,pitch,win.x+44,win.y+15,win.title,
         win.focused ? rgb(246,249,255) : rgb(184,198,217),1);
    const int close_x = win.x + static_cast<int>(win.width) - 25;
    round_rect(p,width,height,pitch,close_x,win.y+9,16,16,8,rgb(88,53,66));
    rect(p,width,height,pitch,close_x+5,win.y+16,6,1,rgb(255,215,220));
    // Native windows always receive rounded clipping and a server-owned titlebar.
    const int content_x = win.x + 18;
    const int content_y = win.y + 55;
    const int content_w = static_cast<int>(win.width) - 36;
    const int content_h = static_cast<int>(win.height) - 75;
    round_rect(p,width,height,pitch,content_x,content_y,content_w,content_h,10,rgb(20,30,46));
    if (win.surface_pixels) {
      blit_rounded(p,width,height,pitch,content_x,content_y,content_w,content_h,10,
                   win.surface_pixels,win.surface_width,win.surface_height);
    } else {
      text(p,width,height,pitch,win.x+34,win.y+77,win.app_id,rgb(117,149,184),1);
      text(p,width,height,pitch,win.x+34,win.y+103,"NATIVE OFDP SURFACE",rgb(117,149,184),1);
    }
  }
  if (visible.empty()) {
    icon(p,width,height,pitch,static_cast<int>(width/2)-18,static_cast<int>(height/2)-82,36,rgb(20,103,236));
    text(p,width,height,pitch,static_cast<int>(width/2)-94,static_cast<int>(height/2)-23,"YOUR DESKTOP IS READY",rgb(231,241,255),2);
    text(p,width,height,pitch,static_cast<int>(width/2)-84,static_cast<int>(height/2)+4,"OPEN APPS TO GET STARTED",rgb(130,152,180),1);
  }
  // Compact floating dock; it is not an application-provided surface.
  const int dock_w = 260;
  const int dock_x = (static_cast<int>(width)-dock_w)/2;
  const int dock_y = static_cast<int>(height)-66;
  round_rect(p,width,height,pitch,dock_x,dock_y,dock_w,50,18,rgb(24,38,58));
  for (int i=0;i<5;++i) {
    const int x=dock_x+14+i*48;
    round_rect(p,width,height,pitch,x,dock_y+9,32,32,10,i==static_cast<int>(state.workspace)?rgb(25,100,202):rgb(43,60,82));
    if (i<4) rect(p,width,height,pitch,x+12,dock_y+21,8,8,rgb(166,197,228));
  }
  text(p,width,height,pitch,static_cast<int>(width)-130,static_cast<int>(height)-34,
       "WS"+std::to_string(state.workspace+1),rgb(153,177,204),1);
}
} // namespace ofox
