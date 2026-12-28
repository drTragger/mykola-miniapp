package system

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/user"
	"strconv"
	"strings"
	"time"

	"github.com/drTragger/mykola-miniapp/internal/sysutil"
)

const (
	vpnInterface = "wg0"
	vpnTable     = "vpn"
	vpnService   = "wg-quick@wg0.service"
	qbitService  = "qbittorrent.service"
	qbitUser     = "qbittorrent"

	// "endpoint handshake-unix-time rx-bytes tx-bytes", written by the root helper
	// mykola-hoststats: only root may ask WireGuard.
	wireguardStatsPath   = "/run/mykola-hoststats/wireguard"
	wireguardStatsMaxAge = 5 * time.Minute

	unknown = "н/д"
)

func (s *Service) collectVPN() VPN {
	vpn := VPN{WgIP: interfaceIP(vpnInterface)}
	vpn.Endpoint, vpn.LastHandshakeAgo, vpn.RX, vpn.TX = unknown, unknown, unknown, unknown
	handshakeOK := false
	if info, err := os.Stat(wireguardStatsPath); err == nil && time.Since(info.ModTime()) < wireguardStatsMaxAge {
		if raw, err := os.ReadFile(wireguardStatsPath); err == nil {
			handshakeOK = vpn.setPeer(string(raw), time.Now())
		}
	}

	services, _ := sysutil.RunCommand("systemctl", "show", vpnService, qbitService, "--property=Id,ActiveState,User")
	units := parseUnits(services)
	vpn.ServiceOK = units[vpnService]["ActiveState"] == "active"
	vpn.QBit.ServiceOK = units[qbitService]["ActiveState"] == "active"
	vpn.QBit.User = orUnknown(units[qbitService]["User"])

	vpn.QBit.Binding, vpn.QBit.WebUI = unknown, unknown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if p, err := s.torrents.Preferences(ctx); err == nil {
		vpn.QBit.Binding = orUnknown(p.Interface)
		vpn.QBit.WebUI = fmt.Sprintf("%s:%d", p.WebUIAddress, p.WebUIPort)
	}

	if rules, err := sysutil.RunCommand("ip", "rule"); err == nil {
		vpn.RuleOK = hasVPNRule(rules)
	}
	vpn.RouteTable = "❌ відсутній"
	if routes, err := sysutil.RunCommand("ip", "route", "show", "table", vpnTable); err == nil && routes != "" {
		vpn.RouteTable = routes
		vpn.RouteOK = strings.Contains(routes, "default dev "+vpnInterface)
	}

	vpn.OK = vpn.ServiceOK && handshakeOK && vpn.RuleOK && vpn.QBit.ServiceOK && vpn.QBit.Binding == vpnInterface
	return vpn
}

// setPeer reports whether the tunnel has ever completed a handshake.
func (v *VPN) setPeer(raw string, now time.Time) bool {
	fields := strings.Fields(raw)
	if len(fields) != 4 {
		return false
	}
	handshake, err1 := strconv.ParseInt(fields[1], 10, 64)
	rx, err2 := strconv.ParseUint(fields[2], 10, 64)
	tx, err3 := strconv.ParseUint(fields[3], 10, 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return false
	}

	v.Endpoint, v.RX, v.TX = fields[0], sysutil.HumanBytes(rx), sysutil.HumanBytes(tx)
	if handshake == 0 {
		v.LastHandshakeAgo = "ніколи"
		return false
	}
	v.LastHandshakeAgo = sysutil.HumanDuration(max(0, now.Sub(time.Unix(handshake, 0)))) + " тому"
	return true
}

// parseUnits reads "systemctl show" output: a block of Key=Value lines per unit.
func parseUnits(out string) map[string]map[string]string {
	units := map[string]map[string]string{}
	for block := range strings.SplitSeq(out, "\n\n") {
		properties := map[string]string{}
		for line := range strings.Lines(block) {
			key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
			properties[key] = value
		}
		units[properties["Id"]] = properties
	}
	return units
}

func hasVPNRule(rules string) bool {
	u, err := user.Lookup(qbitUser)
	return err == nil && strings.Contains(rules, fmt.Sprintf("uidrange %[1]s-%[1]s lookup %[2]s", u.Uid, vpnTable))
}

func interfaceIP(name string) string {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return unknown
	}
	addrs, _ := iface.Addrs()
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && ipNet.IP.To4() != nil {
			return ipNet.String()
		}
	}
	return unknown
}

func orUnknown(v string) string {
	if v == "" {
		return unknown
	}
	return v
}
