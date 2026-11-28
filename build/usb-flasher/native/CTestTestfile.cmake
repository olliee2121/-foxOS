# CMake generated Testfile for 
# Source directory: /mnt/data/olfoxos-next-update/apps/usb-flasher/native
# Build directory: /mnt/data/olfoxos-next-update/build/usb-flasher/native
# 
# This file includes the relevant testing commands required for 
# testing this directory and lists subdirectories to be tested as well.
add_test([=[ofx-flash-self-test]=] "/mnt/data/olfoxos-next-update/build/usb-flasher/native/ofx-flash" "--self-test")
set_tests_properties([=[ofx-flash-self-test]=] PROPERTIES  _BACKTRACE_TRIPLES "/mnt/data/olfoxos-next-update/apps/usb-flasher/native/CMakeLists.txt;10;add_test;/mnt/data/olfoxos-next-update/apps/usb-flasher/native/CMakeLists.txt;0;")
add_test([=[rejects-non-block-device]=] "bash" "/mnt/data/olfoxos-next-update/apps/usb-flasher/native/test-reject-char-device.sh" "/mnt/data/olfoxos-next-update/build/usb-flasher/native/ofx-flash" "/mnt/data/olfoxos-next-update/apps/usb-flasher/native/test-image.img")
set_tests_properties([=[rejects-non-block-device]=] PROPERTIES  _BACKTRACE_TRIPLES "/mnt/data/olfoxos-next-update/apps/usb-flasher/native/CMakeLists.txt;11;add_test;/mnt/data/olfoxos-next-update/apps/usb-flasher/native/CMakeLists.txt;0;")
