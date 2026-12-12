package events_test

import (
	"altune/api/shared/clock"
	"altune/api/shared/correlation"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"encoding/json"
	"path/filepath"
	"testing"
)

func publishedEvent(t *testing.T, payload events.Payload, withID correlation.ID) events.Event {
	t.Helper()
	bus := events.NewInProcessBus(t.Context(), clock.Now, filepath.Join(t.TempDir(), "event-id-floor"))
	uid := ids.NewUserId(ids.Real())
	ch, cancel := bus.Subscribe(uid)
	defer cancel()
	ctx := t.Context()
	if !withID.IsZero() {
		ctx = logging.ContextWithCorrelationID(ctx, withID)
	}
	bus.Publish(ctx, uid, payload)
	return <-ch
}

func frameFields(t *testing.T, evt events.Event) map[string]string {
	t.Helper()
	body, err := json.Marshal(events.NewFrame(evt))
	if err != nil {
		t.Fatalf("marshal the frame: %v", err)
	}
	fields := map[string]string{}
	if err := json.Unmarshal(body, &fields); err != nil {
		t.Fatalf("frame data is not a flat object of strings: %v: %s", err, body)
	}
	return fields
}

func TestFrameData_CarriesTheCorrelationIdOfThePublishingContext(t *testing.T) {
	id, err := correlation.Parse("journey-1")
	if err != nil {
		t.Fatal(err)
	}

	fields := frameFields(t, publishedEvent(t, events.TrackAcquisitionStarted{TrackID: "t1", Title: "a", Artist: "b"}, id))

	if fields["correlation_id"] != "journey-1" {
		t.Errorf("correlation_id = %q, want journey-1", fields["correlation_id"])
	}
	if fields["track_id"] != "t1" || fields["title"] != "a" || fields["artist"] != "b" {
		t.Errorf("the payload fields were lost: %v", fields)
	}
}

func TestFrameData_LeavesTheFieldOutWhenThePublisherHadNoId(t *testing.T) {
	fields := frameFields(t, publishedEvent(t, events.TrackDeleted{TrackID: "t1"}, ""))

	if _, present := fields["correlation_id"]; present {
		t.Errorf("a frame published with no id carries correlation_id %q", fields["correlation_id"])
	}
}

func TestFrameData_KeepsThePayloadsOwnMarshalling(t *testing.T) {
	id := correlation.New()
	payload := events.TrackAddedToLibrary{TrackID: "t1", Track: json.RawMessage(`{"title":"a"}`)}

	fields := frameFields(t, publishedEvent(t, payload, id))

	if fields["track_id"] != "t1" || fields["title"] != "a" || fields["correlation_id"] != id.String() {
		t.Errorf("fields = %v, want the track fields, track_id and the correlation id", fields)
	}
}
