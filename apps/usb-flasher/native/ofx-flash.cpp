#include <algorithm>
#include <array>
#include <cerrno>
#include <cstdint>
#include <cstring>
#include <filesystem>
#include <fstream>
#include <iostream>
#include <sstream>
#include <stdexcept>
#include <climits>
#include <limits>
#include <string>
#include <sys/ioctl.h>
#include <sys/stat.h>
#include <sys/types.h>
#include <fcntl.h>
#include <linux/fs.h>
#include <unistd.h>
#include <vector>
#include <sys/wait.h>

namespace fs = std::filesystem;
namespace {
constexpr std::size_t kChunk = 1024 * 1024;

std::string trim(std::string value) {
    const auto first = value.find_first_not_of(" \t\r\n");
    if (first == std::string::npos) return {};
    const auto last = value.find_last_not_of(" \t\r\n");
    return value.substr(first, last - first + 1);
}


std::string command_output(const std::vector<std::string>& args, int& status) {
    int pipefd[2];
    if (pipe(pipefd) != 0) throw std::runtime_error("pipe() failed");
    pid_t pid = fork();
    if (pid < 0) { close(pipefd[0]); close(pipefd[1]); throw std::runtime_error("fork() failed"); }
    if (pid == 0) {
        dup2(pipefd[1], STDOUT_FILENO);
        close(pipefd[0]); close(pipefd[1]);
        std::vector<char*> argv;
        argv.reserve(args.size() + 1);
        for (const auto& a : args) argv.push_back(const_cast<char*>(a.c_str()));
        argv.push_back(nullptr);
        execvp(argv[0], argv.data());
        _exit(127);
    }
    close(pipefd[1]);
    std::string output;
    std::array<char, 4096> buf{};
    for (;;) {
        ssize_t n = read(pipefd[0], buf.data(), buf.size());
        if (n == 0) break;
        if (n < 0) { if (errno == EINTR) continue; close(pipefd[0]); throw std::runtime_error("read() from helper command failed"); }
        output.append(buf.data(), static_cast<std::size_t>(n));
        if (output.size() > 1024 * 1024) { close(pipefd[0]); throw std::runtime_error("helper command output exceeded limit"); }
    }
    close(pipefd[0]);
    int raw = 0;
    if (waitpid(pid, &raw, 0) < 0) throw std::runtime_error("waitpid() failed");
    status = WIFEXITED(raw) ? WEXITSTATUS(raw) : 128;
    return output;
}

bool device_is_in_system_stack(const std::string& disk) {
    for (const char* mount : {"/", "/boot", "/boot/efi", "/efi"}) {
        int status = 0;
        std::string source = trim(command_output({"findmnt", "-n", "-o", "SOURCE", mount}, status));
        if (status != 0 || source.empty() || source.front() != '/') continue;
        int chain_status = 0;
        const auto chain = command_output({"lsblk", "-s", "-n", "-r", "-p", "-o", "NAME", source}, chain_status);
        if (chain_status == 0) {
            std::size_t start = 0;
            while (start < chain.size()) {
                auto end = chain.find('\n', start);
                std::string line = trim(chain.substr(start, end == std::string::npos ? std::string::npos : end - start));
                if (line == disk) return true;
                if (end == std::string::npos) break;
                start = end + 1;
            }
        }
    }
    return false;
}

struct DeviceInfo { std::uint64_t size{}; std::string transport; bool removable{}; };

DeviceInfo validate_device(const std::string& input) {
    char resolved[PATH_MAX]{};
    if (!realpath(input.c_str(), resolved)) throw std::runtime_error("Cannot resolve target device: " + std::string(std::strerror(errno)));
    const std::string disk(resolved);
    if (disk.rfind("/dev/", 0) != 0) throw std::runtime_error("Target must resolve to a /dev block device.");
    struct stat st{};
    if (stat(disk.c_str(), &st) != 0 || !S_ISBLK(st.st_mode)) throw std::runtime_error("Target is not a whole block device.");

    int status = 0;
    const std::string info = trim(command_output({"lsblk", "-dn", "-r", "-o", "TRAN,RM,RO,TYPE", disk}, status));
    if (status != 0) throw std::runtime_error("lsblk could not identify the target.");
    std::string transport, removable, readonly, type;
    std::istringstream parser(info);
    parser >> transport >> removable >> readonly >> type;
    if (type != "disk") throw std::runtime_error("Select the whole USB disk, not a partition.");
    if (readonly == "1") throw std::runtime_error("Target device is read-only.");
    if (transport != "usb" && removable != "1") throw std::runtime_error("Safety check: target is not identified as USB or removable storage.");
    if (device_is_in_system_stack(disk)) throw std::runtime_error("Safety check: target contains the running system, boot or EFI storage.");

    const auto mounts = command_output({"lsblk", "-n", "-r", "-p", "-o", "MOUNTPOINTS", disk}, status);
    if (status != 0) throw std::runtime_error("Could not inspect target mount points.");
    if (!trim(mounts).empty()) throw std::runtime_error("Unmount every partition on the target USB drive before flashing.");

    int fd = open(disk.c_str(), O_RDONLY | O_CLOEXEC);
    if (fd < 0) throw std::runtime_error("Cannot open target device: " + std::string(std::strerror(errno)));
    std::uint64_t bytes = 0;
    if (ioctl(fd, BLKGETSIZE64, &bytes) != 0) { close(fd); throw std::runtime_error("Cannot read target capacity."); }
    int readonly_flag = 0;
    if (ioctl(fd, BLKROGET, &readonly_flag) == 0 && readonly_flag != 0) { close(fd); throw std::runtime_error("Target device is read-only."); }
    close(fd);
    return DeviceInfo{bytes, transport, removable == "1"};
}

void write_all(int fd, const char* data, std::size_t size) {
    std::size_t offset = 0;
    while (offset < size) {
        ssize_t n = write(fd, data + offset, size - offset);
        if (n < 0) { if (errno == EINTR) continue; throw std::runtime_error("Write failed: " + std::string(std::strerror(errno))); }
        if (n == 0) throw std::runtime_error("Write returned zero bytes.");
        offset += static_cast<std::size_t>(n);
    }
}

bool flash(const std::string& device_input, const std::string& image, const std::string& confirmation, bool verify) {
    char resolved[PATH_MAX]{};
    if (!realpath(device_input.c_str(), resolved)) throw std::runtime_error("Target path cannot be resolved.");
    const std::string device(resolved);
    if (confirmation != device_input && confirmation != device) throw std::runtime_error("Confirmation token does not match the selected device.");

    struct stat source_stat{};
    if (stat(image.c_str(), &source_stat) != 0 || !S_ISREG(source_stat.st_mode) || source_stat.st_size <= 0)
        throw std::runtime_error("Image must be a non-empty regular file.");
    const auto info = validate_device(device);
    if (geteuid() != 0) throw std::runtime_error("Run through pkexec so the system can request authorization.");
    const auto image_size = static_cast<std::uint64_t>(source_stat.st_size);
    if (image_size > info.size) throw std::runtime_error("Image is larger than the selected USB device.");

    std::cerr << "Target: " << device << " (" << info.size << " bytes)\nImage: " << image << " (" << image_size << " bytes)\n";
    std::cerr << "Writing image. Do not remove the USB drive.\n";

    int src = open(image.c_str(), O_RDONLY | O_CLOEXEC);
    if (src < 0) throw std::runtime_error("Cannot open image file.");
    int dst = open(device.c_str(), O_WRONLY | O_CLOEXEC | O_EXCL);
    if (dst < 0) { close(src); throw std::runtime_error("Cannot open target exclusively: " + std::string(std::strerror(errno))); }
    std::vector<char> buffer(kChunk);
    std::uint64_t total = 0;
    try {
        while (true) {
            ssize_t n = read(src, buffer.data(), buffer.size());
            if (n == 0) break;
            if (n < 0) { if (errno == EINTR) continue; throw std::runtime_error("Image read failed."); }
            write_all(dst, buffer.data(), static_cast<std::size_t>(n));
            total += static_cast<std::uint64_t>(n);
            unsigned pct = static_cast<unsigned>((total * 100) / image_size);
            std::cerr << "\rWriting: " << pct << "%" << std::flush;
        }
        if (total != image_size) throw std::runtime_error("Written byte count did not match image size.");
        if (fsync(dst) != 0) throw std::runtime_error("fsync failed: " + std::string(std::strerror(errno)));
        close(dst); dst = -1;
        close(src); src = -1;

        if (verify) {
            std::cerr << "\nRead-back verification...\n";
            src = open(image.c_str(), O_RDONLY | O_CLOEXEC);
            dst = open(device.c_str(), O_RDONLY | O_CLOEXEC);
            if (src < 0 || dst < 0) throw std::runtime_error("Could not reopen image or USB drive for verification.");
            std::uint64_t checked = 0;
            while (true) {
                ssize_t expected = read(src, buffer.data(), buffer.size());
                if (expected == 0) break;
                if (expected < 0) { if (errno == EINTR) continue; throw std::runtime_error("Could not read source during verification."); }
                std::vector<char> actual(static_cast<std::size_t>(expected));
                std::size_t off = 0;
                while (off < actual.size()) {
                    ssize_t got = read(dst, actual.data() + off, actual.size() - off);
                    if (got < 0) { if (errno == EINTR) continue; throw std::runtime_error("Could not read back target device."); }
                    if (got == 0) throw std::runtime_error("Target ended before verification completed.");
                    off += static_cast<std::size_t>(got);
                }
                if (!std::equal(actual.begin(), actual.end(), buffer.begin())) throw std::runtime_error("Read-back verification failed. The target does not match the source image.");
                checked += actual.size();
                std::cerr << "\rVerified: " << (checked * 100 / image_size) << "%" << std::flush;
            }
            if (checked != image_size) throw std::runtime_error("Read-back byte count mismatch.");
        }
    } catch (...) {
        if (src >= 0) close(src);
        if (dst >= 0) close(dst);
        throw;
    }
    if (src >= 0) close(src);
    if (dst >= 0) close(dst);
    std::cerr << "\nFlash and verification completed. Safely eject the device before unplugging.\n";
    return true;
}

void run_self_test() {
    char temp_name[] = "/tmp/ofx-flash-selftest-XXXXXX";
    int fd = mkstemp(temp_name);
    if (fd < 0) throw std::runtime_error("Could not create temporary self-test file.");
    const std::string expected = "olfoxOS native flash stream self-test\n";
    try {
        write_all(fd, expected.data(), expected.size());
        if (fsync(fd) != 0) throw std::runtime_error("Self-test fsync failed.");
        if (lseek(fd, 0, SEEK_SET) < 0) throw std::runtime_error("Self-test seek failed.");
        std::string actual(expected.size(), '\0');
        std::size_t offset = 0;
        while (offset < actual.size()) {
            ssize_t n = read(fd, actual.data() + offset, actual.size() - offset);
            if (n < 0) { if (errno == EINTR) continue; throw std::runtime_error("Self-test read failed."); }
            if (n == 0) throw std::runtime_error("Self-test file ended early.");
            offset += static_cast<std::size_t>(n);
        }
        if (actual != expected) throw std::runtime_error("Self-test read-back comparison failed.");
    } catch (...) {
        close(fd);
        unlink(temp_name);
        throw;
    }
    close(fd);
    unlink(temp_name);
    std::cout << "PASS: native write/fsync/read-back primitive (temporary file only; no disk device accessed).\n";
}

void usage() {
    std::cout << "ofx-flash 1.0\n"
              << "Usage: ofx-flash --device /dev/sdX --image file.img --confirm /dev/sdX [--verify]\n"
              << "       ofx-flash --self-test\n\n"
              << "Writes raw disk image data to a USB/removable whole disk. Existing data is erased.\n";
}
}

int main(int argc, char** argv) {
    try {
        if (argc == 2 && std::string(argv[1]) == "--self-test") {
            run_self_test();
            return 0;
        }
        if (argc == 2 && std::string(argv[1]) == "--version") { std::cout << "ofx-flash 1.0\n"; return 0; }
        std::string device, image, confirm;
        bool verify = false;
        for (int i = 1; i < argc; ++i) {
            const std::string arg(argv[i]);
            if (arg == "--verify") verify = true;
            else if ((arg == "--device" || arg == "--image" || arg == "--confirm") && i + 1 < argc) {
                const std::string value(argv[++i]);
                if (arg == "--device") device = value;
                else if (arg == "--image") image = value;
                else confirm = value;
            } else { usage(); return 2; }
        }
        if (device.empty() || image.empty() || confirm.empty()) { usage(); return 2; }
        flash(device, image, confirm, verify);
        return 0;
    } catch (const std::exception& ex) {
        std::cerr << "ERROR: " << ex.what() << '\n';
        return 1;
    }
}
