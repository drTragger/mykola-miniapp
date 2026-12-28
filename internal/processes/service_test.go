package processes

import (
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestSortProcesses(t *testing.T) {
	items := func() []ProcessInfo {
		return []ProcessInfo{
			{PID: 3, Name: "b", CPUPercent: 5, RSSBytes: 1, UptimeSec: 7},
			{PID: 1, Name: "C", CPUPercent: 5, RSSBytes: 3, UptimeSec: 8},
			{PID: 2, Name: "a", CPUPercent: 9, RSSBytes: 2, UptimeSec: 9},
		}
	}
	for _, tc := range []struct {
		by, dir string
		want    [3]int32
	}{
		{"cpu", "desc", [3]int32{2, 1, 3}}, {"cpu", "asc", [3]int32{1, 3, 2}}, {"", "", [3]int32{2, 1, 3}},
		{"memory", "desc", [3]int32{1, 2, 3}}, {"name", "asc", [3]int32{2, 3, 1}}, {"name", "desc", [3]int32{1, 3, 2}},
		{"pid", "asc", [3]int32{1, 2, 3}}, {"uptime", "desc", [3]int32{2, 1, 3}},
	} {
		list := items()
		sortProcesses(list, tc.by, tc.dir)
		if got := [3]int32{list[0].PID, list[1].PID, list[2].PID}; got != tc.want {
			t.Errorf("%s %s: %v, want %v", tc.by, tc.dir, got, tc.want)
		}
	}
}

func TestCPUPercent(t *testing.T) {
	before := map[processKey]float64{{1, 10}: 100, {2, 10}: 50, {3, 10}: 5}
	after := map[processKey]float64{{1, 10}: 101, {2, 20}: 0.5, {3, 10}: 5}
	usage := cpuPercent(before, after, 2*time.Second)
	for pid, want := range map[int32]float64{1: 50, 2: 25, 3: 0} {
		if usage[pid] != want {
			t.Errorf("pid %d: %v%%, want %v%%", pid, usage[pid], want)
		}
	}
}

func TestListAndSignal(t *testing.T) {
	cmd := exec.Command("sleep", "61.5")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	pid := int32(cmd.Process.Pid)

	s := New()
	items, total, err := s.List(ListParams{Search: "sleep 61.5"})
	if err != nil || total < 1 {
		t.Fatalf("list: %v %d %v", items, total, err)
	}
	if page, total, err := s.List(ListParams{Limit: 1 << 40, Offset: 1 << 40}); err != nil || len(page) != 0 || total == 0 {
		t.Fatalf("page past the end: %d of %d, %v", len(page), total, err)
	}

	for _, tc := range []struct {
		pid    int32
		action string
		want   error
	}{
		{pid, "nope", ErrUnknownAction}, {1, "kill", ErrCritical}, {-1, "kill", ErrCritical},
		{1 << 30, "term", ErrNotFound}, {pid, "term", nil},
	} {
		if err := s.Signal(tc.pid, tc.action); !errors.Is(err, tc.want) {
			t.Errorf("signal %d %s: %v, want %v", tc.pid, tc.action, err, tc.want)
		}
	}
	_ = cmd.Wait()
	if cmd.ProcessState.Success() {
		t.Error("the process was not terminated")
	}
	if isCriticalProcess(int32(os.Getpid()), "mykola-miniapp", "") != true {
		t.Error("the app must not offer to kill itself")
	}
}
