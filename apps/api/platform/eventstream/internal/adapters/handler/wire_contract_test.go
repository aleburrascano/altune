package handler_test

import (
	"altune/api/shared/apispec/apispectest"
	"altune/api/shared/clock"
	"altune/api/shared/correlation"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	wireTrackID    = "00000000-0000-4000-8000-000000000001"
	wireTrackIDTwo = "00000000-0000-4000-8000-000000000002"
	wirePlaylistID = "5d1c3f0e-6f4e-4f55-9a4e-0d6a2c0c9b11"
	eventsPath     = "/v1/events"
)

func wirePayloads() []events.Payload {
	return []events.Payload{
		events.TrackDeleted{TrackID: wireTrackID},
		events.TrackAcquisitionStarted{TrackID: wireTrackID, Title: "Paranoid Android", Artist: "Radiohead"},
		events.TrackAcquisitionProgress{TrackID: wireTrackID, Stage: events.StageTag, Title: "Paranoid Android", Artist: "Radiohead"},
		events.TrackAcquisitionCompleted{TrackID: wireTrackID},
		events.TrackAcquisitionFailed{TrackID: wireTrackID, Reason: "no_source"},
		events.TrackReplaceFailed{TrackID: wireTrackID, Reason: "no_source"},
		events.TrackAddedToPlaylist{PlaylistID: wirePlaylistID, TrackID: wireTrackID},
		events.TracksAddedToPlaylist{PlaylistID: wirePlaylistID, TrackIDs: []string{wireTrackID, wireTrackIDTwo}},
		events.TrackRemovedFromPlaylist{PlaylistID: wirePlaylistID, TrackID: wireTrackID},
		events.TracksRemovedFromPlaylist{PlaylistID: wirePlaylistID, TrackIDs: []string{wireTrackID, wireTrackIDTwo}},
		events.PlaylistCreated{PlaylistID: wirePlaylistID, Name: "Road trip"},
		events.PlaylistDeleted{PlaylistID: wirePlaylistID},
		events.PlaylistRenamed{PlaylistID: wirePlaylistID, Name: "Road trip"},
		events.PlaylistReordered{PlaylistID: wirePlaylistID, TrackIDs: []string{wireTrackIDTwo, wireTrackID}},
	}
}

type sseFrame struct {
	id    string
	event string
	data  string
}

func (f sseFrame) json(t *testing.T) []byte {
	t.Helper()
	fields := map[string]any{"event": f.event, "data": json.RawMessage(f.data)}
	if f.id != "" {
		fields["id"] = f.id
	}
	out, err := json.Marshal(fields)
	if err != nil {
		t.Fatalf("marshal the frame: %v", err)
	}
	return out
}

func readFrame(t *testing.T, r *bufio.Reader) sseFrame {
	t.Helper()
	deadline := timingtest.After(5 * time.Second)
	var frame sseFrame
	for {
		line := strings.TrimRight(readLineBefore(t, r, deadline), "\n")
		switch {
		case line == "" && frame.event != "":
			return frame
		case strings.HasPrefix(line, "id: "):
			frame.id = strings.TrimPrefix(line, "id: ")
		case strings.HasPrefix(line, "event: "):
			frame.event = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			frame.data = strings.TrimPrefix(line, "data: ")
		}
	}
}

func openWireStream(t *testing.T, srvURL, lastEventID string) *bufio.Reader {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srvURL, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	if lastEventID != "" {
		req.Header.Set("Last-Event-ID", lastEventID)
	}
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return bufio.NewReader(resp.Body)
}

func committedSpec(t *testing.T) []byte {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "openapi.json"))
	if err != nil {
		t.Fatalf("read the committed spec: %v", err)
	}
	return spec
}

func TestWire_EveryFrameTheStreamSendsMatchesItsSchemaInTheSpec(t *testing.T) {
	spec := committedSpec(t)
	bus := events.NewInProcessBus(t.Context(), clock.Now, filepath.Join(t.TempDir(), "event-id-floor"))
	uid := ids.NewUserId(ids.Real())
	srv := newTestSSEServer(t, bus, uid, 50*time.Millisecond)
	stream := openWireStream(t, srv.URL, "")
	readUntil(t, stream, func(l string) bool { return strings.HasPrefix(l, ":") })

	payloads := wirePayloads()
	for _, payload := range payloads {
		bus.Publish(t.Context(), uid, payload)
	}

	for _, payload := range payloads {
		frame := readFrame(t, stream)
		if want := string(payload.EventType()); frame.event != want {
			t.Fatalf("frame event = %q, want %q", frame.event, want)
		}
		if frame.id == "" {
			t.Errorf("the %s frame carries no id, so a client cannot resume from it", frame.event)
		}
		apispectest.StreamFrameConforms(t, spec, eventsPath, frame.json(t))
	}
}

func TestWire_EveryFramePublishedUnderAJourneyLeavesOutTheCorrelationIdAndMatchesItsSchema(t *testing.T) {
	spec := committedSpec(t)
	bus := events.NewInProcessBus(t.Context(), clock.Now, filepath.Join(t.TempDir(), "event-id-floor"))
	uid := ids.NewUserId(ids.Real())
	srv := newTestSSEServer(t, bus, uid, 50*time.Millisecond)
	stream := openWireStream(t, srv.URL, "")
	readUntil(t, stream, func(l string) bool { return strings.HasPrefix(l, ":") })
	journey := correlation.New()
	ctx := logging.ContextWithCorrelationID(t.Context(), journey)

	payloads := wirePayloads()
	for _, payload := range payloads {
		bus.Publish(ctx, uid, payload)
	}

	for range payloads {
		frame := readFrame(t, stream)
		var data map[string]json.RawMessage
		if err := json.Unmarshal([]byte(frame.data), &data); err != nil {
			t.Fatalf("decode the %s data: %v", frame.event, err)
		}
		if _, present := data["correlation_id"]; present {
			t.Errorf("the %s frame carries correlation_id: %s", frame.event, frame.data)
		}
		if _, present := data["audio_ref"]; present {
			t.Errorf("the %s frame carries audio_ref: %s", frame.event, frame.data)
		}
		apispectest.StreamFrameConforms(t, spec, eventsPath, frame.json(t))
	}
}

func TestWire_TheResyncFrameMatchesItsSchemaInTheSpec(t *testing.T) {
	bus := events.NewInProcessBus(t.Context(), clock.Now, filepath.Join(t.TempDir(), "event-id-floor"))
	srv := newTestSSEServer(t, bus, ids.NewUserId(ids.Real()), 50*time.Millisecond)

	resync := readFrame(t, openWireStream(t, srv.URL, "not-an-id"))

	if resync.event != "resync" {
		t.Fatalf("frame event = %q, want resync", resync.event)
	}
	apispectest.StreamFrameConforms(t, committedSpec(t), eventsPath, resync.json(t))
}
