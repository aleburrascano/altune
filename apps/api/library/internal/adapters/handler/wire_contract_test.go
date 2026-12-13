package handler_test

import (
	"altune/api/library/internal/adapters/handler"
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/domain"
	"altune/api/library/internal/service"
	"altune/api/library/librarytest"
	"altune/api/shared/apispec"
	"altune/api/shared/apispec/apispectest"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	tracksPath        = "/v1/tracks"
	playlistsPath     = "/v1/playlists"
	playlistPath      = "/v1/playlists/{playlistId}"
	playlistTracksTpl = "/v1/playlists/{playlistId}/tracks"
	playlistBatchTpl  = "/v1/playlists/{playlistId}/tracks/batch"
)

type wireSigner struct {
	*memory.AudioStore
}

func (wireSigner) SignsLinks() bool { return true }

func (wireSigner) PresignGet(_ context.Context, audioRef string, _ time.Duration) (string, error) {
	return "https://signed.example/" + audioRef + "?sig=abc", nil
}

type wireRig struct {
	router chi.Router
	tracks *memory.TrackRepo
	spec   []byte
}

func newWireRig(t *testing.T) *wireRig {
	t.Helper()
	clk := newFakeClock()
	tracks := memory.NewTrackRepo()
	playlists := memory.NewPlaylistRepo()
	playlists.Tracks = tracks
	store := memory.NewAudioStore()
	store.Seed("audio/ok.opus", []byte("opus"))
	resolver := memory.FeaturedResolver{ByTitle: map[string][]domain.FeaturedArtist{"Song": {{Name: "Guest"}}}}
	deps := trackDeps{backfill: service.MustNewBackfillFeaturedService(tracks, tracks, resolver, clk.now, service.BackfillSettings{})}
	audio := handler.MustNewAudioURLHandler(service.MustNewAudioURLService(tracks, wireSigner{store}, clk.now, &librarytest.Metrics{}), clk.now, handler.AudioURLSettings{})
	router := newRouter()
	router.Route("/v1", func(v1 chi.Router) {
		mountTracks(v1, tracks, deps, clk.now)
		mountPlaylists(v1, playlists, tracks, clk.now)
		v1.Mount("/library", handler.NewLibraryHandler(service.NewLibraryLensService(tracks)).Routes())
		audio.Routes(v1)
	})
	spec, err := apispec.Build(router)
	if err != nil {
		t.Fatalf("Build the library spec: %v", err)
	}
	return &wireRig{router: router, tracks: tracks, spec: spec}
}

func (rig *wireRig) conformingBody(t *testing.T, method, specPath string, body any) io.Reader {
	t.Helper()
	if body == nil {
		return nil
	}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal the %s %s request: %v", method, specPath, err)
	}
	apispectest.RequestConforms(t, rig.spec, method, specPath, raw)
	return bytes.NewReader(raw)
}

func (rig *wireRig) exchange(t *testing.T, method, path, specPath string, body any, wantStatus int) []byte {
	t.Helper()
	rec := request(t, rig.router, method, path, rig.conformingBody(t, method, specPath, body))
	if rec.Code != wantStatus {
		t.Fatalf("%s %s status = %d, want %d (body: %s)", method, path, rec.Code, wantStatus, rec.Body.String())
	}
	if wantStatus != http.StatusNoContent {
		apispectest.ResponseConforms(t, rig.spec, method, specPath, wantStatus, rec.Body.Bytes())
	}
	return rec.Body.Bytes()
}

func wireTrackBody() map[string]any {
	return map[string]any{
		"title":            "Song",
		"artist":           "Artist",
		"album":            "Album",
		"duration_seconds": 215.5,
		"artwork_url":      "https://example.com/art.jpg",
		"isrc":             "USRC17607839",
		"year":             2020,
		"genre":            "Rock",
		"album_artist":     "Artist",
		"track_number":     3,
		"featured_artists": []map[string]any{{"name": "Guest", "mbid": "5b11f4ce-a62d-471e-81fc-a69a8278c7da", "deezer_id": 42}},
		"source_url":       "https://soundcloud.com/artist/song",
		"mbid":             "9d2e8d0a-2e5b-4f2f-9c7c-4f3d5b7a1c11",
		"explicit":         false,
		"sources":          []map[string]any{{"provider": "deezer", "external_id": "12345"}},
	}
}

func decodeID(t *testing.T, raw []byte) string {
	t.Helper()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &created); err != nil || created.ID == "" {
		t.Fatalf("decode the id of %s: %v", raw, err)
	}
	return created.ID
}

func (rig *wireRig) createWireTrack(t *testing.T) string {
	t.Helper()
	return decodeID(t, rig.exchange(t, http.MethodPost, "/v1/tracks", tracksPath, wireTrackBody(), http.StatusCreated))
}

func (rig *wireRig) createWirePlaylist(t *testing.T) string {
	t.Helper()
	return decodeID(t, rig.exchange(t, http.MethodPost, "/v1/playlists", playlistsPath, map[string]any{"name": "Road trip"}, http.StatusCreated))
}

func (rig *wireRig) addToPlaylist(t *testing.T, playlistID, trackID string) {
	t.Helper()
	rig.exchange(t, http.MethodPost, "/v1/playlists/"+playlistID+"/tracks/batch", playlistBatchTpl, map[string]any{"track_ids": []string{trackID}}, http.StatusOK)
}

func TestWire_CreateTrackAnswersTheTrackResponseTheClientDecodes(t *testing.T) {
	rig := newWireRig(t)

	out := rig.exchange(t, http.MethodPost, "/v1/tracks", tracksPath, wireTrackBody(), http.StatusCreated)

	for _, want := range []string{`"title":"Song"`, `"acquisition_status":"pending"`, `"featured_artists":[{"name":"Guest"`, `"track_number":3`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("body = %s, want it to carry %s", out, want)
		}
	}
	if strings.Contains(string(out), "audio_ref") {
		t.Errorf("body = %s, want audio_ref kept server side", out)
	}
}

func TestWire_CreateTrackAgainAnswersTheSameTrackWithOK(t *testing.T) {
	rig := newWireRig(t)
	first := rig.createWireTrack(t)

	out := rig.exchange(t, http.MethodPost, "/v1/tracks", tracksPath, wireTrackBody(), http.StatusOK)

	if got := decodeID(t, out); got != first {
		t.Errorf("id = %s, want the first track %s", got, first)
	}
}

func TestWire_ListTracksAnswersTheListEnvelopeOfTrackResponses(t *testing.T) {
	rig := newWireRig(t)
	rig.createWireTrack(t)

	out := rig.exchange(t, http.MethodGet, "/v1/tracks", tracksPath, nil, http.StatusOK)

	var listed struct {
		Items []json.RawMessage `json:"items"`
		Total int               `json:"total"`
	}
	if err := json.Unmarshal(out, &listed); err != nil || len(listed.Items) != 1 || listed.Total != 1 {
		t.Fatalf("listing = %s (%v), want one track and a total of 1", out, err)
	}
}

func TestWire_ListTracksFeaturingAnswersTheSameEnvelopeAsTheListing(t *testing.T) {
	rig := newWireRig(t)
	rig.createWireTrack(t)

	out := rig.exchange(t, http.MethodGet, "/v1/tracks/featuring?name=Guest&mbid=5b11f4ce-a62d-471e-81fc-a69a8278c7da&deezer_id=42", "/v1/tracks/featuring", nil, http.StatusOK)

	var listed struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(out, &listed); err != nil || len(listed.Items) != 1 {
		t.Fatalf("featuring listing = %s (%v), want one track", out, err)
	}
}

func TestWire_TrackStatusAnswersTheAcquisitionStatus(t *testing.T) {
	rig := newWireRig(t)
	trackID := rig.createWireTrack(t)

	out := rig.exchange(t, http.MethodGet, "/v1/tracks/"+trackID+"/status", "/v1/tracks/{trackId}/status", nil, http.StatusOK)

	if !strings.Contains(string(out), `"acquisition_status":"pending"`) {
		t.Errorf("body = %s, want a pending acquisition status", out)
	}
}

func TestWire_SetTrackNumberAcceptsItsRequest(t *testing.T) {
	rig := newWireRig(t)
	trackID := rig.createWireTrack(t)

	rig.exchange(t, http.MethodPatch, "/v1/tracks/"+trackID+"/track-number", "/v1/tracks/{trackId}/track-number", map[string]any{"track_number": 4}, http.StatusNoContent)
}

func TestWire_FeaturedBackfillAnswersTheProgressTheClientDecodes(t *testing.T) {
	rig := newWireRig(t)
	rig.createWireTrack(t)

	out := rig.exchange(t, http.MethodPost, "/v1/tracks/featured-backfill", "/v1/tracks/featured-backfill", nil, http.StatusOK)

	if !strings.Contains(string(out), `"scanned":1`) {
		t.Errorf("body = %s, want one scanned track", out)
	}
}

func TestWire_AudioURLsAnswersTheResolvedUrlsWithTheirExpiry(t *testing.T) {
	rig := newWireRig(t)
	track := librarytest.SeedReadyTrack(t, rig.tracks, librarytest.UserId(), "Ready", "Artist", "Album", "audio/ok.opus")

	out := rig.exchange(t, http.MethodPost, "/v1/audio-urls", "/v1/audio-urls", map[string]any{"track_ids": []string{track.ID().UUID().String()}}, http.StatusOK)

	for _, want := range []string{`"track_id":"` + track.ID().UUID().String() + `"`, `"expires_at":"`, `"prefetch_enabled":true`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("body = %s, want it to carry %s", out, want)
		}
	}
}

func TestWire_LibraryAlbumsAnswersTheGroupedListEnvelope(t *testing.T) {
	rig := newWireRig(t)
	rig.createWireTrack(t)

	out := rig.exchange(t, http.MethodGet, "/v1/library/albums", "/v1/library/albums", nil, http.StatusOK)

	if !strings.Contains(string(out), `"album":"Album"`) || strings.Contains(string(out), `most_recent_added_at`) {
		t.Errorf("body = %s, want the album group without most_recent_added_at", out)
	}
}

func TestWire_LibraryArtistsAnswersTheGroupedListEnvelope(t *testing.T) {
	rig := newWireRig(t)
	rig.createWireTrack(t)

	out := rig.exchange(t, http.MethodGet, "/v1/library/artists", "/v1/library/artists", nil, http.StatusOK)

	if !strings.Contains(string(out), `"artist":"Artist"`) || strings.Contains(string(out), `most_recent_added_at`) {
		t.Errorf("body = %s, want the artist group without most_recent_added_at", out)
	}
}

func TestWire_EmptyListsAnswerAnEmptyArrayNeverNull(t *testing.T) {
	rig := newWireRig(t)
	for _, path := range []string{"/v1/tracks", "/v1/library/albums", "/v1/library/artists", "/v1/playlists", "/v1/tracks/featuring?name=Nobody"} {
		specPath, _, _ := strings.Cut(path, "?")

		out := rig.exchange(t, http.MethodGet, path, specPath, nil, http.StatusOK)

		if !strings.Contains(string(out), `"items":[]`) {
			t.Errorf("GET %s = %s, want an empty items array and never null", path, out)
		}
	}
}

func TestWire_CreatePlaylistAnswersThePlaylistResponse(t *testing.T) {
	rig := newWireRig(t)

	out := rig.exchange(t, http.MethodPost, "/v1/playlists", playlistsPath, map[string]any{"name": "Road trip"}, http.StatusCreated)

	if !strings.Contains(string(out), `"preview_artwork_urls":[]`) {
		t.Errorf("body = %s, want an empty preview list and never null", out)
	}
}

func TestWire_RenamePlaylistAnswersThePlaylistResponse(t *testing.T) {
	rig := newWireRig(t)
	playlistID := rig.createWirePlaylist(t)

	out := rig.exchange(t, http.MethodPatch, "/v1/playlists/"+playlistID, playlistPath, map[string]any{"name": "Night drive"}, http.StatusOK)

	if !strings.Contains(string(out), `"name":"Night drive"`) {
		t.Errorf("body = %s, want the new name", out)
	}
}

func TestWire_AddTrackToPlaylistAcceptsItsRequest(t *testing.T) {
	rig := newWireRig(t)
	playlistID := rig.createWirePlaylist(t)
	trackID := rig.createWireTrack(t)

	rig.exchange(t, http.MethodPost, "/v1/playlists/"+playlistID+"/tracks", playlistTracksTpl, map[string]any{"track_id": trackID}, http.StatusNoContent)
}

func TestWire_AddTracksToPlaylistAnswersTheAddedAndSkippedCounts(t *testing.T) {
	rig := newWireRig(t)
	playlistID := rig.createWirePlaylist(t)
	trackID := rig.createWireTrack(t)

	out := rig.exchange(t, http.MethodPost, "/v1/playlists/"+playlistID+"/tracks/batch", playlistBatchTpl, map[string]any{"track_ids": []string{trackID}}, http.StatusOK)

	if string(bytes.TrimSpace(out)) != `{"added":1,"skipped":0}` {
		t.Errorf("body = %s, want one added and none skipped", out)
	}
}

func TestWire_RemoveTracksFromPlaylistAnswersTheRemovedCount(t *testing.T) {
	rig := newWireRig(t)
	playlistID := rig.createWirePlaylist(t)
	trackID := rig.createWireTrack(t)
	rig.addToPlaylist(t, playlistID, trackID)

	out := rig.exchange(t, http.MethodDelete, "/v1/playlists/"+playlistID+"/tracks", playlistTracksTpl, map[string]any{"track_ids": []string{trackID}}, http.StatusOK)

	if string(bytes.TrimSpace(out)) != `{"removed":1}` {
		t.Errorf("body = %s, want one removed", out)
	}
}

func TestWire_ReorderPlaylistAcceptsItsRequest(t *testing.T) {
	rig := newWireRig(t)
	playlistID := rig.createWirePlaylist(t)
	trackID := rig.createWireTrack(t)
	rig.addToPlaylist(t, playlistID, trackID)

	rig.exchange(t, http.MethodPatch, "/v1/playlists/"+playlistID+"/tracks/reorder", "/v1/playlists/{playlistId}/tracks/reorder", map[string]any{"track_ids": []string{trackID}}, http.StatusNoContent)
}

func TestWire_ListPlaylistsAnswersTheListEnvelopeWithPreviewArtwork(t *testing.T) {
	rig := newWireRig(t)
	playlistID := rig.createWirePlaylist(t)
	rig.addToPlaylist(t, playlistID, rig.createWireTrack(t))

	out := rig.exchange(t, http.MethodGet, "/v1/playlists?limit=10&offset=0", playlistsPath, nil, http.StatusOK)

	if !strings.Contains(string(out), `"preview_artwork_urls":["https://example.com/art.jpg"]`) {
		t.Errorf("body = %s, want the preview artwork", out)
	}
}

func TestWire_GetPlaylistAnswersTheDetailWithItsTracks(t *testing.T) {
	rig := newWireRig(t)
	playlistID := rig.createWirePlaylist(t)
	rig.addToPlaylist(t, playlistID, rig.createWireTrack(t))

	out := rig.exchange(t, http.MethodGet, "/v1/playlists/"+playlistID, playlistPath, nil, http.StatusOK)

	if !strings.Contains(string(out), `"total_duration_seconds":215.5`) || !strings.Contains(string(out), `"tracks":[{`) {
		t.Errorf("body = %s, want the duration and the tracks", out)
	}
}
