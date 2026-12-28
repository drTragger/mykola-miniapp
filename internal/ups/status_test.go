package ups

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func snap(f func(*rawSnapshot)) *rawSnapshot {
	// healthy: external power, charged, balanced, both chips alive
	s := &rawSnapshot{
		CommState: 0x03, ChargeState: 0x20,
		VBUSVoltageMV: 5100, VBUSCurrentMA: 300,
		BatteryVoltageMV: 16400, BatteryCurrentMA: 50, BatteryPercent: 100, FullCapacityMAh: 5000,
		Cell1MV: 4100, Cell2MV: 4090, Cell3MV: 4095, Cell4MV: 4085,
	}
	if f != nil {
		f(s)
	}
	return s
}

func TestComputeStatus(t *testing.T) {
	cases := []struct {
		name      string
		s         *rawSnapshot
		wantCode  string
		wantLevel string
		alert     string
	}{
		{"healthy", snap(nil), CodeOK, LevelOK, ""},
		{"charging", snap(func(s *rawSnapshot) { s.BatteryCurrentMA = 1500; s.BatteryPercent = 60 }), CodeCharging, LevelInfo, ""},
		{"full charge, load fed from battery (real reading)", snap(func(s *rawSnapshot) {
			s.ChargeState, s.VBUSVoltageMV, s.VBUSCurrentMA = 0xE5, 15180, 10
			s.BatteryCurrentMA, s.BatteryPercent = -355, 99
		}), CodeFullOnBattery, LevelInfo, ""},
		{"discharging on mains, not in full phase", snap(func(s *rawSnapshot) {
			s.ChargeState, s.VBUSVoltageMV, s.BatteryCurrentMA, s.BatteryPercent = 0xE3, 15100, -400, 60
		}), CodeAssistNoCharge, LevelWarning, ""},
		{"full charge idle on mains", snap(func(s *rawSnapshot) {
			s.ChargeState, s.BatteryCurrentMA, s.BatteryPercent = 0xE5, 0, 100
		}), CodeOK, LevelOK, ""},
		{"ups off, no batteries (all zero)", snap(func(s *rawSnapshot) {
			*s = rawSnapshot{CommState: 0, ChargeState: 0}
		}), CodeUPSOff, LevelOffline, ""},
		{"no battery installed, ups powered", snap(func(s *rawSnapshot) {
			s.BatteryVoltageMV, s.BatteryCurrentMA, s.BatteryPercent = 0, 0, 0
			s.Cell1MV, s.Cell2MV, s.Cell3MV, s.Cell4MV = 0, 0, 0, 0
		}), CodeNoBattery, LevelError, ""},
		{"gauge chip dead", snap(func(s *rawSnapshot) { s.CommState = 0x01 }), CodeControllerFail, LevelError, ""},
		{"on battery", snap(func(s *rawSnapshot) {
			s.VBUSVoltageMV, s.ChargeState, s.BatteryCurrentMA, s.BatteryPercent, s.RemainDisMin = 0, 0, -1200, 70, 90
		}), CodeOnBattery, LevelWarning, ""},
		{"on battery, low", snap(func(s *rawSnapshot) {
			s.VBUSVoltageMV, s.ChargeState, s.BatteryCurrentMA, s.BatteryPercent = 0, 0, -1200, 12
		}), CodeBatteryLow, LevelWarning, CodeOnBattery},
		{"on battery, critical", snap(func(s *rawSnapshot) {
			s.VBUSVoltageMV, s.ChargeState, s.BatteryCurrentMA, s.BatteryPercent = 0, 0, -1200, 5
		}), CodeBatteryCrit, LevelError, CodeOnBattery},
		{"on battery, weak cell (today's incident)", snap(func(s *rawSnapshot) {
			s.VBUSVoltageMV, s.ChargeState, s.BatteryCurrentMA, s.BatteryPercent = 0, 0, -1200, 72
			s.Cell1MV, s.Cell2MV, s.Cell3MV, s.Cell4MV = 3882, 3851, 3829, 3049
		}), CodeCellCrit, LevelError, CodeCellImbalance},
		{"imbalance on mains (cell 4 lags)", snap(func(s *rawSnapshot) {
			s.Cell1MV, s.Cell2MV, s.Cell3MV, s.Cell4MV = 4115, 4079, 4083, 3659
		}), CodeCellImbalance, LevelWarning, ""},
	}

	for _, tc := range cases {
		got := tc.s.ComputeStatus()
		if got.Code != tc.wantCode || got.Level != tc.wantLevel {
			t.Errorf("%s: got %s/%s, want %s/%s", tc.name, got.Code, got.Level, tc.wantCode, tc.wantLevel)
			continue
		}
		if tc.alert != "" {
			found := false
			for _, a := range got.Alerts {
				if a.Code == tc.alert {
					found = true
				}
			}
			if !found {
				t.Errorf("%s: missing alert %s in %+v", tc.name, tc.alert, got.Alerts)
			}
		}
	}
}

func TestCellStatuses(t *testing.T) {
	// today's pack on mains: cell 4 is 420 mV behind the others
	s := snap(func(s *rawSnapshot) { s.Cell1MV, s.Cell2MV, s.Cell3MV, s.Cell4MV = 4115, 4079, 4083, 3659 })
	cells := s.CellStatuses()
	for i := 0; i < 3; i++ {
		if cells[i].Level != LevelOK {
			t.Errorf("cell %d: want ok, got %s/%s", i+1, cells[i].Level, cells[i].Code)
		}
	}
	if cells[3].Level != LevelError || cells[3].Code != "weak" {
		t.Errorf("cell 4: want error/weak, got %s/%s", cells[3].Level, cells[3].Code)
	}

	// missing cell, overvoltage, deep discharge
	s = snap(func(s *rawSnapshot) { s.Cell1MV, s.Cell2MV, s.Cell3MV, s.Cell4MV = 0, 4310, 2900, 4100 })
	c := s.CellStatuses()
	want := []string{"missing", "overvoltage", "deep_discharge", "ok"}
	for i, w := range want {
		if c[i].Code != w {
			t.Errorf("cell %d: want %s, got %s", i+1, w, c[i].Code)
		}
	}
}

func TestClassifyReadError(t *testing.T) {
	for err, want := range map[error]string{
		syscall.EREMOTEIO: CodeOffline, syscall.ENXIO: CodeOffline,
		syscall.ETIMEDOUT: CodeTimeout, errors.New("odd"): CodeReadError,
		fs.ErrNotExist: CodeBusUnavailable, fs.ErrPermission: CodeBusUnavailable,
	} {
		if got := classifyReadError(fmt.Errorf("read register: %w", err)); got != want {
			t.Errorf("%v: got %s, want %s", err, got, want)
		}
	}
}

// Bytes captured from the real board.
func TestReadSnapshot(t *testing.T) {
	registers := map[byte][]byte{
		0x02: {227, 3}, 0x10: {38, 59, 174, 2, 176, 40},
		0x20: {255, 64, 0, 255, 100, 0, 191, 18, 255, 255, 30, 0, 136, 19},
		0x30: {64, 16, 146, 16, 214, 15, 86, 16}, 0x50: {20},
	}
	read := func(reg byte, buf []byte) error {
		if registers[reg] == nil {
			return syscall.EREMOTEIO
		}
		if len(registers[reg]) != len(buf) {
			t.Fatalf("register %#x: asked for %d bytes", reg, len(buf))
		}
		copy(buf, registers[reg])
		return nil
	}
	s, err := readSnapshot(read)
	want := rawSnapshot{
		CommState: 3, ChargeState: 227, VBUSVoltageMV: 15142, VBUSCurrentMA: 686, VBUSPowerMW: 10416,
		BatteryVoltageMV: 16639, BatteryCurrentMA: -256, BatteryPercent: 100, RemainingMAh: 4799, FullCapacityMAh: 5000,
		RemainDisMin: 65535, RemainChgMin: 30, Cell1MV: 4160, Cell2MV: 4242, Cell3MV: 4054, Cell4MV: 4182, FirmwareVersion: 20,
	}
	if err != nil || *s != want {
		t.Fatalf("got %+v %v", s, err)
	}
	if d := s.response(time.Now()).Data; d.BatteryCurrentA != -0.256 || d.CellDeltaMV != 188 {
		t.Errorf("converted: %+v", d)
	}

	delete(registers, 0x02) // optional
	if s, err := readSnapshot(read); err != nil || s.HasCommState() || s.HasChargeState() {
		t.Errorf("state registers are optional: %+v %v", s, err)
	}
	delete(registers, 0x30)
	if _, err := readSnapshot(read); err == nil {
		t.Error("cells are required")
	}
}

func TestServiceOffline(t *testing.T) {
	s, err := New(filepath.Join(t.TempDir(), "ups.db"))
	if err != nil {
		t.Fatal(err)
	}
	reading := snap(nil)
	var failure error
	s.read = func() (*rawSnapshot, error) { return reading, failure }

	if got := s.Snapshot(); got.HasData || !got.Stale {
		t.Errorf("before the first reading: %+v", got)
	}
	s.refresh()
	if got := s.Snapshot(); !got.HasData || got.Stale || got.Status.Code != CodeOK || *s.Battery().Percent != 100 {
		t.Errorf("healthy: %+v", got)
	}
	failure = syscall.EREMOTEIO
	s.refresh()
	if got := s.Snapshot(); !got.HasData {
		t.Error("one failed read must not hide the data")
	}
	s.refresh()
	if got := s.Snapshot(); got.HasData || got.Status.Code != CodeOffline || !s.Battery().Offline {
		t.Errorf("offline: %+v", got)
	}
	reading, failure = &rawSnapshot{}, nil // switched off: all zeros
	s.refresh()
	if points, err := s.History(0); err != nil || len(points) != 1 || points[0].Cell1MV != 4100 {
		t.Errorf("history: %+v %v", points, err)
	}
}

func TestFaultStatusLevels(t *testing.T) {
	if s := faultStatus(CodeOffline); s.Level != LevelOffline {
		t.Errorf("offline fault must be level offline, got %s", s.Level)
	}
	if s := faultStatus(CodeBusUnavailable); s.Level != LevelError {
		t.Errorf("bus fault must be error, got %s", s.Level)
	}
}
