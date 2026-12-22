package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	shellfind "altune/api/search/internal/shell/find"
	"altune/api/shared/music"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

var findNow = func() time.Time { return time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC) }

func findRouter(t *testing.T, catalog *memory.LiveCatalog, limit handler.RequestLimit) chi.Router {
	t.Helper()
	finder, err := shellfind.New(catalog)
	if err != nil {
		t.Fatalf("shellfind.New: %v", err)
	}
	h, err := handler.NewFindHandler(finder, limit, findNow)
	if err != nil {
		t.Fatalf("NewFindHandler: %v", err)
	}
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	h.Mount(r)
	return r
}

var roomyLimit = handler.RequestLimit{Max: 60, Window: time.Minute}

func ytLink(id string) core.ProviderLink {
	return core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: core.ProviderExternalID(id), URL: "https://music.youtube.com/watch?v=" + id}
}

func findPath(q string) string { return "/search?q=" + url.QueryEscape(q) }

func TestFind_AnswersTheTopResultAndASectionPerKindForATypedQuery(t *testing.T) {
	catalog := &memory.LiveCatalog{Items: []find.Item{
		{Kind: find.KindTrack, Title: "back to friends", Artists: []string{"sombr"}, Length: music.KnownTrackLength(200), Source: ytLink("song")},
		{Kind: find.KindTrack, Title: "back to friends", Artists: []string{"sombr"}, Length: music.KnownTrackLength(203), Image: "https://i.ytimg.com/btf.jpg", Source: ytLink("video")},
		{Kind: find.KindAlbum, Title: "I Barely Know Her", Artists: []string{"sombr"}, Year: 2025, Release: core.RecordTypeAlbum, Source: ytLink("MPREb_Va0lfSWvZTo")},
		{Kind: find.KindArtist, Title: "sombr", Source: ytLink("UCyI0V6RmULLsRxegMTCmkWQ")},
	}}

	rec := discServe(t, findRouter(t, catalog, roomyLimit), http.MethodGet, findPath("sombr"), nil)

	discAssertStatus(t, rec, http.StatusOK)
	var body handler.FindResponse
	discDecodeJSON(t, rec, &body)
	if body.Query != "sombr" {
		t.Errorf("query = %q, want sombr", body.Query)
	}
	if body.TopResult == nil || body.TopResult.Kind != handler.ResultKindNameArtist || body.TopResult.Title != "sombr" {
		t.Fatalf("top_result = %+v, want the artist sombr", body.TopResult)
	}
	if len(body.Sections) != 2 || body.Sections[0].Kind != handler.ResultKindNameTrack || body.Sections[1].Kind != handler.ResultKindNameAlbum {
		t.Fatalf("sections = %+v, want tracks then albums", body.Sections)
	}
	song := body.Sections[0].Items
	if len(song) != 1 || song[0].DurationSeconds != 200 || len(song[0].Sources) != 2 || song[0].ImageURL != "https://i.ytimg.com/btf.jpg" {
		t.Errorf("tracks = %+v, want back to friends once, 200 s long, with both sources and the video's image", song)
	}
	lp := body.Sections[1].Items
	if len(lp) != 1 || lp[0].Year != 2025 || lp[0].RecordType != core.RecordTypeAlbum || len(lp[0].Artists) != 1 || lp[0].Artists[0] != "sombr" {
		t.Errorf("albums = %+v, want I Barely Know Her, an album of 2025 by sombr", lp)
	}
}

func TestFind_AMissingQueryIsQRequired(t *testing.T) {
	rec := discServe(t, findRouter(t, &memory.LiveCatalog{}, roomyLimit), http.MethodGet, "/search", nil)

	assertErrorCode(t, rec, http.StatusBadRequest, "discovery.q_required")
}

func TestFind_AQueryOfOnlySpacesIsQRequired(t *testing.T) {
	rec := discServe(t, findRouter(t, &memory.LiveCatalog{}, roomyLimit), http.MethodGet, findPath("   "), nil)

	assertErrorCode(t, rec, http.StatusBadRequest, "discovery.q_required")
}

func TestFind_AQueryOfTwoHundredAndOneCharactersIsAnInvalidParam(t *testing.T) {
	rec := discServe(t, findRouter(t, &memory.LiveCatalog{}, roomyLimit), http.MethodGet, findPath(strings.Repeat("a", 201)), nil)

	assertErrorCode(t, rec, http.StatusBadRequest, "discovery.invalid_param")
}

func TestFind_NothingFoundIsAnEmptyAnswerNotAnError(t *testing.T) {
	rec := discServe(t, findRouter(t, &memory.LiveCatalog{}, roomyLimit), http.MethodGet, findPath("zzqx"), nil)

	discAssertStatus(t, rec, http.StatusOK)
	var body handler.FindResponse
	discDecodeJSON(t, rec, &body)
	if body.TopResult != nil || body.Sections == nil || len(body.Sections) != 0 {
		t.Errorf("answer = top %+v, sections %+v; want no top and an empty section list", body.TopResult, body.Sections)
	}
}

func TestFind_ATimedOutSourceIsAProviderTimeoutNotAnEmptyAnswer(t *testing.T) {
	catalog := &memory.LiveCatalog{Err: &find.SourceError{Reason: find.SourceTimedOut, Err: errors.New("deadline")}}

	rec := discServe(t, findRouter(t, catalog, roomyLimit), http.MethodGet, findPath("sombr"), nil)

	assertErrorCode(t, rec, http.StatusGatewayTimeout, "discovery.provider_timeout")
}

func TestFind_ARefusedSourceIsAProviderRateLimit(t *testing.T) {
	catalog := &memory.LiveCatalog{Err: &find.SourceError{Reason: find.SourceRefused, Err: errors.New("429")}}

	rec := discServe(t, findRouter(t, catalog, roomyLimit), http.MethodGet, findPath("sombr"), nil)

	assertErrorCode(t, rec, http.StatusServiceUnavailable, "discovery.provider_rate_limited")
}

func TestFind_AFailedSourceIsAProviderError(t *testing.T) {
	catalog := &memory.LiveCatalog{Err: &find.SourceError{Reason: find.SourceFailed, Err: errors.New("500")}}

	rec := discServe(t, findRouter(t, catalog, roomyLimit), http.MethodGet, findPath("sombr"), nil)

	assertErrorCode(t, rec, http.StatusBadGateway, "discovery.provider_error")
}

func TestFind_ASearchOverTheUsersLimitIsRateLimited(t *testing.T) {
	router := findRouter(t, &memory.LiveCatalog{}, handler.RequestLimit{Max: 2, Window: time.Minute})
	discServe(t, router, http.MethodGet, findPath("one"), nil)
	discServe(t, router, http.MethodGet, findPath("two"), nil)

	rec := discServe(t, router, http.MethodGet, findPath("three"), nil)

	assertErrorCode(t, rec, http.StatusTooManyRequests, "discovery.rate_limited")
}
