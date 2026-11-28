#include "ofox/kms_backend.hpp"
#include "ofox/render.hpp"
#include <string>

#ifdef OFOX_WITH_LIBDRM
#include <cerrno>
#include <cstring>
#include <fcntl.h>
#include <sys/ioctl.h>
#include <sys/mman.h>
#include <unistd.h>
#include <xf86drm.h>
#include <xf86drmMode.h>
#include <drm_mode.h>
#endif

namespace ofox {
struct KmsBackend::Impl {
  bool active{false};
  std::uint32_t width{1280}, height{800};
#ifdef OFOX_WITH_LIBDRM
  int fd{-1};
  std::uint32_t connector_id{}, crtc_id{}, fb_id{}, handle{}, pitch{};
  std::uint64_t map_size{};
  void* map{MAP_FAILED};
  drmModeCrtc* old_crtc{};
  drmModeModeInfo mode{};
#endif
};
KmsBackend::KmsBackend() : impl_(std::make_unique<Impl>()) {}
KmsBackend::~KmsBackend() { shutdown(); }

bool KmsBackend::initialize(const std::string& device, std::string* error) {
#ifdef OFOX_WITH_LIBDRM
  impl_->fd = open(device.c_str(), O_RDWR | O_CLOEXEC);
  if (impl_->fd < 0) { if (error) *error = "cannot open DRM device " + device + ": " + std::strerror(errno); return false; }
  if (drmSetMaster(impl_->fd) != 0) { if (error) *error = "cannot acquire DRM master for active seat"; shutdown(); return false; }
  drmModeRes* resources = drmModeGetResources(impl_->fd);
  if (!resources) { if (error) *error = "DRM device has no resources"; shutdown(); return false; }
  drmModeConnector* selected = nullptr;
  for (int i=0; i<resources->count_connectors; ++i) {
    auto* c = drmModeGetConnector(impl_->fd, resources->connectors[i]);
    if (c && c->connection == DRM_MODE_CONNECTED && c->count_modes > 0) { selected = c; break; }
    if (c) drmModeFreeConnector(c);
  }
  if (!selected) { drmModeFreeResources(resources); if (error) *error = "no connected DRM connector found"; shutdown(); return false; }
  impl_->connector_id = selected->connector_id;
  impl_->mode = selected->modes[0];
  for (int i=0; i<selected->count_modes; ++i) {
    if (selected->modes[i].type & DRM_MODE_TYPE_PREFERRED) { impl_->mode = selected->modes[i]; break; }
  }
  std::uint32_t encoder_id = selected->encoder_id;
  drmModeEncoder* encoder = encoder_id ? drmModeGetEncoder(impl_->fd, encoder_id) : nullptr;
  if (!encoder && selected->count_encoders > 0) encoder = drmModeGetEncoder(impl_->fd, selected->encoders[0]);
  if (!encoder) { drmModeFreeConnector(selected); drmModeFreeResources(resources); if (error) *error = "connected connector has no usable encoder"; shutdown(); return false; }
  if (encoder->crtc_id) impl_->crtc_id = encoder->crtc_id;
  else {
    for (int i=0; i<resources->count_crtcs; ++i) {
      if (encoder->possible_crtcs & (1u << i)) { impl_->crtc_id = resources->crtcs[i]; break; }
    }
  }
  drmModeFreeEncoder(encoder);
  impl_->old_crtc = drmModeGetCrtc(impl_->fd, impl_->crtc_id);
  impl_->width = impl_->mode.hdisplay;
  impl_->height = impl_->mode.vdisplay;
  drmModeFreeConnector(selected);
  drmModeFreeResources(resources);
  if (!impl_->crtc_id) { if (error) *error = "no compatible CRTC found"; shutdown(); return false; }

  drm_mode_create_dumb create{};
  create.width = impl_->width; create.height = impl_->height; create.bpp = 32;
  if (drmIoctl(impl_->fd, DRM_IOCTL_MODE_CREATE_DUMB, &create) != 0) { if (error) *error = "DRM dumb-buffer allocation failed"; shutdown(); return false; }
  impl_->handle = create.handle; impl_->pitch = create.pitch; impl_->map_size = create.size;
  drm_mode_map_dumb map_request{};
  map_request.handle = impl_->handle;
  if (drmIoctl(impl_->fd, DRM_IOCTL_MODE_MAP_DUMB, &map_request) != 0) { if (error) *error = "DRM buffer mapping failed"; shutdown(); return false; }
  impl_->map = mmap(nullptr, impl_->map_size, PROT_READ|PROT_WRITE, MAP_SHARED, impl_->fd, static_cast<off_t>(map_request.offset));
  if (impl_->map == MAP_FAILED) { if (error) *error = "DRM mmap failed"; shutdown(); return false; }
  if (drmModeAddFB(impl_->fd, impl_->width, impl_->height, 24, 32, impl_->pitch, impl_->handle, &impl_->fb_id) != 0) {
    if (error) *error = "DRM framebuffer registration failed"; shutdown(); return false;
  }
  if (drmModeSetCrtc(impl_->fd, impl_->crtc_id, impl_->fb_id, 0, 0, &impl_->connector_id, 1, &impl_->mode) != 0) {
    if (error) *error = "DRM mode setting failed; active session may own the display"; shutdown(); return false;
  }
  impl_->active = true;
  return true;
#else
  (void)device;
  if (error) *error = "ofox-win was built without libdrm development support; rebuild with libdrm-devel to enable the KMS backend";
  return false;
#endif
}

void KmsBackend::render(const ManagerState& state) {
#ifdef OFOX_WITH_LIBDRM
  if (!impl_->active || impl_->map == MAP_FAILED) return;
  render_desktop(static_cast<std::uint32_t*>(impl_->map), impl_->width, impl_->height,
                 impl_->pitch / 4, state);
#else
  (void)state;
#endif
}
void KmsBackend::shutdown() {
#ifdef OFOX_WITH_LIBDRM
  if (impl_->fd >= 0) {
    if (impl_->old_crtc) drmModeSetCrtc(impl_->fd, impl_->old_crtc->crtc_id, impl_->old_crtc->buffer_id,
      impl_->old_crtc->x, impl_->old_crtc->y, impl_->old_crtc->mode_valid ? &impl_->connector_id : nullptr,
      impl_->old_crtc->mode_valid ? 1 : 0, impl_->old_crtc->mode_valid ? &impl_->old_crtc->mode : nullptr);
    if (impl_->old_crtc) drmModeFreeCrtc(impl_->old_crtc);
    if (impl_->fb_id) drmModeRmFB(impl_->fd, impl_->fb_id);
    if (impl_->map != MAP_FAILED) munmap(impl_->map, impl_->map_size);
    if (impl_->handle) { drm_mode_destroy_dumb d{}; d.handle = impl_->handle; drmIoctl(impl_->fd, DRM_IOCTL_MODE_DESTROY_DUMB, &d); }
    drmDropMaster(impl_->fd);
    close(impl_->fd);
  }
  impl_->fd = -1; impl_->active = false; impl_->map = MAP_FAILED; impl_->fb_id = 0; impl_->handle = 0;
#endif
}
bool KmsBackend::active() const { return impl_->active; }
std::uint32_t KmsBackend::width() const { return impl_->width; }
std::uint32_t KmsBackend::height() const { return impl_->height; }
} // namespace ofox
