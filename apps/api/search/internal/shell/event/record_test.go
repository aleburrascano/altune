package event_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/event"
	"altune/api/search/internal/ports"
	shellevent "altune/api/search/internal/shell/event"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestNewRecorder_RefusesAMissingCollaborator(t *testing.T) {
	tests := []struct {
		name  string
		store ports.EventStore
		feed  ports.ActivityFeed
	}{
		{"event store", nil, shellevent.NoopActivityFeed{}},
		{"activity feed", &memory.FakeEventStore{}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, err := shellevent.NewRecorder(tt.store, tt.feed, clock.Now)

			if svc != nil || !errors.Is(err, shellevent.ErrActivityCollaboratorRequired) {
				t.Fatalf("got (%v, %v), want a refusal wrapping ErrCollaboratorRequired", svc, err)
			}
		})
	}
}

const (
	payloadByteCap = 8 << 10
	payloadKeyCap  = 32
)

type failingEventStore struct{}

func (failingEventStore) Append(context.Context, event.InteractionEvent) error {
	return errors.New("db down")
}

func newEventID() event.EventID {
	return event.EventID(ids.Real().String())
}

func newRecorderWithFeed(t *testing.T, store ports.EventStore, feed ports.ActivityFeed) *shellevent.Recorder {
	t.Helper()
	svc, err := shellevent.NewRecorder(store, feed, clock.Now)
	if err != nil {
		t.Fatalf("NewRecorder: %v", err)
	}
	return svc
}

func newRecorder(t *testing.T, store ports.EventStore) *shellevent.Recorder {
	t.Helper()
	return newRecorderWithFeed(t, store, shellevent.NoopActivityFeed{})
}

func TestRecorder_Record_AppendsEvent(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := newRecorder(t, store)
	userId := ids.NewUserId(ids.Real())

	err := svc.Record(t.Context(), userId, shellevent.Input{
		Type:    event.InteractionTypePlay,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"video_id": "abc"}),
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	events := store.Recorded()
	if len(events) != 1 {
		t.Fatalf("want 1 event, got %d", len(events))
	}
	if events[0].Type != event.InteractionTypePlay {
		t.Errorf("type = %s, want play", events[0].Type)
	}
	if events[0].UserId != userId {
		t.Errorf("user_id mismatch")
	}
}

func TestRecorder_Record_ThreadsSearchId(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := newRecorder(t, store)
	userId := ids.NewUserId(ids.Real())
	searchId := event.SearchID(ids.Real().String())

	err := svc.Record(t.Context(), userId, shellevent.Input{
		Type:     event.InteractionTypeResultClicked,
		SearchId: searchId,
		EventId:  newEventID(),
		Payload:  memory.Payload(map[string]any{"position": 0}),
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	events := store.Recorded()
	if len(events) != 1 {
		t.Fatalf("want 1 event, got %d", len(events))
	}
	if events[0].SearchId != searchId {
		t.Errorf("search_id = %q, want %q", events[0].SearchId, searchId)
	}
}

func TestRecorder_Record_RejectsUnknownType(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := newRecorder(t, store)

	err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type: event.InteractionTypeUnknown,
	})
	if err == nil {
		t.Fatal("expected error for unknown event type")
	}
	if len(store.Recorded()) != 0 {
		t.Error("nothing should be appended for an unknown type")
	}
}

func assertRejected400(t *testing.T, store *memory.FakeEventStore, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected a validation error")
	}
	var invalid *event.InvalidEventError
	if !errors.As(err, &invalid) {
		t.Errorf("error should be an invalid-input error, got %v", err)
	}
	if len(store.Recorded()) != 0 {
		t.Error("nothing should be appended for a rejected event")
	}
}

func TestRecorder_Record_RejectsServerReservedTypes(t *testing.T) {
	for _, typ := range []event.InteractionType{event.InteractionTypeSearchPerformed} {
		store := &memory.FakeEventStore{}
		svc := newRecorder(t, store)
		err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{Type: typ})
		assertRejected400(t, store, err)
	}
}

func TestRecorder_Record_AcceptsResultsShown(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := newRecorder(t, store)
	err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type:    event.InteractionTypeResultsShown,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"results": []any{}}),
	})
	if err != nil {
		t.Fatalf("results_shown should be client-submittable, got %v", err)
	}
	if len(store.Recorded()) != 1 {
		t.Errorf("appended %d events, want 1", len(store.Recorded()))
	}
}

func TestRecorder_Record_RejectsNonNumericDwell(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := newRecorder(t, store)
	err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type:    event.InteractionTypeSkip,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"dwell_ms": "abc"}),
	})
	assertRejected400(t, store, err)
}

func TestRecorder_Record_HoldsADeclaredFieldToTheCatalog(t *testing.T) {
	cases := map[string]struct {
		eventType event.InteractionType
		payload   map[string]any
		rejected  bool
	}{
		"an id with a space":             {event.InteractionTypeResultClicked, map[string]any{"provider": "deez er"}, true},
		"an unlisted confidence":         {event.InteractionTypeResultClicked, map[string]any{"confidence": "certain"}, true},
		"a row with a negative position": {event.InteractionTypeResultsShown, map[string]any{"results": []any{map[string]any{"position": -1}}}, true},
		"an undeclared title is stored":  {event.InteractionTypeResultClicked, map[string]any{"title": "First Light", "kind": "track"}, false},
		"a null for a declared field":    {event.InteractionTypeResultClicked, map[string]any{"provider": nil}, false},
		"a valid row":                    {event.InteractionTypeResultsShown, map[string]any{"results": []any{map[string]any{"result_signature": "", "position": 0, "provider": "deezer", "confidence": "high"}}}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			store := &memory.FakeEventStore{}
			svc := newRecorder(t, store)

			err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
				Type:    tc.eventType,
				EventId: newEventID(),
				Payload: memory.Payload(tc.payload),
			})

			if tc.rejected {
				assertRejected400(t, store, err)
				return
			}
			if err != nil || len(store.Recorded()) != 1 {
				t.Fatalf("want the event stored, got err %v and %d stored", err, len(store.Recorded()))
			}
		})
	}
}

func resultSignature(kind core.ResultKind, title, subtitle string) string {
	return kind.String() + "|" + music.NormalizeForMatch(title) + "|" + music.NormalizeForMatch(subtitle)
}

func TestRecorder_Record_AcceptsAResultSignature(t *testing.T) {
	signature := resultSignature(core.ResultKindTrack, "Owned Song (Remix) – Ünïcode / Live!", "Ada Artist & Friends")
	for _, eventType := range []event.InteractionType{
		event.InteractionTypeResultClicked, event.InteractionTypePlay,
		event.InteractionTypeSkip, event.InteractionTypeCompleted, event.InteractionTypeLibraryAdd,
	} {
		t.Run(eventType.String(), func(t *testing.T) {
			store := &memory.FakeEventStore{}
			svc := newRecorder(t, store)

			err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
				Type:    eventType,
				EventId: newEventID(),
				Payload: memory.Payload(map[string]any{"result_signature": signature}),
			})

			if err != nil || len(store.Recorded()) != 1 {
				t.Fatalf("signature %q: want the event stored, got err %v and %d stored", signature, err, len(store.Recorded()))
			}
		})
	}
}

func TestRecorder_Record_AcceptsALongResultSignature(t *testing.T) {
	signature := resultSignature(core.ResultKindAlbum, strings.Repeat("a long title ", 25), strings.Repeat("a long subtitle ", 20))
	if len(signature) < 600 {
		t.Fatalf("test setup: the signature has %d bytes, want a real one of at least 600", len(signature))
	}
	store := &memory.FakeEventStore{}
	svc := newRecorder(t, store)

	err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type:    event.InteractionTypePlay,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"result_signature": signature}),
	})

	if err != nil || len(store.Recorded()) != 1 {
		t.Fatalf("a %d byte signature: want the event stored, got err %v and %d stored", len(signature), err, len(store.Recorded()))
	}
}

func TestRecorder_Record_RefusesAControlCharacterInASignature(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := newRecorder(t, store)

	err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type:    event.InteractionTypePlay,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"result_signature": "track|a\nb|c"}),
	})

	assertRejected400(t, store, err)
}

func TestRecorder_Record_RejectsNonBooleanZeroResult(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := newRecorder(t, store)
	err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type:    event.InteractionTypePlay,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"zero_result": "false"}),
	})
	assertRejected400(t, store, err)
}

func TestRecorder_Record_RejectsNonStringSignatureAndSession(t *testing.T) {
	for _, key := range []string{"result_signature", "session_id"} {
		store := &memory.FakeEventStore{}
		svc := newRecorder(t, store)
		err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
			Type:    event.InteractionTypePlay,
			EventId: newEventID(),
			Payload: memory.Payload(map[string]any{key: 42.0}),
		})
		assertRejected400(t, store, err)
	}
}

func TestRecorder_Record_AcceptsWellTypedPayload(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := newRecorder(t, store)
	err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type:    event.InteractionTypeSkip,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"dwell_ms": 1500.0, "result_signature": "sig", "session_id": "s1"}),
	})
	if err != nil {
		t.Fatalf("well-typed payload rejected: %v", err)
	}
	if len(store.Recorded()) != 1 {
		t.Fatalf("want 1 event appended, got %d", len(store.Recorded()))
	}
}

func TestRecorder_Record_RejectsPayloadOverTheSizeCap(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := newRecorder(t, store)
	err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type:    event.InteractionTypePlay,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"junk": strings.Repeat("x", payloadByteCap+1)}),
	})
	assertRejected400(t, store, err)
}

func TestRecorder_Record_RejectsPayloadOverTheKeyCap(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := newRecorder(t, store)
	payload := make(map[string]any, payloadKeyCap+1)
	for i := range payloadKeyCap + 1 {
		payload[fmt.Sprintf("k%d", i)] = 1.0
	}
	err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type:    event.InteractionTypePlay,
		EventId: newEventID(),
		Payload: memory.Payload(payload),
	})
	assertRejected400(t, store, err)
}

func TestRecorder_Record_AcceptsPayloadAtTheKeyCap(t *testing.T) {
	store := &memory.FakeEventStore{}
	payload := make(map[string]any, payloadKeyCap)
	for i := range payloadKeyCap {
		payload[fmt.Sprintf("k%d", i)] = 1.0
	}
	err := newRecorder(t, store).Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type:    event.InteractionTypePlay,
		EventId: newEventID(),
		Payload: memory.Payload(payload),
	})
	if err != nil {
		t.Fatalf("payload at the key cap rejected: %v", err)
	}
	if len(store.Recorded()) != 1 {
		t.Fatalf("appended %d events, want 1", len(store.Recorded()))
	}
}

func TestRecorder_Record_RejectsNULOrInvalidUTF8InPayloadStrings(t *testing.T) {
	cases := map[string]event.EventPayload{
		"top-level value": memory.Payload(map[string]any{"result_signature": "a\x00b"}),
		"key":             memory.Payload(map[string]any{"k\x00": 1.0}),
		"nested value":    memory.Payload(map[string]any{"extra": map[string]any{"deep": []any{"a\x00"}}}),
		"invalid UTF-8":   {"session_id": json.RawMessage("\"a\xffb\"")},
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			store := &memory.FakeEventStore{}
			err := newRecorder(t, store).Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
				Type:    event.InteractionTypePlay,
				EventId: newEventID(),
				Payload: payload,
			})
			assertRejected400(t, store, err)
		})
	}
}

func TestRecorder_Record_AcceptsPayloadUnderTheSizeCap(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := newRecorder(t, store)
	err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type:    event.InteractionTypePlay,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"junk": strings.Repeat("x", payloadByteCap-100)}),
	})
	if err != nil {
		t.Fatalf("payload under the cap rejected: %v", err)
	}
	if len(store.Recorded()) != 1 {
		t.Fatalf("appended %d events, want 1", len(store.Recorded()))
	}
}

func TestRecorder_Record_SizeCapCountsTheSerializedPayloadBytes(t *testing.T) {
	envelope := len(`{"junk":""}`)
	for _, tc := range []struct {
		name     string
		bytes    int
		accepted bool
	}{
		{"exactly at the cap", payloadByteCap, true},
		{"one byte over the cap", payloadByteCap + 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &memory.FakeEventStore{}
			err := newRecorder(t, store).Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
				Type:    event.InteractionTypePlay,
				EventId: newEventID(),
				Payload: memory.Payload(map[string]any{"junk": strings.Repeat("x", tc.bytes-envelope)}),
			})
			if !tc.accepted {
				assertRejected400(t, store, err)
				return
			}
			if err != nil || len(store.Recorded()) != 1 {
				t.Fatalf("payload of %d serialized bytes: err %v, appended %d, want accepted", tc.bytes, err, len(store.Recorded()))
			}
		})
	}
}

func TestRecorder_Record_WrapsStoreError(t *testing.T) {
	svc := newRecorder(t, failingEventStore{})

	err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type:    event.InteractionTypePlay,
		EventId: newEventID(),
	})
	if err == nil {
		t.Fatal("expected error when the store fails")
	}
}

func TestRecorder_Record_RefusesAnEventWithoutEventId(t *testing.T) {
	for _, eventType := range []event.InteractionType{event.InteractionTypePlay, event.InteractionTypeResultsShown} {
		t.Run(eventType.String(), func(t *testing.T) {
			store := &memory.FakeEventStore{}
			svc := newRecorder(t, store)

			err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
				Type:    eventType,
				Payload: memory.Payload(map[string]any{"session_id": "s"}),
			})
			assertRejected400(t, store, err)
			if err == nil || !strings.Contains(err.Error(), "event_id is required") {
				t.Errorf("error = %v, want it to mention event_id", err)
			}
		})
	}
}

func TestInvalidEventLookAlikeIsNotCoded(t *testing.T) {
	var invalid *event.InvalidEventError
	if errors.As(errors.New("discovery.invalid_event"), &invalid) {
		t.Error("a plain error whose text is the code must not match *core.InvalidEventError")
	}
	if !errors.As(event.NewInvalidEventError("x"), &invalid) || invalid.Reason != "x" {
		t.Errorf("NewInvalidEventError should match *core.InvalidEventError carrying its reason, got %v", invalid)
	}
}

var _ ports.ActivityFeed = (*memory.RecordingActivityFeed)(nil)

func TestRecorder_EmitsActivityOnRecordedEvent(t *testing.T) {
	store := &memory.FakeEventStore{}
	feed := &memory.RecordingActivityFeed{}
	svc := newRecorderWithFeed(t, store, feed)

	err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type:    event.InteractionTypeLibraryAdd,
		EventId: event.EventID(ids.Real().String()),
		Payload: memory.Payload(map[string]any{"track_id": "abc"}),
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if got := feed.Recorded(); len(got) != 1 || got[0] != "library_add" {
		t.Errorf("feed activity = %v, want [library_add]", got)
	}
}

func TestRecorder_SkipsActivityOnStoreFailure(t *testing.T) {
	feed := &memory.RecordingActivityFeed{}
	svc := newRecorderWithFeed(t, failingEventStore{}, feed)

	err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
		Type:    event.InteractionTypePlay,
		EventId: newEventID(),
	})
	if err == nil {
		t.Fatal("Execute: want error from a failing store")
	}
	if got := feed.Recorded(); len(got) != 0 {
		t.Errorf("feed activity = %v, want none", got)
	}
}

func TestRecordEvent_NonClientSubmittableRenders400(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := newRecorder(t, store)

	err := svc.Record(t.Context(), memory.NewUser(), shellevent.Input{
		Type: event.InteractionTypeSearchPerformed,
	})
	if err == nil {
		t.Fatal("want a validation error")
	}
	var invalid *event.InvalidEventError
	if !errors.As(err, &invalid) {
		t.Fatalf("error = %v, want an invalid-input error", err)
	}
	if !strings.Contains(err.Error(), "not client-submittable") {
		t.Errorf("Error() = %q, want the not-client-submittable message", err.Error())
	}
	if len(store.Recorded()) != 0 {
		t.Error("rejected event must not be appended")
	}
}

func TestRecorder_Record_RequiresEventIdForAcquisitionUiAndClientError(t *testing.T) {
	for _, eventType := range []event.InteractionType{event.InteractionTypeAcquisitionUi, event.InteractionTypeClientError} {
		t.Run(eventType.String(), func(t *testing.T) {
			store := &memory.FakeEventStore{}
			svc := newRecorder(t, store)

			err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
				Type:    eventType,
				Payload: memory.Payload(map[string]any{}),
			})
			if err == nil {
				t.Fatalf("expected an error for a missing event_id on %s", eventType)
			}
			if !strings.Contains(err.Error(), "event_id is required") {
				t.Errorf("error = %q, want it to mention event_id", err.Error())
			}

			err = svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{
				Type:    eventType,
				EventId: event.EventID(ids.Real().String()),
				Payload: memory.Payload(map[string]any{}),
			})
			if err != nil {
				t.Fatalf("Execute with an event_id: %v", err)
			}
		})
	}
}

func TestNewRecorder_RefusesANilClock(t *testing.T) {
	svc, err := shellevent.NewRecorder(&memory.FakeEventStore{}, shellevent.NoopActivityFeed{}, nil)

	if svc != nil || !errors.Is(err, shellevent.ErrActivityCollaboratorRequired) {
		t.Fatalf("got (%v, %v), want a refusal wrapping ErrCollaboratorRequired", svc, err)
	}
}

func TestRecorder_StampsEventsFromTheInjectedClock(t *testing.T) {
	start := time.Date(2026, time.March, 4, 10, 30, 0, 0, time.UTC)
	manual := clocktest.NewManual(start)
	store := &memory.FakeEventStore{}
	svc, err := shellevent.NewRecorder(store, shellevent.NoopActivityFeed{}, manual.Func())
	if err != nil {
		t.Fatalf("NewRecordEventService: %v", err)
	}

	if err := svc.Record(t.Context(), ids.NewUserId(ids.Real()), shellevent.Input{Type: event.InteractionTypePlay, EventId: newEventID()}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	manual.Advance(90 * time.Second)
	if err := svc.RecordAnonymousAuthFailure(t.Context(), "expired", "1.2.3"); err != nil {
		t.Fatalf("RecordAnonymousAuthFailure: %v", err)
	}

	events := store.Recorded()
	if len(events) != 2 {
		t.Fatalf("want 2 events, got %d", len(events))
	}
	if !events[0].OccurredAt.Equal(start) {
		t.Errorf("first event OccurredAt = %v, want %v", events[0].OccurredAt, start)
	}
	if want := start.Add(90 * time.Second); !events[1].OccurredAt.Equal(want) {
		t.Errorf("auth failure OccurredAt = %v, want %v", events[1].OccurredAt, want)
	}
}
