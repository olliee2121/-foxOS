# Adaptive device surfaces

olfoxOS shares a visual language across separate device profiles:

- **Desktop:** taskbar, resizable windows, snapping, search and mouse/keyboard navigation.
- **Tablet:** larger hit targets, touch-first launcher and adaptive settings/layouts.
- **Mobile:** single-column navigation, notification surface and phone-sized controls.
- **TV:** full-screen controller-first home, focus rings and directional navigation.

The current GTK shell contains early TV and touch-related UI surfaces and first-run preferences. It does not yet include a complete mobile/TV interaction system, remote-control provider, verified phone kernel or device image.

The Galaxy A41 and Galaxy J6+ require device-specific kernel sources, device trees, vendor firmware, bootloader/recovery compatibility, display/touch, modem, audio, camera and power drivers. No flashable phone image is supplied. Do not treat generic ARM64 user-mode binaries as a phone OS port.
