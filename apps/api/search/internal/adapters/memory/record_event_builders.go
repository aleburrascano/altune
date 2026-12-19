package memory

import (
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/shared/clock"
)

func NewRecordEvent(t TB, store ports.EventStore) *shell.RecordEventService {
	t.Helper()
	return NewRecordEventWithFeed(t, store, shell.NoopActivityFeed{})
}

func NewRecordEventWithFeed(t TB, store ports.EventStore, feed ports.ActivityFeed) *shell.RecordEventService {
	t.Helper()
	svc, err := shell.NewRecordEventService(store, feed, clock.Now)
	if err != nil {
		t.Fatalf("useractivity.NewRecordEventService: %v", err)
	}
	return svc
}
