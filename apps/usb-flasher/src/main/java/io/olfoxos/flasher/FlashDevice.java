package io.olfoxos.flasher;

public record FlashDevice(String id, String label, long bytes, String transport, boolean removable, boolean readOnly) {
    @Override public String toString() {
        double gib = bytes / 1024.0 / 1024.0 / 1024.0;
        return id + "  |  " + label + "  |  " + String.format(java.util.Locale.ROOT, "%.2f GiB", gib)
                + "  |  " + transport + (readOnly ? "  |  READ-ONLY" : "");
    }
}
