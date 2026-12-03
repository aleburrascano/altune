package handler_test

import (
	"altune/go-api/internal/playback/internal/adapters/handler"
	"altune/go-api/internal/playback/internal/domain"
	"altune/go-api/internal/playback/internal/ports"
	"altune/go-api/internal/playback/internal/service"
	"altune/go-api/internal/shared/apispec/apispectest"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/requestuser"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

const (
	wireTrackA = "00000000-0000-4000-8000-000000000001"
	wireTrackB = "00000000-0000-4000-8000-000000000002"
)

type artworkNowPlaying struct{}

func (artworkNowPlaying) Lookup(_ context.Context, _ ids.UserId, trackId string) (*ports.NowPlayingTrack, error) {
	artwork := "https://cdn.example.com/art/ok-computer.jpg"
	duration := 233.5
	return &ports.NowPlayingTrack{
		Id:                trackId,
		Title:             "Paranoid Android",
		Artist:            "Radiohead",
		ArtworkURL:        &artwork,
		DurationSeconds:   &duration,
		AcquisitionStatus: "ready",
	}, nil
}

func wireGet(t *testing.T, sourceId string, nowPlaying nowPlayingReader) []byte {
	t.Helper()
	repo := &recordingRepo{saved: &domain.QueueState{
		TrackIds:     []domain.TrackID{wireTrackA, wireTrackB},
		CurrentIdx:   1,
		PositionMs:   42000,
		Shuffled:     true,
		SourceId:     domain.SourceID(sourceId),
		NaturalOrder: []domain.TrackID{wireTrackB, wireTrackA},
	}}
	h := handler.MustNewQueueHandler(service.MustNewQueueService(repo, nowPlaying, clock.Now), handler.DefaultQueueSaveLimit(), clock.Now, noopRateLimitMetrics{})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/queue-state", nil)
	req = req.WithContext(requestuser.ContextWithUserID(req.Context(), ids.NewUserId(uuid.New())))
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	return rec.Body.Bytes()
}

func sourceOf(t *testing.T, body []byte) string {
	t.Helper()
	var state struct {
		Source json.RawMessage `json:"source"`
	}
	if err := json.Unmarshal(body, &state); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}
	return string(state.Source)
}

func TestWire_QueueStateSourceIsTheVariantTheStoredSourceNames(t *testing.T) {
	const playlistId = "5d1c3f0e-6f4e-4f55-9a4e-0d6a2c0c9b11"
	cases := []struct {
		name     string
		sourceId string
		want     string
	}{
		{"playlist", "playlist:" + playlistId + ":Road+trip", `{"kind":"playlist","playlist_id":"` + playlistId + `","name":"Road trip"}`},
		{"nameless playlist", "playlist:" + playlistId + ":", `{"kind":"playlist","playlist_id":"` + playlistId + `"}`},
		{"library", "library", `{"kind":"library"}`},
		{"search", "search:radiohead", `{"kind":"search","query":"radiohead"}`},
		{"search without a query", "search", `{"kind":"search"}`},
		{"no source", "", `null`},
	}
	spec := playbackSpec(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := wireGet(t, tc.sourceId, artworkNowPlaying{})

			if got := sourceOf(t, body); got != tc.want {
				t.Errorf("source = %s, want %s", got, tc.want)
			}
			apispectest.ResponseConforms(t, spec, http.MethodGet, queueStatePath, http.StatusOK, body)
		})
	}
}

func TestWire_QueueStateWithACurrentTrackConformsToTheSchema(t *testing.T) {
	body := wireGet(t, "library", artworkNowPlaying{})

	apispectest.ResponseConforms(t, playbackSpec(t), http.MethodGet, queueStatePath, http.StatusOK, body)
	if !strings.Contains(string(body), `"current_track":{"id":"`+wireTrackB+`","title":"Paranoid Android"`) {
		t.Errorf("body = %s, want the current track under current_track", body)
	}
}

type bareNowPlaying struct{}

func (bareNowPlaying) Lookup(_ context.Context, _ ids.UserId, trackId string) (*ports.NowPlayingTrack, error) {
	return &ports.NowPlayingTrack{Id: trackId, Title: "Untitled", Artist: "Unknown", AcquisitionStatus: "pending"}, nil
}

func TestWire_QueueStateWithACurrentTrackWithoutArtworkOrDuration(t *testing.T) {
	body := wireGet(t, "library", bareNowPlaying{})

	apispectest.ResponseConforms(t, playbackSpec(t), http.MethodGet, queueStatePath, http.StatusOK, body)
	if !strings.Contains(string(body), `"artwork_url":null,"duration_seconds":null`) {
		t.Errorf("body = %s, want null artwork and duration kept as null", body)
	}
}

func TestWire_QueueStateWithAnUnavailableCurrentTrack(t *testing.T) {
	body := wireGet(t, "library", failingNowPlaying{})

	apispectest.ResponseConforms(t, playbackSpec(t), http.MethodGet, queueStatePath, http.StatusOK, body)
	if !strings.Contains(string(body), `"current_track_unavailable":true`) || strings.Contains(string(body), `"current_track":`) {
		t.Errorf("body = %s, want current_track_unavailable and no current_track", body)
	}
}

func TestWire_SaveQueueStateRequestIsAccepted(t *testing.T) {
	body := `{
  "track_ids": ["` + wireTrackA + `", "` + wireTrackB + `"],
  "current_index": 1,
  "position_ms": 42000,
  "shuffled": true,
  "repeat_mode": "all",
  "source": {"kind": "playlist", "playlist_id": "5d1c3f0e-6f4e-4f55-9a4e-0d6a2c0c9b11", "name": "Road trip"},
  "natural_order": ["` + wireTrackB + `", "` + wireTrackA + `"]
}`
	repo := &recordingRepo{}
	h := newHandler(repo)
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/queue-state", strings.NewReader(body))
	req = req.WithContext(requestuser.ContextWithUserID(req.Context(), ids.NewUserId(uuid.New())))

	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d body %q, want 204", rec.Code, rec.Body.String())
	}
	if repo.saved == nil || repo.saved.CurrentIdx != 1 || !repo.saved.Shuffled {
		t.Fatalf("saved = %+v, want the request fields persisted", repo.saved)
	}
	apispectest.RequestConforms(t, playbackSpec(t), http.MethodPut, queueStatePath, []byte(body))
}
