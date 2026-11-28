package io.olfoxos.flasher;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Arrays;

public final class ImageContainerTest {
    public static void main(String[] args) throws Exception {
        Path dir = Files.createTempDirectory("ofximg-tests-");
        try {
            Path raw = dir.resolve("source.img");
            Path packed = dir.resolve("source.ofximg");
            Path unpacked = dir.resolve("unpacked.img");
            byte[] data = new byte[3 * 1024 * 1024 + 17];
            for (int i = 0; i < data.length; i++) data[i] = (byte) ((i * 31 + (i >>> 7)) & 0xff);
            Files.write(raw, data);
            ImageContainer.pack(raw, packed, "unit test image");
            ImageContainer.Info info = ImageContainer.inspect(packed);
            check(info.rawSize() == data.length, "raw size recorded");
            check(info.compressedSize() > 0, "compressed size recorded");
            ImageContainer.unpack(packed, unpacked);
            check(Arrays.equals(Files.readAllBytes(raw), Files.readAllBytes(unpacked)), "round-trip bytes");

            byte[] damaged = Files.readAllBytes(packed);
            damaged[damaged.length - 1] ^= 0x40;
            Path bad = dir.resolve("damaged.ofximg");
            Files.write(bad, damaged);
            boolean rejected = false;
            try { ImageContainer.unpack(bad, dir.resolve("bad.img")); }
            catch (IOException expected) { rejected = true; }
            check(rejected, "corrupt payload rejected");

            Path fixture = dir.resolve("demo.ofximg");
            ImageContainer.createDemo(fixture);
            check(ImageContainer.inspect(fixture).metadata().contains("NON-BOOTABLE-USB-FLASH-TEST-FIXTURE"), "demo labeled non-bootable");
            System.out.println("PASS: OFXIMG header, compression, checksum, round trip and demo fixture tests.");
        } finally {
            try (var files = Files.walk(dir)) {
                files.sorted(java.util.Comparator.reverseOrder()).forEach(path -> {
                    try { Files.deleteIfExists(path); } catch (IOException ex) { throw new RuntimeException(ex); }
                });
            }
        }
    }
    private static void check(boolean condition, String name) {
        if (!condition) throw new AssertionError("FAILED: " + name);
    }
}
