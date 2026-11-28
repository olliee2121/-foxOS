package io.olfoxos.flasher;

import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

public final class DeviceScanner {
    private static final Pattern FIELD = Pattern.compile("([A-Z]+)=\"((?:\\\\.|[^\"])*)\"");
    private DeviceScanner() { }

    public static List<FlashDevice> scan() throws IOException, InterruptedException {
        String os = System.getProperty("os.name", "").toLowerCase(Locale.ROOT);
        if (os.contains("linux")) return linux();
        if (os.contains("windows")) return windows();
        throw new IOException("USB device discovery currently supports Linux and Windows.");
    }

    private static List<FlashDevice> linux() throws IOException, InterruptedException {
        Process p = new ProcessBuilder("lsblk", "--bytes", "--nodeps", "--paths", "--pairs", "--output",
                "NAME,SIZE,MODEL,TRAN,RM,RO,TYPE,SERIAL").redirectErrorStream(true).start();
        List<FlashDevice> found = new ArrayList<>();
        try (BufferedReader reader = new BufferedReader(new InputStreamReader(p.getInputStream(), StandardCharsets.UTF_8))) {
            for (String line; (line = reader.readLine()) != null;) {
                Map<String, String> fields = fields(line);
                if (!"disk".equals(fields.get("TYPE"))) continue;
                String transport = fields.getOrDefault("TRAN", "unknown");
                boolean removable = "1".equals(fields.get("RM")) || "usb".equalsIgnoreCase(transport);
                if (!removable) continue;
                String path = fields.get("NAME");
                if (path == null || !path.startsWith("/dev/")) continue;
                long size = parseLong(fields.get("SIZE"));
                String model = fields.getOrDefault("MODEL", "USB storage").trim();
                String serial = fields.getOrDefault("SERIAL", "").trim();
                String label = model.isEmpty() ? "USB storage" : model;
                if (!serial.isEmpty()) label += " (" + serial + ")";
                found.add(new FlashDevice(path, label, size, transport, removable, "1".equals(fields.get("RO"))));
            }
        }
        int exit = p.waitFor();
        if (exit != 0) throw new IOException("lsblk failed with exit code " + exit);
        return found;
    }

    private static List<FlashDevice> windows() throws IOException, InterruptedException {
        String script = "$ErrorActionPreference='Stop'; Get-Disk | ForEach-Object { $n=$_.Number; $f=$_.FriendlyName -replace '\\|','/'; $s=$_.SerialNumber -replace '\\|','/'; $b=$_.BusType; $z=$_.Size; $boot=$_.IsBoot; $sys=$_.IsSystem; $ro=$_.IsReadOnly; if ($b -eq 'USB') { Write-Output ($n.ToString()+'|'+$f+'|'+$s+'|'+$b+'|'+$z+'|'+$boot+'|'+$sys+'|'+$ro) } }";
        Process p = new ProcessBuilder("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
                .redirectErrorStream(true).start();
        List<FlashDevice> found = new ArrayList<>();
        try (BufferedReader reader = new BufferedReader(new InputStreamReader(p.getInputStream(), StandardCharsets.UTF_8))) {
            for (String line; (line = reader.readLine()) != null;) {
                String[] x = line.split("\\|", -1);
                if (x.length < 8) continue;
                int number = Integer.parseInt(x[0].trim());
                String id = "PhysicalDrive" + number;
                String label = x[1].trim() + (x[2].isBlank() ? "" : " (" + x[2].trim() + ")");
                found.add(new FlashDevice(id, label, parseLong(x[4]), "USB", true, Boolean.parseBoolean(x[7].trim())));
            }
        }
        int exit = p.waitFor();
        if (exit != 0) throw new IOException("Windows disk discovery failed with exit code " + exit);
        return found;
    }

    private static Map<String, String> fields(String line) {
        Map<String, String> result = new LinkedHashMap<>();
        Matcher matcher = FIELD.matcher(line);
        while (matcher.find()) result.put(matcher.group(1), matcher.group(2).replace("\\\\", "\\").replace("\\\"", "\""));
        return result;
    }

    private static long parseLong(String value) {
        try { return Long.parseLong(value == null ? "0" : value); }
        catch (NumberFormatException ignored) { return 0; }
    }
}
