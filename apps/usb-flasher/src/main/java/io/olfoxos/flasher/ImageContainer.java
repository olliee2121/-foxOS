package io.olfoxos.flasher;

import java.io.BufferedInputStream;
import java.io.BufferedOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.FilterInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.AtomicMoveNotSupportedException;
import java.nio.file.Files;
import java.nio.file.FileStore;
import java.nio.file.Path;
import java.nio.file.StandardCopyOption;
import java.security.DigestInputStream;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.HexFormat;
import java.util.zip.Deflater;
import java.util.zip.DeflaterOutputStream;
import java.util.zip.InflaterInputStream;

/** Streaming OFXIMG v1 container. No third-party libraries are required. */
public final class ImageContainer {
    private static final byte[] MAGIC = "OFOXIMG1".getBytes(StandardCharsets.US_ASCII);
    private static final int VERSION = 1;
    private static final int FIXED_HEADER = 8 + 4 + 4 + 8 + 8 + 32;
    private static final int MAX_METADATA = 64 * 1024;
    private static final int BUFFER_SIZE = 1024 * 1024;

    private ImageContainer() { }

    public record Info(long rawSize, long compressedSize, String sha256, String metadata) { }

    public static Info inspect(Path container) throws IOException {
        try (DataInputStream in = new DataInputStream(new BufferedInputStream(Files.newInputStream(container)))) {
            Header h = readHeader(in, Files.size(container));
            return new Info(h.rawSize, h.compressedSize, HexFormat.of().formatHex(h.digest), h.metadata);
        }
    }

    public static void pack(Path raw, Path target, String label) throws IOException {
        Path source = raw.toAbsolutePath().normalize();
        Path output = target.toAbsolutePath().normalize();
        if (!Files.isRegularFile(source) || Files.size(source) <= 0) {
            throw new IOException("Input must be a non-empty regular image file.");
        }
        if (source.equals(output)) throw new IOException("Input and output paths must differ.");
        Files.createDirectories(output.getParent());
        Path compressed = Files.createTempFile(output.getParent(), ".ofximg-compressed-", ".tmp");
        Path partial = output.resolveSibling(output.getFileName() + ".part");
        try {
            MessageDigest digest = sha256();
            try (InputStream in = new DigestInputStream(new BufferedInputStream(Files.newInputStream(source)), digest)) {
                in.transferTo(OutputStream.nullOutputStream());
            }
            byte[] sum = digest.digest();
            try (InputStream in = new BufferedInputStream(Files.newInputStream(source));
                 OutputStream file = new BufferedOutputStream(Files.newOutputStream(compressed));
                 DeflaterOutputStream deflated = new DeflaterOutputStream(file, new Deflater(9, false), BUFFER_SIZE)) {
                in.transferTo(deflated);
            }
            long compressedSize = Files.size(compressed);
            String metadata = "format=OFXIMG\nlabel=" + safeLabel(label) + "\ncompression=zlib-deflate\n";
            byte[] meta = metadata.getBytes(StandardCharsets.UTF_8);
            if (meta.length > MAX_METADATA) throw new IOException("Metadata is too large.");
            try (DataOutputStream out = new DataOutputStream(new BufferedOutputStream(Files.newOutputStream(partial)));
                 InputStream in = new BufferedInputStream(Files.newInputStream(compressed))) {
                out.write(MAGIC);
                out.writeInt(VERSION);
                out.writeInt(meta.length);
                out.writeLong(Files.size(source));
                out.writeLong(compressedSize);
                out.write(sum);
                out.write(meta);
                in.transferTo(out);
            }
            moveReplace(partial, output);
        } finally {
            Files.deleteIfExists(compressed);
            Files.deleteIfExists(partial);
        }
    }

    public static void unpack(Path container, Path target) throws IOException {
        Path source = container.toAbsolutePath().normalize();
        Path output = target.toAbsolutePath().normalize();
        if (source.equals(output)) throw new IOException("Input and output paths must differ.");
        Files.createDirectories(output.getParent());
        Path partial = output.resolveSibling(output.getFileName() + ".part");
        try {
            long fileSize = Files.size(source);
            try (DataInputStream in = new DataInputStream(new BufferedInputStream(Files.newInputStream(source)))) {
                Header h = readHeader(in, fileSize);
                FileStore destinationStore = Files.getFileStore(output.getParent());
                if (h.rawSize > destinationStore.getUsableSpace()) {
                    throw new IOException("Not enough free space to safely unpack this image.");
                }
                MessageDigest digest = sha256();
                CountingInputStream count = new CountingInputStream(new InflaterInputStream(new LimitedInputStream(in, h.compressedSize)));
                try (OutputStream out = new BufferedOutputStream(Files.newOutputStream(partial))) {
                    byte[] buffer = new byte[BUFFER_SIZE];
                    long total = 0;
                    for (int n; (n = count.read(buffer)) != -1;) {
                        total += n;
                        if (total > h.rawSize) throw new IOException("Container expands beyond declared image size.");
                        digest.update(buffer, 0, n);
                        out.write(buffer, 0, n);
                    }
                    if (total != h.rawSize) throw new IOException("Uncompressed image size does not match the header.");
                }
                if (!MessageDigest.isEqual(digest.digest(), h.digest)) {
                    throw new IOException("Image checksum mismatch. The container may be damaged or modified.");
                }
            }
            moveReplace(partial, output);
        } finally {
            Files.deleteIfExists(partial);
        }
    }

    public static Path createDemo(Path destination) throws IOException {
        Path target = destination.toAbsolutePath().normalize();
        Files.createDirectories(target.getParent());
        Path raw = Files.createTempFile(target.getParent(), ".ofximg-demo-", ".img");
        try {
            byte[] sector = new byte[2 * 1024 * 1024];
            byte[] banner = "OFOX USB FLASH TEST ONLY - NOT AN OPERATING SYSTEM".getBytes(StandardCharsets.US_ASCII);
            System.arraycopy(banner, 0, sector, 0, banner.length);
            sector[510] = 0x55;
            sector[511] = (byte) 0xAA;
            Files.write(raw, sector);
            pack(raw, target, "NON-BOOTABLE-USB-FLASH-TEST-FIXTURE");
            return target;
        } finally {
            Files.deleteIfExists(raw);
        }
    }

    private static Header readHeader(DataInputStream in, long actualFileSize) throws IOException {
        byte[] magic = in.readNBytes(MAGIC.length);
        if (!MessageDigest.isEqual(magic, MAGIC)) throw new IOException("Not an OFXIMG container.");
        int version = in.readInt();
        if (version != VERSION) throw new IOException("Unsupported OFXIMG version: " + version);
        int metaLength = in.readInt();
        long rawSize = in.readLong();
        long compressedSize = in.readLong();
        byte[] digest = in.readNBytes(32);
        if (metaLength < 0 || metaLength > MAX_METADATA || rawSize <= 0 || compressedSize <= 0 || digest.length != 32) {
            throw new IOException("Invalid OFXIMG header values.");
        }
        long expected;
        try {
            expected = Math.addExact(Math.addExact(FIXED_HEADER, metaLength), compressedSize);
        } catch (ArithmeticException ex) {
            throw new IOException("OFXIMG length overflow.", ex);
        }
        if (expected != actualFileSize) throw new IOException("Container length does not match its header.");
        byte[] meta = in.readNBytes(metaLength);
        if (meta.length != metaLength) throw new IOException("Truncated OFXIMG metadata.");
        String metadata = new String(meta, StandardCharsets.UTF_8);
        if (!metadata.startsWith("format=OFXIMG\n")) throw new IOException("Unrecognized OFXIMG metadata.");
        return new Header(rawSize, compressedSize, digest, metadata);
    }

    private static String safeLabel(String label) {
        String cleaned = label == null ? "unnamed" : label.replaceAll("[^A-Za-z0-9._ -]", "_").trim();
        return cleaned.isEmpty() ? "unnamed" : cleaned.substring(0, Math.min(96, cleaned.length()));
    }

    private static MessageDigest sha256() {
        try { return MessageDigest.getInstance("SHA-256"); }
        catch (NoSuchAlgorithmException impossible) { throw new IllegalStateException(impossible); }
    }

    private static void moveReplace(Path source, Path target) throws IOException {
        try { Files.move(source, target, StandardCopyOption.REPLACE_EXISTING, StandardCopyOption.ATOMIC_MOVE); }
        catch (AtomicMoveNotSupportedException ex) { Files.move(source, target, StandardCopyOption.REPLACE_EXISTING); }
    }

    private record Header(long rawSize, long compressedSize, byte[] digest, String metadata) { }

    private static final class LimitedInputStream extends FilterInputStream {
        private long remaining;
        LimitedInputStream(InputStream in, long limit) { super(in); remaining = limit; }
        @Override public int read() throws IOException {
            if (remaining <= 0) return -1;
            int value = super.read();
            if (value >= 0) remaining--;
            return value;
        }
        @Override public int read(byte[] b, int off, int len) throws IOException {
            if (remaining <= 0) return -1;
            int n = super.read(b, off, (int) Math.min(len, remaining));
            if (n > 0) remaining -= n;
            return n;
        }
    }

    private static final class CountingInputStream extends FilterInputStream {
        CountingInputStream(InputStream in) { super(in); }
    }
}
