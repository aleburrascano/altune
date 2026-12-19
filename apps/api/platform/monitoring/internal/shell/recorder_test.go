package shell_test

import (
	"altune/api/platform/monitoring/internal/core"
	"altune/api/platform/monitoring/internal/shell"
	"context"
	"errors"
	"testing"
	"time"
)

type recordingStore struct {
	appended []core.ClientEvent
	err      error
}

func (s *recordingStore) Append(_ context.Context, events ...core.ClientEvent) error {
	if s.err != nil {
		return s.err
	}
	s.appended = append(s.appended, events...)
	return nil
}

func (s *recordingStore) EraseRowsOfDeletedIdentities(context.Context) (int64, error) {
	return 0, nil
}

func (s *recordingStore) Prune(context.Context, time.Time) (int64, error) {
	return 0, nil
}

func fixedNow() time.Time { return time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC) }

func TestNewRecorder_RefusesAMissingCollaborator(t *testing.T) {
	if _, err := shell.NewRecorder(nil, fixedNow); !errors.Is(err, shell.ErrCollaboratorRequired) {
		t.Errorf("no store: err = %v, want ErrCollaboratorRequired", err)
	}
	if _, err := shell.NewRecorder(&recordingStore{}, nil); !errors.Is(err, shell.ErrCollaboratorRequired) {
		t.Errorf("no clock: err = %v, want ErrCollaboratorRequired", err)
	}
}

func TestRecorder_StampsTheServerTimeAndStoresAValidEvent(t *testing.T) {
	store := &recordingStore{}
	recorder, err := shell.NewRecorder(store, fixedNow)
	if err != nil {
		t.Fatalf("NewRecorder: %v", err)
	}

	if err := recorder.Record(t.Context(), core.ClientEvent{Type: core.ClientEventScreenView, EventId: "6f1c2f6e-8f3a-4f0e-9d1c-0a3b6a8c9d10"}); err != nil {
		t.Fatalf("Record: %v", err)
	}

	if len(store.appended) != 1 || !store.appended[0].OccurredAt.Equal(fixedNow()) {
		t.Errorf("appended = %+v, want one event stamped with the server clock", store.appended)
	}
}

func TestRecorder_AnInvalidEventIsRefusedAndNeverStored(t *testing.T) {
	store := &recordingStore{}
	recorder, _ := shell.NewRecorder(store, fixedNow)

	err := recorder.Record(t.Context(), core.ClientEvent{Type: core.ClientEventClientError})

	var invalid *core.InvalidClientEventError
	if !errors.As(err, &invalid) {
		t.Fatalf("err = %v, want an invalid-event error", err)
	}
	if len(store.appended) != 0 {
		t.Errorf("appended = %+v, want nothing stored", store.appended)
	}
}

func TestRecorder_AStoreFailureIsReturned(t *testing.T) {
	boom := errors.New("down")
	recorder, _ := shell.NewRecorder(&recordingStore{err: boom}, fixedNow)

	err := recorder.Record(t.Context(), core.ClientEvent{Type: core.ClientEventScreenView, EventId: "6f1c2f6e-8f3a-4f0e-9d1c-0a3b6a8c9d10"})

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the store's error wrapped", err)
	}
}
