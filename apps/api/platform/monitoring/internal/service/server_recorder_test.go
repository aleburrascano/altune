package service_test

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/service"
	"altune/api/shared/ids"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

const serverEventID = "6f1c2f6e-8f3a-4f0e-9d1c-0a3b6a8c9d10"

func serverUser() ids.UserId {
	id, err := ids.ParseUserId("0b0f6f0e-5a5e-4f8e-8a57-0d6a1d1d1d01")
	if err != nil {
		panic(err)
	}
	return id
}

func serverEvent(name string, payload domain.Payload) domain.ServerEvent {
	return domain.ServerEvent{
		UserId:        serverUser(),
		Name:          name,
		EventId:       serverEventID,
		CorrelationId: "corr-1",
		Payload:       payload,
	}
}

func TestServerRecorder_StoresAServerEventWithTheServerPlatform(t *testing.T) {
	store := &recordingStore{}
	recorder, err := service.NewServerRecorder(store, fixedNow)
	if err != nil {
		t.Fatalf("NewServerRecorder: %v", err)
	}

	payload := domain.Payload{"version_ok": json.RawMessage("true"), "title_label": json.RawMessage(`"none"`)}
	if err := recorder.Record(t.Context(), serverEvent("version_checked", payload)); err != nil {
		t.Fatalf("Record: %v", err)
	}

	if len(store.appended) != 1 {
		t.Fatalf("appended = %d rows, want 1", len(store.appended))
	}
	got := store.appended[0]
	if got.Platform != "server" || string(got.Type) != "version_checked" || got.CorrelationId != "corr-1" || !got.OccurredAt.Equal(fixedNow()) {
		t.Errorf("stored row = %+v, want platform server, type version_checked, the correlation id and the server clock", got)
	}
}

func TestServerRecorder_KeepsTheTimeAnEventHappenedWhenItIsRecordedLater(t *testing.T) {
	store := &recordingStore{}
	recorder, err := service.NewServerRecorder(store, fixedNow)
	if err != nil {
		t.Fatalf("NewServerRecorder: %v", err)
	}
	happened := fixedNow().Add(-3 * time.Hour)
	event := serverEvent("track_below_floor", nil)
	event.OccurredAt = happened

	if err := recorder.Record(t.Context(), event); err != nil {
		t.Fatalf("Record: %v", err)
	}

	if len(store.appended) != 1 || !store.appended[0].OccurredAt.Equal(happened) {
		t.Errorf("stored rows = %+v, want one stamped %v, the time the event happened", store.appended, happened)
	}
}

func TestServerRecorder_RefusesWhatTheServerDoesNotSend(t *testing.T) {
	cases := map[string]domain.ServerEvent{
		"a client event":        serverEvent("screen_view", nil),
		"an unknown name":       serverEvent("made_up", nil),
		"an out of range field": serverEvent("length_measured", domain.Payload{"margin_seconds": json.RawMessage("-1")}),
		"an unlisted enum":      serverEvent("grade_written", domain.Payload{"grade": json.RawMessage(`"Z"`)}),
		"no user": {
			Name: "track_below_floor", EventId: serverEventID,
		},
		"no event id": {
			UserId: serverUser(), Name: "track_below_floor",
		},
	}
	for name, event := range cases {
		t.Run(name, func(t *testing.T) {
			store := &recordingStore{}
			recorder, _ := service.NewServerRecorder(store, fixedNow)

			err := recorder.Record(t.Context(), event)

			var invalid *domain.InvalidClientEventError
			if !errors.As(err, &invalid) {
				t.Fatalf("err = %v, want an InvalidClientEventError", err)
			}
			if len(store.appended) != 0 {
				t.Errorf("stored %d rows, want none", len(store.appended))
			}
		})
	}
}

func TestServerRecorder_ABatchWithOneRefusedEventStoresNone(t *testing.T) {
	store := &recordingStore{}
	recorder, err := service.NewServerRecorder(store, fixedNow)
	if err != nil {
		t.Fatalf("NewServerRecorder: %v", err)
	}

	err = recorder.Record(t.Context(), serverEvent("track_below_floor", nil), serverEvent("made_up", nil))

	var invalid *domain.InvalidClientEventError
	if !errors.As(err, &invalid) || len(store.appended) != 0 {
		t.Errorf("Record = %v with %d rows stored, want an InvalidClientEventError and none", err, len(store.appended))
	}
}

func TestClientEventTypesNeverAcceptAServerEvent(t *testing.T) {
	for _, name := range []string{"grade_written", "version_checked", "length_measured", "source_format_written", "track_below_floor", "upgrade_stored"} {
		if _, ok := domain.ParseClientEventType(name); ok {
			t.Errorf("a client may send %q, want it refused: only the server sends it", name)
		}
		if _, ok := domain.ParseServerEventType(name); !ok {
			t.Errorf("the server cannot send %q", name)
		}
	}
}

func TestNewServerRecorder_RefusesAMissingCollaborator(t *testing.T) {
	if _, err := service.NewServerRecorder(nil, fixedNow); !errors.Is(err, service.ErrCollaboratorRequired) {
		t.Errorf("no store: err = %v", err)
	}
	if _, err := service.NewServerRecorder(&recordingStore{}, nil); !errors.Is(err, service.ErrCollaboratorRequired) {
		t.Errorf("no clock: err = %v", err)
	}
}
