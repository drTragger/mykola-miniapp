package metrics

import (
	"time"

	"github.com/drTragger/mykola-miniapp/internal/sysutil"
)

type Response struct {
	CollectedAt time.Time       `json:"collectedAt"`
	Overview    Overview        `json:"overview"`
	Network     sysutil.Network `json:"network"`
	Services    Services        `json:"services"`
	Disks       []Disk          `json:"disks"`
}

type Overview struct {
	CPUUsagePercent       float64 `json:"cpuUsagePercent"`
	CPUTemperatureCelsius float64 `json:"cpuTemperatureCelsius"`
	CPUThrottled          bool    `json:"cpuThrottled"`
	RAMUsedBytes          uint64  `json:"ramUsedBytes"`
	RAMTotalBytes         uint64  `json:"ramTotalBytes"`
	RAMUsagePercent       float64 `json:"ramUsagePercent"`
	DiskUsedBytes         uint64  `json:"diskUsedBytes"`
	DiskTotalBytes        uint64  `json:"diskTotalBytes"`
	DiskUsagePercent      float64 `json:"diskUsagePercent"`
	UptimeSeconds         uint64  `json:"uptimeSeconds"`
}

type Disk struct {
	Name               string  `json:"name"`
	Device             string  `json:"device"`
	Mountpoint         string  `json:"mountpoint"`
	Fstype             string  `json:"fstype"`
	UsedBytes          uint64  `json:"usedBytes"`
	TotalBytes         uint64  `json:"totalBytes"`
	FreeBytes          uint64  `json:"freeBytes"`
	UsagePercent       float64 `json:"usagePercent"`
	TemperatureCelsius float64 `json:"temperatureCelsius"`
}

type Services struct {
	Jellyfin    bool `json:"jellyfin"`
	QBittorrent bool `json:"qBittorrent"`
	Sonarr      bool `json:"sonarr"`
	Radarr      bool `json:"radarr"`
	Prowlarr    bool `json:"prowlarr"`
}
