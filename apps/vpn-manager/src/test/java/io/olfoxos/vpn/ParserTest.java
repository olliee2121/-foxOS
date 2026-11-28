package io.olfoxos.vpn;

import java.util.List;

public final class ParserTest {
    public static void main(String[] args) {
        List<Main.Profile> profiles = Main.parseProfiles("proton\\:uk:wireguard:no\nmanual-openvpn:vpn:yes\nHome:wifi:yes");
        if (profiles.size() != 2) throw new AssertionError("Expected two VPN profiles.");
        if (!profiles.get(0).name().equals("proton:uk")) throw new AssertionError("Escaped profile name was not decoded.");
        if (!profiles.get(1).type().equals("vpn")) throw new AssertionError("OpenVPN profile type was not preserved.");
        System.out.println("PASS: VPN profile parser preserves escaped names and filters non-VPN links.");
    }
}
