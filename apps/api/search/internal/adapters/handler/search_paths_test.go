package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	eventcore "altune/api/search/internal/core/event"
	favoritecore "altune/api/search/internal/core/favorite"
	historycore "altune/api/search/internal/core/history"
	"altune/api/search/internal/ports"
	shellevent "altune/api/search/internal/shell/event"
	shellfavorite "altune/api/search/internal/shell/favorite"
	shellhistory "altune/api/search/internal/shell/history"
	apierror "altune/api/shared/apierror"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/requestuser"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

var (
	discTestUserUUID = uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	discTestUserId   = ids.NewUserId(discTestUserUUID)
	otherTestUserId  = ids.NewUserId(uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"))
)

func signedInAs(userFor func(token string) ids.UserId) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, signedIn := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !signedIn {
				next.ServeHTTP(w, r)
				return
			}
			userId := userFor(token)
			ctx := logging.ContextWithSubjectUser(requestuser.ContextWithUserID(r.Context(), userId), userId.String())
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

var discAsTestUser = signedInAs(func(string) ids.UserId { return discTestUserId })

var discAsTokenUser = signedInAs(func(token string) ids.UserId {
	if token == "other" {
		return otherTestUserId
	}
	return discTestUserId
})

const mobileOutboxEventID = "3f2b8c1e-9a4d-4e6f-b1c2-7d8e9f0a1b2c"

var errStoreFailed = errors.New("store failed")

type fakeSearchHistoryRepo struct {
	entries   []*historycore.SearchHistoryEntry
	err       error
	lastLimit int
}

func (r *fakeSearchHistoryRepo) Insert(_ context.Context, entry *historycore.SearchHistoryEntry) error {
	if r.err != nil {
		return r.err
	}
	r.entries = append(r.entries, entry)
	return nil
}

func (r *fakeSearchHistoryRepo) TrimToN(context.Context, ids.UserId, int) error {
	return nil
}

func (r *fakeSearchHistoryRepo) ListDistinctRecent(_ context.Context, _ ids.UserId, limit int) ([]*historycore.SearchHistoryEntry, error) {
	r.lastLimit = limit
	if r.err != nil {
		return nil, r.err
	}
	return r.entries[:min(limit, len(r.entries))], nil
}

func (r *fakeSearchHistoryRepo) EraseSearchTextForUser(context.Context, ids.UserId) error {
	if r.err != nil {
		return r.err
	}
	r.entries = nil
	return nil
}

func discServe(t *testing.T, router chi.Router, method, path string, body io.Reader) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, body)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer fake-token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func serveAs(t *testing.T, router chi.Router, token, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func discJsonBody(t *testing.T, v any) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	if err := json.NewEncoder(buf).Encode(v); err != nil {
		t.Fatalf("discJsonBody: %v", err)
	}
	return buf
}

func discDecodeJSON(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.NewDecoder(rec.Body).Decode(dst); err != nil {
		t.Fatalf("discDecodeJSON: %v (body: %s)", err, rec.Body.String())
	}
}

func discAssertStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Errorf("status = %d, want %d (body: %s)", rec.Code, want, rec.Body.String())
	}
}

func assertErrorCode(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	discAssertStatus(t, rec, wantStatus)
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("Content-Type = %q, want application/problem+json", ct)
	}
	var resp httpserver.Problem
	discDecodeJSON(t, rec, &resp)
	if resp.Code != wantCode {
		t.Errorf("code = %q, want %q (detail: %q)", resp.Code, wantCode, resp.Detail)
	}
}

func assertRateLimited(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Header().Get("Retry-After") == "" {
		t.Error("throttled response has no Retry-After header")
	}
	assertErrorCode(t, rec, http.StatusTooManyRequests, "discovery.rate_limited")
}

func captureLogs(t *testing.T) *logging.RingBuffer {
	t.Helper()
	return logging.CaptureRing(t, "info")
}

func findRecord(ring *logging.RingBuffer, msg string) (logging.CapturedRecord, bool) {
	for _, r := range ring.Snapshot() {
		if r.Message == msg {
			return r, true
		}
	}
	return logging.CapturedRecord{}, false
}

type searchPaths struct {
	router    chi.Router
	history   *fakeSearchHistoryRepo
	favorites *memory.FakeFavoritesRepo
	events    *memory.FakeEventStore
}

type pathsSetup struct {
	limits       handler.DiscoveryRateLimits
	now          clock.Func
	signIn       func(http.Handler) http.Handler
	favorites    ports.FavoritesRepository
	clientEvents handler.ClientEventSink
}

func newSearchPaths(t *testing.T) searchPaths {
	t.Helper()
	return newSearchPathsWith(t, pathsSetup{})
}

func newSearchPathsWith(t *testing.T, setup pathsSetup) searchPaths {
	t.Helper()
	p := searchPaths{history: &fakeSearchHistoryRepo{}, favorites: &memory.FakeFavoritesRepo{}, events: &memory.FakeEventStore{}}
	signIn := setup.signIn
	if signIn == nil {
		signIn = discAsTestUser
	}
	r := chi.NewRouter()
	r.Use(signIn)
	for _, part := range searchParts(t, p, setup) {
		part.Mount(r)
	}
	p.router = r
	return p
}

func limitOr(limit handler.RequestLimit) handler.RequestLimit {
	if limit.Max == 0 {
		return roomyLimit
	}
	return limit
}

func searchParts(t *testing.T, p searchPaths, setup pathsSetup) []interface{ Mount(chi.Router) } {
	t.Helper()
	now := setup.now
	if now == nil {
		now = clock.Now
	}
	lister, err := shellhistory.NewLister(p.history)
	if err != nil {
		t.Fatalf("NewLister: %v", err)
	}
	history, err := handler.NewHistoryHandler(handler.HistoryServices{
		List:   lister,
		Record: shellhistory.MustNewRecorder(p.history, clock.Now, ids.Real),
		Clear:  shellhistory.MustNewClearer(p.history, clock.Now),
	}, limitOr(setup.limits.History), now)
	if err != nil {
		t.Fatalf("NewHistoryHandler: %v", err)
	}
	var favoritesRepo ports.FavoritesRepository = p.favorites
	if setup.favorites != nil {
		favoritesRepo = setup.favorites
	}
	favorites, err := shellfavorite.New(favoritesRepo)
	if err != nil {
		t.Fatalf("favorite.New: %v", err)
	}
	favorite, err := handler.NewFavoriteHandler(favorites, limitOr(setup.limits.Favorites), now)
	if err != nil {
		t.Fatalf("NewFavoriteHandler: %v", err)
	}
	recorder, err := shellevent.NewRecorder(p.events, shellevent.NoopActivityFeed{}, clock.Now)
	if err != nil {
		t.Fatalf("NewRecorder: %v", err)
	}
	var sink handler.ClientEventSink = handler.NoClientEvents{}
	if setup.clientEvents != nil {
		sink = setup.clientEvents
	}
	event, err := handler.NewEventHandler(recorder, sink, limitOr(setup.limits.Events), now)
	if err != nil {
		t.Fatalf("NewEventHandler: %v", err)
	}
	return []interface{ Mount(chi.Router) }{history, favorite, event}
}

func problemCode(t *testing.T, body string) string {
	t.Helper()
	var problem struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal([]byte(body), &problem); err != nil {
		t.Fatalf("decode problem %q: %v", body, err)
	}
	return problem.Code
}

func TestSearchHistory_RecordsListsAndClearsUnderTheSearchPath(t *testing.T) {
	p := newSearchPaths(t)

	recorded := discServe(t, p.router, http.MethodPost, "/search/history", strings.NewReader(`{"query":"bohemian rhapsody"}`))
	listed := discServe(t, p.router, http.MethodGet, "/search/history?limit=5", nil)
	cleared := discServe(t, p.router, http.MethodDelete, "/search/history", nil)

	if recorded.Code != http.StatusNoContent || listed.Code != http.StatusOK || cleared.Code != http.StatusNoContent {
		t.Fatalf("statuses = %d, %d, %d; want 204, 200, 204", recorded.Code, listed.Code, cleared.Code)
	}
	var list struct {
		Items []struct {
			Query string `json:"query"`
		} `json:"items"`
	}
	discDecodeJSON(t, listed, &list)
	if len(list.Items) != 1 || list.Items[0].Query != "bohemian rhapsody" {
		t.Errorf("listed %+v, want the one recorded search", list.Items)
	}
	if len(p.history.entries) != 0 {
		t.Errorf("history after the clear = %d entries, want none", len(p.history.entries))
	}
}

func TestSearchHistory_AQueryOfOnlyPunctuationIsStoredAsTheAppsStillSendIt(t *testing.T) {
	p := newSearchPaths(t)

	rec := discServe(t, p.router, http.MethodPost, "/search/history", strings.NewReader(`{"query":"!!"}`))

	if rec.Code != http.StatusNoContent || len(p.history.entries) != 1 || p.history.entries[0].Query != "!!" {
		t.Errorf("status %d, body %s, %d entries; want 204 and the query stored, as at 4870c8d98, since the web and iOS 0.3.2 send it", rec.Code, rec.Body, len(p.history.entries))
	}
}

func TestSearchFavorites_AddsListsAndRemovesUnderTheSearchPath(t *testing.T) {
	p := newSearchPaths(t)
	const body = `{"kind":"track","title":"Bohemian Rhapsody","subtitle":"Queen","provider":"youtube","external_id":"fJ9rUzIMcZQ"}`

	added := discServe(t, p.router, http.MethodPut, "/search/favorites", strings.NewReader(body))
	listed := discServe(t, p.router, http.MethodGet, "/search/favorites", nil)
	removed := discServe(t, p.router, http.MethodDelete, "/search/favorites", strings.NewReader(body))

	if added.Code != http.StatusOK || listed.Code != http.StatusOK || removed.Code != http.StatusNoContent {
		t.Fatalf("statuses = %d, %d, %d; want 200, 200, 204", added.Code, listed.Code, removed.Code)
	}
	if len(p.favorites.Added) != 1 || p.favorites.Added[0].ExternalID != "fJ9rUzIMcZQ" || p.favorites.Added[0].Provider != core.ProviderYouTube {
		t.Errorf("added %+v, want the YouTube song", p.favorites.Added)
	}
	if len(p.favorites.Removed) != 1 || p.favorites.Removed[0] != "track|"+favoritecore.FavoriteKey(core.ResultKindTrack, "Bohemian Rhapsody", "Queen") {
		t.Errorf("removed %v, want the song's key", p.favorites.Removed)
	}
}

func TestSearchFavorites_AFavoriteWithNoTitleIsAnInvalidFavorite(t *testing.T) {
	p := newSearchPaths(t)

	rec := discServe(t, p.router, http.MethodPut, "/search/favorites", strings.NewReader(`{"kind":"track","subtitle":"Queen"}`))

	if rec.Code != http.StatusBadRequest || problemCode(t, rec.Body.String()) != apierror.CodeDiscoveryInvalidFavorite.String() {
		t.Errorf("status %d, body %s; want 400 search.invalid_favorite", rec.Code, rec.Body)
	}
	if len(p.favorites.Added) != 0 {
		t.Errorf("stored %+v, want nothing", p.favorites.Added)
	}
}

func TestSearchFavorites_OnlyAYouTubeSourceIsKnown(t *testing.T) {
	p := newSearchPaths(t)

	rec := discServe(t, p.router, http.MethodPut, "/search/favorites",
		strings.NewReader(`{"kind":"track","title":"Bohemian Rhapsody","subtitle":"Queen","provider":"deezer","external_id":"9997018"}`))

	if rec.Code != http.StatusBadRequest || problemCode(t, rec.Body.String()) != apierror.CodeDiscoveryInvalidFavorite.String() {
		t.Errorf("status %d, body %s; want 400 search.invalid_favorite", rec.Code, rec.Body)
	}
	if len(p.favorites.Added) != 0 {
		t.Errorf("stored %+v, want nothing", p.favorites.Added)
	}
}

func TestSearchFavorites_RemovingAStoredDeezerFavoriteIgnoresItsSource(t *testing.T) {
	p := newSearchPaths(t)

	rec := discServe(t, p.router, http.MethodDelete, "/search/favorites",
		strings.NewReader(`{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar","provider":"deezer","external_id":"42"}`))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d, body %s; want 204", rec.Code, rec.Body)
	}
	if len(p.favorites.Removed) != 1 || p.favorites.Removed[0] != "album|"+favoritecore.FavoriteKey(core.ResultKindAlbum, "DAMN.", "Kendrick Lamar") {
		t.Errorf("removed %v, want the album's key", p.favorites.Removed)
	}
}

func TestSearchFavorites_TheListLeavesOutASourceNoPageReads(t *testing.T) {
	p := newSearchPaths(t)
	p.favorites.Favorites = []favoritecore.Favorite{
		{Kind: core.ResultKindAlbum, Key: favoritecore.FavoriteKey(core.ResultKindAlbum, "DAMN.", "Kendrick Lamar"), Title: "DAMN.", Subtitle: "Kendrick Lamar", Provider: core.ProviderDeezer, ExternalID: "42"},
		{Kind: core.ResultKindArtist, Key: favoritecore.FavoriteKey(core.ResultKindArtist, "Queen", ""), Title: "Queen", Provider: core.ProviderYouTube, ExternalID: "UCiMhD4jzUqG-IgPzUmmytRQ"},
	}

	rec := discServe(t, p.router, http.MethodGet, "/search/favorites", nil)

	var list struct {
		Items []struct {
			Title      string  `json:"title"`
			Provider   *string `json:"provider"`
			ExternalID *string `json:"external_id"`
		} `json:"items"`
	}
	discDecodeJSON(t, rec, &list)
	if len(list.Items) != 2 {
		t.Fatalf("listed %+v, want both favourites", list.Items)
	}
	if damn := list.Items[0]; damn.Title != "DAMN." || damn.Provider != nil || damn.ExternalID != nil {
		t.Errorf("the Deezer album = %+v, want its title with no source, so it opens as a search", damn)
	}
	if queen := list.Items[1]; queen.Provider == nil || *queen.Provider != "youtube" || queen.ExternalID == nil || *queen.ExternalID != "UCiMhD4jzUqG-IgPzUmmytRQ" {
		t.Errorf("the YouTube artist = %+v, want its youtube source kept", queen)
	}
}

func TestSearchEvents_AWrongAlbumReportIsStored(t *testing.T) {
	p := newSearchPaths(t)
	body := map[string]any{
		"type": "wrong_album", "event_id": mobileOutboxEventID,
		"payload": map[string]any{"kind": "track", "provider": "youtube", "external_id": "fJ9rUzIMcZQ", "result_signature": "track|bohemian rhapsody|queen"},
	}

	rec := discServe(t, p.router, http.MethodPost, "/search/events", discJsonBody(t, body))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d, body %s; want 204", rec.Code, rec.Body)
	}
	if len(p.events.Events) != 1 || p.events.Events[0].Type != eventcore.InteractionTypeWrongAlbum {
		t.Errorf("stored %+v, want one wrong_album event", p.events.Events)
	}
}

func TestSearchParts_EachHandlerRefusesAMissingPartOrLimit(t *testing.T) {
	recorder, err := shellevent.NewRecorder(&memory.FakeEventStore{}, shellevent.NoopActivityFeed{}, clock.Now)
	if err != nil {
		t.Fatal(err)
	}
	favorites, err := shellfavorite.New(&memory.FakeFavoritesRepo{})
	if err != nil {
		t.Fatal(err)
	}
	refusals := map[string]func() bool{
		"history without its services": func() bool {
			_, err := handler.NewHistoryHandler(handler.HistoryServices{}, roomyLimit, clock.Now)
			return err != nil
		},
		"favourites without a service": func() bool {
			_, err := handler.NewFavoriteHandler(nil, roomyLimit, clock.Now)
			return err != nil
		},
		"favourites without a limit": func() bool {
			_, err := handler.NewFavoriteHandler(favorites, handler.RequestLimit{}, clock.Now)
			return err != nil
		},
		"events without a recorder": func() bool {
			_, err := handler.NewEventHandler(nil, handler.NoClientEvents{}, roomyLimit, clock.Now)
			return err != nil
		},
		"events without a client sink": func() bool {
			_, err := handler.NewEventHandler(recorder, nil, roomyLimit, clock.Now)
			return err != nil
		},
		"events without a clock": func() bool {
			_, err := handler.NewEventHandler(recorder, handler.NoClientEvents{}, roomyLimit, nil)
			return err != nil
		},
	}
	for name, refused := range refusals {
		if !refused() {
			t.Errorf("%s was built, want a refusal", name)
		}
	}
}

func TestSearchEvents_AnUnknownTypeIsRefused(t *testing.T) {
	p := newSearchPaths(t)

	rec := discServe(t, p.router, http.MethodPost, "/search/events", strings.NewReader(`{"type":"bogus"}`))

	if rec.Code != http.StatusBadRequest || problemCode(t, rec.Body.String()) != apierror.CodeDiscoveryInvalidEventType.String() {
		t.Errorf("status %d, body %s; want 400 search.invalid_event_type", rec.Code, rec.Body)
	}
}
