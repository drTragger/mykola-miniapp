package sysutil

import (
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	gnet "github.com/shirou/gopsutil/v4/net"
)

const (
	noAddress = "—"

	publicIPTTL        = 10 * time.Minute
	publicIPRetryDelay = time.Minute
)

type Network struct {
	LocalIPv4    string  `json:"localIpv4"`
	PublicIP     string  `json:"publicIp"`
	PingMs       float64 `json:"pingMs"`
	RxBytesTotal uint64  `json:"rxBytesTotal"`
	TxBytesTotal uint64  `json:"txBytesTotal"`
	RxSpeedBps   float64 `json:"rxSpeedBps"`
	TxSpeedBps   float64 `json:"txSpeedBps"`
	RxTotalHuman string  `json:"rxTotalHuman"`
	TxTotalHuman string  `json:"txTotalHuman"`
	RxSpeedHuman string  `json:"rxSpeedHuman"`
	TxSpeedHuman string  `json:"txSpeedHuman"`
}

// NetworkMonitor measures traffic between two Collect calls. Use it from one goroutine.
type NetworkMonitor struct {
	client *http.Client

	publicIP     string
	publicIPNext time.Time

	sampledAt time.Time
	rx, tx    uint64
}

func NewNetworkMonitor() *NetworkMonitor {
	return &NetworkMonitor{client: &http.Client{Timeout: 2 * time.Second}, publicIP: noAddress}
}

func (m *NetworkMonitor) Collect() Network {
	n := Network{LocalIPv4: localIPv4()}

	var wg sync.WaitGroup
	wg.Go(func() { n.PingMs = tcpPing("1.1.1.1:443") })
	wg.Go(func() { n.PublicIP = m.lookupPublicIP(time.Now()) })
	if rx, tx, err := physicalTraffic(); err == nil {
		n.RxBytesTotal, n.TxBytesTotal = rx, tx
		n.RxSpeedBps, n.TxSpeedBps = m.speed(rx, tx, time.Now())
	}
	wg.Wait()

	n.RxTotalHuman, n.TxTotalHuman = HumanBytes(n.RxBytesTotal), HumanBytes(n.TxBytesTotal)
	n.RxSpeedHuman, n.TxSpeedHuman = HumanBytes(uint64(n.RxSpeedBps))+"/s", HumanBytes(uint64(n.TxSpeedBps))+"/s"
	return n
}

func (m *NetworkMonitor) speed(rx, tx uint64, now time.Time) (rxSpeed, txSpeed float64) {
	elapsed := now.Sub(m.sampledAt).Seconds()
	// Counters start over when an interface is re-created.
	if !m.sampledAt.IsZero() && elapsed > 0 && rx >= m.rx && tx >= m.tx {
		rxSpeed, txSpeed = float64(rx-m.rx)/elapsed, float64(tx-m.tx)/elapsed
	}
	m.sampledAt, m.rx, m.tx = now, rx, tx
	return rxSpeed, txSpeed
}

// physicalTraffic sums real network cards only: VPN and container traffic
// also passes through them and would otherwise be counted twice.
func physicalTraffic() (rx, tx uint64, err error) {
	counters, err := gnet.IOCounters(true)
	if err != nil {
		return 0, 0, err
	}
	for _, c := range counters {
		if _, err := os.Stat(filepath.Join("/sys/class/net", c.Name, "device")); err != nil {
			continue
		}
		rx += c.BytesRecv
		tx += c.BytesSent
	}
	return rx, tx, nil
}

func (m *NetworkMonitor) lookupPublicIP(now time.Time) string {
	if now.Before(m.publicIPNext) {
		return m.publicIP
	}
	m.publicIPNext = now.Add(publicIPRetryDelay)

	resp, err := m.client.Get("https://api.ipify.org")
	if err != nil {
		return m.publicIP
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64))
	if ip := net.ParseIP(string(body)); err == nil && ip != nil {
		m.publicIP = ip.String()
		m.publicIPNext = now.Add(publicIPTTL)
	}
	return m.publicIP
}

func localIPv4() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return noAddress
	}
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && ipNet.IP.To4() != nil && !ipNet.IP.IsLoopback() {
			return ipNet.IP.String()
		}
	}
	return noAddress
}

func tcpPing(address string) float64 {
	start := time.Now()
	if !IsTCPPortOpen(address, 1500*time.Millisecond) {
		return 0
	}
	return float64(time.Since(start).Microseconds()) / 1000
}

func IsTCPPortOpen(address string, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}
