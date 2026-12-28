// Package metrics collects the live numbers of the overview tab.
package metrics

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"

	"github.com/drTragger/mykola-miniapp/internal/cache"
	"github.com/drTragger/mykola-miniapp/internal/history"
	"github.com/drTragger/mykola-miniapp/internal/sysutil"
)

const (
	HistoryPath = "storage/metrics-history.db"

	refreshInterval = 5 * time.Second
	portTimeout     = 500 * time.Millisecond
)

type Service struct {
	network  *sysutil.NetworkMonitor
	snapshot *cache.Snapshot[Response]
	history  *history.Store[HistoryPoint]
}

func New(historyPath string) (*Service, error) {
	h, err := openHistory(historyPath)
	if err != nil {
		return nil, err
	}
	s := &Service{network: sysutil.NewNetworkMonitor(), history: h}
	s.snapshot = cache.New(s.collect, s.store)
	return s, nil
}

func (s *Service) Run(ctx context.Context) { s.snapshot.Run(ctx, refreshInterval) }

func (s *Service) Snapshot() Response { return s.snapshot.Get() }

// Network returns the latest network numbers, so other tabs need not measure again.
func (s *Service) Network() sysutil.Network { return s.snapshot.Get().Network }

func (s *Service) History(limit int) ([]HistoryPoint, error) { return s.history.Recent(limit) }

func (s *Service) store(r Response) {
	if err := s.history.Add(r.CollectedAt, HistoryPoint{
		CPUUsagePercent: r.Overview.CPUUsagePercent,
		CPUTempCelsius:  r.Overview.CPUTemperatureCelsius,
		RAMUsagePercent: r.Overview.RAMUsagePercent,
		RxSpeedBps:      r.Network.RxSpeedBps,
		TxSpeedBps:      r.Network.TxSpeedBps,
	}); err != nil {
		log.Printf("metrics history: %v", err)
	}
}

func (s *Service) collect() Response {
	r := Response{CollectedAt: time.Now(), Disks: collectDisks()}
	var wg sync.WaitGroup
	wg.Go(func() { r.Network = s.network.Collect() })
	wg.Go(func() { r.Services = collectServices() })
	r.Overview = collectOverview(r.Disks)
	wg.Wait()
	return r
}

func collectOverview(disks []Disk) Overview {
	o := Overview{CPUTemperatureCelsius: cpuTemperature(), CPUThrottled: cpuThrottled()}

	// Usage since the previous call.
	if usage, err := cpu.Percent(0, false); err == nil && len(usage) > 0 {
		o.CPUUsagePercent = usage[0]
	}
	if vm, err := mem.VirtualMemory(); err == nil {
		o.RAMUsedBytes, o.RAMTotalBytes, o.RAMUsagePercent = vm.Used, vm.Total, vm.UsedPercent
	}
	if uptime, err := host.Uptime(); err == nil {
		o.UptimeSeconds = uptime
	}

	for _, d := range disks {
		o.DiskUsedBytes += d.UsedBytes
		o.DiskTotalBytes += d.TotalBytes
	}
	if o.DiskTotalBytes > 0 {
		o.DiskUsagePercent = float64(o.DiskUsedBytes) / float64(o.DiskTotalBytes) * 100
	}
	return o
}

func collectServices() Services {
	var services Services
	var wg sync.WaitGroup
	for address, up := range map[string]*bool{
		"127.0.0.1:8096": &services.Jellyfin,
		"127.0.0.1:8080": &services.QBittorrent,
		"127.0.0.1:8989": &services.Sonarr,
		"127.0.0.1:7878": &services.Radarr,
		"127.0.0.1:9696": &services.Prowlarr,
	} {
		wg.Go(func() { *up = sysutil.IsTCPPortOpen(address, portTimeout) })
	}
	wg.Wait()
	return services
}
