package system

import (
	"net"
	"strings"

	"github.com/drTragger/mykola-miniapp/internal/sysutil"
)

func loggedInUsers() []UserSession {
	sessions := []UserSession{}
	out, err := sysutil.RunCommand("who", "-u")
	if err != nil {
		return sessions
	}
	for line := range strings.Lines(out) {
		if session, ok := parseWhoLine(line); ok {
			sessions = append(sessions, session)
		}
	}
	return sessions
}

// parseWhoLine reads "user tty date time idle pid (host)"; the host is absent for local logins.
func parseWhoLine(line string) (UserSession, bool) {
	fields := strings.Fields(line)
	if len(fields) < 6 {
		return UserSession{}, false
	}
	from := ""
	if len(fields) > 6 {
		from = strings.Trim(fields[6], "()")
	}
	session := UserSession{
		Username:       fields[0],
		TTY:            fields[1],
		LoginAt:        fields[2] + " " + fields[3],
		Idle:           normalizeIdle(fields[4]),
		RemoteIP:       normalizeRemoteIP(from),
		ConnectionType: detectConnectionType(fields[1], from),
	}
	session.Location = detectLocationLabel(session.RemoteIP, session.ConnectionType)
	return session, true
}

func detectConnectionType(tty, from string) string {
	if strings.HasPrefix(tty, "tty") {
		return "local"
	}

	if strings.HasPrefix(tty, "pts/") {
		if from != "" && from != ":0" && from != "localhost" {
			return "ssh"
		}
		return "terminal"
	}

	return "unknown"
}

func normalizeRemoteIP(from string) string {
	if ip := net.ParseIP(from); ip != nil {
		return ip.String()
	}

	return from
}

func normalizeIdle(idle string) string {
	idle = strings.TrimSpace(idle)

	switch idle {
	case "", "—":
		return "—"
	case ".":
		return "активний"
	case "old":
		return "давно неактивний"
	default:
		return idle
	}
}

func detectLocationLabel(remoteIP, connectionType string) string {
	if connectionType == "local" {
		return "Ця машина"
	}

	if remoteIP == "" || remoteIP == ":0" || remoteIP == "localhost" {
		return "Локально"
	}

	ip := net.ParseIP(remoteIP)
	if ip == nil {
		return "Віддалений хост"
	}

	if ip.IsLoopback() {
		return "Локально"
	}

	if isPrivateOrLocalIP(ip) {
		return "Локальна / VPN мережа"
	}

	return "Публічна мережа"
}

func isPrivateOrLocalIP(ip net.IP) bool {
	return ip.IsPrivate() ||
		ip.IsLoopback() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast()
}
