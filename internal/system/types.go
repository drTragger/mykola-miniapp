package system

import (
	"time"

	"github.com/drTragger/mykola-miniapp/internal/sysutil"
)

type Response struct {
	CollectedAt time.Time       `json:"collectedAt"`
	System      Host            `json:"system"`
	Network     sysutil.Network `json:"network"`
	VPN         VPN             `json:"vpn"`
	Users       []UserSession   `json:"users"`
}

type VPNSummary struct {
	VPNOk            bool   `json:"vpnOk"`
	LastHandshakeAgo string `json:"lastHandshakeAgo"`
	RouteOK          bool   `json:"routeOk"`
}

type Host struct {
	Hostname        string  `json:"hostname"`
	Platform        string  `json:"platform"`
	PlatformVersion string  `json:"platformVersion"`
	KernelVersion   string  `json:"kernelVersion"`
	Architecture    string  `json:"architecture"`
	Load1           float64 `json:"load1"`
	Load5           float64 `json:"load5"`
	Load15          float64 `json:"load15"`
	Processes       uint64  `json:"processes"`
	BootTimeUnix    uint64  `json:"bootTimeUnix"`
	LogicalCPUCount int     `json:"logicalCpuCount"`
	CPUModel        string  `json:"cpuModel"`
	CPUFrequencyMHz float64 `json:"cpuFrequencyMHz"`
}

type VPN struct {
	OK               bool           `json:"ok"`
	ServiceOK        bool           `json:"serviceOk"`
	WgIP             string         `json:"wgIp"`
	Endpoint         string         `json:"endpoint"`
	LastHandshakeAgo string         `json:"lastHandshakeAgo"`
	RX               string         `json:"rx"`
	TX               string         `json:"tx"`
	RuleOK           bool           `json:"ruleOk"`
	RouteOK          bool           `json:"routeOk"`
	RouteTable       string         `json:"routeTable"`
	QBit             QBittorrentVPN `json:"qbit"`
}

type QBittorrentVPN struct {
	ServiceOK bool   `json:"serviceOk"`
	User      string `json:"user"`
	Binding   string `json:"binding"`
	WebUI     string `json:"webui"`
}

type UserSession struct {
	Username       string `json:"username"`
	TTY            string `json:"tty"`
	RemoteIP       string `json:"remoteIp"`
	LoginAt        string `json:"loginAt"`
	Idle           string `json:"idle"`
	ConnectionType string `json:"connectionType"`
	Location       string `json:"location"`
}
