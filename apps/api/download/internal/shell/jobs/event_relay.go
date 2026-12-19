package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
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
	var failures []error
	for range relayBatchesPerRun {
		moreDue, err := r.relayBatch(ctx)
		failures = append(failures, err)
		if !moreDue {
			break
		}
	}
	return errors.Join(failures...)
}

func (r *EventRelay) relayBatch(ctx context.Context) (moreDue bool, err error) {
	due, err := r.outbox.Due(ctx, r.now().UTC(), relayBatchSize)
	if err != nil {
		return false, fmt.Errorf("find due pipeline events: %w", err)
	}
	if len(due) == 0 {
		return false, nil
	}
	events := make([]core.PipelineEvent, len(due))
	stored := make([]core.PipelineEventID, len(due))
	for i, event := range due {
		events[i], stored[i] = event.PipelineEvent, event.EventID()
	}
	everyEventSettled := true
	recordErr := r.sink.Record(ctx, events...)
	if recordErr != nil {
		stored, everyEventSettled, recordErr = r.relayOneByOne(ctx, due, recordErr)
	}
	if err := r.markStored(ctx, stored); err != nil {
		return false, errors.Join(err, recordErr)
	}
	return everyEventSettled && len(stored) > 0 && len(due) == relayBatchSize, recordErr
}

func (r *EventRelay) relayOneByOne(ctx context.Context, due []core.OutboxEvent, batchErr error) (stored []core.PipelineEventID, everyEventSettled bool, err error) {
	if ctx.Err() != nil {
		return nil, false, fmt.Errorf("record %d pipeline events: %w", len(due), batchErr)
	}
	slog.WarnContext(ctx, "acquisition.event_batch_refused", "events", len(due), logging.KeyError, batchErr)
	var failures []error
	for _, event := range due {
		recordErr := r.sink.Record(ctx, event.PipelineEvent)
		if recordErr == nil {
			stored = append(stored, event.EventID())
			continue
		}
		deferred, failure := r.deferFailed(ctx, event.EventID(), event.Attempts, recordErr)
		failures = append(failures, failure)
		if !deferred {
			return stored, false, errors.Join(failures...)
		}
	}
	return stored, true, errors.Join(failures...)
}

func (r *EventRelay) markStored(ctx context.Context, stored []core.PipelineEventID) error {
	if len(stored) == 0 {
		return nil
	}
	if err := r.outbox.MarkSent(ctx, stored, r.now().UTC()); err != nil {
		return fmt.Errorf("mark %d stored pipeline events sent: %w", len(stored), err)
	}
	return nil
}

func (r *EventRelay) deferFailed(ctx context.Context, eventID core.PipelineEventID, attempts int, cause error) (deferred bool, err error) {
	if ctx.Err() != nil {
		return false, fmt.Errorf("record pipeline event: %w", cause)
	}
	until := r.now().UTC().Add(RelayBackoff(attempts))
	if err := r.outbox.Defer(ctx, eventID, until); err != nil {
		return false, errors.Join(fmt.Errorf("record pipeline event: %w", cause), fmt.Errorf("defer pipeline event: %w", err))
	}
	return true, fmt.Errorf("record pipeline event, retrying at %s: %w", until.Format(time.RFC3339), cause)
}
