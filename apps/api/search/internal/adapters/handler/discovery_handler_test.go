package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/search/searchtest"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/requestuser"
	"altune/api/shared/telemetry"
	"bytes"
	"context"
	"encoding/json"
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

type fakeSearchProvider struct {
	name    domain.Provider
	results []domain.SearchResult
	err     error
}

func (p *fakeSearchProvider) Name() domain.Provider { return p.name }
func (p *fakeSearchProvider) Search(_ context.Context, _ string, _ map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	if p.err != nil {
		return nil, p.err
	}
	return p.results, nil
}

func (p *fakeSearchProvider) SupportedKinds() map[domain.ResultKind]bool {
	return map[domain.ResultKind]bool{
		domain.ResultKindTrack:  true,
		domain.ResultKindAlbum:  true,
		domain.ResultKindArtist: true,
	}
}

type fakeSearchHistoryRepo struct {
	entries   []*domain.SearchHistoryEntry
	err       error
	lastLimit int
}

func (r *fakeSearchHistoryRepo) Insert(_ context.Context, entry *domain.SearchHistoryEntry) error {
	if r.err != nil {
		return r.err
	}
	r.entries = append(r.entries, entry)
	return nil
}

func (r *fakeSearchHistoryRepo) TrimToN(_ context.Context, _ ids.UserId, _ int) error {
	return nil
}

func (r *fakeSearchHistoryRepo) ListDistinctRecent(_ context.Context, _ ids.UserId, limit int) ([]*domain.SearchHistoryEntry, error) {
	r.lastLimit = limit
	if r.err != nil {
		return nil, r.err
	}
	if limit > len(r.entries) {
		limit = len(r.entries)
	}
	return r.entries[:limit], nil
}

func (r *fakeSearchHistoryRepo) EraseSearchTextForUser(_ context.Context, _ ids.UserId) error {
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

func discAssertJSON(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" && ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}

func discAssertProblem(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("Content-Type = %q, want application/problem+json", ct)
	}
}

func buildDiscoveryRouter(t *testing.T,
	searchProvider *fakeSearchProvider,
	historyRepo *fakeSearchHistoryRepo,
	albumProviders map[domain.Provider]ports.AlbumContentProvider,
	artistProviders map[domain.Provider]ports.ArtistContentProvider,
) chi.Router {
	bg := memory.NewTracker(t)
	var providers []ports.SearchProvider
	if searchProvider != nil {
		providers = append(providers, searchProvider)
	}

	cb := service.NewCircuitBreaker(clock.Now)
	withHistory := func(*service.Collaborators) {}
	if historyRepo != nil {
		withHistory = func(c *service.Collaborators) { c.History = historyRepo }
	}
	searchSvc := searchtest.NewSearchServiceWith(t, bg, providers, cb, withHistory)
	historySvc := memory.NewListHistory(t, historyRepo)
	clearHistorySvc := memory.NewClearHistory(t, historyRepo)

	var albumSvc *service.GetAlbumTracksService
	if albumProviders != nil {
		albumSvc = searchtest.NewAlbumTracks(t, albumProviders)
	}

	var artistSvc *service.GetArtistContentService
	if artistProviders != nil {
		artistSvc = searchtest.NewArtistContent(t, artistProviders)
	}

	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{
		Search:        searchSvc,
		History:       historySvc,
		RecordHistory: searchtest.NewHistoryRecorder(t, historyRepo),
		ClearHistory:  clearHistorySvc,
		Album:         albumSvc,
		Artist:        artistSvc,
	}), clock.Now)

	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())
	return r
}

func TestHandleRecordEvent(t *testing.T) {
	router := buildDiscoveryRouter(t, nil, nil, nil, nil)

	t.Run("valid event returns 204", func(t *testing.T) {
		body := map[string]any{"type": "play", "event_id": mobileOutboxEventID, "payload": map[string]any{"video_id": "abc"}}
		rec := discServe(t, router, http.MethodPost, "/discovery/events", discJsonBody(t, body))
		discAssertStatus(t, rec, http.StatusNoContent)
	})

	t.Run("unknown event type returns 400", func(t *testing.T) {
		body := map[string]any{"type": "bogus"}
		rec := discServe(t, router, http.MethodPost, "/discovery/events", discJsonBody(t, body))
		discAssertStatus(t, rec, http.StatusBadRequest)
	})

	t.Run("malformed body returns 400", func(t *testing.T) {
		rec := discServe(t, router, http.MethodPost, "/discovery/events", strings.NewReader("{invalid"))
		discAssertStatus(t, rec, http.StatusBadRequest)
	})
}

type nopEventStore struct{}

func (nopEventStore) Append(context.Context, domain.InteractionEvent) error { return nil }

func TestHandleRecordEvent_ServiceValidation(t *testing.T) {
	bg := memory.NewTracker(t)
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{
		Search: searchtest.NewSearchService(t, bg, nil, service.NewCircuitBreaker(clock.Now)),
		Event:  memory.NewRecordEvent(t, nopEventStore{}),
	}), clock.Now)
	router := chi.NewRouter()
	router.Use(discAsTestUser)
	router.Mount("/discovery", h.Routes())

	t.Run("server-reserved type returns 400", func(t *testing.T) {
		body := map[string]any{"type": "search_performed"}
		rec := discServe(t, router, http.MethodPost, "/discovery/events", discJsonBody(t, body))
		discAssertStatus(t, rec, http.StatusBadRequest)
	})

	t.Run("mistyped payload value returns 400", func(t *testing.T) {
		body := map[string]any{"type": "skip", "event_id": mobileOutboxEventID, "payload": map[string]any{"dwell_ms": "abc"}}
		rec := discServe(t, router, http.MethodPost, "/discovery/events", discJsonBody(t, body))
		discAssertStatus(t, rec, http.StatusBadRequest)
	})

	t.Run("well-formed interaction event returns 204", func(t *testing.T) {
		body := map[string]any{"type": "skip", "event_id": mobileOutboxEventID, "payload": map[string]any{"dwell_ms": 1500, "result_signature": "sig"}}
		rec := discServe(t, router, http.MethodPost, "/discovery/events", discJsonBody(t, body))
		discAssertStatus(t, rec, http.StatusNoContent)
	})
}

func TestHandleRecordEvent_StoresTheCorrelationId(t *testing.T) {
	store := &recordingEventStore{}
	bg := memory.NewTracker(t)
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{
		Search: searchtest.NewSearchService(t, bg, nil, service.NewCircuitBreaker(clock.Now)),
		Event:  memory.NewRecordEvent(t, store),
	}), clock.Now)
	router := chi.NewRouter()
	router.Use(discAsTestUser)
	router.Mount("/discovery", h.Routes())
	body := map[string]any{"type": "skip", "event_id": mobileOutboxEventID, "correlation_id": "corr-1", "payload": map[string]any{"dwell_ms": 1500}}

	rec := discServe(t, router, http.MethodPost, "/discovery/events", discJsonBody(t, body))

	discAssertStatus(t, rec, http.StatusNoContent)
	if len(store.events) != 1 || store.events[0].CorrelationId != "corr-1" {
		t.Fatalf("stored %+v, want one event carrying correlation id corr-1", store.events)
	}
}

func TestHandleRecordEvent_StoresThePlatformAndAppVersionTheClientSent(t *testing.T) {
	store := &recordingEventStore{}
	bg := memory.NewTracker(t)
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{
		Search: searchtest.NewSearchService(t, bg, nil, service.NewCircuitBreaker(clock.Now)),
		Event:  memory.NewRecordEvent(t, store),
	}), clock.Now)
	router := chi.NewRouter()
	router.Use(discAsTestUser)
	router.Mount("/discovery", h.Routes())
	body := map[string]any{"type": "skip", "event_id": mobileOutboxEventID, "payload": map[string]any{"dwell_ms": 1500}}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/discovery/events", discJsonBody(t, body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer fake-token")
	req.Header.Set(telemetry.PlatformHeader, " iOS ")
	req.Header.Set(telemetry.AppVersionHeader, "1.4.2")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	discAssertStatus(t, rec, http.StatusNoContent)
	if len(store.events) != 1 || store.events[0].Platform != "ios" || store.events[0].AppVersion != "1.4.2" {
		t.Fatalf("stored %+v, want one event for platform ios at version 1.4.2", store.events)
	}
}

func TestHandleRecordEvent_KeepsEveryIDAClientHasSentAndDropsOneThatCouldForgeALogLine(t *testing.T) {
	for name, tc := range map[string]struct{ sent, want string }{
		"the old 8-hex server id": {"3fa85f64", "3fa85f64"},
		"an Expo 16-hex id":       {"0123456789abcdef", "0123456789abcdef"},
		"a UUID":                  {"3fa85f64-5717-4562-b3fc-2c963f66afa6", "3fa85f64-5717-4562-b3fc-2c963f66afa6"},
		"a newline":               {"abc\nlevel=ERROR", ""},
	} {
		t.Run(name, func(t *testing.T) {
			store := &recordingEventStore{}
			bg := memory.NewTracker(t)
			h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{
				Search: searchtest.NewSearchService(t, bg, nil, service.NewCircuitBreaker(clock.Now)),
				Event:  memory.NewRecordEvent(t, store),
			}), clock.Now)
			router := chi.NewRouter()
			router.Use(discAsTestUser)
			router.Mount("/discovery", h.Routes())
			body := map[string]any{"type": "skip", "event_id": mobileOutboxEventID, "correlation_id": tc.sent, "payload": map[string]any{"dwell_ms": 1}}

			rec := discServe(t, router, http.MethodPost, "/discovery/events", discJsonBody(t, body))

			discAssertStatus(t, rec, http.StatusNoContent)
			if len(store.events) != 1 || store.events[0].CorrelationId.String() != tc.want {
				t.Fatalf("stored %+v, want one event with correlation id %q", store.events, tc.want)
			}
		})
	}
}

func TestHandleRecordEvent_DropsAnOversizedCorrelationId(t *testing.T) {
	store := &recordingEventStore{}
	bg := memory.NewTracker(t)
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{
		Search: searchtest.NewSearchService(t, bg, nil, service.NewCircuitBreaker(clock.Now)),
		Event:  memory.NewRecordEvent(t, store),
	}), clock.Now)
	router := chi.NewRouter()
	router.Use(discAsTestUser)
	router.Mount("/discovery", h.Routes())
	body := map[string]any{"type": "skip", "event_id": mobileOutboxEventID, "correlation_id": strings.Repeat("c", 65), "payload": map[string]any{"dwell_ms": 1}}

	rec := discServe(t, router, http.MethodPost, "/discovery/events", discJsonBody(t, body))

	discAssertStatus(t, rec, http.StatusNoContent)
	if len(store.events) != 1 || store.events[0].CorrelationId != "" {
		t.Fatalf("stored %+v, want the event without its oversized correlation id", store.events)
	}
}

func TestHandleSearch(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		results    []domain.SearchResult
		wantStatus int
	}{
		{
			name:  "valid query returns results",
			query: "?q=test+query",
			results: []domain.SearchResult{
				memory.NewResult(
					domain.ResultKindTrack,
					"Test Song",
					memory.WithSubtitle("Test Artist"),
					memory.WithConfidence(domain.ConfidenceLow),
					memory.WithSources([]domain.ProviderLink{
						{Provider: domain.ProviderDeezer, ExternalID: "123", URL: "https://deezer.com/123"},
					}),
				),
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing q returns 400",
			query:      "",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid kinds returns 400",
			query:      "?q=test&kinds=invalid_kind",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "valid query with explicit kinds",
			query:      "?q=test&kinds=track,album",
			results:    []domain.SearchResult{},
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := &fakeSearchProvider{
				name:    domain.ProviderDeezer,
				results: tt.results,
			}
			historyRepo := &fakeSearchHistoryRepo{}
			router := buildDiscoveryRouter(t, provider, historyRepo, nil, nil)

			rec := discServe(t, router, http.MethodGet, "/discovery/search"+tt.query, nil)

			discAssertStatus(t, rec, tt.wantStatus)

			if tt.wantStatus == http.StatusOK {
				assertSearchResponseIsComplete(t, rec)
			}
		})
	}
}

func assertSearchResponseIsComplete(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	discAssertJSON(t, rec)
	var resp handler.DiscoverySearchResponse
	discDecodeJSON(t, rec, &resp)
	if resp.Query == "" {
		t.Error("expected non-empty query in response")
	}
	if resp.Results == nil {
		t.Error("expected non-nil results array in response")
	}
	if resp.Providers == nil {
		t.Error("expected non-nil providers array in response")
	}
}

func TestHandleSearch_ResponseShape(t *testing.T) {
	provider := &fakeSearchProvider{
		name: domain.ProviderDeezer,
		results: []domain.SearchResult{
			memory.NewResult(
				domain.ResultKindTrack,
				"Shape Test",
				memory.WithSubtitle("Shape Artist"),
				memory.WithImageURL("https://img.example.com/art.jpg"),
				memory.WithConfidence(domain.ConfidenceHigh),
				memory.WithSources([]domain.ProviderLink{
					{Provider: domain.ProviderDeezer, ExternalID: "456", URL: "https://deezer.com/456"},
				}),
				memory.WithExtras(domain.Extras{Duration: music.KnownTrackLength(180)}),
			),
		},
	}
	router := buildDiscoveryRouter(t, provider, &fakeSearchHistoryRepo{}, nil, nil)

	rec := discServe(t, router, http.MethodGet, "/discovery/search?q=shape+test", nil)

	discAssertStatus(t, rec, http.StatusOK)
	var raw map[string]json.RawMessage
	discDecodeJSON(t, rec, &raw)

	requiredFields := []string{"query", "query_norm", "results", "providers", "partial", "cache"}
	for _, f := range requiredFields {
		if _, ok := raw[f]; !ok {
			t.Errorf("response missing required field %q", f)
		}
	}
}

func TestHandleSearch_ExploredSlateStillLeavesExplorationOffTheWire(t *testing.T) {
	provider := &fakeSearchProvider{name: domain.ProviderDeezer, results: searchSlate("x-", 4)}
	bg := memory.NewTracker(t)
	searchSvc := searchtest.NewSearchServiceConfigured(t, bg, []ports.SearchProvider{provider}, service.NewCircuitBreaker(clock.Now),
		func(c *service.Collaborators) { c.ExplorationDraw = func() float64 { return 0 } },
		service.SearchSettings{ExplorationRate: 1.0})
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Search: searchSvc}), clock.Now)
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())

	rec := discServe(t, r, http.MethodGet, "/discovery/search?q=humble", nil)

	discAssertStatus(t, rec, http.StatusOK)
	var raw map[string]json.RawMessage
	discDecodeJSON(t, rec, &raw)
	var results []json.RawMessage
	if err := json.Unmarshal(raw["results"], &results); err != nil || len(results) < 2 {
		t.Fatalf("want at least 2 results so the slate can be explored, got %d (%v)", len(results), err)
	}
	if _, ok := raw["exploration"]; ok {
		t.Errorf("response carries the retired exploration: %s", rec.Body.String())
	}
}

func TestHandleSearchHistory(t *testing.T) {
	tests := []struct {
		name         string
		seedEntries  int
		wantStatus   int
		wantItemsLen int
	}{
		{
			name:         "returns seeded history entries",
			seedEntries:  3,
			wantStatus:   http.StatusOK,
			wantItemsLen: 3,
		},
		{
			name:         "empty history returns empty items",
			seedEntries:  0,
			wantStatus:   http.StatusOK,
			wantItemsLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			historyRepo := &fakeSearchHistoryRepo{}
			for i := 0; i < tt.seedEntries; i++ {
				historyRepo.entries = append(historyRepo.entries, &domain.SearchHistoryEntry{
					ID:         ids.NewEntityId(),
					UserId:     discTestUserId,
					Query:      "test query",
					QueryNorm:  "test query",
					ExecutedAt: clock.Now().UTC(),
				})
			}
			router := buildDiscoveryRouter(t, nil, historyRepo, nil, nil)

			rec := discServe(t, router, http.MethodGet, "/discovery/search-history?limit=10", nil)

			discAssertStatus(t, rec, tt.wantStatus)
			discAssertJSON(t, rec)

			var resp httpserver.List[handler.SearchHistoryItemDTO]
			discDecodeJSON(t, rec, &resp)
			if len(resp.Items) != tt.wantItemsLen {
				t.Errorf("len(Items) = %d, want %d", len(resp.Items), tt.wantItemsLen)
			}
			if resp.Total != tt.wantItemsLen {
				t.Errorf("Total = %d, want %d", resp.Total, tt.wantItemsLen)
			}
		})
	}
}

func TestHandleClearSearchHistory(t *testing.T) {
	historyRepo := &fakeSearchHistoryRepo{}
	for i := 0; i < 3; i++ {
		historyRepo.entries = append(historyRepo.entries, &domain.SearchHistoryEntry{
			ID:         ids.NewEntityId(),
			UserId:     discTestUserId,
			Query:      "test query",
			QueryNorm:  "test query",
			ExecutedAt: clock.Now().UTC(),
		})
	}
	router := buildDiscoveryRouter(t, nil, historyRepo, nil, nil)

	rec := discServe(t, router, http.MethodDelete, "/discovery/search-history", nil)

	discAssertStatus(t, rec, http.StatusNoContent)
	if len(historyRepo.entries) != 0 {
		t.Errorf("expected repo entries cleared, got %d", len(historyRepo.entries))
	}

	getRec := discServe(t, router, http.MethodGet, "/discovery/search-history?limit=10", nil)
	discAssertStatus(t, getRec, http.StatusOK)
	var resp httpserver.List[handler.SearchHistoryItemDTO]
	discDecodeJSON(t, getRec, &resp)
	if len(resp.Items) != 0 {
		t.Errorf("expected 0 items after clear, got %d", len(resp.Items))
	}
}

func TestHandleAlbumTracks(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		albumProv  *memory.AlbumContentProvider
		wantStatus int
	}{
		{
			name: "valid request returns OK with items",
			path: "/discovery/albums/deezer/12345/tracks",
			albumProv: &memory.AlbumContentProvider{
				Results: []domain.SearchResult{
					memory.NewResult(
						domain.ResultKindTrack,
						"Album Track 1",
						memory.WithConfidence(domain.ConfidenceLow),
						memory.WithSources([]domain.ProviderLink{
							{Provider: domain.ProviderDeezer, ExternalID: "t1", URL: "https://deezer.com/t1"},
						}),
					),
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "unknown provider returns 400",
			path:       "/discovery/albums/unknown_provider/12345/tracks",
			albumProv:  &memory.AlbumContentProvider{Results: []domain.SearchResult{}},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			albumProviders := map[domain.Provider]ports.AlbumContentProvider{
				domain.ProviderDeezer: tt.albumProv,
			}
			router := buildDiscoveryRouter(t, nil, &fakeSearchHistoryRepo{}, albumProviders, nil)

			rec := discServe(t, router, http.MethodGet, tt.path, nil)

			assertContentOutcome(t, rec, tt.wantStatus)
			if tt.wantStatus != http.StatusOK {
				return
			}
			var resp handler.ContentFetchResponseDTO
			discDecodeJSON(t, rec, &resp)
			if resp.Provider == "" {
				t.Error("expected non-empty provider_name in response")
			}
		})
	}
}

type artistContentCase struct {
	name       string
	path       string
	artistProv *memory.ArtistContentProvider
	wantStatus int
}

func artistContentCases(segment string, result domain.SearchResult, provide func([]domain.SearchResult) *memory.ArtistContentProvider) []artistContentCase {
	return []artistContentCase{
		{
			name:       "valid request returns OK",
			path:       "/discovery/artists/deezer/789/" + segment,
			artistProv: provide([]domain.SearchResult{result}),
			wantStatus: http.StatusOK,
		},
		{
			name:       "unknown provider returns 400",
			path:       "/discovery/artists/unknown/789/" + segment,
			artistProv: &memory.ArtistContentProvider{},
			wantStatus: http.StatusBadRequest,
		},
	}
}

func lowConfidenceDeezer(kind domain.ResultKind, title, externalID string) domain.SearchResult {
	return memory.NewResult(
		kind,
		title,
		memory.WithConfidence(domain.ConfidenceLow),
		memory.WithSource(domain.ProviderDeezer, externalID, "https://deezer.com/"+externalID),
	)
}

func TestHandleArtistContent(t *testing.T) {
	runArtistContentCases(t, artistContentCases("content", lowConfidenceDeezer(domain.ResultKindTrack, "Top Song", "t1"),
		func(results []domain.SearchResult) *memory.ArtistContentProvider {
			return &memory.ArtistContentProvider{TopTracks: results}
		}))
}

func runArtistContentCases(t *testing.T, tests []artistContentCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			artistProviders := map[domain.Provider]ports.ArtistContentProvider{
				domain.ProviderDeezer: tt.artistProv,
			}
			router := buildDiscoveryRouter(t, nil, &fakeSearchHistoryRepo{}, nil, artistProviders)

			rec := discServe(t, router, http.MethodGet, tt.path, nil)

			assertContentOutcome(t, rec, tt.wantStatus)
		})
	}
}

func assertContentOutcome(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int) {
	t.Helper()
	discAssertStatus(t, rec, wantStatus)
	if wantStatus != http.StatusOK {
		discAssertProblem(t, rec)
		return
	}
	discAssertJSON(t, rec)
}

type fakeMetadataEnricher struct {
	enrichment domain.MusicBrainzEnrichment
}

func (f *fakeMetadataEnricher) ResolveMBID(_ context.Context, _ domain.ResultKind, _, _ string) (string, error) {
	return "resolved-mbid", nil
}

func (f *fakeMetadataEnricher) Lookup(_ context.Context, _ domain.ResultKind, _ string) (domain.MusicBrainzEnrichment, error) {
	return f.enrichment, nil
}

func mustEnrichment(svc *service.DetailsService, err error) *service.DetailsService {
	if err != nil {
		panic(err)
	}
	return svc
}

func buildEnrichmentRouter(t *testing.T, svc handler.Enricher) chi.Router {
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Enrich: svc}), clock.Now)
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())
	return r
}

func sampleAlbumEnrichment() domain.MusicBrainzEnrichment {
	e := domain.EmptyEnrichment()
	e.MBID = "resolved-mbid"
	e.Genres = []string{"conscious hip hop", "hip hop"}
	e.Year = 2017
	e.PrimaryType = "Album"
	e.ArtworkURL = "https://coverartarchive.org/x-1200.jpg"
	return e
}

func TestHandleEnrichment(t *testing.T) {
	t.Run("valid request returns enrichment DTO", func(t *testing.T) {
		svc := mustEnrichment(service.NewEnrichmentService(&fakeMetadataEnricher{enrichment: sampleAlbumEnrichment()}, service.NoArtwork{}, service.NoEnrichmentCache{}, service.NoDetailsMBIDIndex{}))
		router := buildEnrichmentRouter(t, svc)

		rec := discServe(t, router, http.MethodGet,
			"/discovery/enrichment?kind=album&title=DAMN.&subtitle=Kendrick+Lamar", nil)
		discAssertStatus(t, rec, http.StatusOK)
		discAssertJSON(t, rec)

		var resp handler.EnrichmentResponseDTO
		discDecodeJSON(t, rec, &resp)
		if resp.Year != 2017 || resp.PrimaryType != "Album" {
			t.Errorf("unexpected DTO: %+v", resp)
		}
		if len(resp.Genres) != 2 || resp.Genres[0] != "conscious hip hop" {
			t.Errorf("genres = %v", resp.Genres)
		}
		if resp.ArtworkURL != "https://coverartarchive.org/x-1200.jpg" {
			t.Errorf("artwork_url = %q", resp.ArtworkURL)
		}
	})

	t.Run("missing kind returns 400", func(t *testing.T) {
		router := buildEnrichmentRouter(t, mustEnrichment(service.NewEnrichmentService(&fakeMetadataEnricher{}, service.NoArtwork{}, service.NoEnrichmentCache{}, service.NoDetailsMBIDIndex{})))
		rec := discServe(t, router, http.MethodGet, "/discovery/enrichment?title=DAMN.", nil)
		discAssertStatus(t, rec, http.StatusBadRequest)
	})

	t.Run("unknown kind returns 400", func(t *testing.T) {
		router := buildEnrichmentRouter(t, mustEnrichment(service.NewEnrichmentService(&fakeMetadataEnricher{}, service.NoArtwork{}, service.NoEnrichmentCache{}, service.NoDetailsMBIDIndex{})))
		rec := discServe(t, router, http.MethodGet, "/discovery/enrichment?kind=playlistx&title=X", nil)
		discAssertStatus(t, rec, http.StatusBadRequest)
	})

	t.Run("blank title and no mbid returns 400", func(t *testing.T) {
		router := buildEnrichmentRouter(t, mustEnrichment(service.NewEnrichmentService(&fakeMetadataEnricher{}, service.NoArtwork{}, service.NoEnrichmentCache{}, service.NoDetailsMBIDIndex{})))
		rec := discServe(t, router, http.MethodGet, "/discovery/enrichment?kind=album", nil)
		discAssertStatus(t, rec, http.StatusBadRequest)
	})

	t.Run("unconfigured enrichment returns 503 enrichment_unavailable", func(t *testing.T) {
		router := buildEnrichmentRouter(t, handler.UnconfiguredEnrichment{})
		rec := discServe(t, router, http.MethodGet, "/discovery/enrichment?kind=album&title=X", nil)
		assertErrorCode(t, rec, http.StatusServiceUnavailable, "enrichment_unavailable")
	})
}

type fakeRelatedTracksProvider struct {
	results []domain.SearchResult
	err     error
}

func (p *fakeRelatedTracksProvider) GetRelatedTracks(_ context.Context, _ domain.Provider, _ string) ([]domain.SearchResult, error) {
	if p.err != nil {
		return nil, p.err
	}
	return p.results, nil
}

func buildRelatedRouter(t testing.TB, provider *fakeRelatedTracksProvider) chi.Router {
	svc := memory.NewRelatedTracks(t, map[string]ports.RelatedTracksProvider{
		"soundcloud": provider,
	})
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Related: svc}), clock.Now)

	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())
	return r
}

func TestHandleRelatedTracks(t *testing.T) {
	t.Run("soundcloud source returns mapped items", func(t *testing.T) {
		provider := &fakeRelatedTracksProvider{results: []domain.SearchResult{
			memory.NewResult(
				domain.ResultKindTrack,
				"Fell In Love",
				memory.WithSubtitle("Lil Tecca"),
				memory.WithConfidence(domain.ConfidenceLow),
				memory.WithSources([]domain.ProviderLink{
					{Provider: domain.ProviderSoundCloud, ExternalID: "555", URL: "https://soundcloud.com/x/fil"},
				}),
			),
		}}
		router := buildRelatedRouter(t, provider)

		rec := discServe(t, router, http.MethodGet, "/discovery/tracks/soundcloud/12345/related", nil)
		discAssertStatus(t, rec, http.StatusOK)
		discAssertJSON(t, rec)

		var resp handler.ContentFetchResponseDTO
		discDecodeJSON(t, rec, &resp)
		if resp.Status != "ok" {
			t.Errorf("status = %q, want ok", resp.Status)
		}
		if len(resp.Items) != 1 || resp.Items[0].Title != "Fell In Love" {
			t.Fatalf("unexpected items: %+v", resp.Items)
		}
	})

	t.Run("non-soundcloud provider returns 404 unserved", func(t *testing.T) {
		router := buildRelatedRouter(t, &fakeRelatedTracksProvider{})

		rec := discServe(t, router, http.MethodGet, "/discovery/tracks/deezer/9/related", nil)
		assertErrorCode(t, rec, http.StatusNotFound, "discovery.content_unserved")
	})

	t.Run("missing external id returns 400", func(t *testing.T) {
		router := buildRelatedRouter(t, &fakeRelatedTracksProvider{})

		rec := discServe(t, router, http.MethodGet, "/discovery/tracks/soundcloud//related", nil)
		if rec.Code != http.StatusBadRequest && rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 400 or 404 for missing external id", rec.Code)
		}
	})
}

func assertErrorCode(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	discAssertStatus(t, rec, wantStatus)
	discAssertProblem(t, rec)
	var resp httpserver.Problem
	discDecodeJSON(t, rec, &resp)
	if resp.Code != wantCode {
		t.Errorf("code = %q, want %q (detail: %q)", resp.Code, wantCode, resp.Detail)
	}
}

func rejectionCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body httpserver.Problem
	discDecodeJSON(t, rec, &body)
	if body.Code == "" {
		t.Fatalf("rejected request carried no code (detail %q)", body.Detail)
	}
	return body.Code
}

func TestHandleRecordSearchHistory(t *testing.T) {
	t.Run("submitted query is saved once", func(t *testing.T) {
		historyRepo := &fakeSearchHistoryRepo{}
		router := buildDiscoveryRouter(t, nil, historyRepo, nil, nil)

		rec := discServe(t, router, http.MethodPost, "/discovery/search-history",
			discJsonBody(t, map[string]string{"query": "  Radiohead "}))

		discAssertStatus(t, rec, http.StatusNoContent)
		if len(historyRepo.entries) != 1 {
			t.Fatalf("history entries = %d, want 1", len(historyRepo.entries))
		}
		if got := historyRepo.entries[0]; got.Query != "Radiohead" || got.QueryNorm != "radiohead" {
			t.Errorf("saved query = %q / %q, want %q / %q", got.Query, got.QueryNorm, "Radiohead", "radiohead")
		}
	})

	rejected := []struct {
		name string
		body any
	}{
		{name: "blank query", body: map[string]string{"query": "   "}},
		{name: "missing query", body: map[string]string{}},
		{name: "query over the length cap", body: map[string]string{"query": strings.Repeat("a", 201)}},
		{name: "body is not an object", body: "radiohead"},
	}
	for _, tc := range rejected {
		t.Run(tc.name+" is rejected and nothing is saved", func(t *testing.T) {
			historyRepo := &fakeSearchHistoryRepo{}
			router := buildDiscoveryRouter(t, nil, historyRepo, nil, nil)

			rec := discServe(t, router, http.MethodPost, "/discovery/search-history", discJsonBody(t, tc.body))

			discAssertStatus(t, rec, http.StatusBadRequest)
			if len(historyRepo.entries) != 0 {
				t.Errorf("history entries = %d, want 0", len(historyRepo.entries))
			}
		})
	}
}
