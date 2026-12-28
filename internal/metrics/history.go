package metrics

import "github.com/drTragger/mykola-miniapp/internal/history"

type HistoryPoint struct {
	history.Stamp
	CPUUsagePercent float64 `json:"cpuUsagePercent"`
	CPUTempCelsius  float64 `json:"cpuTempCelsius"`
	RAMUsagePercent float64 `json:"ramUsagePercent"`
	RxSpeedBps      float64 `json:"rxSpeedBps"`
	TxSpeedBps      float64 `json:"txSpeedBps"`
}

func openHistory(path string) (*history.Store[HistoryPoint], error) {
	return history.Open(path, "metrics_history", func(p *HistoryPoint) *history.Stamp { return &p.Stamp },
		[]history.Column[HistoryPoint]{
			{Name: "cpu_usage_percent", Type: "REAL", Field: func(p *HistoryPoint) any { return &p.CPUUsagePercent }},
			{Name: "cpu_temp_celsius", Type: "REAL", Field: func(p *HistoryPoint) any { return &p.CPUTempCelsius }},
			{Name: "ram_usage_percent", Type: "REAL", Field: func(p *HistoryPoint) any { return &p.RAMUsagePercent }},
			{Name: "rx_speed_bps", Type: "REAL", Field: func(p *HistoryPoint) any { return &p.RxSpeedBps }},
			{Name: "tx_speed_bps", Type: "REAL", Field: func(p *HistoryPoint) any { return &p.TxSpeedBps }},
		})
}
