package service

import (
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	relayBatchSize     = 100
	relayBatchesPerRun = 10
	relayBackoffBase   = 30 * time.Second
	relayBackoffCap    = 15 * time.Minute
	relayMaxShift      = 16
)

var errRelayPortMissing = errors.New("download: the event relay needs the outbox, the recorder and a clock")

type EventRelay struct {
	outbox ports.EventOutbox
	sink   ports.PipelineEventRecorder
	now    clock.Func
}

func NewEventRelay(outbox ports.EventOutbox, sink ports.PipelineEventRecorder, now clock.Func) (*EventRelay, error) {
	if outbox == nil || sink == nil || now == nil {
		return nil, errRelayPortMissing
	}
	return &EventRelay{outbox: outbox, sink: sink, now: now}, nil
}

func RelayBackoff(attempts int) time.Duration {
	return min(relayBackoffBase<<min(max(attempts, 0), relayMaxShift), relayBackoffCap)
}

func (r *EventRelay) Run(ctx context.Context) error {
	for range relayBatchesPerRun {
		drained, err := r.relayBatch(ctx)
		if err != nil || drained {
			return err
		}
	}
	return nil
}

func (r *EventRelay) relayBatch(ctx context.Context) (drained bool, err error) {
	due, err := r.outbox.Due(ctx, r.now().UTC(), relayBatchSize)
	if err != nil {
		return false, fmt.Errorf("find due pipeline events: %w", err)
	}
	stored := make([]string, 0, len(due))
	var recordErr error
	for _, event := range due {
		if recordErr = r.sink.Record(ctx, event.PipelineEvent); recordErr != nil {
			recordErr = r.deferFailed(ctx, event.EventID(), event.Attempts, recordErr)
			break
		}
		stored = append(stored, event.EventID())
	}
	if err := r.markStored(ctx, stored); err != nil {
		return false, errors.Join(err, recordErr)
	}
	return len(due) < relayBatchSize, recordErr
}

func (r *EventRelay) markStored(ctx context.Context, stored []string) error {
	if len(stored) == 0 {
		return nil
	}
	if err := r.outbox.MarkSent(ctx, stored, r.now().UTC()); err != nil {
		return fmt.Errorf("mark %d stored pipeline events sent: %w", len(stored), err)
	}
	return nil
}

func (r *EventRelay) deferFailed(ctx context.Context, eventID string, attempts int, cause error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("record pipeline event: %w", cause)
	}
	until := r.now().UTC().Add(RelayBackoff(attempts))
	if err := r.outbox.Defer(ctx, eventID, until); err != nil {
		return errors.Join(fmt.Errorf("record pipeline event: %w", cause), fmt.Errorf("defer pipeline event: %w", err))
	}
	return fmt.Errorf("record pipeline event, retrying at %s: %w", until.Format(time.RFC3339), cause)
}
