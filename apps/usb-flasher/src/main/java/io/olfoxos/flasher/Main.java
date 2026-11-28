package io.olfoxos.flasher;

import javax.swing.BorderFactory;
import javax.swing.JButton;
import javax.swing.JComboBox;
import javax.swing.JFileChooser;
import javax.swing.JFrame;
import javax.swing.JLabel;
import javax.swing.JOptionPane;
import javax.swing.JPanel;
import javax.swing.JScrollPane;
import javax.swing.JTextArea;
import javax.swing.JTextField;
import javax.swing.SwingUtilities;
import javax.swing.SwingWorker;
import javax.swing.filechooser.FileNameExtensionFilter;
import java.awt.BorderLayout;
import java.awt.Dimension;
import java.awt.FlowLayout;
import java.awt.GridLayout;
import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.net.URI;
import java.util.List;
import java.util.Locale;
import java.util.concurrent.ExecutionException;

public final class Main {
    private Main() { }

    public static void main(String[] args) throws Exception {
        if (args.length > 0) {
            cli(args);
            return;
        }
        SwingUtilities.invokeLater(() -> new FlasherWindow().setVisible(true));
    }

    private static void cli(String[] args) throws Exception {
        switch (args[0]) {
            case "--create-demo" -> {
                requireArgs(args, 2);
                Path file = ImageContainer.createDemo(Path.of(args[1]));
                ImageContainer.Info info = ImageContainer.inspect(file);
                System.out.printf("Created NON-BOOTABLE test fixture: %s%nRaw bytes: %d%nContainer bytes: %d%nSHA-256: %s%n",
                        file, info.rawSize(), Files.size(file), info.sha256());
            }
            case "--inspect" -> {
                requireArgs(args, 2);
                ImageContainer.Info info = ImageContainer.inspect(Path.of(args[1]));
                System.out.printf("OFXIMG v1%nRaw bytes: %d%nCompressed bytes: %d%nSHA-256: %s%nMetadata:%n%s",
                        info.rawSize(), info.compressedSize(), info.sha256(), info.metadata());
            }
            case "--pack" -> {
                requireArgs(args, 3);
                ImageContainer.pack(Path.of(args[1]), Path.of(args[2]), Path.of(args[1]).getFileName().toString());
            }
            case "--unpack" -> {
                requireArgs(args, 3);
                ImageContainer.unpack(Path.of(args[1]), Path.of(args[2]));
            }
            case "--verify" -> {
                requireArgs(args, 2);
                Path temp = Files.createTempFile("ofximg-verify-", ".img");
                try { ImageContainer.unpack(Path.of(args[1]), temp); System.out.println("PASS: container checksum and lengths verified."); }
                finally { Files.deleteIfExists(temp); }
            }
            default -> throw new IllegalArgumentException("Usage: [--create-demo file.ofximg | --inspect file.ofximg | --pack raw.img file.ofximg | --unpack file.ofximg raw.img | --verify file.ofximg]");
        }
    }

    private static void requireArgs(String[] args, int count) {
        if (args.length != count) throw new IllegalArgumentException("Wrong number of arguments.");
    }

    private static final class FlasherWindow extends JFrame {
        private static final long serialVersionUID = 1L;
        private final JTextField imageField = new JTextField();
        private final JComboBox<FlashDevice> deviceBox = new JComboBox<>();
        private final JTextField confirmation = new JTextField();
        private final JTextArea log = new JTextArea();
        private final JButton flash = new JButton("Flash selected USB drive");
        private final JButton refresh = new JButton("Refresh USB devices");
        private final JButton choose = new JButton("Choose image…");

        FlasherWindow() {
            super("olfoxOS USB Flasher");
            setDefaultCloseOperation(JFrame.EXIT_ON_CLOSE);
            setMinimumSize(new Dimension(780, 560));
            setLocationByPlatform(true);
            log.setEditable(false);
            log.setLineWrap(true);
            log.setWrapStyleWord(true);
            JPanel root = new JPanel(new BorderLayout(10, 10));
            root.setBorder(BorderFactory.createEmptyBorder(14, 14, 14, 14));
            JPanel form = new JPanel(new GridLayout(0, 1, 6, 6));
            form.add(new JLabel("Image file (.iso, .img, .raw or .ofximg)"));
            JPanel image = new JPanel(new BorderLayout(6, 0));
            image.add(imageField, BorderLayout.CENTER);
            image.add(choose, BorderLayout.EAST);
            form.add(image);
            form.add(new JLabel("Detected removable USB device"));
            form.add(deviceBox);
            form.add(new JLabel("Type the exact device identifier shown above to unlock flashing"));
            form.add(confirmation);
            JPanel actions = new JPanel(new FlowLayout(FlowLayout.LEFT));
            actions.add(refresh);
            actions.add(flash);
            form.add(actions);
            root.add(form, BorderLayout.NORTH);
            root.add(new JScrollPane(log), BorderLayout.CENTER);
            root.add(new JLabel("Warning: flashing erases the selected drive. System disks and mounted disks are rejected by the native helper."), BorderLayout.SOUTH);
            setContentPane(root);

            choose.addActionListener(e -> chooseImage());
            refresh.addActionListener(e -> refreshDevices());
            flash.addActionListener(e -> startFlash());
            confirmation.getDocument().addDocumentListener(new javax.swing.event.DocumentListener() {
                public void insertUpdate(javax.swing.event.DocumentEvent e) { updateFlashState(); }
                public void removeUpdate(javax.swing.event.DocumentEvent e) { updateFlashState(); }
                public void changedUpdate(javax.swing.event.DocumentEvent e) { updateFlashState(); }
            });
            deviceBox.addActionListener(e -> updateFlashState());
            append("Choose a disk image, select a removable USB device, then type its exact identifier.");
            append("OFXIMG is a compact, checksummed container. It is not itself a bootable operating system.");
            refreshDevices();
        }

        private void chooseImage() {
            JFileChooser chooser = new JFileChooser();
            chooser.setFileFilter(new FileNameExtensionFilter("Disk images (*.iso, *.img, *.raw, *.ofximg)", "iso", "img", "raw", "ofximg"));
            if (chooser.showOpenDialog(this) == JFileChooser.APPROVE_OPTION) imageField.setText(chooser.getSelectedFile().getAbsolutePath());
            updateFlashState();
        }

        private void refreshDevices() {
            refresh.setEnabled(false);
            new SwingWorker<List<FlashDevice>, Void>() {
                @Override protected List<FlashDevice> doInBackground() throws Exception { return DeviceScanner.scan(); }
                @Override protected void done() {
                    try {
                        List<FlashDevice> devices = get();
                        deviceBox.removeAllItems();
                        for (FlashDevice device : devices) deviceBox.addItem(device);
                        append("Device scan complete: " + devices.size() + " removable USB device(s) found.");
                    } catch (Exception ex) { append("Device scan failed: " + rootMessage(ex)); }
                    refresh.setEnabled(true);
                    updateFlashState();
                }
            }.execute();
        }

        private void updateFlashState() {
            FlashDevice selected = (FlashDevice) deviceBox.getSelectedItem();
            flash.setEnabled(selected != null && !selected.readOnly() && !imageField.getText().isBlank()
                    && confirmation.getText().trim().equals(selected.id()));
        }

        private void startFlash() {
            FlashDevice target = (FlashDevice) deviceBox.getSelectedItem();
            if (target == null) return;
            Path input = Path.of(imageField.getText()).toAbsolutePath().normalize();
            if (!Files.isRegularFile(input)) { warn("The selected image file does not exist."); return; }
            Path temporary = null;
            try {
                long requestedBytes;
                if (input.toString().toLowerCase(Locale.ROOT).endsWith(".ofximg")) {
                    ImageContainer.Info info = ImageContainer.inspect(input);
                    requestedBytes = info.rawSize();
                    if (!confirm("This OFXIMG contains " + info.rawSize() + " raw bytes. Verify and unpack it before flashing?")) return;
                } else {
                    requestedBytes = Files.size(input);
                }
                if (requestedBytes <= 0 || requestedBytes > target.bytes()) {
                    warn("Image size must be greater than zero and no larger than the selected USB device.");
                    return;
                }
                if (input.toString().toLowerCase(Locale.ROOT).endsWith(".ofximg")) {
                    temporary = Files.createTempFile("olfoxos-flash-", ".img");
                    ImageContainer.unpack(input, temporary);
                }
                Path raw = temporary == null ? input : temporary;
                if (!confirm("FINAL CHECK\n\nTarget: " + target.id() + "\nDevice: " + target.label() + "\nImage: " + input.getFileName()
                        + "\n\nAll existing data on this USB device will be replaced. Continue?")) {
                    if (temporary != null) Files.deleteIfExists(temporary);
                    return;
                }
                Path tempToDelete = temporary;
                flash.setEnabled(false);
                refresh.setEnabled(false);
                log.setText("");
                append("Starting elevated native flash helper. The system will request administrator authorization.");
                new SwingWorker<Integer, String>() {
                    @Override protected Integer doInBackground() throws Exception {
                        return runFlash(target, raw, this::publish);
                    }
                    @Override protected void process(List<String> chunks) { chunks.forEach(FlasherWindow.this::append); }
                    @Override protected void done() {
                        try { int result = get(); append(result == 0 ? "FLASH COMPLETE. Read-back verification passed." : "Flash helper returned exit code " + result + "."); }
                        catch (Exception ex) { append("Flash failed: " + rootMessage(ex)); }
                        finally {
                            try { if (tempToDelete != null) Files.deleteIfExists(tempToDelete); } catch (IOException ignored) { }
                            refresh.setEnabled(true);
                            refreshDevices();
                        }
                    }
                }.execute();
            } catch (Exception ex) {
                try { if (temporary != null) Files.deleteIfExists(temporary); } catch (IOException ignored) { }
                warn(rootMessage(ex));
            }
        }

        private int runFlash(FlashDevice target, Path image, java.util.function.Consumer<String> output) throws IOException, InterruptedException {
            String os = System.getProperty("os.name", "").toLowerCase(Locale.ROOT);
            ProcessBuilder builder;
            if (os.contains("linux")) {
                Path helper = locate("apps/usb-flasher/native/ofx-flash", "native/linux/ofx-flash", "native/ofx-flash", "/usr/libexec/olfoxos/ofx-flash");
                builder = new ProcessBuilder("pkexec", helper.toString(), "--device", target.id(), "--image", image.toString(), "--confirm", target.id(), "--verify");
            } else if (os.contains("windows")) {
                Path helper = locate("apps/usb-flasher/native/windows-flash.ps1", "native/windows/windows-flash.ps1", "native/windows-flash.ps1");
                String args = "-NoProfile -ExecutionPolicy Bypass -File " + winQuote(helper.toString())
                        + " -Device " + winQuote(target.id()) + " -Image " + winQuote(image.toString())
                        + " -Confirm " + winQuote(target.id()) + " -Verify";
                String ps = "$p=Start-Process -FilePath 'powershell.exe' -Verb RunAs -ArgumentList " + psLiteral(args) + " -Wait -PassThru; exit $p.ExitCode";
                builder = new ProcessBuilder("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps);
            } else throw new IOException("No native flash helper is available for this operating system.");
            builder.redirectErrorStream(true);
            Process process = builder.start();
            try (BufferedReader reader = new BufferedReader(new InputStreamReader(process.getInputStream(), StandardCharsets.UTF_8))) {
                for (String line; (line = reader.readLine()) != null;) output.accept(line);
            }
            return process.waitFor();
        }

        private static Path locate(String... candidates) throws IOException {
            Path appDirectory = Path.of(".").toAbsolutePath().normalize();
            try {
                URI location = Main.class.getProtectionDomain().getCodeSource().getLocation().toURI();
                Path codePath = Path.of(location);
                appDirectory = Files.isDirectory(codePath) ? codePath : codePath.getParent();
            } catch (Exception ignored) {
                // Fall back to the process working directory; installed Linux builds use an absolute helper path.
            }
            for (String candidate : candidates) {
                Path requested = Path.of(candidate);
                if (requested.isAbsolute() && Files.isRegularFile(requested)) return requested;
                Path fromWorkingDirectory = Path.of(candidate).toAbsolutePath().normalize();
                if (Files.isRegularFile(fromWorkingDirectory)) return fromWorkingDirectory;
                Path fromApplication = appDirectory.resolve(candidate).normalize();
                if (Files.isRegularFile(fromApplication)) return fromApplication;
            }
            throw new IOException("Native flash helper not found. Extract/run the complete flasher bundle or install the OS helper.");
        }

        private static String winQuote(String value) { return "\"" + value.replace("\"", "\\\"") + "\""; }
        private static String psLiteral(String value) { return "'" + value.replace("'", "''") + "'"; }
        private boolean confirm(String message) { return JOptionPane.showConfirmDialog(this, message, "Confirm USB write", JOptionPane.YES_NO_OPTION, JOptionPane.WARNING_MESSAGE) == JOptionPane.YES_OPTION; }
        private void warn(String message) { JOptionPane.showMessageDialog(this, message, "olfoxOS USB Flasher", JOptionPane.ERROR_MESSAGE); }
        private void append(String line) { log.append(line + System.lineSeparator()); log.setCaretPosition(log.getDocument().getLength()); }
        private static String rootMessage(Throwable e) {
            Throwable t = e;
            while ((t instanceof ExecutionException || t.getCause() != null) && t.getCause() != null) t = t.getCause();
            return t.getMessage() == null ? t.toString() : t.getMessage();
        }
    }
}
