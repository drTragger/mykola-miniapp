package history

import (
	"path/filepath"
	"testing"
	"time"
)

type point struct {
	Stamp
	Load  float64
	Count int
}

func TestStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dir", "h.db")
	open := func() *Store[point] {
		s, err := Open(path, "samples", func(p *point) *Stamp { return &p.Stamp }, []Column[point]{
			{"load", "REAL", func(p *point) any { return &p.Load }},
			{"count", "INTEGER", func(p *point) any { return &p.Count }},
		})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	s := open()
	base := time.Now().Truncate(sampleInterval)
	add := func(at time.Time, count int) {
		t.Helper()
		if err := s.Add(at, point{Load: 0.5, Count: count}); err != nil {
			t.Fatal(err)
		}
	}
	add(base.Add(-retention-time.Hour), 1) // removed by the next insert
	add(base.Add(-10*time.Minute), 2)
	add(base.Add(-10*time.Minute+5*time.Second), 99) // same interval
	add(base.Add(-5*time.Minute), 3)
	s.Close()
	s = open() // the interval must stay unique after a restart
	defer s.Close()
	add(base.Add(-5*time.Minute+time.Second), 99)
	add(base, 4)

	for limit, want := range map[int][]int{0: {2, 3, 4}, 2: {3, 4}, 1 << 62: {2, 3, 4}} {
		points, err := s.Recent(limit)
		if err != nil || len(points) != len(want) {
			t.Fatalf("limit %d: %v %v", limit, points, err)
		}
		for i, p := range points {
			if p.Count != want[i] || p.Load != 0.5 || p.Timestamp == 0 || p.Time == "" {
				t.Errorf("limit %d, point %d: %+v, want count %d", limit, i, p, want[i])
			}
		}
	}
}
