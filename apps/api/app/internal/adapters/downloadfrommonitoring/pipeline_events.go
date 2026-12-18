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

func (p *PipelineEvents) Record(ctx context.Context, events ...download.PipelineEvent) error {
	rows := make([]monitoring.ServerEvent, len(events))
	for i, event := range events {
		rows[i] = serverEventOf(event)
	}
	if err := p.recorder.Record(ctx, rows...); err != nil {
		return fmt.Errorf("record %d pipeline events: %w", len(events), err)
	}
	return nil
}

func serverEventOf(event download.PipelineEvent) monitoring.ServerEvent {
	payload := make(monitoring.EventPayload, len(event.Fields))
	for key, value := range event.Fields {
		payload[key] = value
	}
	return monitoring.ServerEvent{
		UserId:        event.UserID,
		Name:          string(event.Name),
		EventId:       monitoring.ClientEventID(event.EventID()),
		CorrelationId: event.Correlation,
		Payload:       payload,
		OccurredAt:    event.OccurredAt,
	}
}
