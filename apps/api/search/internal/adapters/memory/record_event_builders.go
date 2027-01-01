package memory

import (
	"altune/api/search/internal/ports"
	shellevent "altune/api/search/internal/shell/event"
	"altune/api/shared/clock"
)

func NewRecordEvent(t TB, store ports.EventStore) *shellevent.Recorder {
	t.Helper()
	return NewRecordEventWithFeed(t, store, shellevent.NoopActivityFeed{})
}

func NewRecordEventWithFeed(t TB, store ports.EventStore, feed ports.ActivityFeed) *shellevent.Recorder {
	t.Helper()
	svc, err := shellevent.NewRecorder(store, feed, clock.Now)
	if err != nil {
		t.Fatalf("event.NewRecorder: %v", err)
	}
	return svc
}
