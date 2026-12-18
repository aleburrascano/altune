package downloadtest

import (
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"context"
	"encoding/json"
	"sync"
)

func wireFields(payload events.Payload) map[string]any {
	raw, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	fields := map[string]any{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		panic(err)
	}
	return fields
}

type RecordingPublisher struct {
	mu     sync.Mutex
	ByType map[events.EventType]int
	Last   map[events.EventType]map[string]any
}

func NewRecordingPublisher() *RecordingPublisher {
	return &RecordingPublisher{ByType: make(map[events.EventType]int), Last: make(map[events.EventType]map[string]any)}
}

func (p *RecordingPublisher) Publish(_ context.Context, _ ids.UserId, payload events.Payload) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.ByType[payload.EventType()]++
	p.Last[payload.EventType()] = wireFields(payload)
}

func (p *RecordingPublisher) Count(eventType events.EventType) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.ByType[eventType]
}
