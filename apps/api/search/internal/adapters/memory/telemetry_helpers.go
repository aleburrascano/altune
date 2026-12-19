package memory

import (
	"altune/api/search/internal/core"
	"context"
	"sync"
)

type FakeEventStore struct {
	Mu     sync.Mutex
	Events []core.InteractionEvent
	Err    error
}

func (f *FakeEventStore) Append(_ context.Context, e core.InteractionEvent) error {
	f.Mu.Lock()
	defer f.Mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Events = append(f.Events, e)
	return nil
}

func (f *FakeEventStore) Snapshot() []core.InteractionEvent {
	f.Mu.Lock()
	defer f.Mu.Unlock()
	return append([]core.InteractionEvent(nil), f.Events...)
}

func (f *FakeEventStore) Recorded() []core.InteractionEvent {
	return f.Snapshot()
}
