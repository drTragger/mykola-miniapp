// Package system collects the details of the system tab: host, VPN and logged in users.
package system

import (
	"context"
	"runtime"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"

	"github.com/drTragger/mykola-miniapp/internal/cache"
	"github.com/drTragger/mykola-miniapp/internal/qbittorrent"
	"github.com/drTragger/mykola-miniapp/internal/sysutil"
)

const refreshInterval = 30 * time.Second

type TorrentClient interface {
	Preferences(ctx context.Context) (qbittorrent.Preferences, error)
}

type Service struct {
	torrents TorrentClient
	network  func() sysutil.Network
	snapshot *cache.Snapshot[Response]
}

func New(torrents TorrentClient, network func() sysutil.Network) *Service {
	s := &Service{torrents: torrents, network: network}
	s.snapshot = cache.New(s.collect, nil)
	return s
}

func (s *Service) Run(ctx context.Context) { s.snapshot.Run(ctx, refreshInterval) }

func (s *Service) Snapshot() Response {
	r := s.snapshot.Get()
	r.Network = s.network() // refreshed more often than the rest
	return r
}

func (s *Service) VPNSummary() VPNSummary {
	vpn := s.snapshot.Get().VPN
	return VPNSummary{VPNOk: vpn.OK, LastHandshakeAgo: vpn.LastHandshakeAgo, RouteOK: vpn.RouteOK}
}

func (s *Service) collect() Response {
	r := Response{CollectedAt: time.Now()}
	var wg sync.WaitGroup
	wg.Go(func() { r.System = collectHost() })
	wg.Go(func() { r.VPN = s.collectVPN() })
	wg.Go(func() { r.Users = loggedInUsers() })
	wg.Wait()
	return r
}

func collectHost() Host {
	h := Host{Architecture: runtime.GOARCH}
	if info, err := host.Info(); err == nil {
		h.Hostname = info.Hostname
		h.Platform = info.Platform
		h.PlatformVersion = info.PlatformVersion
		h.KernelVersion = info.KernelVersion
		h.Processes = info.Procs
		h.BootTimeUnix = info.BootTime
	}
	if avg, err := load.Avg(); err == nil {
		h.Load1, h.Load5, h.Load15 = avg.Load1, avg.Load5, avg.Load15
	}
	if cpus, err := cpu.Info(); err == nil && len(cpus) > 0 {
		h.CPUModel, h.CPUFrequencyMHz = cpus[0].ModelName, cpus[0].Mhz
	}
	h.LogicalCPUCount, _ = cpu.Counts(true)
	return h
}
