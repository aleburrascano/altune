package handler_test

import (
	"altune/api/playback/internal/adapters/handler"
	"altune/api/playback/internal/adapters/memory"
	"altune/api/playback/internal/core"
	"altune/api/playback/playbacktest"
	"altune/api/shared/apispec"
	"altune/api/shared/apispec/apispectest"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"altune/api/shared/requestuser"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/go-chi/chi/v5"
	"pgregory.net/rapid"
)

const (
	queueStatePath     = "/v1/playback/queue-state"
	positionPath       = "/v1/playback/queue-state/position"
	maxDurationSeconds = 1e6
)

func playbackSpec(t *testing.T) []byte {
	t.Helper()
	routes := handler.NewRoutes(newHandler(t, &recordingRepo{}), newLyricsHandler(t, &memory.LyricsSource{}, memory.NewLyricsCache()))
	r := chi.NewRouter()
	r.Route("/v1", routes.Bounded)
	spec, err := apispec.Build(r)
	if err != nil {
		t.Fatalf("Build the playback spec: %v", err)
	}
	return spec
}

func drawStrings(t *rapid.T, label string) []core.TrackID {
	raw := rapid.SliceOf(rapid.String()).Draw(t, label)
	out := make([]core.TrackID, len(raw))
	for i, id := range raw {
		out[i] = core.TrackID(id)
	}
	return out
}

func drawSource(t *rapid.T) handler.QueueSourceRequest {
	kinds := []handler.QueueSourceKind{handler.QueueSourceKindLibrary, handler.QueueSourceKindPlaylist, handler.QueueSourceKindSearch}
	return handler.QueueSourceRequest{
		Kind:       rapid.SampledFrom(kinds).Draw(t, "kind"),
		PlaylistId: core.PlaylistID(rapid.String().Draw(t, "playlist_id")),
		Name:       rapid.String().Draw(t, "name"),
		Query:      rapid.String().Draw(t, "query"),
	}
}

func drawSaveRequest(t *rapid.T) handler.SaveQueueRequest {
	req := handler.SaveQueueRequest{
		TrackIds:     drawStrings(t, "track_ids"),
		CurrentIdx:   rapid.Int().Draw(t, "current_index"),
		PositionMs:   rapid.Int64().Draw(t, "position_ms"),
		Shuffled:     rapid.Bool().Draw(t, "shuffled"),
		RepeatMode:   rapid.String().Draw(t, "repeat_mode"),
		SourceId:     core.SourceID(rapid.String().Draw(t, "source_id")),
		NaturalOrder: drawStrings(t, "natural_order"),
	}
	if rapid.Bool().Draw(t, "has_source") {
		source := drawSource(t)
		req.Source = &source
	}
	return req
}

func drawCurrentTrack(t *rapid.T) *handler.CurrentTrackResponse {
	track := handler.CurrentTrackResponse{
		Id:                core.TrackID(rapid.String().Draw(t, "id")),
		Title:             rapid.String().Draw(t, "title"),
		Artist:            rapid.String().Draw(t, "artist"),
		AcquisitionStatus: rapid.SampledFrom([]music.AcquisitionStatusName{music.AcquisitionStatusPending, music.AcquisitionStatusReady, music.AcquisitionStatusFailed}).Draw(t, "acquisition_status"),
	}
	if rapid.Bool().Draw(t, "has_artwork") {
		artwork := rapid.String().Draw(t, "artwork_url")
		track.ArtworkURL = &artwork
	}
	if rapid.Bool().Draw(t, "has_duration") {
		duration := rapid.Float64Range(0, maxDurationSeconds).Draw(t, "duration_seconds")
		track.DurationSeconds = &duration
	}
	return &track
}

func drawResponse(t *rapid.T) handler.QueueStateResponse {
	sourceID := core.SourceID(rapid.String().Draw(t, "source_id"))
	resp := handler.QueueStateResponse{
		TrackIds:                drawStrings(t, "track_ids"),
		CurrentIdx:              rapid.Int().Draw(t, "current_index"),
		PositionMs:              rapid.Int64().Draw(t, "position_ms"),
		Shuffled:                rapid.Bool().Draw(t, "shuffled"),
		RepeatMode:              rapid.SampledFrom([]handler.RepeatModeName{handler.RepeatModeOff, handler.RepeatModeAll, handler.RepeatModeOne}).Draw(t, "repeat_mode"),
		SourceId:                &sourceID,
		NaturalOrder:            drawStrings(t, "natural_order"),
		CurrentTrackUnavailable: rapid.Bool().Draw(t, "unavailable"),
	}
	if rapid.Bool().Draw(t, "has_source") {
		source := drawSource(t)
		resp.Source = handler.NewQueueSourceDTO(core.QueueSource{
			Kind: core.SourceKind(source.Kind), PlaylistId: source.PlaylistId, Name: source.Name, Query: source.Query,
		})
	}
	if rapid.Bool().Draw(t, "has_track") {
		resp.CurrentTrack = drawCurrentTrack(t)
	}
	return resp
}

func TestOpenAPI_RandomQueueStateResponsesMatchTheSchema(t *testing.T) {
	spec := playbackSpec(t)

	rapid.Check(t, func(rt *rapid.T) {
		body, err := json.Marshal(drawResponse(rt))
		if err != nil {
			rt.Fatalf("marshal: %v", err)
		}

		apispectest.ResponseConforms(rt, spec, http.MethodGet, queueStatePath, http.StatusOK, body)
	})
}

func TestOpenAPI_RandomSaveRequestsMatchTheSchema(t *testing.T) {
	spec := playbackSpec(t)

	rapid.Check(t, func(rt *rapid.T) {
		body, err := json.Marshal(drawSaveRequest(rt))
		if err != nil {
			rt.Fatalf("marshal: %v", err)
		}

		apispectest.RequestConforms(rt, spec, http.MethodPut, queueStatePath, body)
	})
}

func TestOpenAPI_RandomPositionRequestsMatchTheSchema(t *testing.T) {
	spec := playbackSpec(t)

	rapid.Check(t, func(rt *rapid.T) {
		body, err := json.Marshal(handler.SaveQueuePositionRequest{
			CurrentIdx:     rapid.Int().Draw(rt, "current_index"),
			CurrentTrackId: core.TrackID(rapid.String().Draw(rt, "current_track_id")),
			PositionMs:     rapid.Int64().Draw(rt, "position_ms"),
		})
		if err != nil {
			rt.Fatalf("marshal: %v", err)
		}

		apispectest.RequestConforms(rt, spec, http.MethodPut, positionPath, body)
	})
}

func TestOpenAPI_AResponseWithAKeyTheSchemaLacksIsRejected(t *testing.T) {
	spec := playbackSpec(t)
	rec := &failureRecorder{}

	apispectest.ResponseConforms(rec, spec, http.MethodGet, queueStatePath, http.StatusOK, []byte(`{"track_ids":null,"surprise":1}`))

	if len(rec.errs) < 2 {
		t.Errorf("errors = %q, want the null array and the unexpected key reported", rec.errs)
	}
}

type failureRecorder struct{ errs []string }

func (r *failureRecorder) Helper() {}

func (r *failureRecorder) Errorf(format string, args ...any) {
	r.errs = append(r.errs, format)
}

func (r *failureRecorder) Fatalf(format string, args ...any) { panic(format) }

func maybeNil(t *rapid.T, label string) []core.TrackID {
	if rapid.Bool().Draw(t, label+"_nil") {
		return nil
	}
	return drawStrings(t, label)
}

func TestOpenAPI_TheRealHandlerNeverSendsANilArrayWhateverIsStored(t *testing.T) {
	spec := playbackSpec(t)
	lookups := []nowPlayingReader{&playbacktest.NowPlaying{}, artworkNowPlaying{}, bareNowPlaying{}, failingNowPlaying{}}
	sources := []string{"", "library", "search", "search:radiohead", "playlist:5d1c3f0e-6f4e-4f55-9a4e-0d6a2c0c9b11:Road+trip", "mixtape:7"}

	rapid.Check(t, func(rt *rapid.T) {
		repo := &recordingRepo{saved: &core.QueueState{
			TrackIds:     maybeNil(rt, "track_ids"),
			CurrentIdx:   rapid.IntRange(0, 3).Draw(rt, "current_index"),
			PositionMs:   rapid.Int64Range(0, 1e9).Draw(rt, "position_ms"),
			Shuffled:     rapid.Bool().Draw(rt, "shuffled"),
			RepeatMode:   rapid.SampledFrom([]core.RepeatMode{core.RepeatOff, core.RepeatAll, core.RepeatOne}).Draw(rt, "repeat"),
			SourceId:     core.SourceID(rapid.SampledFrom(sources).Draw(rt, "source_id")),
			NaturalOrder: maybeNil(rt, "natural_order"),
		}}
		lookup := rapid.SampledFrom(lookups).Draw(rt, "lookup")
		h := newQueueHandler(t, handler.QueueHandlerDeps{Service: playbacktest.NewQueueService(t, repo, lookup, clock.Now), Limit: roomyQueueSaveLimit(), Clock: clock.Now, Metrics: noopRateLimitMetrics{}})
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/queue-state", nil)
		req = req.WithContext(requestuser.ContextWithUserID(req.Context(), ids.NewUserId(ids.Real())))
		rec := httptest.NewRecorder()

		h.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			rt.Fatalf("status = %d body %q, want 200", rec.Code, rec.Body.String())
		}
		apispectest.ResponseConforms(rt, spec, http.MethodGet, queueStatePath, http.StatusOK, rec.Body.Bytes())
	})
}

func TestOpenAPI_TheSourceKindEnumIsTheConstBlockAlone(t *testing.T) {
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Enum []string `json:"enum"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(playbackSpec(t), &doc); err != nil {
		t.Fatal(err)
	}

	got := doc.Components.Schemas["QueueSourceKind"].Enum

	want := []string{string(core.SourceKindLibrary), string(core.SourceKindPlaylist), string(core.SourceKindSearch)}
	if !slices.Equal(got, want) {
		t.Errorf("QueueSourceKind enum = %v, want %v", got, want)
	}
}
