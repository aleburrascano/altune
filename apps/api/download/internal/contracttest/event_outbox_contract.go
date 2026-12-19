package contracttest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/correlation"
	"altune/api/shared/database"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

type EventOutboxUnderTest interface {
	ports.EventOutbox
	Commit(t *testing.T, work database.Step) error
}

const (
	outboxScan       = 10_000
	contractDeferral = 10 * time.Minute
)

func probeEvent(subject string) core.PipelineEvent {
	fields := core.PipelineFields{}
	fields.Int("elapsed_ms", 7)
	fields.Word("grade", "A")
	return core.PipelineEvent{
		UserID: contractIDs.NewUserId(), TrackID: contractIDs.NewTrackId(), Name: core.PipelineGradeWritten,
		Subject: subject, Correlation: "contract-correlation", Fields: fields, OccurredAt: clock.Now().UTC().Add(-time.Minute).Truncate(time.Microsecond),
	}
}

func staged(t *testing.T, o EventOutboxUnderTest, events ...core.PipelineEvent) {
	t.Helper()
	if err := o.Commit(t, o.Stage(events)); err != nil {
		t.Fatalf("commit: %v", err)
	}
}

type dueEvents []core.OutboxEvent

func dueAt(t *testing.T, o EventOutboxUnderTest, at time.Time) dueEvents {
	t.Helper()
	due, err := o.Due(context.Background(), at, outboxScan)
	if err != nil {
		t.Fatalf("Due: %v", err)
	}
	return due
}

func (d dueEvents) entry(event core.PipelineEvent) (core.OutboxEvent, bool) {
	index := slices.IndexFunc(d, func(have core.OutboxEvent) bool { return have.EventID() == event.EventID() })
	if index < 0 {
		return core.OutboxEvent{}, false
	}
	return d[index], true
}

func contractAStagedEventIsDueWithEverythingItWasStagedWith(t *testing.T, o EventOutboxUnderTest) {
	event := probeEvent("ref-a")
	staged(t, o, event)

	got, ok := dueAt(t, o, clock.Now().UTC()).entry(event)
	if !ok {
		t.Fatal("a committed event is not due")
	}
	if got.UserID != event.UserID || got.TrackID != event.TrackID || got.Name != event.Name || got.Subject != event.Subject ||
		got.Correlation != event.Correlation || !got.OccurredAt.Equal(event.OccurredAt) || got.Attempts != 0 {
		t.Errorf("due event = %+v, want %+v with no attempts", got, event)
	}
	if string(got.Fields["elapsed_ms"]) != "7" || string(got.Fields["grade"]) != `"A"` {
		t.Errorf("fields = %v, want elapsed_ms 7 and grade A", got.Fields)
	}
}

func contractStagingAnEventTwiceKeepsOneRow(t *testing.T, o EventOutboxUnderTest) {
	event := probeEvent("ref-twice")
	staged(t, o, event, event)
	staged(t, o, event)

	copies := 0
	for _, have := range dueAt(t, o, clock.Now().UTC()) {
		if have.EventID() == event.EventID() {
			copies++
		}
	}
	if copies != 1 {
		t.Errorf("%d rows for one event id, want 1", copies)
	}
}

func contractAnEventNotYetDueIsHeldBack(t *testing.T, o EventOutboxUnderTest) {
	event := probeEvent("ref-later")
	event.OccurredAt = clock.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	staged(t, o, event)

	if _, ok := dueAt(t, o, clock.Now().UTC()).entry(event); ok {
		t.Error("an event whose time has not come is due")
	}
	if _, ok := dueAt(t, o, event.OccurredAt).entry(event); !ok {
		t.Error("an event is not due at its own time")
	}
}

func contractASentEventIsNeverDueAgainAndMarkingTwiceIsHarmless(t *testing.T, o EventOutboxUnderTest) {
	event := probeEvent("ref-sent")
	staged(t, o, event)

	for range 2 {
		if err := o.MarkSent(context.Background(), []core.PipelineEventID{event.EventID(), "00000000-0000-0000-0000-000000000000"}, clock.Now().UTC()); err != nil {
			t.Fatalf("MarkSent: %v", err)
		}
	}

	if _, ok := dueAt(t, o, clock.Now().UTC().Add(time.Hour)).entry(event); ok {
		t.Error("a sent event is still due")
	}
}

func contractDeferringAnEventCountsTheAttemptAndHoldsItBack(t *testing.T, o EventOutboxUnderTest) {
	event := probeEvent("ref-defer")
	staged(t, o, event)
	until := clock.Now().UTC().Add(contractDeferral)

	if err := o.Defer(context.Background(), event.EventID(), until); err != nil {
		t.Fatalf("Defer: %v", err)
	}

	if _, ok := dueAt(t, o, clock.Now().UTC()).entry(event); ok {
		t.Error("a deferred event is due before its retry time")
	}
	got, ok := dueAt(t, o, until.Add(time.Second)).entry(event)
	if !ok || got.Attempts != 1 {
		t.Errorf("deferred event after its retry time = %+v, %v, want it due with 1 attempt", got, ok)
	}
}

func contractPruneRemovesOnlySentEventsOlderThanTheRetention(t *testing.T, o EventOutboxUnderTest) {
	now := clock.Now().UTC()
	old, recent, unsent := probeEvent("ref-old"), probeEvent("ref-recent"), probeEvent("ref-unsent")
	staged(t, o, old, recent, unsent)
	mark := func(event core.PipelineEvent, at time.Time) {
		if err := o.MarkSent(context.Background(), []core.PipelineEventID{event.EventID()}, at); err != nil {
			t.Fatalf("MarkSent: %v", err)
		}
	}
	mark(old, now.Add(-core.EventOutboxRetention-time.Hour))
	mark(recent, now.Add(-time.Hour))

	pruned, err := o.Prune(context.Background(), now)
	if err != nil || pruned < 1 {
		t.Fatalf("Prune = %d, %v, want at least the one expired row", pruned, err)
	}

	staged(t, o, old, recent, unsent)
	if _, ok := dueAt(t, o, now).entry(old); !ok {
		t.Error("the expired sent event survived the prune")
	}
	if _, ok := dueAt(t, o, now).entry(recent); ok {
		t.Error("a recently sent event was pruned")
	}
	if _, ok := dueAt(t, o, now).entry(unsent); !ok {
		t.Error("an unsent event was pruned")
	}
}

var eventOutboxContractCases = []struct {
	name string
	run  func(t *testing.T, o EventOutboxUnderTest)
}{
	{"a staged event is due with everything it was staged with", contractAStagedEventIsDueWithEverythingItWasStagedWith},
	{"staging an event twice keeps one row", contractStagingAnEventTwiceKeepsOneRow},
	{"a batch holding an event that breaks a rule of the store is refused whole", contractABatchHoldingAnEventThatBreaksARuleIsRefusedWhole},
	{"an event not yet due is held back", contractAnEventNotYetDueIsHeldBack},
	{"a sent event is never due again and marking twice is harmless", contractASentEventIsNeverDueAgainAndMarkingTwiceIsHarmless},
	{"deferring an event counts the attempt and holds it back", contractDeferringAnEventCountsTheAttemptAndHoldsItBack},
	{"prune removes only sent events older than the retention", contractPruneRemovesOnlySentEventsOlderThanTheRetention},
}

func EventOutboxContract(t *testing.T, newOutbox func(t *testing.T) EventOutboxUnderTest) {
	t.Helper()
	for _, c := range eventOutboxContractCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newOutbox(t)) })
	}
}

func contractABatchHoldingAnEventThatBreaksARuleIsRefusedWhole(t *testing.T, o EventOutboxUnderTest) {
	for name, spoil := range map[string]func(*core.PipelineEvent){
		"no name":                func(e *core.PipelineEvent) { e.Name = "" },
		"a name too long":        func(e *core.PipelineEvent) { e.Name = core.PipelineEventName(strings.Repeat("n", 65)) },
		"a subject too long":     func(e *core.PipelineEvent) { e.Subject = strings.Repeat("s", 513) },
		"a correlation too long": func(e *core.PipelineEvent) { e.Correlation = correlation.ID(strings.Repeat("c", 129)) },
	} {
		sound, broken := probeEvent("ref-sound"), probeEvent("ref-broken")
		spoil(&broken)

		if err := o.Commit(t, o.Stage([]core.PipelineEvent{sound, broken})); !errors.Is(err, core.ErrRowRefused) {
			t.Errorf("commit of an event with %s = %v, want ErrRowRefused", name, err)
		}
		if _, ok := dueAt(t, o, clock.Now().UTC()).entry(sound); ok {
			t.Errorf("the sound event staged beside one with %s is due, want the batch refused whole", name)
		}
	}
}
