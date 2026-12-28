package cache

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestSnapshot(t *testing.T) {
	var fetched, stored int
	s := New(func() int { time.Sleep(5 * time.Millisecond); fetched++; return fetched }, func(int) { stored++ })

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if got := s.Get(); got != 1 {
				t.Errorf("got %d, want the first value", got)
			}
		})
	}
	wg.Wait()
	if fetched != 1 || stored != 1 {
		t.Fatalf("concurrent readers collected %d times, stored %d", fetched, stored)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Run(ctx, time.Millisecond); close(done) }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done
	if s.Get() < 2 {
		t.Fatal("Run did not refresh the value")
	}
}
