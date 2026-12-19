package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/ids"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestNewRecordEventService_RefusesAMissingCollaborator(t *testing.T) {
	tests := []struct {
		name  string
		store ports.EventStore
		feed  ports.ActivityFeed
	}{
		{"event store", nil, shell.NoopActivityFeed{}},
		{"activity feed", &memory.FakeEventStore{}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, err := shell.NewRecordEventService(tt.store, tt.feed, clock.Now)

			if svc != nil || !errors.Is(err, core.ErrActivityCollaboratorRequired) {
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

func (failingEventStore) Append(context.Context, core.InteractionEvent) error {
	return errors.New("db down")
}

func newEventID() core.EventID {
	return core.EventID(ids.Real().String())
}

func TestRecordEventService_Execute_AppendsEvent(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := memory.NewRecordEvent(t, store)
	userId := ids.NewUserId(ids.Real())

	err := svc.Execute(t.Context(), userId, shell.RecordEventInput{
		Type:    core.InteractionTypePlay,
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
	if events[0].Type != core.InteractionTypePlay {
		t.Errorf("type = %s, want play", events[0].Type)
	}
	if events[0].UserId != userId {
		t.Errorf("user_id mismatch")
	}
}

func TestRecordEventService_Execute_ThreadsSearchId(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := memory.NewRecordEvent(t, store)
	userId := ids.NewUserId(ids.Real())
	searchId := core.SearchID(ids.Real().String())

	err := svc.Execute(t.Context(), userId, shell.RecordEventInput{
		Type:     core.InteractionTypeResultClicked,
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

func TestRecordEventService_Execute_RejectsUnknownType(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := memory.NewRecordEvent(t, store)

	err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type: core.InteractionTypeUnknown,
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
	var invalid *core.InvalidEventError
	if !errors.As(err, &invalid) {
		t.Errorf("error should be an invalid-input error, got %v", err)
	}
	if len(store.Recorded()) != 0 {
		t.Error("nothing should be appended for a rejected event")
	}
}

func TestRecordEventService_Execute_RejectsServerReservedTypes(t *testing.T) {
	for _, typ := range []core.InteractionType{core.InteractionTypeSearchPerformed} {
		store := &memory.FakeEventStore{}
		svc := memory.NewRecordEvent(t, store)
		err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{Type: typ})
		assertRejected400(t, store, err)
	}
}

func TestRecordEventService_Execute_AcceptsResultsShown(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := memory.NewRecordEvent(t, store)
	err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type:    core.InteractionTypeResultsShown,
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

func TestRecordEventService_Execute_RejectsNonNumericDwell(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := memory.NewRecordEvent(t, store)
	err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type:    core.InteractionTypeSkip,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"dwell_ms": "abc"}),
	})
	assertRejected400(t, store, err)
}

func TestRecordEventService_Execute_HoldsADeclaredFieldToTheCatalog(t *testing.T) {
	cases := map[string]struct {
		eventType core.InteractionType
		payload   map[string]any
		rejected  bool
	}{
		"an id with a space":             {core.InteractionTypeResultClicked, map[string]any{"provider": "deez er"}, true},
		"an unlisted confidence":         {core.InteractionTypeResultClicked, map[string]any{"confidence": "certain"}, true},
		"a row with a negative position": {core.InteractionTypeResultsShown, map[string]any{"results": []any{map[string]any{"position": -1}}}, true},
		"an undeclared title is stored":  {core.InteractionTypeResultClicked, map[string]any{"title": "First Light", "kind": "track"}, false},
		"a null for a declared field":    {core.InteractionTypeResultClicked, map[string]any{"provider": nil}, false},
		"a valid row":                    {core.InteractionTypeResultsShown, map[string]any{"results": []any{map[string]any{"result_signature": "", "position": 0, "provider": "deezer", "confidence": "high"}}}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			store := &memory.FakeEventStore{}
			svc := memory.NewRecordEvent(t, store)

			err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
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

func TestRecordEventService_Execute_AcceptsTheSignatureTheServerIssues(t *testing.T) {
	signature := core.ResultSignature(memory.NewResult(
		core.ResultKindTrack, "Owned Song (Remix) – Ünïcode / Live!",
		memory.WithSubtitle("Ada Artist & Friends"),
	))
	for _, eventType := range []core.InteractionType{
		core.InteractionTypeResultClicked, core.InteractionTypePlay,
		core.InteractionTypeSkip, core.InteractionTypeCompleted, core.InteractionTypeLibraryAdd,
	} {
		t.Run(eventType.String(), func(t *testing.T) {
			store := &memory.FakeEventStore{}
			svc := memory.NewRecordEvent(t, store)

			err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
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

func TestRecordEventService_Execute_AcceptsALongSignatureTheServerIssues(t *testing.T) {
	signature := core.ResultSignature(memory.NewResult(
		core.ResultKindAlbum, strings.Repeat("a long title ", 25),
		memory.WithSubtitle(strings.Repeat("a long subtitle ", 20)),
	))
	if len(signature) < 600 {
		t.Fatalf("test setup: the signature has %d bytes, want a real one of at least 600", len(signature))
	}
	store := &memory.FakeEventStore{}
	svc := memory.NewRecordEvent(t, store)

	err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type:    core.InteractionTypePlay,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"result_signature": signature}),
	})

	if err != nil || len(store.Recorded()) != 1 {
		t.Fatalf("a %d byte signature: want the event stored, got err %v and %d stored", len(signature), err, len(store.Recorded()))
	}
}

func TestRecordEventService_Execute_RefusesAControlCharacterInASignature(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := memory.NewRecordEvent(t, store)

	err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type:    core.InteractionTypePlay,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"result_signature": "track|a\nb|c"}),
	})

	assertRejected400(t, store, err)
}

func TestRecordEventService_Execute_RejectsNonBooleanZeroResult(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := memory.NewRecordEvent(t, store)
	err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type:    core.InteractionTypePlay,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"zero_result": "false"}),
	})
	assertRejected400(t, store, err)
}

func TestRecordEventService_Execute_RejectsNonStringSignatureAndSession(t *testing.T) {
	for _, key := range []string{"result_signature", "session_id"} {
		store := &memory.FakeEventStore{}
		svc := memory.NewRecordEvent(t, store)
		err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
			Type:    core.InteractionTypePlay,
			EventId: newEventID(),
			Payload: memory.Payload(map[string]any{key: 42.0}),
		})
		assertRejected400(t, store, err)
	}
}

func TestRecordEventService_Execute_AcceptsWellTypedPayload(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := memory.NewRecordEvent(t, store)
	err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type:    core.InteractionTypeSkip,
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

func TestRecordEventService_Execute_RejectsPayloadOverTheSizeCap(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := memory.NewRecordEvent(t, store)
	err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type:    core.InteractionTypePlay,
		EventId: newEventID(),
		Payload: memory.Payload(map[string]any{"junk": strings.Repeat("x", payloadByteCap+1)}),
	})
	assertRejected400(t, store, err)
}

func TestRecordEventService_Execute_RejectsPayloadOverTheKeyCap(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := memory.NewRecordEvent(t, store)
	payload := make(map[string]any, payloadKeyCap+1)
	for i := range payloadKeyCap + 1 {
		payload[fmt.Sprintf("k%d", i)] = 1.0
	}
	err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type:    core.InteractionTypePlay,
		EventId: newEventID(),
		Payload: memory.Payload(payload),
	})
	assertRejected400(t, store, err)
}

func TestRecordEventService_Execute_AcceptsPayloadAtTheKeyCap(t *testing.T) {
	store := &memory.FakeEventStore{}
	payload := make(map[string]any, payloadKeyCap)
	for i := range payloadKeyCap {
		payload[fmt.Sprintf("k%d", i)] = 1.0
	}
	err := memory.NewRecordEvent(t, store).Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type:    core.InteractionTypePlay,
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

func TestRecordEventService_Execute_RejectsNULOrInvalidUTF8InPayloadStrings(t *testing.T) {
	cases := map[string]core.EventPayload{
		"top-level value": memory.Payload(map[string]any{"result_signature": "a\x00b"}),
		"key":             memory.Payload(map[string]any{"k\x00": 1.0}),
		"nested value":    memory.Payload(map[string]any{"extra": map[string]any{"deep": []any{"a\x00"}}}),
		"invalid UTF-8":   {"session_id": json.RawMessage("\"a\xffb\"")},
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			store := &memory.FakeEventStore{}
			err := memory.NewRecordEvent(t, store).Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
				Type:    core.InteractionTypePlay,
				EventId: newEventID(),
				Payload: payload,
			})
			assertRejected400(t, store, err)
		})
	}
}

func TestRecordEventService_Execute_AcceptsPayloadUnderTheSizeCap(t *testing.T) {
	store := &memory.FakeEventStore{}
	svc := memory.NewRecordEvent(t, store)
	err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type:    core.InteractionTypePlay,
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

func TestRecordEventService_Execute_SizeCapCountsTheSerializedPayloadBytes(t *testing.T) {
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
			err := memory.NewRecordEvent(t, store).Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
				Type:    core.InteractionTypePlay,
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

func TestRecordEventService_Execute_WrapsStoreError(t *testing.T) {
	svc := memory.NewRecordEvent(t, failingEventStore{})

	err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type:    core.InteractionTypePlay,
		EventId: newEventID(),
	})
	if err == nil {
		t.Fatal("expected error when the store fails")
	}
}

func TestRecordEventService_Execute_RefusesAnEventWithoutEventId(t *testing.T) {
	for _, eventType := range []core.InteractionType{core.InteractionTypePlay, core.InteractionTypeResultsShown} {
		t.Run(eventType.String(), func(t *testing.T) {
			store := &memory.FakeEventStore{}
			svc := memory.NewRecordEvent(t, store)

			err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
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
	var invalid *core.InvalidEventError
	if errors.As(errors.New("discovery.invalid_event"), &invalid) {
		t.Error("a plain error whose text is the code must not match *domain.InvalidEventError")
	}
	if !errors.As(core.NewInvalidEventError("x"), &invalid) || invalid.Reason != "x" {
		t.Errorf("NewInvalidEventError should match *domain.InvalidEventError carrying its reason, got %v", invalid)
	}
}

var _ ports.ActivityFeed = (*memory.RecordingActivityFeed)(nil)

func TestRecordEventService_EmitsActivityOnRecordedEvent(t *testing.T) {
	store := &memory.FakeEventStore{}
	feed := &memory.RecordingActivityFeed{}
	svc := memory.NewRecordEventWithFeed(t, store, feed)

	err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type:    core.InteractionTypeLibraryAdd,
		EventId: core.EventID(ids.Real().String()),
		Payload: memory.Payload(map[string]any{"track_id": "abc"}),
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if got := feed.Recorded(); len(got) != 1 || got[0] != "library_add" {
		t.Errorf("feed activity = %v, want [library_add]", got)
	}
}

func TestRecordEventService_SkipsActivityOnStoreFailure(t *testing.T) {
	feed := &memory.RecordingActivityFeed{}
	svc := memory.NewRecordEventWithFeed(t, failingEventStore{}, feed)

	err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
		Type:    core.InteractionTypePlay,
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
	svc := memory.NewRecordEvent(t, store)

	err := svc.Execute(t.Context(), memory.NewUser(), shell.RecordEventInput{
		Type: core.InteractionTypeSearchPerformed,
	})
	if err == nil {
		t.Fatal("want a validation error")
	}
	var invalid *core.InvalidEventError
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

func TestRecordEventService_Execute_RequiresEventIdForAcquisitionUiAndClientError(t *testing.T) {
	for _, eventType := range []core.InteractionType{core.InteractionTypeAcquisitionUi, core.InteractionTypeClientError} {
		t.Run(eventType.String(), func(t *testing.T) {
			store := &memory.FakeEventStore{}
			svc := memory.NewRecordEvent(t, store)

			err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
				Type:    eventType,
				Payload: memory.Payload(map[string]any{}),
			})
			if err == nil {
				t.Fatalf("expected an error for a missing event_id on %s", eventType)
			}
			if !strings.Contains(err.Error(), "event_id is required") {
				t.Errorf("error = %q, want it to mention event_id", err.Error())
			}

			err = svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{
				Type:    eventType,
				EventId: core.EventID(ids.Real().String()),
				Payload: memory.Payload(map[string]any{}),
			})
			if err != nil {
				t.Fatalf("Execute with an event_id: %v", err)
			}
		})
	}
}

func TestNewRecordEventService_RefusesANilClock(t *testing.T) {
	svc, err := shell.NewRecordEventService(&memory.FakeEventStore{}, shell.NoopActivityFeed{}, nil)

	if svc != nil || !errors.Is(err, core.ErrActivityCollaboratorRequired) {
		t.Fatalf("got (%v, %v), want a refusal wrapping ErrCollaboratorRequired", svc, err)
	}
}

func TestRecordEventService_StampsEventsFromTheInjectedClock(t *testing.T) {
	start := time.Date(2026, time.March, 4, 10, 30, 0, 0, time.UTC)
	manual := clocktest.NewManual(start)
	store := &memory.FakeEventStore{}
	svc, err := shell.NewRecordEventService(store, shell.NoopActivityFeed{}, manual.Func())
	if err != nil {
		t.Fatalf("NewRecordEventService: %v", err)
	}

	if err := svc.Execute(t.Context(), ids.NewUserId(ids.Real()), shell.RecordEventInput{Type: core.InteractionTypePlay, EventId: newEventID()}); err != nil {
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
