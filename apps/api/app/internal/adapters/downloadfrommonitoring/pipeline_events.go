package downloadfrommonitoring

import (
	"altune/api/download"
	"altune/api/platform/monitoring"
	"context"
	"fmt"
)

type PipelineEvents struct {
	recorder *monitoring.ServerEventRecorder
}

var _ download.PipelineEventRecorder = (*PipelineEvents)(nil)

func NewPipelineEvents(recorder *monitoring.ServerEventRecorder) *PipelineEvents {
	if recorder == nil {
		panic("downloadfrommonitoring: NewPipelineEvents requires a recorder")
	}
	return &PipelineEvents{recorder: recorder}
}

func (p *PipelineEvents) Record(ctx context.Context, event download.PipelineEvent) error {
	payload := make(monitoring.EventPayload, len(event.Fields))
	for key, value := range event.Fields {
		payload[key] = value
	}
	err := p.recorder.Record(ctx, monitoring.ServerEvent{
		UserId:        event.UserID,
		Name:          string(event.Name),
		EventId:       monitoring.ClientEventID(event.EventID()),
		CorrelationId: event.Correlation,
		Payload:       payload,
		OccurredAt:    event.OccurredAt,
	})
	if err != nil {
		return fmt.Errorf("record pipeline event: %w", err)
	}
	return nil
}
