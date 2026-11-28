# Cross-architecture guest userspaces

`fox-compat` can use QEMU user-mode emulation to launch a guest-architecture ELF file. A dynamically linked executable needs a matching guest userspace with the correct dynamic loader and libraries.

Rootfs lookup order:

1. `OLFOX_ROOTFS_<ARCH>` environment variable (for example `OLFOX_ROOTFS_AARCH64`).
2. `$HOME/.local/share/olfoxos/compat/rootfs/<arch>`.
3. `/usr/share/olfoxos/rootfs/<arch>`.

Supported folder names currently include `aarch64`, `arm`, `x86_64` and `i386`. The directory must be a real directory, not a symlink. The launcher does not fetch, unpack or update a root filesystem. Only use a rootfs from a trusted distribution repository, keep it current and treat it as a separate userland with its own packages and security updates.

QEMU user-mode translates guest CPU instructions and system calls; it does not supply guest GPU drivers, proprietary services, kernel drivers, ABI completeness or anti-cheat compatibility. Native applications should be preferred when available. On ARM64, an installed FEX interpreter is preferred for x86/x86-64 when it is configured with a matching rootfs. Proton is selected for PE executables if a supported Steam Proton runtime is discoverable; otherwise the launcher tries Wine.
