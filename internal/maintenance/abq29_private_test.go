package maintenance

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestConcurrentTickClaimsMaintenanceTaskOnceABQ29(t *testing.T) {
	r := New()
	started := make(chan struct{})
	release := make(chan struct{})
	var mu sync.Mutex
	calls := 0
	if !r.Add(Task{ID: "audit", Run: func(context.Context) error {
		mu.Lock()
		calls++
		mu.Unlock()
		close(started)
		<-release
		return nil
	}, Interval: time.Hour, NextRun: time.Now(), Enabled: true}) {
		t.Fatal("add failed")
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); r.Tick(context.Background(), time.Now()) }()
	<-started
	go func() { defer wg.Done(); r.Tick(context.Background(), time.Now()) }()
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()
	mu.Lock()
	defer mu.Unlock()
	if calls != 1 {
		t.Fatalf("maintenance task ran %d times", calls)
	}
}
