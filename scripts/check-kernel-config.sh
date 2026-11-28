#!/usr/bin/env bash
set -euo pipefail
CONFIG="${1:-.config}"
[[ -r "$CONFIG" ]] || { echo "Cannot read kernel config: $CONFIG" >&2; exit 2; }
required=(
  CONFIG_CGROUPS CONFIG_MEMCG CONFIG_NAMESPACES CONFIG_USER_NS CONFIG_PID_NS
  CONFIG_NET_NS CONFIG_SECCOMP CONFIG_SECCOMP_FILTER CONFIG_BPF CONFIG_BPF_SYSCALL
  CONFIG_SECURITY CONFIG_SECURITY_LANDLOCK CONFIG_SECURITY_YAMA CONFIG_MODULES
  CONFIG_EFI CONFIG_EFI_STUB CONFIG_DRM CONFIG_FW_LOADER
)
optional_modules=(
  CONFIG_CGROUP_BPF CONFIG_OVERLAY_FS CONFIG_FUSE_FS CONFIG_SQUASHFS CONFIG_DM_CRYPT
  CONFIG_DM_VERITY CONFIG_ZRAM CONFIG_NVME_CORE CONFIG_BLK_DEV_NVME CONFIG_USB_STORAGE
  CONFIG_USB_UAS CONFIG_CFG80211 CONFIG_MAC80211 CONFIG_WIREGUARD CONFIG_NF_TABLES
  CONFIG_DRM_I915 CONFIG_DRM_AMDGPU CONFIG_DRM_NOUVEAU CONFIG_SND_HDA_INTEL
  CONFIG_SND_USB_AUDIO CONFIG_BTRFS_FS CONFIG_EXFAT_FS
)
missing=0
for symbol in "${required[@]}"; do
  if ! grep -Eq "^${symbol}=y$" "$CONFIG"; then
    echo "MISSING built-in requirement: $symbol"
    missing=1
  fi
done
for symbol in "${optional_modules[@]}"; do
  if ! grep -Eq "^${symbol}=(y|m)$" "$CONFIG"; then
    echo "MISSING driver/feature (module or built-in): $symbol"
    missing=1
  fi
done
recommended_drivers=(
  CONFIG_MOUSE_PS2_SYNAPTICS CONFIG_RMI4_CORE CONFIG_RMI4_SMB CONFIG_RMI4_I2C
  CONFIG_RMI4_F11 CONFIG_RMI4_F12 CONFIG_IWLWIFI CONFIG_IWLMVM CONFIG_RTL8XXXU
  CONFIG_RTW88 CONFIG_RTW89 CONFIG_ATH9K CONFIG_ATH10K CONFIG_ATH11K
  CONFIG_R8169 CONFIG_E1000E CONFIG_IGC CONFIG_USB_VIDEO_CLASS CONFIG_THUNDERBOLT
  CONFIG_TCG_TPM CONFIG_TCG_TIS
)
for symbol in "${recommended_drivers[@]}"; do
  if ! grep -Eq "^${symbol}=(y|m)$" "$CONFIG"; then
    echo "OPTIONAL hardware driver not enabled for this kernel/architecture: $symbol"
  fi
done
if ((missing)); then
  echo 'Kernel config does not meet the olfoxOS desktop baseline.' >&2
  exit 1
fi
echo 'PASS: kernel config meets the olfoxOS desktop feature baseline.'
