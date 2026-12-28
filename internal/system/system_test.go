package system

import (
	"testing"
	"time"
)

func TestParseWhoLine(t *testing.T) {
	for line, want := range map[string]UserSession{
		"mykola   pts/0        2026-12-28 10:25 02:04     4021444 (192.168.1.24)": {
			Username: "mykola", TTY: "pts/0", RemoteIP: "192.168.1.24", LoginAt: "2026-12-28 10:25", Idle: "02:04",
			ConnectionType: "ssh", Location: "Локальна / VPN мережа"},
		"mykola pts/1 2026-12-28 10:25 . 12 (8.8.8.8)": {
			Username: "mykola", TTY: "pts/1", RemoteIP: "8.8.8.8", LoginAt: "2026-12-28 10:25", Idle: "активний",
			ConnectionType: "ssh", Location: "Публічна мережа"},
		"root tty1 2026-12-28 10:25 old 12": {
			Username: "root", TTY: "tty1", LoginAt: "2026-12-28 10:25", Idle: "давно неактивний",
			ConnectionType: "local", Location: "Ця машина"},
	} {
		if got, ok := parseWhoLine(line); !ok || got != want {
			t.Errorf("%q:\n got %+v\nwant %+v", line, got, want)
		}
	}
	if _, ok := parseWhoLine("too short"); ok {
		t.Error("short line accepted")
	}
}

func TestSetPeer(t *testing.T) {
	now := time.Unix(1000, 0)
	var v VPN
	if !v.setPeer("1.2.3.4:51820 910 2048 1024\n", now) || v.LastHandshakeAgo != "1хв тому" || v.RX != "2.00 KiB" || v.Endpoint != "1.2.3.4:51820" {
		t.Errorf("peer: %+v", v)
	}
	if v.setPeer("1.2.3.4:51820 0 0 0", now) || v.LastHandshakeAgo != "ніколи" {
		t.Errorf("no handshake yet: %+v", v)
	}
	for _, raw := range []string{"", "a b", "e x 1 2"} {
		if v.setPeer(raw, now) {
			t.Errorf("accepted %q", raw)
		}
	}
}

func TestParseUnits(t *testing.T) {
	units := parseUnits("User=\nId=wg-quick@wg0.service\nActiveState=active\n\nUser=qbittorrent\nId=qbittorrent.service\nActiveState=failed")
	if units[vpnService]["ActiveState"] != "active" || units[qbitService]["User"] != "qbittorrent" || units[qbitService]["ActiveState"] != "failed" {
		t.Errorf("%v", units)
	}
}
