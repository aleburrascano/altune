package history_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"context"
	"testing"
	"time"
)

func TestTailReturnsOnlyTheMostRecentPointsOldestFirst(t *testing.T) {
	d, _ := openTemp(t)
	for i := 0; i < 40; i++ {
		d.Record(context.Background(), "reliability", "latency_ms", domain.Point{At: sQLiteBase.Add(time.Duration(i) * time.Second), Value: float64(i)})
	}

	points, err := d.Tail(context.Background(), "reliability", "latency_ms", sQLiteBase.Add(-time.Hour), sQLiteBase.Add(time.Hour), 30)
	if err != nil {
		t.Fatalf("Tail: %v", err)
	}
	if len(points) != 30 {
		t.Fatalf("Tail returned %d points, want 30", len(points))
	}
	if points[0].Value != 10 {
		t.Errorf("points[0].Value = %v, want 10 (the tail of the last 30 of 40)", points[0].Value)
	}
	if points[29].Value != 39 {
		t.Errorf("points[29].Value = %v, want 39 (the most recent point)", points[29].Value)
	}
}

func TestTailRespectsTheWindow(t *testing.T) {
	d, _ := openTemp(t)
	d.Record(context.Background(), "reliability", "latency_ms", domain.Point{At: sQLiteBase.Add(-2 * time.Hour), Value: 1})
	d.Record(context.Background(), "reliability", "latency_ms", domain.Point{At: sQLiteBase, Value: 2})

	points, err := d.Tail(context.Background(), "reliability", "latency_ms", sQLiteBase.Add(-time.Hour), sQLiteBase.Add(time.Hour), 30)
	if err != nil {
		t.Fatalf("Tail: %v", err)
	}
	if len(points) != 1 || points[0].Value != 2 {
		t.Fatalf("Tail = %+v, want only the in-window point", points)
	}
}
