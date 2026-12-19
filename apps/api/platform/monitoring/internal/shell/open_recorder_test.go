package shell_test

import (
	"altune/api/platform/monitoring/internal/core"
	"altune/api/platform/monitoring/internal/shell"
	"altune/api/shared/ids"
	"context"
	"errors"
	"testing"
	"time"
)

type flakyOpenStore struct {
	failures int
	appended []core.OpenClientEvent
}

func (s *flakyOpenStore) Append(_ context.Context, e core.OpenClientEvent) error {
	if s.failures > 0 {
		s.failures--
		return core.ErrClientEventsUnavailable
	}
	s.appended = append(s.appended, e)
	return nil
}

func (s *flakyOpenStore) Prune(context.Context, time.Time) (int64, error) { return 0, nil }

func openEvent() core.OpenClientEvent {
	return core.OpenClientEvent{
		Type:          core.OpenEventSigninSubmitted,
		EventId:       core.ClientEventID(ids.NewEntityId().UUID().String()),
		CorrelationId: core.ClientCorrelationID(ids.NewEntityId().UUID().String()),
		Platform:      "web",
		AppVersion:    "1.2.3",
		Payload:       core.Payload{},
	}
}

func TestOpenRecorder_AFailedWriteGivesItsDailySlotBack(t *testing.T) {
	store := &flakyOpenStore{failures: 1}
	recorder, err := shell.NewOpenRecorder(store, fixedNow, 1)
	if err != nil {
		t.Fatal(err)
	}

	first := recorder.Record(t.Context(), openEvent())
	second := recorder.Record(t.Context(), openEvent())

	if !errors.Is(first, core.ErrClientEventsUnavailable) || second != nil || len(store.appended) != 1 {
		t.Errorf("first = %v second = %v rows = %d, want the store error, then success and one row", first, second, len(store.appended))
	}
}

func TestOpenRecorder_RefusesAMissingCollaboratorOrCeiling(t *testing.T) {
	if _, err := shell.NewOpenRecorder(nil, fixedNow, 1); err == nil {
		t.Error("no store: want an error")
	}
	if _, err := shell.NewOpenRecorder(&flakyOpenStore{}, nil, 1); err == nil {
		t.Error("no clock: want an error")
	}
	if _, err := shell.NewOpenRecorder(&flakyOpenStore{}, fixedNow, 0); err == nil {
		t.Error("no ceiling: want an error")
	}
}
