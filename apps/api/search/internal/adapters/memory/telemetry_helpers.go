package memory

import (
	eventcore "altune/api/search/internal/core/event"
	"context"
	"sync"
)

type FakeEventStore struct {
	Mu     sync.Mutex
	Events []eventcore.InteractionEvent
	Err    error
}

func (f *FakeEventStore) Append(_ context.Context, e eventcore.InteractionEvent) error {
	f.Mu.Lock()
	defer f.Mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Events = append(f.Events, e)
	return nil
}

func (f *FakeEventStore) Snapshot() []eventcore.InteractionEvent {
	f.Mu.Lock()
	defer f.Mu.Unlock()
	return append([]eventcore.InteractionEvent(nil), f.Events...)
}

func (f *FakeEventStore) Recorded() []eventcore.InteractionEvent {
	return f.Snapshot()
}
