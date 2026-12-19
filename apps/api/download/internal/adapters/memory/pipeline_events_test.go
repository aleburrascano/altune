package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/shared/ids"
	"testing"
)

func pipelineEvent(user ids.UserId, track ids.TrackId, name core.PipelineEventName) core.PipelineEvent {
	return core.PipelineEvent{UserID: user, TrackID: track, Name: name, Subject: "fixture"}
}

func TestPipelineEvents_AnEventRelayedTwiceIsKeptOnce(t *testing.T) {
	events := memory.NewPipelineEvents()
	event := pipelineEvent(ids.NewUserId(ids.Real()), ids.NewTrackId(), core.PipelineGradeWritten)

	for range 2 {
		if err := events.Record(t.Context(), event); err != nil {
			t.Fatalf("Record: %v", err)
		}
	}

	if got := events.Events(); len(got) != 1 || got[0].EventID() != event.EventID() {
		t.Errorf("Events = %+v, want the one event once", got)
	}
}

func TestPipelineEvents_KeepsEachUsersCopyAndTheOrderTheyCameIn(t *testing.T) {
	events := memory.NewPipelineEvents()
	track := ids.NewTrackId()
	first, second := ids.NewUserId(ids.Real()), ids.NewUserId(ids.Real())
	want := []core.PipelineEvent{
		pipelineEvent(first, track, core.PipelineLengthMeasured),
		pipelineEvent(second, track, core.PipelineLengthMeasured),
		pipelineEvent(first, track, core.PipelineGradeWritten),
	}

	for _, event := range want {
		if err := events.Record(t.Context(), event); err != nil {
			t.Fatalf("Record: %v", err)
		}
	}

	got := events.Events()
	if len(got) != len(want) {
		t.Fatalf("Events = %d events, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].UserID != want[i].UserID || got[i].Name != want[i].Name {
			t.Errorf("event %d = %s for %s, want %s for %s", i, got[i].Name, got[i].UserID, want[i].Name, want[i].UserID)
		}
	}
}

func TestPipelineEvents_ACallerCannotChangeWhatWasRecordedThroughTheListItRead(t *testing.T) {
	events := memory.NewPipelineEvents()
	if err := events.Record(t.Context(), pipelineEvent(ids.NewUserId(ids.Real()), ids.NewTrackId(), core.PipelineGradeWritten)); err != nil {
		t.Fatalf("Record: %v", err)
	}

	events.Events()[0].Name = core.PipelineVersionChecked

	if got := events.Events()[0].Name; got != core.PipelineGradeWritten {
		t.Errorf("recorded event name = %s after the caller changed its copy, want %s", got, core.PipelineGradeWritten)
	}
}
