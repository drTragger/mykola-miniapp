package ups

import "github.com/drTragger/mykola-miniapp/internal/history"

type HistoryPoint struct {
	history.Stamp
	BatteryPercent int `json:"batteryPercent"`
	CellDeltaMV    int `json:"cellDeltaMv"`
	Cell1MV        int `json:"cell1Mv"`
	Cell2MV        int `json:"cell2Mv"`
	Cell3MV        int `json:"cell3Mv"`
	Cell4MV        int `json:"cell4Mv"`
}

func openHistory(path string) (*history.Store[HistoryPoint], error) {
	return history.Open(path, "ups_history", func(p *HistoryPoint) *history.Stamp { return &p.Stamp },
		[]history.Column[HistoryPoint]{
			{Name: "battery_percent", Type: "INTEGER", Field: func(p *HistoryPoint) any { return &p.BatteryPercent }},
			{Name: "cell_delta_mv", Type: "INTEGER", Field: func(p *HistoryPoint) any { return &p.CellDeltaMV }},
			{Name: "cell1_mv", Type: "INTEGER", Field: func(p *HistoryPoint) any { return &p.Cell1MV }},
			{Name: "cell2_mv", Type: "INTEGER", Field: func(p *HistoryPoint) any { return &p.Cell2MV }},
			{Name: "cell3_mv", Type: "INTEGER", Field: func(p *HistoryPoint) any { return &p.Cell3MV }},
			{Name: "cell4_mv", Type: "INTEGER", Field: func(p *HistoryPoint) any { return &p.Cell4MV }},
		})
}
