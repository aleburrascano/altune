package handler_test

import (
	"altune/api/library/internal/adapters/handler"
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/core"
	"altune/api/library/internal/shell"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHandleListTracks(t *testing.T) {
	tests := []struct {
		name         string
		query        string
		seedCount    int
		wantStatus   int
		wantItemsLen int
		wantTotal    int
		wantHasMore  bool
		wantLimit    int
	}{
		{
			name:         "returns tracks with default limit",
			query:        "",
			seedCount:    2,
			wantStatus:   http.StatusOK,
			wantItemsLen: 2,
			wantTotal:    2,
			wantHasMore:  false,
			wantLimit:    50,
		},
		{
			name:         "respects explicit limit and offset",
			query:        "?limit=1&offset=0",
			seedCount:    3,
			wantStatus:   http.StatusOK,
			wantItemsLen: 1,
			wantTotal:    3,
			wantHasMore:  true,
			wantLimit:    1,
		},
		{
			name:         "empty library returns empty items array",
			query:        "",
			seedCount:    0,
			wantStatus:   http.StatusOK,
			wantItemsLen: 0,
			wantTotal:    0,
			wantHasMore:  false,
			wantLimit:    50,
		},
		{
			name:         "a limit of zero falls back to default",
			query:        "?limit=0",
			seedCount:    1,
			wantStatus:   http.StatusOK,
			wantItemsLen: 1,
			wantTotal:    1,
			wantHasMore:  false,
			wantLimit:    50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			for i := 0; i < tt.seedCount; i++ {
				librarytest.SeedTrack(t, repo, librarytest.UserId(), "Track "+string(rune('A'+i)), "Artist", "Album")
			}
			router := trackRoutes(repo)

			rec := request(t, router, http.MethodGet, "/tracks"+tt.query, nil)

			assertStatus(t, rec, tt.wantStatus)
			assertJSON(t, rec)

			var body handler.ListTracksResponse
			decodeJSON(t, rec, &body)
			got := trackPageShape{Items: len(body.Items), Total: body.Total, HasMore: body.HasMore, Limit: body.Limit}
			if want := (trackPageShape{Items: tt.wantItemsLen, Total: tt.wantTotal, HasMore: tt.wantHasMore, Limit: tt.wantLimit}); got != want {
				t.Errorf("page = %+v, want %+v", got, want)
			}
		})
	}
}

func TestHandleListTracks_FiltersByTheIdentityKeysOfAnAlbumAndAnArtist(t *testing.T) {
	repo := memory.NewTrackRepo()
	user := librarytest.UserId()
	librarytest.SeedTrack(t, repo, user, "Dreams", "Fleetwood Mac", "Rumours")
	librarytest.SeedTrack(t, repo, user, "Gold Dust Woman", "FLEETWOOD  MAC", "RUMOURS")
	librarytest.SeedTrack(t, repo, user, "Rumours", "Other Band", "Rumours")
	librarytest.SeedTrack(t, repo, user, "Halo", "Beyoncé", "I Am")
	router := trackRoutes(repo)

	tests := []struct {
		name  string
		query string
		want  int
	}{
		{"an album and its artist, spelled any way", "?album_key=" + url.QueryEscape("rumours|fleetwood mac"), 2},
		{"an album whatever its artist", "?album_key=" + url.QueryEscape("rumours|"), 3},
		{"an artist spelled without the accent", "?artist_key=beyonce", 1},
		{"an artist the library has none of", "?artist_key=nobody", 0},
		{"no key lists everything", "", 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := request(t, router, http.MethodGet, "/tracks"+tt.query, nil)

			assertStatus(t, rec, http.StatusOK)
			var body handler.ListTracksResponse
			decodeJSON(t, rec, &body)
			if len(body.Items) != tt.want || body.Total != tt.want {
				t.Errorf("items = %d, total = %d, want %d", len(body.Items), body.Total, tt.want)
			}
		})
	}
}

func TestHandleListTracks_IdentityKeyLengthCapped(t *testing.T) {
	router := trackRoutes(memory.NewTrackRepo())
	overCap := strings.Repeat("a", core.MaxLibrarySearchLength+1)

	for _, param := range []string{"album_key", "artist_key"} {
		rec := request(t, router, http.MethodGet, "/tracks?"+param+"="+overCap, nil)

		assertStatus(t, rec, http.StatusBadRequest)
	}
}

type trackResponseShape struct {
	Title     string
	HasID     bool
	HasStatus bool
}

func rawOrJSONBody(t *testing.T, body any) io.Reader {
	t.Helper()
	if raw, ok := body.(string); ok {
		return strings.NewReader(raw)
	}
	return jsonBody(t, body)
}

type trackPageShape struct {
	Items   int
	Total   int
	HasMore bool
	Limit   int
}

func TestHandleCreateTrack(t *testing.T) {
	tests := []struct {
		name       string
		body       any
		seedDedup  bool
		wantStatus int
		wantField  string
	}{
		{
			name: "valid track returns 201 Created",
			body: handler.CreateTrackRequest{
				Title:  "New Track",
				Artist: "New Artist",
			},
			wantStatus: http.StatusCreated,
			wantField:  "New Track",
		},
		{
			name: "dedup hit returns 200 OK",
			body: handler.CreateTrackRequest{
				Title:  "Existing",
				Artist: "Artist",
			},
			seedDedup:  true,
			wantStatus: http.StatusOK,
			wantField:  "Existing",
		},
		{
			name: "missing title returns 400",
			body: handler.CreateTrackRequest{
				Title:  "",
				Artist: "Artist",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "missing artist returns 400",
			body: handler.CreateTrackRequest{
				Title:  "Track",
				Artist: "",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid JSON returns 400",
			body:       "not json{{{",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			if tt.seedDedup {
				librarytest.SeedTrack(t, repo, librarytest.UserId(), "Existing", "Artist", "")
			}
			router := trackRoutesWith(repo, trackDeps{scheduler: &memory.Scheduler{}})

			rec := request(t, router, http.MethodPost, "/tracks", rawOrJSONBody(t, tt.body))

			assertStatus(t, rec, tt.wantStatus)
			if tt.wantStatus != http.StatusCreated && tt.wantStatus != http.StatusOK {
				return
			}
			var resp handler.TrackResponse
			decodeJSON(t, rec, &resp)
			got := trackResponseShape{Title: resp.Title, HasID: resp.ID != uuid.Nil, HasStatus: resp.DownloadStatus != ""}
			if want := (trackResponseShape{Title: tt.wantField, HasID: true, HasStatus: true}); got != want {
				t.Errorf("track response = %+v, want %+v (a real ID and a non-empty acquisition_status)", got, want)
			}
		})
	}
}

func TestHandleDeleteTrack(t *testing.T) {
	tests := []struct {
		name       string
		trackIdFn  func(repo *memory.TrackRepo) string
		wantStatus int
	}{
		{
			name: "existing track returns 204",
			trackIdFn: func(repo *memory.TrackRepo) string {
				track := librarytest.SeedTrack(t, repo, librarytest.UserId(), "To Delete", "Artist", "Album")
				return track.ID().UUID().String()
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name: "not found returns 404",
			trackIdFn: func(repo *memory.TrackRepo) string {
				return ids.Real().String()
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "invalid UUID returns 400",
			trackIdFn: func(repo *memory.TrackRepo) string {
				return "not-a-uuid"
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			trackId := tt.trackIdFn(repo)
			router := trackRoutes(repo)

			rec := request(t, router, http.MethodDelete, "/tracks/"+trackId, nil)

			assertStatus(t, rec, tt.wantStatus)
		})
	}
}

func TestHandleCreateTrack_NulByteRejected(t *testing.T) {
	withNul := "a\x00b"
	tests := []struct {
		name string
		body handler.CreateTrackRequest
	}{
		{"title", handler.CreateTrackRequest{Title: withNul, Artist: "Artist"}},
		{"artist", handler.CreateTrackRequest{Title: "Title", Artist: withNul}},
		{"album", handler.CreateTrackRequest{Title: "Title", Artist: "Artist", Album: &withNul}},
		{"genre", handler.CreateTrackRequest{Title: "Title", Artist: "Artist", Genre: &withNul}},
		{"isrc", handler.CreateTrackRequest{Title: "Title", Artist: "Artist", ISRC: &withNul}},
		{
			"featured artist name",
			handler.CreateTrackRequest{
				Title:           "Title",
				Artist:          "Artist",
				FeaturedArtists: []handler.FeaturedArtistRequest{{Name: withNul}},
			},
		},
		{
			"source url",
			handler.CreateTrackRequest{
				Title:     "Title",
				Artist:    "Artist",
				SourceURL: new("https://example.com/" + withNul),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := trackRoutesWith(memory.NewTrackRepo(), trackDeps{scheduler: &memory.Scheduler{}})

			rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, tt.body))

			assertStatus(t, rec, http.StatusBadRequest)
		})
	}
}

func TestHandleCreateTrack_NulByteInIdempotencyKeyRejected(t *testing.T) {
	router := trackRoutesWith(memory.NewTrackRepo(), trackDeps{scheduler: &memory.Scheduler{}})
	body := handler.CreateTrackRequest{Title: "Title", Artist: "Artist"}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/tracks", jsonBody(t, body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+librarytest.UserId().String())
	req.Header.Set("Idempotency-Key", "a\x00b")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assertStatus(t, rec, http.StatusBadRequest)
}

func TestHandleCreateTrack_ResponseShape(t *testing.T) {
	repo := memory.NewTrackRepo()
	router := trackRoutesWith(repo, trackDeps{scheduler: &memory.Scheduler{}})

	dur := 180.5
	artwork := "https://example.com/art.jpg"
	year := 2024
	genre := "Rock"
	albumArtist := "Various Artists"
	isrc := "USRC12345678"
	body := handler.CreateTrackRequest{
		Title:           "Full Track",
		Artist:          "Full Artist",
		Album:           new("Full Album"),
		DurationSeconds: &dur,
		ArtworkURL:      &artwork,
		Year:            &year,
		Genre:           &genre,
		AlbumArtist:     &albumArtist,
		ISRC:            &isrc,
	}

	rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, body))

	assertStatus(t, rec, http.StatusCreated)

	var raw map[string]json.RawMessage
	decodeJSON(t, rec, &raw)

	requiredFields := []string{"id", "title", "artist", "added_at", "acquisition_status"}
	for _, f := range requiredFields {
		if _, ok := raw[f]; !ok {
			t.Errorf("response missing required field %q", f)
		}
	}
}

func TestHandleCreateTrack_RejectsAnImplausibleDurationBeforeStoring(t *testing.T) {
	for name, seconds := range map[string]float64{
		"negative":       -100,
		"above the cap":  7*24*60*60 + 1,
		"max float":      math.MaxFloat64,
		"negative large": -math.MaxFloat64,
	} {
		t.Run(name, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			router := trackRoutesWith(repo, trackDeps{scheduler: &memory.Scheduler{}})

			rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, handler.CreateTrackRequest{Title: "T", Artist: "A", DurationSeconds: &seconds}))

			assertStatus(t, rec, http.StatusBadRequest)
			if !strings.Contains(rec.Body.String(), "duration_seconds") {
				t.Errorf("body = %s, want it to name duration_seconds", rec.Body.String())
			}
			if len(repo.Tracks) != 0 {
				t.Errorf("stored %d tracks, want none", len(repo.Tracks))
			}
		})
	}
}

func TestHandleCreateTrack_KeepsAFractionalDurationOnTheWire(t *testing.T) {
	router := trackRoutesWith(memory.NewTrackRepo(), trackDeps{scheduler: &memory.Scheduler{}})
	seconds := 215.25

	rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, handler.CreateTrackRequest{Title: "T", Artist: "A", DurationSeconds: &seconds}))

	assertStatus(t, rec, http.StatusCreated)
	var got struct {
		DurationSeconds *float64 `json:"duration_seconds"`
	}
	decodeJSON(t, rec, &got)
	if got.DurationSeconds == nil || *got.DurationSeconds != seconds {
		t.Errorf("duration_seconds = %v, want %v", got.DurationSeconds, seconds)
	}
}

func TestHandleCreateTrackPersistsTrackNumber(t *testing.T) {
	repo := memory.NewTrackRepo()
	router := trackRoutesWith(repo, trackDeps{scheduler: &memory.Scheduler{}})

	trackNumber := 7
	body := handler.CreateTrackRequest{
		Title:       "Dreams",
		Artist:      "Fleetwood Mac",
		Album:       new("Rumours"),
		TrackNumber: &trackNumber,
	}

	rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, body))

	assertStatus(t, rec, http.StatusCreated)

	var resp handler.TrackResponse
	decodeJSON(t, rec, &resp)
	if resp.TrackNumber == nil {
		t.Fatal("track_number was dropped: the client sends it on every album-context save")
	}
	if *resp.TrackNumber != trackNumber {
		t.Errorf("TrackNumber = %d, want %d", *resp.TrackNumber, trackNumber)
	}
}

func TestHandleCreateTrackOmitsTrackNumberWhenAbsent(t *testing.T) {
	repo := memory.NewTrackRepo()
	router := trackRoutesWith(repo, trackDeps{scheduler: &memory.Scheduler{}})

	body := handler.CreateTrackRequest{Title: "Single", Artist: "Artist"}

	rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, body))

	assertStatus(t, rec, http.StatusCreated)

	var resp handler.TrackResponse
	decodeJSON(t, rec, &resp)
	if resp.TrackNumber != nil {
		t.Errorf("TrackNumber = %d, want nil for a track saved outside an album context", *resp.TrackNumber)
	}
}

func TestHandleSetTrackNumber(t *testing.T) {
	ring := logging.CaptureRing(t, "info")

	repo := memory.NewTrackRepo()
	track := librarytest.SeedTrack(t, repo, librarytest.UserId(), "Dreams", "Fleetwood Mac", "Rumours")
	router := trackRoutes(repo)
	path := "/tracks/" + track.ID().UUID().String() + "/track-number"

	rec := request(t, router, http.MethodPatch, path, jsonBody(t, handler.SetTrackNumberRequest{TrackNumber: 3}))
	assertStatus(t, rec, http.StatusNoContent)

	rec = request(t, router, http.MethodPatch, path, jsonBody(t, handler.SetTrackNumberRequest{TrackNumber: 9}))
	assertStatus(t, rec, http.StatusNoContent)

	stored, ok := repo.Tracks[track.ID().String()]
	if !ok || stored == nil || stored.TrackNumber() == nil || *stored.TrackNumber() != 3 {
		t.Fatal("track number must be 3 after the first fill and stay 3 after the second")
	}

	var events []string
	for _, r := range ring.Snapshot() {
		if strings.HasPrefix(r.Message, "track.track_number_") {
			events = append(events, r.Message)
		}
	}
	want := []string{"track.track_number_set", "track.track_number_unchanged"}
	if strings.Join(events, ",") != strings.Join(want, ",") {
		t.Fatalf("logged events = %v, want %v", events, want)
	}
}

func TestHandleSetTrackNumber_NotFound(t *testing.T) {
	repo := memory.NewTrackRepo()
	foreign := librarytest.SeedTrack(t, repo, ids.NewUserId(ids.Real()), "Theirs", "Artist", "Album")
	router := trackRoutes(repo)

	tests := []struct{ name, trackId string }{
		{"nonexistent track", ids.Real().String()},
		{"foreign track", foreign.ID().UUID().String()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := request(t, router, http.MethodPatch, "/tracks/"+tt.trackId+"/track-number",
				jsonBody(t, handler.SetTrackNumberRequest{TrackNumber: 4}))
			assertStatus(t, rec, http.StatusNotFound)
		})
	}
	if foreign.TrackNumber() != nil {
		t.Fatalf("foreign track number = %d, want it left unset", *foreign.TrackNumber())
	}
}

func TestHandleSetTrackNumber_ALostVersionRaceEveryTimeAnswersTemporarilyUnavailable(t *testing.T) {
	repo := memory.NewTrackRepo()
	track := librarytest.SeedTrack(t, repo, librarytest.UserId(), "Dreams", "Fleetwood Mac", "Rumours")
	repo.ErrOnUpdate = core.ErrTrackVersionConflict
	router := trackRoutes(repo)

	rec := request(t, router, http.MethodPatch, "/tracks/"+track.ID().UUID().String()+"/track-number",
		jsonBody(t, handler.SetTrackNumberRequest{TrackNumber: 3}))

	assertStatus(t, rec, http.StatusServiceUnavailable)
	assertErrorCode(t, rec, "catalog.temporarily_unavailable")
}

func featuredDTOs(n int) []handler.FeaturedArtistRequest {
	out := make([]handler.FeaturedArtistRequest, n)
	for i := range out {
		out[i] = handler.FeaturedArtistRequest{Name: fmt.Sprintf("Guest %d", i)}
	}
	return out
}

func TestHandleCreateTrack_RejectsTooManyFeaturedArtists(t *testing.T) {
	repo := memory.NewTrackRepo()
	sched := &memory.Scheduler{}
	router := trackRoutesWith(repo, trackDeps{scheduler: sched})
	body := handler.CreateTrackRequest{Title: "Posse Cut", Artist: "Everyone", FeaturedArtists: featuredDTOs(shell.MaxFeaturedArtistsPerTrack + 1)}

	rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, body))

	assertStatus(t, rec, http.StatusBadRequest)
	if !strings.Contains(rec.Body.String(), "featured_artists") {
		t.Errorf("body = %s, want the featured_artists validation message", rec.Body.String())
	}
	if len(sched.TrackIds) != 0 || len(repo.Tracks) != 0 {
		t.Errorf("scheduled %v and stored %d tracks, want neither", sched.TrackIds, len(repo.Tracks))
	}
}

func TestHandleCreateTrack_AcceptsFeaturedArtistsAtCap(t *testing.T) {
	repo := memory.NewTrackRepo()
	router := trackRoutesWith(repo, trackDeps{scheduler: &memory.Scheduler{}})
	body := handler.CreateTrackRequest{Title: "Posse Cut", Artist: "Everyone", FeaturedArtists: featuredDTOs(shell.MaxFeaturedArtistsPerTrack)}

	rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, body))

	assertStatus(t, rec, http.StatusCreated)
	for _, tr := range repo.Tracks {
		if got := len(tr.FeaturedArtists()); got != shell.MaxFeaturedArtistsPerTrack {
			t.Errorf("stored %d featured artists, want %d", got, shell.MaxFeaturedArtistsPerTrack)
		}
	}
}

func TestHandleCreateTrack_RejectsOversizedFeaturedArtistFields(t *testing.T) {
	longMBID := core.MBID(strings.Repeat("a", 37))
	cases := map[string]handler.FeaturedArtistRequest{
		"name": {Name: strings.Repeat("n", 301)},
		"mbid": {Name: "Guest", MBID: &longMBID},
	}
	for field, dto := range cases {
		t.Run(field, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			sched := &memory.Scheduler{}
			router := trackRoutesWith(repo, trackDeps{scheduler: sched})
			body := handler.CreateTrackRequest{Title: "Song", Artist: "Artist", FeaturedArtists: []handler.FeaturedArtistRequest{dto}}

			rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, body))

			assertStatus(t, rec, http.StatusBadRequest)
			if !strings.Contains(rec.Body.String(), "featured_artists "+field) {
				t.Errorf("body = %s, want the featured_artists %s validation message", rec.Body.String(), field)
			}
			if len(sched.TrackIds) != 0 || len(repo.Tracks) != 0 {
				t.Errorf("scheduled %v and stored %d tracks, want neither", sched.TrackIds, len(repo.Tracks))
			}
		})
	}
}

func TestHandleCreateTrack_RejectsOversizedAlbum(t *testing.T) {
	repo := memory.NewTrackRepo()
	router := trackRoutesWith(repo, trackDeps{scheduler: &memory.Scheduler{}})
	body := handler.CreateTrackRequest{Title: "Song", Artist: "Artist", Album: new(strings.Repeat("a", 301))}

	rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, body))

	assertStatus(t, rec, http.StatusBadRequest)
	if len(repo.Tracks) != 0 {
		t.Errorf("stored %d tracks, want none", len(repo.Tracks))
	}
}

func TestHandleCreateTrack_AcceptsAlbumAtCap(t *testing.T) {
	repo := memory.NewTrackRepo()
	router := trackRoutesWith(repo, trackDeps{scheduler: &memory.Scheduler{}})
	body := handler.CreateTrackRequest{Title: "Song", Artist: "Artist", Album: new(strings.Repeat("a", 300))}

	rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, body))

	assertStatus(t, rec, http.StatusCreated)
}

func TestHandleCreateTrack_AcceptsFeaturedArtistFieldsAtCap(t *testing.T) {
	repo := memory.NewTrackRepo()
	router := trackRoutesWith(repo, trackDeps{scheduler: &memory.Scheduler{}})
	mbid := core.MBID("f27ec8db-af05-4f36-916e-3d57f91ecf5e")
	name := strings.Repeat("n", 300)
	body := handler.CreateTrackRequest{Title: "Song", Artist: "Artist", FeaturedArtists: []handler.FeaturedArtistRequest{{Name: name, MBID: &mbid}}}

	rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, body))

	assertStatus(t, rec, http.StatusCreated)
	if len(repo.Tracks) != 1 {
		t.Fatalf("stored %d tracks, want 1", len(repo.Tracks))
	}
	for _, tr := range repo.Tracks {
		if len(tr.FeaturedArtists()) != 1 || tr.FeaturedArtists()[0].MBID != mbid || tr.FeaturedArtists()[0].Name != name {
			t.Errorf("stored featured artists = %+v, want the submitted one", tr.FeaturedArtists())
		}
	}
}

func TestHandleCreateTrack_RejectsInternalSourceURL(t *testing.T) {
	for _, sourceURL := range []string{
		"http://169.254.169.254/latest/meta-data/",
		"http://127.0.0.1:8080/admin",
		"http://[::1]/",
		"http://10.0.0.1/",
	} {
		t.Run(sourceURL, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			sched := &memory.Scheduler{}
			router := trackRoutesWith(repo, trackDeps{scheduler: sched})
			body := handler.CreateTrackRequest{Title: "Dreams", Artist: "Fleetwood Mac", SourceURL: new(sourceURL)}

			rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, body))

			assertStatus(t, rec, http.StatusBadRequest)
			if !strings.Contains(rec.Body.String(), "public host") {
				t.Errorf("body = %s, want the public-host validation message", rec.Body.String())
			}
			if len(sched.TrackIds) != 0 || len(repo.Tracks) != 0 {
				t.Errorf("scheduled %v and stored %d tracks, want neither", sched.TrackIds, len(repo.Tracks))
			}
		})
	}
}

func TestHandleCreateTrack_SchedulesTheTrackThatCarriesItsPublicSourceURL(t *testing.T) {
	repo := memory.NewTrackRepo()
	sched := &memory.Scheduler{}
	router := trackRoutesWith(repo, trackDeps{scheduler: sched})
	sourceURL := "https://soundcloud.com/fleetwoodmac/dreams"
	body := handler.CreateTrackRequest{Title: "Dreams", Artist: "Fleetwood Mac", SourceURL: new(sourceURL)}

	rec := request(t, router, http.MethodPost, "/tracks", jsonBody(t, body))

	assertStatus(t, rec, http.StatusCreated)
	if len(sched.TrackIds) != 1 {
		t.Fatalf("scheduled %v, want the one new track", sched.TrackIds)
	}
	if got := soundCloudURLOf(repo, sched.TrackIds[0]); got != sourceURL {
		t.Errorf("scheduled track's SoundCloud source = %q, want %q", got, sourceURL)
	}
}

func soundCloudURLOf(repo *memory.TrackRepo, id core.TrackId) string {
	for _, track := range repo.Tracks {
		if track.ID() != id {
			continue
		}
		for _, source := range track.CatalogSources() {
			if source.Provider == "soundcloud" {
				return source.URL
			}
		}
	}
	return ""
}

func TestHandleCreateTrack_RejectsUnencodableDuration(t *testing.T) {
	for _, raw := range []string{"1e400", "-1e400", "1.7976931348623157e308", "1e300", "604801"} {
		t.Run(raw, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			router := trackRoutesWith(repo, trackDeps{scheduler: &memory.Scheduler{}})

			rec := request(t, router, http.MethodPost, "/tracks", createTrackWithRawDuration(raw))

			assertStatus(t, rec, http.StatusBadRequest)
			if len(repo.Tracks) != 0 {
				t.Errorf("stored %d tracks, want none", len(repo.Tracks))
			}
		})
	}
}

func TestHandleCreateTrack_AcceptsMaxDuration(t *testing.T) {
	repo := memory.NewTrackRepo()
	router := trackRoutesWith(repo, trackDeps{scheduler: &memory.Scheduler{}})

	rec := request(t, router, http.MethodPost, "/tracks", createTrackWithRawDuration("604800"))

	assertStatus(t, rec, http.StatusCreated)
}

func createTrackWithRawDuration(raw string) *strings.Reader {
	return strings.NewReader(`{"title":"Dreams","artist":"Fleetwood Mac","duration_seconds":` + raw + `}`)
}

func TestCreateTrack_ThrottlesPerUser(t *testing.T) {
	fake := newFakeClock()
	rig := newThrottledWriteRig(fake.now)
	user := ids.NewUserId(ids.Real())

	for i := range trackWriteBurst {
		rec := rig.createTrack(t, user, fmt.Sprintf("Inside %d", i))
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %d inside the burst must store, got %d (%s)", i, rec.Code, rec.Body.String())
		}
	}
	for i := range 20 {
		assertWriteThrottled(t, rig.createTrack(t, user, fmt.Sprintf("Flood %d", i)), "1")
	}

	if len(rig.tracks.Tracks) != trackWriteBurst {
		t.Fatalf("stored tracks = %d, want %d: a throttled create must not insert", len(rig.tracks.Tracks), trackWriteBurst)
	}

	fake.advance(trackWriteEvery)
	if rec := rig.createTrack(t, user, "After refill"); rec.Code != http.StatusCreated {
		t.Fatalf("a refilled token must admit the next create, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestHandleListTracks_EchoesTheRequestedOffset(t *testing.T) {
	repo := memory.NewTrackRepo()
	for _, title := range []string{"One", "Two", "Three"} {
		librarytest.SeedTrack(t, repo, librarytest.UserId(), title, "Artist", "Album")
	}
	router := trackRoutes(repo)

	rec := request(t, router, http.MethodGet, "/tracks?offset=2", nil)

	assertStatus(t, rec, http.StatusOK)
	var body handler.ListTracksResponse
	decodeJSON(t, rec, &body)
	if body.Offset != 2 || len(body.Items) != 1 {
		t.Fatalf("offset = %d with %d items, want offset 2 echoed with the 1 remaining item", body.Offset, len(body.Items))
	}
}

func TestHandleListTracks_FiltersByTheSearchTerm(t *testing.T) {
	repo := memory.NewTrackRepo()
	librarytest.SeedTrack(t, repo, librarytest.UserId(), "Enter Sandman", "Metallica", "Metallica")
	librarytest.SeedTrack(t, repo, librarytest.UserId(), "Dreams", "Fleetwood Mac", "Rumours")
	router := trackRoutes(repo)

	rec := request(t, router, http.MethodGet, "/tracks?q=metallica", nil)

	assertStatus(t, rec, http.StatusOK)
	var body handler.ListTracksResponse
	decodeJSON(t, rec, &body)
	if body.Total != 1 || len(body.Items) != 1 || body.Items[0].Title != "Enter Sandman" {
		t.Fatalf("search returned total %d, items %+v; want only Enter Sandman", body.Total, body.Items)
	}
}

func TestTrackRoutes_ARefusedCatalogDatabaseAnswersTemporarilyUnavailable(t *testing.T) {
	router := postgresTrackRoutes(refusedPool(t))
	trackPath := "/tracks/" + ids.Real().String()

	t.Run("list tracks", func(t *testing.T) {
		rec := request(t, router, http.MethodGet, "/tracks/", nil)

		assertCatalogTemporarilyUnavailable(t, rec)
	})
	t.Run("delete a track", func(t *testing.T) {
		rec := request(t, router, http.MethodDelete, trackPath, nil)

		assertCatalogTemporarilyUnavailable(t, rec)
	})
	t.Run("set a track number", func(t *testing.T) {
		rec := request(t, router, http.MethodPatch, trackPath+"/track-number", jsonBody(t, handler.SetTrackNumberRequest{TrackNumber: 3}))

		assertCatalogTemporarilyUnavailable(t, rec)
	})
}

func TestHandleCreateTrack_AnInsertStalledBehindAnotherWriterAnswersTemporarilyUnavailable(t *testing.T) {
	pool := dbtest.Pool(t)
	user := ids.NewUserId(ids.Real())
	holdUncommittedTrack(t, user, "Held Title", "Held Artist", "Held Album")
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	body := jsonBody(t, map[string]string{"title": "Held Title", "artist": "Held Artist", "album": "Held Album"})
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/tracks/", body)
	req.Header.Set("Content-Type", "application/json")

	rec := sendAs(postgresTrackRoutes(pool), req, user)

	assertCatalogTemporarilyUnavailable(t, rec)
}

func holdUncommittedTrack(t *testing.T, user ids.UserId, title, artist, album string) {
	t.Helper()
	track := librarytest.Track(t, librarytest.WithUser(user), librarytest.WithTitle(title), librarytest.WithArtist(artist), librarytest.WithAlbum(album))
	if _, err := dbtest.Tx(t).Exec(t.Context(),
		`INSERT INTO tracks (id, user_id, title, artist, dedup_key, acquisition_status) VALUES ($1, $2, $3, $4, $5, 'pending')`,
		track.ID().UUID(), user.UUID(), title, artist, track.DedupKey(),
	); err != nil {
		t.Fatalf("hold track: %v", err)
	}
}

func TestCatalogRoutes_OnlyATransientRepositoryErrorAnswersTemporarilyUnavailable(t *testing.T) {
	trackPath := "/tracks/" + ids.Real().String()
	routes := []struct {
		name, method, path, op string
		body                   any
	}{
		{"list tracks", http.MethodGet, "/tracks/", "list tracks", nil},
		{"add a track", http.MethodPost, "/tracks/", "add track", map[string]string{"title": "Title", "artist": "Artist", "album": "Album"}},
		{"delete a track", http.MethodDelete, trackPath, "delete track", nil},
		{"set a track number", http.MethodPatch, trackPath + "/track-number", "set track number", handler.SetTrackNumberRequest{TrackNumber: 3}},
		{"resolve audio urls", http.MethodPost, "/audio-urls", "resolve audio urls", resolveRequest{TrackIDs: []string{ids.Real().String()}}},
	}
	failures := []struct {
		name      string
		err       error
		status    int
		code      string
		transient bool
	}{
		{"a plain repository error answers 500", errors.New("duplicate key value violates unique constraint"), http.StatusInternalServerError, "internal", false},
		{"a transient repository error answers 503 and is logged", fmt.Errorf("query: %w", core.ErrDBTransient), http.StatusServiceUnavailable, "catalog.temporarily_unavailable", true},
	}
	for _, failure := range failures {
		router := failingRepoRoutes(failure.err)
		for _, route := range routes {
			t.Run(route.name+"/"+failure.name, func(t *testing.T) {
				logs := memory.CaptureAuditLogs(t)

				rec := request(t, router, route.method, route.path, optionalJSONBody(t, route.body))

				assertStatus(t, rec, failure.status)
				assertErrorCode(t, rec, failure.code)
				if !failure.transient {
					return
				}
				requireTransientLogged(t, logs, route.op, failure.err)
			})
		}
	}
}

func optionalJSONBody(t *testing.T, body any) io.Reader {
	t.Helper()
	if body == nil {
		return nil
	}
	return jsonBody(t, body)
}

func requireTransientLogged(t *testing.T, logs *memory.AuditCapture, op string, repoErr error) {
	t.Helper()
	entry := logs.Find(t, "catalog.db_transient")
	if got := entry.Attrs["op"]; got != op {
		t.Errorf("catalog.db_transient op = %q, want %q", got, op)
	}
	if cause := entry.Attrs["error"]; !strings.Contains(cause, repoErr.Error()) {
		t.Errorf("catalog.db_transient error = %q, want the repository error %q", cause, repoErr)
	}
}

func seededStatusRig(t *testing.T, facts *memory.TrackFacts) (*memory.TrackRepo, core.TrackId, func() (map[string]any, int)) {
	t.Helper()
	repo := memory.NewTrackRepo()
	trackId := librarytest.SeedTrack(t, repo, librarytest.UserId(), "Title", "Artist", "Album").ID()
	get := func() (map[string]any, int) {
		router := newRouter()
		mountTracks(router, repo, trackDeps{facts: facts}, clock.Now)
		rec := request(t, router, http.MethodGet, "/tracks/"+trackId.String()+"/status", nil)
		var body map[string]any
		if rec.Code == http.StatusOK {
			decodeJSON(t, rec, &body)
		}
		return body, rec.Code
	}
	return repo, trackId, get
}

func TestTrackStatus_CarriesTheStoredOutcome(t *testing.T) {
	facts := memory.NewTrackFacts()
	_, trackId, get := seededStatusRig(t, facts)
	facts.Facts[trackId] = core.AcquisitionFacts{
		CompletedAt:     time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
		ElapsedMs:       9000,
		StageMs:         map[core.StageName]int64{core.StageQueue: 120, core.StageSearch: 800, core.StageDownload: 3000},
		SourceCodec:     "opus",
		SourceKbps:      160,
		TargetSeconds:   215,
		MeasuredSeconds: 214.5,
		StoredBytes:     5_000_000,
	}

	body, code := get()

	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	got, ok := body["server_facts"].(map[string]any)
	if !ok {
		t.Fatalf("server_facts missing from %v", body)
	}
	want := map[string]any{
		"completed_at": "2026-12-01T10:00:00Z", "elapsed_ms": 9000.0,
		"queue_wait_ms": 120.0, "search_ms": 800.0, "download_ms": 3000.0,
		"source_codec": "opus", "source_kbps": 160.0,
		"target_seconds": 215.0, "measured_seconds": 214.5, "stored_bytes": 5_000_000.0,
	}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("server_facts.%s = %v, want %v", key, got[key], value)
		}
	}
	if _, present := got["select_ms"]; present {
		t.Errorf("select_ms is present although the outcome has no select stage: %v", got)
	}
}

func statusWithAttempt(t *testing.T, attempt core.DownloadAttempt, readErr error) map[string]any {
	t.Helper()
	repo, attempts := memory.NewTrackRepo(), memory.NewDownloadAttempts()
	track := librarytest.SeedReadyTrack(t, repo, librarytest.UserId(), "Title", "Artist", "Album", "audio/ok.opus")
	attempts.Attempts[track.ID()], attempts.ErrOnRead = attempt, readErr

	rec := request(t, trackRoutesWith(repo, trackDeps{attempts: attempts}), http.MethodGet, "/tracks/"+track.ID().String()+"/status", nil)

	var body map[string]any
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	decodeJSON(t, rec, &body)
	if body["acquisition_status"] != "ready" {
		t.Errorf("acquisition_status = %v, want ready as before", body["acquisition_status"])
	}
	return body
}

func TestTrackStatus_AReplaceThatStillRunsIsSaidBesideReadyWithItsAttempt(t *testing.T) {
	body := statusWithAttempt(t, core.DownloadAttempt{Number: 6, IsRunning: true}, nil)

	if body["attempt"] != 6.0 || body["is_running"] != true {
		t.Errorf("attempt = %v, is_running = %v, want attempt 6 running", body["attempt"], body["is_running"])
	}
}

func TestTrackStatus_AnEndedAttemptIsNamedAndNotSaidToRun(t *testing.T) {
	body := statusWithAttempt(t, core.DownloadAttempt{Number: 6}, nil)

	if _, isSaid := body["is_running"]; body["attempt"] != 6.0 || isSaid {
		t.Errorf("attempt = %v, is_running = %v, want attempt 6 and no running", body["attempt"], body["is_running"])
	}
}

func TestTrackStatus_ReadsTheAttemptBeforeTheStatusSoOldNewsNeverCarriesANewerNumber(t *testing.T) {
	repo, attempts := memory.NewTrackRepo(), memory.NewDownloadAttempts()
	track := librarytest.SeedTrack(t, repo, librarytest.UserId(), "Title", "Artist", "Album")
	attempts.Attempts[track.ID()] = core.DownloadAttempt{Number: 6, IsRunning: true}
	attempts.OnRead = func() {
		if err := track.MarkReady("audio/ok.opus", ids.Real); err != nil {
			t.Errorf("MarkReady: %v", err)
		}
	}

	rec := request(t, trackRoutesWith(repo, trackDeps{attempts: attempts}), http.MethodGet, "/tracks/"+track.ID().String()+"/status", nil)

	var body map[string]any
	decodeJSON(t, rec, &body)
	if body["acquisition_status"] != "ready" {
		t.Errorf("acquisition_status = %v, want ready, which the song became just after its attempt was read", body["acquisition_status"])
	}
}

func TestTrackStatus_WithNoKnownAttemptAnswersAsBefore(t *testing.T) {
	for name, readErr := range map[string]error{"never downloaded": nil, "a failed read": errors.New("jobs table unavailable")} {
		t.Run(name, func(t *testing.T) {
			body := statusWithAttempt(t, core.DownloadAttempt{}, readErr)

			for _, field := range []string{"attempt", "is_running"} {
				if value, isSaid := body[field]; isSaid {
					t.Errorf("%s = %v, want it left out", field, value)
				}
			}
		})
	}
}

func TestTrackStatus_WithoutAnOutcomeHasNoServerFacts(t *testing.T) {
	_, _, get := seededStatusRig(t, memory.NewTrackFacts())

	body, code := get()

	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	if _, present := body["server_facts"]; present {
		t.Errorf("server_facts = %v, want none", body["server_facts"])
	}
}

func TestTrackStatus_AFailedFactsReadStillAnswersTheStatus(t *testing.T) {
	facts := memory.NewTrackFacts()
	facts.ErrOnRead = errors.New("outcomes table unavailable")
	_, _, get := seededStatusRig(t, facts)

	body, code := get()

	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	if _, present := body["server_facts"]; present {
		t.Errorf("server_facts = %v, want none", body["server_facts"])
	}
	if _, present := body["acquisition_status"]; !present {
		t.Errorf("acquisition_status missing from %v", body)
	}
}
