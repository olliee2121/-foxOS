package io.olfoxos.vpn;

import javax.swing.BorderFactory;
import javax.swing.DefaultComboBoxModel;
import javax.swing.JButton;
import javax.swing.JComboBox;
import javax.swing.JFileChooser;
import javax.swing.JFrame;
import javax.swing.JLabel;
import javax.swing.JOptionPane;
import javax.swing.JPanel;
import javax.swing.JScrollPane;
import javax.swing.JTextArea;
import javax.swing.SwingUtilities;
import javax.swing.SwingWorker;
import javax.swing.filechooser.FileNameExtensionFilter;
import java.awt.BorderLayout;
import java.awt.Dimension;
import java.awt.FlowLayout;
import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.ExecutionException;

public final class Main {
    private Main() { }

    public static void main(String[] args) {
        SwingUtilities.invokeLater(() -> new Window().setVisible(true));
    }

    static List<Profile> parseProfiles(String output) {
        List<Profile> result = new ArrayList<>();
        for (String line : output.split("\\R")) {
            List<String> fields = splitNmcli(line);
            if (fields.size() < 2) continue;
            String name = fields.get(0).trim();
            String type = fields.get(1).trim();
            if (!name.isEmpty() && (type.equals("wireguard") || type.equals("vpn"))) {
                result.add(new Profile(name, type));
            }
        }
        return result;
    }

    static List<String> splitNmcli(String line) {
        List<String> fields = new ArrayList<>();
        StringBuilder current = new StringBuilder();
        boolean escaped = false;
        for (int i = 0; i < line.length(); i++) {
            char c = line.charAt(i);
            if (escaped) {
                current.append(c);
                escaped = false;
            } else if (c == '\\') {
                escaped = true;
            } else if (c == ':') {
                fields.add(current.toString());
                current.setLength(0);
            } else {
                current.append(c);
            }
        }
        if (escaped) current.append('\\');
        fields.add(current.toString());
        return fields;
    }

    record Profile(String name, String type) {
        @Override public String toString() { return name + "  ·  " + (type.equals("wireguard") ? "WireGuard" : "OpenVPN / VPN"); }
    }

    private record CommandResult(int exitCode, String output) { }

    private static CommandResult run(String... command) throws IOException, InterruptedException {
        Process process = new ProcessBuilder(command).redirectErrorStream(true).start();
        StringBuilder output = new StringBuilder();
        try (BufferedReader reader = new BufferedReader(new InputStreamReader(process.getInputStream(), StandardCharsets.UTF_8))) {
            for (String line; (line = reader.readLine()) != null;) output.append(line).append(System.lineSeparator());
        }
        return new CommandResult(process.waitFor(), output.toString().trim());
    }

    private static final class Window extends JFrame {
        private static final long serialVersionUID = 1L;
        private final JComboBox<Profile> profiles = new JComboBox<>();
        private final JLabel state = new JLabel("Not checked yet");
        private final JTextArea output = new JTextArea();
        private final JButton refresh = new JButton("Refresh");
        private final JButton add = new JButton("Add VPN profile…");
        private final JButton connect = new JButton("Connect");
        private final JButton disconnect = new JButton("Disconnect");
        private boolean busy;

        Window() {
            super("olfoxOS VPN Manager");
            setDefaultCloseOperation(JFrame.DISPOSE_ON_CLOSE);
            setMinimumSize(new Dimension(620, 420));
            setLocationByPlatform(true);
            output.setEditable(false);
            output.setLineWrap(true);
            output.setWrapStyleWord(true);
            JPanel root = new JPanel(new BorderLayout(8, 8));
            root.setBorder(BorderFactory.createEmptyBorder(14, 14, 14, 14));
            JPanel top = new JPanel(new BorderLayout(6, 8));
            top.add(new JLabel("VPN profiles managed by NetworkManager"), BorderLayout.NORTH);
            top.add(profiles, BorderLayout.CENTER);
            JPanel actions = new JPanel(new FlowLayout(FlowLayout.LEFT));
            actions.add(add); actions.add(refresh); actions.add(connect); actions.add(disconnect);
            top.add(actions, BorderLayout.SOUTH);
            root.add(top, BorderLayout.NORTH);
            JPanel bottom = new JPanel(new BorderLayout(4, 4));
            bottom.add(state, BorderLayout.NORTH);
            bottom.add(new JScrollPane(output), BorderLayout.CENTER);
            root.add(bottom, BorderLayout.CENTER);
            setContentPane(root);

            add.addActionListener(e -> chooseProfile());
            refresh.addActionListener(e -> refreshProfiles());
            connect.addActionListener(e -> changeConnection(true));
            disconnect.addActionListener(e -> changeConnection(false));
            profiles.addActionListener(e -> updateButtons());
            refreshProfiles();
        }

        private void chooseProfile() {
            JFileChooser chooser = new JFileChooser();
            chooser.setFileFilter(new FileNameExtensionFilter("WireGuard or OpenVPN profiles (*.conf, *.ovpn)", "conf", "ovpn"));
            if (chooser.showOpenDialog(this) != JFileChooser.APPROVE_OPTION) return;
            java.nio.file.Path file = chooser.getSelectedFile().toPath().toAbsolutePath().normalize();
            runAsync("Importing VPN profile", () -> run("ofx-vpn", "import", file.toString()), result -> {
                showResult(result);
                if (result.exitCode == 0) refreshProfiles();
            });
        }

        private void refreshProfiles() {
            setBusy(true);
            runAsync("Refreshing VPN profiles", () -> run("nmcli", "--terse", "--escape", "yes", "--fields", "NAME,TYPE,AUTOCONNECT", "connection", "show"), result -> {
                if (result.exitCode != 0) {
                    state.setText("NetworkManager is unavailable");
                    showResult(result);
                    setBusy(false);
                    return;
                }
                List<Profile> items = parseProfiles(result.output);
                profiles.setModel(new DefaultComboBoxModel<>(items.toArray(Profile[]::new)));
                state.setText(items.size() + " VPN profile(s) found. No profile secrets are displayed by this app.");
                runAsync("Checking active connections", () -> run("nmcli", "--terse", "--escape", "yes", "--fields", "NAME,TYPE", "connection", "show", "--active"), active -> {
                    if (active.exitCode == 0) {
                        List<String> activeNames = new ArrayList<>();
                        for (String line : active.output.split("\\R")) {
                            List<String> fields = splitNmcli(line);
                            if (fields.size() >= 2 && (fields.get(1).equals("vpn") || fields.get(1).equals("wireguard"))) activeNames.add(fields.get(0));
                        }
                        state.setText(state.getText() + (activeNames.isEmpty() ? " No VPN tunnel is active." : " Active: " + String.join(", ", activeNames)));
                    }
                    updateButtons();
                    setBusy(false);
                });
            });
        }

        private void changeConnection(boolean up) {
            Profile profile = (Profile) profiles.getSelectedItem();
            if (profile == null) return;
            String verb = up ? "connect" : "disconnect";
            int answer = JOptionPane.showConfirmDialog(this,
                    (up ? "Connect" : "Disconnect") + " VPN profile '" + profile.name + "'?",
                    "Confirm VPN action", JOptionPane.YES_NO_OPTION,
                    up ? JOptionPane.QUESTION_MESSAGE : JOptionPane.WARNING_MESSAGE);
            if (answer != JOptionPane.YES_OPTION) return;
            runAsync((up ? "Connecting " : "Disconnecting ") + profile.name,
                    () -> run("ofx-vpn", verb, profile.name), result -> {
                        showResult(result);
                        refreshProfiles();
                    });
        }

        private void runAsync(String title, ThrowingSupplier<CommandResult> work, java.util.function.Consumer<CommandResult> complete) {
            setBusy(true);
            state.setText(title + "…");
            new SwingWorker<CommandResult, Void>() {
                @Override protected CommandResult doInBackground() throws Exception { return work.get(); }
                @Override protected void done() {
                    try { complete.accept(get()); }
                    catch (Exception ex) { output.setText("ERROR: " + rootMessage(ex)); state.setText("Operation failed"); setBusy(false); }
                }
            }.execute();
        }

        private void showResult(CommandResult result) {
            output.setText(result.output.isBlank() ? (result.exitCode == 0 ? "Completed successfully." : "Command failed without additional output.") : result.output);
            output.setCaretPosition(0);
            if (result.exitCode != 0) state.setText("Operation failed with exit code " + result.exitCode);
        }

        private void setBusy(boolean busy) {
            this.busy = busy;
            refresh.setEnabled(!busy);
            add.setEnabled(!busy);
            updateButtons();
        }

        private void updateButtons() {
            boolean selected = !busy && profiles.getSelectedItem() != null;
            connect.setEnabled(selected);
            disconnect.setEnabled(selected);
        }

        private static String rootMessage(Throwable error) {
            Throwable current = error;
            while (current.getCause() != null) current = current.getCause();
            return current.getMessage() == null ? current.toString() : current.getMessage();
        }
    }

    @FunctionalInterface private interface ThrowingSupplier<T> { T get() throws Exception; }
}
