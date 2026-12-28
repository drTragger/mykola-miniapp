package metrics

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParentDisk(t *testing.T) {
	root := t.TempDir()
	block := filepath.Join(root, "class")
	for disk, part := range map[string]string{"sda": "sda1", "nvme0n1": "nvme0n1p2"} {
		dir := filepath.Join(root, "devices", disk, part)
		for _, err := range []error{
			os.MkdirAll(dir, 0o755), os.MkdirAll(block, 0o755),
			os.WriteFile(filepath.Join(dir, "partition"), []byte("1"), 0o644),
			os.Symlink(dir, filepath.Join(block, part)),
			os.Symlink(filepath.Dir(dir), filepath.Join(block, disk)),
		} {
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, name := range []string{disk, part} {
			if got := parentDisk(block, name); got != disk {
				t.Errorf("parentDisk(%s) = %s, want %s", name, got, disk)
			}
		}
	}
	if got := parentDisk(block, "gone"); got != "gone" {
		t.Errorf("unknown device: %s", got)
	}
}

func TestThrottledNow(t *testing.T) {
	for raw, want := range map[string]bool{"0\n": false, "0x0": false, "50005\n": true, "50000\n": false, "4": true, "junk": false} {
		if got := throttledNow(raw); got != want {
			t.Errorf("throttledNow(%q) = %v", raw, got)
		}
	}
}

func TestSnapshotAndHistory(t *testing.T) {
	s, err := New(filepath.Join(t.TempDir(), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	r := s.Snapshot()
	if r.CollectedAt.IsZero() || r.Overview.RAMTotalBytes == 0 {
		t.Fatalf("empty snapshot: %+v", r)
	}
	if points, err := s.History(0); err != nil || len(points) != 1 || points[0].RAMUsagePercent != r.Overview.RAMUsagePercent {
		t.Fatalf("history: %v %v", points, err)
	}
}
