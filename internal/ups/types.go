package ups

import "time"

type Response struct {
	CollectedAt   time.Time `json:"collectedAt"`
	LastSuccessAt time.Time `json:"lastSuccessAt"`
	Data          Snapshot  `json:"data"`
	Stale         bool      `json:"stale"`
	HasData       bool      `json:"hasData"`
	Status        Status    `json:"status"`
}

type Snapshot struct {
	ModeText        string `json:"modeText"`
	PowerSourceText string `json:"powerSourceText"`
	ChargeText      string `json:"chargeText"`

	VBUSVoltageV float64 `json:"vbusVoltageV"`
	VBUSCurrentA float64 `json:"vbusCurrentA"`
	VBUSPowerW   float64 `json:"vbusPowerW"`

	BatteryVoltageV float64 `json:"batteryVoltageV"`
	BatteryCurrentA float64 `json:"batteryCurrentA"`
	BatteryPercent  int     `json:"batteryPercent"`
	RemainingMAh    int     `json:"remainingMAh"`
	FullCapacityMAh int     `json:"fullCapacityMAh"`

	Cell1MV int `json:"cell1Mv"`
	Cell2MV int `json:"cell2Mv"`
	Cell3MV int `json:"cell3Mv"`
	Cell4MV int `json:"cell4Mv"`

	CellDeltaMV   int    `json:"cellDeltaMv"`
	CellDeltaText string `json:"cellDeltaText"`

	TimeToChargeMin     int    `json:"timeToChargeMin"`
	TimeToChargeText    string `json:"timeToChargeText"`
	TimeToDischargeMin  int    `json:"timeToDischargeMin"`
	TimeToDischargeText string `json:"timeToDischargeText"`
	EtaText             string `json:"etaText"`

	CommText     string `json:"commText"`
	FirmwareText string `json:"firmwareText"`

	Cells []CellStatus `json:"cells"`
}

// Battery is the short form for the header. Percent is null when the UPS cannot be read.
type Battery struct {
	Percent *int `json:"batteryPercent"`
	Offline bool `json:"offline"`
}
