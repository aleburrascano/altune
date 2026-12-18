package service_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"context"
	"errors"
	"strconv"
	"testing"
	"time"
)

var relayNow = time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)

func relayClock() time.Time { return relayNow }

func stagedEvents(t *testing.T, outbox *memory.EventOutbox, count int) []domain.PipelineEvent {
	t.Helper()
	userID, trackID := ids.NewUserId(ids.Real()), ids.NewTrackId()
	events := make([]domain.PipelineEvent, count)
	for i := range events {
		events[i] = domain.PipelineEvent{
			UserID: userID, TrackID: trackID, Name: domain.PipelineGradeWritten,
			Subject: "ref-" + strconv.Itoa(i), OccurredAt: relayNow.Add(-time.Minute),
		}
	}
	if err := outbox.Stage(events).Run(t.Context(), nil); err != nil {
		t.Fatalf("stage: %v", err)
	}
	return events
}

func dueCount(t *testing.T, outbox *memory.EventOutbox, at time.Time) int {
	t.Helper()
	due, err := outbox.Due(t.Context(), at, 1<<20)
	if err != nil {
		t.Fatalf("Due: %v", err)
	}
	return len(due)
}

type failingFor struct {
	*memory.PipelineEvents
	err error
}

func (f failingFor) Record(context.Context, ...domain.PipelineEvent) error { return f.err }

type poisonedRecorder struct {
	*memory.PipelineEvents
	poison string
	err    error
	calls  int
}

func (p *poisonedRecorder) Record(ctx context.Context, events ...domain.PipelineEvent) error {
	p.calls++
	for _, event := range events {
		if event.EventID() == p.poison {
			return p.err
		}
	}
	return errtest.Surface(p.PipelineEvents.Record(ctx, events...))
}

func TestEventRelay_ABatchIsStoredInOneCall(t *testing.T) {
	outbox, sink := memory.NewEventOutbox(), &poisonedRecorder{PipelineEvents: memory.NewPipelineEvents()}
	stagedEvents(t, outbox, 40)
	relay, err := service.NewEventRelay(outbox, sink, relayClock)
	if err != nil {
		t.Fatalf("NewEventRelay: %v", err)
	}

	if err := relay.Run(t.Context()); err != nil {
		t.Fatalf("Run: %v", err)
	}

	if len(sink.Events()) != 40 || sink.calls != 1 {
		t.Errorf("stored %d events in %d calls, want 40 in one", len(sink.Events()), sink.calls)
	}
}

func TestEventRelay_OneBadEventDoesNotDelayTheRestOfItsBatch(t *testing.T) {
	outbox := memory.NewEventOutbox()
	events := stagedEvents(t, outbox, 5)
	boom := errors.New("payload refused")
	sink := &poisonedRecorder{PipelineEvents: memory.NewPipelineEvents(), poison: events[1].EventID(), err: boom}
	relay, err := service.NewEventRelay(outbox, sink, relayClock)
	if err != nil {
		t.Fatalf("NewEventRelay: %v", err)
	}

	runErr := relay.Run(t.Context())

	t.Run("[Run] reports the bad event's cause", func(t *testing.T) {
		if !errors.Is(runErr, boom) {
			t.Errorf("Run = %v, want the recorder's error", runErr)
		}
	})
	t.Run("[Run] stores the other four in the same run", func(t *testing.T) {
		if got := len(sink.Events()); got != 4 {
			t.Errorf("stored %d events, want 4", got)
		}
		if got := dueCount(t, outbox, relayNow); got != 0 {
			t.Errorf("%d events due now, want none: four sent and one backed off", got)
		}
	})
	t.Run("[Run] keeps only the bad event for later", func(t *testing.T) {
		due, err := outbox.Due(t.Context(), relayNow.Add(service.RelayBackoff(0)), 10)
		if err != nil || len(due) != 1 || due[0].EventID() != events[1].EventID() {
			t.Errorf("due after the backoff = %+v, %v, want only %s", due, err, events[1].EventID())
		}
	})
}

func TestEventRelay_StoresEveryDueEventOnceAndMarksItSent(t *testing.T) {
	outbox, sink := memory.NewEventOutbox(), memory.NewPipelineEvents()
	stagedEvents(t, outbox, 3)
	relay, err := service.NewEventRelay(outbox, sink, relayClock)
	if err != nil {
		t.Fatalf("NewEventRelay: %v", err)
	}

	t.Run("[Run] stores each event and leaves nothing due", func(t *testing.T) {
		if err := relay.Run(t.Context()); err != nil {
			t.Fatalf("Run: %v", err)
		}
		if got := len(sink.Events()); got != 3 {
			t.Errorf("stored %d events, want 3", got)
		}
		if got := dueCount(t, outbox, relayNow); got != 0 {
			t.Errorf("%d events still due, want none", got)
		}
	})
	t.Run("[Run] on an empty outbox does nothing", func(t *testing.T) {
		if err := relay.Run(t.Context()); err != nil {
			t.Fatalf("Run: %v", err)
		}
		if got := len(sink.Events()); got != 3 {
			t.Errorf("stored %d events after an idle run, want still 3", got)
		}
	})
}

func TestEventRelay_AFailingRecorderBacksEveryEventOffAndKeepsThemDue(t *testing.T) {
	outbox := memory.NewEventOutbox()
	stagedEvents(t, outbox, 2)
	boom := errors.New("monitoring down")
	relay, err := service.NewEventRelay(outbox, failingFor{memory.NewPipelineEvents(), boom}, relayClock)
	if err != nil {
		t.Fatalf("NewEventRelay: %v", err)
	}

	runErr := relay.Run(t.Context())

	t.Run("[Run] fails once and names the cause", func(t *testing.T) {
		if !errors.Is(runErr, boom) {
			t.Fatalf("Run = %v, want the recorder's error", runErr)
		}
	})
	t.Run("[Run] backs both events off and loses neither", func(t *testing.T) {
		if got := dueCount(t, outbox, relayNow); got != 0 {
			t.Errorf("%d events due now, want both backed off", got)
		}
		if got := dueCount(t, outbox, relayNow.Add(service.RelayBackoff(0))); got != 2 {
			t.Errorf("%d events due after the backoff, want both", got)
		}
	})
}

type brokenOutbox struct {
	*memory.EventOutbox
	markErr  error
	deferErr error
}

func (o brokenOutbox) MarkSent(ctx context.Context, eventIDs []string, now time.Time) error {
	if o.markErr != nil {
		return o.markErr
	}
	return errtest.Surface(o.EventOutbox.MarkSent(ctx, eventIDs, now))
}

func (o brokenOutbox) Defer(ctx context.Context, eventID string, until time.Time) error {
	if o.deferErr != nil {
		return o.deferErr
	}
	return errtest.Surface(o.EventOutbox.Defer(ctx, eventID, until))
}

func TestEventRelay_AnOutboxThatCannotMarkEventsSentFailsTheRun(t *testing.T) {
	outbox := brokenOutbox{EventOutbox: memory.NewEventOutbox(), markErr: errors.New("outbox down")}
	stagedEvents(t, outbox.EventOutbox, 2)
	relay, err := service.NewEventRelay(outbox, memory.NewPipelineEvents(), relayClock)
	if err != nil {
		t.Fatalf("NewEventRelay: %v", err)
	}

	if err := relay.Run(t.Context()); !errors.Is(err, outbox.markErr) {
		t.Errorf("Run = %v, want the outbox's error so the events are relayed again", err)
	}
}

func TestEventRelay_AnOutboxThatCannotDeferAFailedEventReportsBothCauses(t *testing.T) {
	outbox := brokenOutbox{EventOutbox: memory.NewEventOutbox(), deferErr: errors.New("outbox down")}
	stagedEvents(t, outbox.EventOutbox, 3)
	boom := errors.New("monitoring down")
	relay, err := service.NewEventRelay(outbox, failingFor{memory.NewPipelineEvents(), boom}, relayClock)
	if err != nil {
		t.Fatalf("NewEventRelay: %v", err)
	}

	err = relay.Run(t.Context())

	if !errors.Is(err, boom) || !errors.Is(err, outbox.deferErr) {
		t.Errorf("Run = %v, want both the recorder's and the outbox's error", err)
	}
}

func TestEventRelay_ACancelledRunDoesNotCountAsAFailureOfTheEvent(t *testing.T) {
	outbox := memory.NewEventOutbox()
	stagedEvents(t, outbox, 1)
	relay, err := service.NewEventRelay(outbox, failingFor{memory.NewPipelineEvents(), context.Canceled}, relayClock)
	if err != nil {
		t.Fatalf("NewEventRelay: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := relay.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run = %v, want the cancellation", err)
	}

	t.Run("[Run] leaves the event due with no backoff", func(t *testing.T) {
		if got := dueCount(t, outbox, relayNow); got != 1 {
			t.Errorf("%d events due, want the event still due", got)
		}
	})
}

func TestEventRelay_ARunIsBoundedAndTheRestWaitsForTheNext(t *testing.T) {
	outbox, sink := memory.NewEventOutbox(), memory.NewPipelineEvents()
	stagedEvents(t, outbox, 1100)
	relay, err := service.NewEventRelay(outbox, sink, relayClock)
	if err != nil {
		t.Fatalf("NewEventRelay: %v", err)
	}

	t.Run("[Run] stores at most ten batches of a hundred", func(t *testing.T) {
		if err := relay.Run(t.Context()); err != nil {
			t.Fatalf("Run: %v", err)
		}
		if got := len(sink.Events()); got != 1000 {
			t.Errorf("stored %d events in one run, want 1000", got)
		}
	})
	t.Run("[Run] the next run takes the rest", func(t *testing.T) {
		if err := relay.Run(t.Context()); err != nil {
			t.Fatalf("Run: %v", err)
		}
		if got := len(sink.Events()); got != 1100 {
			t.Errorf("stored %d events after two runs, want 1100", got)
		}
	})
}

func TestRelayBackoff_DoublesFromThirtySecondsAndStopsAtFifteenMinutes(t *testing.T) {
	cases := []struct {
		attempts int
		want     time.Duration
	}{
		{-3, 30 * time.Second},
		{0, 30 * time.Second},
		{1, time.Minute},
		{2, 2 * time.Minute},
		{5, 15 * time.Minute},
		{50, 15 * time.Minute},
		{1 << 30, 15 * time.Minute},
	}
	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.attempts), func(t *testing.T) {
			if got := service.RelayBackoff(tc.attempts); got != tc.want {
				t.Errorf("RelayBackoff(%d) = %v, want %v", tc.attempts, got, tc.want)
			}
		})
	}
}

func TestNewEventRelay_RefusesAMissingPort(t *testing.T) {
	outbox, sink := memory.NewEventOutbox(), memory.NewPipelineEvents()
	cases := []struct {
		name   string
		outbox ports.EventOutbox
		sink   ports.PipelineEventRecorder
		now    clock.Func
	}{
		{"outbox", nil, sink, relayClock},
		{"sink", outbox, nil, relayClock},
		{"clock", outbox, sink, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			relay, err := service.NewEventRelay(tc.outbox, tc.sink, tc.now)
			if err == nil || relay != nil {
				t.Fatalf("NewEventRelay without a %s = %v, %v, want a refusal", tc.name, relay, err)
			}
		})
	}
}

func TestEventRelay_ABadEventDoesNotStopTheBatchesBehindIt(t *testing.T) {
	outbox := memory.NewEventOutbox()
	events := stagedEvents(t, outbox, 250)
	boom := errors.New("payload refused")
	sink := &poisonedRecorder{PipelineEvents: memory.NewPipelineEvents(), poison: events[1].EventID(), err: boom}
	relay, err := service.NewEventRelay(outbox, sink, relayClock)
	if err != nil {
		t.Fatalf("NewEventRelay: %v", err)
	}

	runErr := relay.Run(t.Context())

	if got := len(sink.Events()); got != 249 {
		t.Errorf("stored %d events in one run, want every good one, 249", got)
	}
	if !errors.Is(runErr, boom) {
		t.Errorf("Run = %v, want the bad event's cause still reported", runErr)
	}
}

func TestEventRelay_StopsAfterABatchThatIsRefusedWhole(t *testing.T) {
	outbox := memory.NewEventOutbox()
	stagedEvents(t, outbox, 250)
	relay, err := service.NewEventRelay(outbox, failingFor{memory.NewPipelineEvents(), errors.New("monitoring down")}, relayClock)
	if err != nil {
		t.Fatalf("NewEventRelay: %v", err)
	}

	if err := relay.Run(t.Context()); err == nil {
		t.Fatal("Run = nil, want the recorder's error")
	}

	if got := dueCount(t, outbox, relayNow); got != 150 {
		t.Errorf("%d events still due, want the 150 of the batches behind left untried", got)
	}
}
