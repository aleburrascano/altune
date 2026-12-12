package memory

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"context"
	"sync"
)

var _ ports.PipelineEventRecorder = (*PipelineEvents)(nil)

type PipelineEvents struct {
	mu     sync.Mutex
	stored map[string]domain.PipelineEvent
	order  []string
	err    error
}

func NewPipelineEvents() *PipelineEvents {
	return &PipelineEvents{stored: map[string]domain.PipelineEvent{}}
}

func NewFailingPipelineEvents(err error) *PipelineEvents {
	return &PipelineEvents{stored: map[string]domain.PipelineEvent{}, err: err}
}

func (p *PipelineEvents) Record(_ context.Context, event domain.PipelineEvent) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err != nil {
		return p.err
	}
	id := event.UserID.String() + "|" + event.EventID()
	if _, seen := p.stored[id]; seen {
		return nil
	}
	p.stored[id] = event
	p.order = append(p.order, id)
	return nil
}

func (p *PipelineEvents) Events() []domain.PipelineEvent {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]domain.PipelineEvent, 0, len(p.order))
	for _, id := range p.order {
		out = append(out, p.stored[id])
	}
	return out
}
