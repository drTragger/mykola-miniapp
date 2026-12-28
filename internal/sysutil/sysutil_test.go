package sysutil

import (
	"math"
	"testing"
	"time"
)

func TestNetworkSpeed(t *testing.T) {
	m := NewNetworkMonitor()
	start := time.Now()
	for i, tc := range []struct {
		rx, tx         uint64
		wantRx, wantTx float64
	}{
		{1000, 500, 0, 0}, // first sample
		{3000, 500, 1000, 0},
		{100, 700, 0, 0}, // counter went back
		{300, 900, 100, 100},
	} {
		rx, tx := m.speed(tc.rx, tc.tx, start.Add(time.Duration(i)*2*time.Second))
		if rx != tc.wantRx || tx != tc.wantTx {
			t.Errorf("sample %d: got %v/%v, want %v/%v", i, rx, tx, tc.wantRx, tc.wantTx)
		}
	}
}

func TestFormat(t *testing.T) {
	for v, want := range map[uint64]string{
		0: "0 B", 1023: "1023 B", 1536: "1.50 KiB", 5 << 40: "5.00 TiB", 3 << 50: "3.00 PiB", math.MaxUint64: "16.00 EiB",
	} {
		if got := HumanBytes(v); got != want {
			t.Errorf("HumanBytes(%d) = %q, want %q", v, got, want)
		}
	}
	for d, want := range map[time.Duration]string{
		-1: "н/д", 59 * time.Second: "59с", 61 * time.Minute: "1г 1хв", 49 * time.Hour: "2д 1г",
	} {
		if got := HumanDuration(d); got != want {
			t.Errorf("HumanDuration(%s) = %q, want %q", d, got, want)
		}
	}
}
