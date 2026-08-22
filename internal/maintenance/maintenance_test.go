package maintenance

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMaintenanceRunner(t *testing.T) {
	r := New()
	now := time.Now()
	calls := 0
	if !r.Add(Task{ID: "purge", Run: func(context.Context) error { calls++; return nil }, Interval: time.Hour, NextRun: now, Enabled: true}) {
		t.Fatal("add")
	}
	if r.Add(Task{ID: "purge", Run: func(context.Context) error { return nil }, Interval: time.Hour}) {
		t.Fatal("duplicate")
	}
	if r.Tick(context.Background(), now) != 1 || calls != 1 {
		t.Fatal("tick")
	}
	if !r.Disable("purge") || r.Tick(context.Background(), now.Add(2*time.Hour)) != 0 {
		t.Fatal("disable")
	}
	if !r.Add(Task{ID: "fail", Run: func(context.Context) error { return errors.New("bad") }, Interval: time.Hour, NextRun: now, Enabled: true}) {
		t.Fatal("fail add")
	}
	r.Tick(context.Background(), now)
	found := false
	for _, task := range r.Snapshot() {
		if task.ID == "fail" && task.LastError != "" {
			found = true
		}
	}
	if !found {
		t.Fatal("error not stored")
	}
}
