package ups

import (
	"encoding/binary"
	"fmt"
	"slices"
	"time"
)

const (
	minVBUSPresentMV   = 5000
	minChargeCurrentMA = 100

	// With external power connected, a battery current below this (discharge) means the load
	// is being fed from the battery rather than from VBUS.
	minDischargeCurrentMA = 50

	// notAvailable marks an optional register that could not be read.
	notAvailable = -1
)

type rawSnapshot struct {
	CommState   int
	ChargeState int

	VBUSVoltageMV int
	VBUSCurrentMA int
	VBUSPowerMW   int

	BatteryVoltageMV int
	BatteryCurrentMA int
	BatteryPercent   int
	RemainingMAh     int
	FullCapacityMAh  int
	RemainDisMin     int
	RemainChgMin     int

	Cell1MV int
	Cell2MV int
	Cell3MV int
	Cell4MV int

	FirmwareVersion int
}

func readUPS() (*rawSnapshot, error) {
	read, closeBus, err := openI2C()
	if err != nil {
		return nil, err
	}
	defer closeBus()
	return readSnapshot(read)
}

// readSnapshot reads the register map of the UPS HAT: little-endian words, grouped in blocks.
func readSnapshot(read registerReader) (*rawSnapshot, error) {
	var vbus [6]byte     // 0x10: voltage, current, power
	var battery [14]byte // 0x20: voltage, current, percent, capacity, minutes left, full capacity
	var cells [8]byte    // 0x30: four voltages
	for _, block := range []struct {
		reg byte
		buf []byte
	}{{0x10, vbus[:]}, {0x20, battery[:]}, {0x30, cells[:]}} {
		if err := read(block.reg, block.buf); err != nil {
			return nil, err
		}
	}
	word := func(buf []byte, i int) int { return int(binary.LittleEndian.Uint16(buf[2*i:])) }

	s := &rawSnapshot{
		CommState: notAvailable, ChargeState: notAvailable, FirmwareVersion: notAvailable,

		VBUSVoltageMV: word(vbus[:], 0), VBUSCurrentMA: word(vbus[:], 1), VBUSPowerMW: word(vbus[:], 2),

		BatteryVoltageMV: word(battery[:], 0),
		BatteryCurrentMA: int(int16(word(battery[:], 1))), // negative while discharging
		BatteryPercent:   word(battery[:], 2),
		RemainingMAh:     word(battery[:], 3),
		RemainDisMin:     word(battery[:], 4),
		RemainChgMin:     word(battery[:], 5),
		FullCapacityMAh:  word(battery[:], 6),

		Cell1MV: word(cells[:], 0), Cell2MV: word(cells[:], 1), Cell3MV: word(cells[:], 2), Cell4MV: word(cells[:], 3),
	}

	var state [2]byte // 0x02: charge state, chip state
	if read(0x02, state[:]) == nil {
		s.ChargeState, s.CommState = int(state[0]), int(state[1])
	}
	var firmware [1]byte
	if read(0x50, firmware[:]) == nil {
		s.FirmwareVersion = int(firmware[0])
	}
	return s, nil
}

func (s *rawSnapshot) response(at time.Time) Response {
	status := s.ComputeStatus()
	return Response{
		HasData:     status.Level != LevelOffline,
		Status:      status,
		CollectedAt: at,
		Data: Snapshot{
			ModeText:        s.StateText(),
			PowerSourceText: s.PowerSourceText(),
			ChargeText:      s.ChargeDetailsText(),

			VBUSVoltageV: milli(s.VBUSVoltageMV),
			VBUSCurrentA: milli(s.VBUSCurrentMA),
			VBUSPowerW:   milli(s.VBUSPowerMW),

			BatteryVoltageV: milli(s.BatteryVoltageMV),
			BatteryCurrentA: milli(s.BatteryCurrentMA),
			BatteryPercent:  s.BatteryPercent,
			RemainingMAh:    s.RemainingMAh,
			FullCapacityMAh: s.FullCapacityMAh,

			Cell1MV: s.Cell1MV,
			Cell2MV: s.Cell2MV,
			Cell3MV: s.Cell3MV,
			Cell4MV: s.Cell4MV,

			CellDeltaMV:   s.CellDeltaMV(),
			CellDeltaText: s.CellDeltaText(),

			TimeToChargeMin:     s.RemainChgMin,
			TimeToChargeText:    s.TimeToChargeText(),
			TimeToDischargeMin:  s.RemainDisMin,
			TimeToDischargeText: s.TimeToDischargeText(),
			EtaText:             s.EtaText(),

			CommText:     s.CommText(),
			FirmwareText: s.FirmwareText(),

			Cells: s.CellStatuses(),
		},
	}
}

// milli converts thousandths to units: 15142 mV to 15.142 V.
func milli(v int) float64 { return float64(v) / 1000 }

func (s *rawSnapshot) HasCommState() bool {
	return s.CommState >= 0
}

func (s *rawSnapshot) HasChargeState() bool {
	return s.ChargeState >= 0
}

func (s *rawSnapshot) HasFirmwareVersion() bool {
	return s.FirmwareVersion >= 0
}

func (s *rawSnapshot) VBUSPresent() bool {
	return s.VBUSVoltageMV >= minVBUSPresentMV || s.HasVBUSBit()
}

func (s *rawSnapshot) Charging() bool {
	if !s.VBUSPresent() {
		return false
	}

	if s.BatteryCurrentMA > minChargeCurrentMA {
		return true
	}

	// The controller keeps the "charging" bit set at full charge and while the battery is
	// actually discharging, so don't trust the bit in those cases.
	if s.FullyCharged() || s.BatteryAssist() {
		return false
	}

	return s.IsChargingBitSet()
}

// FullyCharged reports the charger's "full charge" phase while external power is present.
func (s *rawSnapshot) FullyCharged() bool {
	return s.VBUSPresent() && s.HasChargeState() && s.ChargeState&0x07 == 5
}

// BatteryAssist reports that external power is connected, yet the battery is discharging
// (the load is fed from the battery). Normal right after "full charge" (the charger tops up
// again once the voltage sags); suspicious in other charge phases.
func (s *rawSnapshot) BatteryAssist() bool {
	return s.VBUSPresent() && s.BatteryCurrentMA <= -minDischargeCurrentMA
}

func (s *rawSnapshot) Discharging() bool {
	return s.BatteryCurrentMA < 0
}

func (s *rawSnapshot) IdleCharging() bool {
	return s.VBUSPresent() && s.BatteryCurrentMA > 0 && s.BatteryCurrentMA <= minChargeCurrentMA
}

func (s *rawSnapshot) IsChargingBitSet() bool {
	if !s.HasChargeState() {
		return false
	}

	return ((s.ChargeState >> 7) & 0x01) == 1
}

func (s *rawSnapshot) IsFastCharging() bool {
	if !s.HasChargeState() {
		return false
	}

	return ((s.ChargeState >> 6) & 0x01) == 1
}

func (s *rawSnapshot) HasVBUSBit() bool {
	if !s.HasChargeState() {
		return false
	}

	return ((s.ChargeState >> 5) & 0x01) == 1
}

func (s *rawSnapshot) StateText() string {
	switch {
	case s.FullyCharged() && s.BatteryAssist():
		return "заряд завершено, живлення від батареї"
	case s.BatteryAssist():
		return "розряджається при підключеній зарядці"
	case s.Charging():
		return "заряджається"
	case s.Discharging():
		return "розряджається"
	case s.IdleCharging():
		return "підтримка заряду"
	case s.VBUSPresent():
		return "підключено до живлення"
	default:
		return "стан невідомий"
	}
}

func (s *rawSnapshot) PowerSourceText() string {
	switch {
	case s.BatteryAssist():
		return "батарея (зарядка підключена)"
	case s.VBUSPresent() && s.Charging():
		return "зовнішнє живлення + зарядка"
	case s.VBUSPresent():
		return "зовнішнє живлення"
	case s.Discharging():
		return "живлення від батареї"
	default:
		return "невідомо"
	}
}

func (s *rawSnapshot) ChargePhase() string {
	if !s.HasChargeState() {
		return "н/д"
	}

	switch s.ChargeState & 0x07 {
	case 0:
		return "очікування"
	case 1:
		return "попередній заряд"
	case 2:
		return "постійний струм"
	case 3:
		return "постійна напруга"
	case 4:
		return "очікує зарядки"
	case 5:
		return "повністю заряджено"
	case 6:
		return "таймаут зарядки"
	default:
		return "невідомо"
	}
}

func (s *rawSnapshot) ChargeDetailsText() string {
	if !s.VBUSPresent() {
		return "—"
	}

	if s.IdleCharging() {
		return "підтримка заряду"
	}

	if s.FullyCharged() {
		return "повністю заряджено"
	}

	if !s.Charging() {
		if !s.HasChargeState() {
			return "заряд не виконується (стан контролера н/д)"
		}
		return "заряд не виконується"
	}

	if !s.HasChargeState() {
		return "заряд виконується (фаза н/д)"
	}

	phase := s.ChargePhase()
	if s.IsFastCharging() {
		return phase + " (швидка)"
	}

	return phase
}

func (s *rawSnapshot) CellDeltaMV() int {
	cells := []int{s.Cell1MV, s.Cell2MV, s.Cell3MV, s.Cell4MV}
	return slices.Max(cells) - slices.Min(cells)
}

func (s *rawSnapshot) CellDeltaText() string {
	d := s.CellDeltaMV()

	switch {
	case d < 50:
		return fmt.Sprintf("%d mV (ідеально)", d)
	case d < 100:
		return fmt.Sprintf("%d mV (норма)", d)
	case d < 200:
		return fmt.Sprintf("%d mV (є розбаланс)", d)
	default:
		return fmt.Sprintf("%d mV (⚠️ проблема)", d)
	}
}

func formatMinutes(mins int) string {
	if mins <= 0 || mins >= 65535 {
		return "—"
	}

	h := mins / 60
	m := mins % 60

	if h > 0 && m > 0 {
		return fmt.Sprintf("%dг %dхв", h, m)
	}

	if h > 0 {
		return fmt.Sprintf("%dг", h)
	}

	return fmt.Sprintf("%dхв", m)
}

func (s *rawSnapshot) TimeToChargeText() string {
	if !s.VBUSPresent() || !s.Charging() {
		return "—"
	}

	return formatMinutes(s.RemainChgMin)
}

func (s *rawSnapshot) TimeToDischargeText() string {
	if !s.Discharging() {
		return "—"
	}

	return formatMinutes(s.RemainDisMin)
}

func (s *rawSnapshot) EtaText() string {
	switch {
	case s.Charging():
		text := s.TimeToChargeText()
		if text == "—" {
			return "До повного заряду: —"
		}
		return "До повного заряду: " + text

	case s.Discharging():
		text := s.TimeToDischargeText()
		if text == "—" {
			return "Час роботи: —"
		}
		return "Час роботи: " + text

	case s.IdleCharging():
		return "Підтримка заряду"

	case s.VBUSPresent():
		return "Живлення підключено"

	default:
		return "ETA недоступний"
	}
}

func (s *rawSnapshot) BQ4050OK() bool {
	if !s.HasCommState() {
		return false
	}

	return ((s.CommState >> 1) & 0x01) == 1
}

func (s *rawSnapshot) IP2368OK() bool {
	if !s.HasCommState() {
		return false
	}

	return (s.CommState & 0x01) == 1
}

func (s *rawSnapshot) CommText() string {
	if !s.HasCommState() {
		return "BQ4050: н/д, IP2368: н/д"
	}

	bq := "не активний"
	if s.BQ4050OK() {
		bq = "активний"
	}

	ip := "не активний"
	if s.IP2368OK() {
		ip = "активний"
	}

	if !s.VBUSPresent() && !s.IP2368OK() {
		ip = "вимкнений"
	}

	return fmt.Sprintf("BQ4050: %s, IP2368: %s", bq, ip)
}

func (s *rawSnapshot) FirmwareText() string {
	if !s.HasFirmwareVersion() {
		return "н/д"
	}
	return fmt.Sprintf("0x%X", s.FirmwareVersion)
}
