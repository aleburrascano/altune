package handler_test

import (
	"altune/api/library/internal/adapters/handler"
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/adapters/persistence"
	"altune/api/library/internal/adapters/storage"
	"altune/api/library/internal/ports"
	"altune/api/library/internal/service"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

const audioURLBatchCap = 200

type resolveRequest struct {
	TrackIDs []string `json:"track_ids"`
}

func audioURLRoutes(store ports.AudioLinkSigner, settings handler.AudioURLSettings) (*memory.TrackRepo, chi.Router) {
	repo := memory.NewTrackRepo()
	router := chi.NewRouter()
	router.Use(asBearer)
	handler.MustNewAudioURLHandler(service.MustNewAudioURLService(repo, store, clock.Now, &librarytest.Metrics{}), clock.Now, settings).Routes(router)
	return repo, router
}

func resolveOneReadyTrack(t *testing.T, settings handler.AudioURLSettings) map[string]any {
	t.Helper()
	repo, router := audioURLRoutes(storage.NoAudioLinks{}, settings)
	track := librarytest.SeedReadyTrack(t, repo, librarytest.UserId(), "Track", "Artist", "Album", "audio/ok.opus")

	rec := request(t, router, http.MethodPost, "/audio-urls", jsonBody(t, resolveRequest{TrackIDs: []string{track.ID().UUID().String()}}))

	assertStatus(t, rec, http.StatusOK)
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return resp
}

func TestAudioURLs_ReportPrefetchKillSwitch(t *testing.T) {
	if got := resolveOneReadyTrack(t, handler.AudioURLSettings{})["prefetch_enabled"]; got != true {
		t.Errorf("default prefetch_enabled = %v, want true (preserve current behavior)", got)
	}
	if got := resolveOneReadyTrack(t, handler.AudioURLSettings{PrefetchDisabled: false})["prefetch_enabled"]; got != true {
		t.Errorf("enabled prefetch_enabled = %v, want true", got)
	}
	if got := resolveOneReadyTrack(t, handler.AudioURLSettings{PrefetchDisabled: true})["prefetch_enabled"]; got != false {
		t.Errorf("disabled prefetch_enabled = %v, want false so clients stop prefetching", got)
	}
}

func unknownTrackIDs(n int) []string {
	unknown := make([]string, n)
	for i := range unknown {
		unknown[i] = ids.Real().String()
	}
	return unknown
}

func TestAudioURLs_TheBatchCapIsTwoHundred(t *testing.T) {
	_, router := audioURLRoutes(storage.NoAudioLinks{}, handler.AudioURLSettings{})

	atCap := request(t, router, http.MethodPost, "/audio-urls", jsonBody(t, resolveRequest{TrackIDs: unknownTrackIDs(audioURLBatchCap)}))
	assertStatus(t, atCap, http.StatusOK)

	overCap := request(t, router, http.MethodPost, "/audio-urls", jsonBody(t, resolveRequest{TrackIDs: unknownTrackIDs(audioURLBatchCap + 1)}))
	assertStatus(t, overCap, http.StatusBadRequest)
	assertErrorCode(t, overCap, "catalog.batch_too_large")
}

func TestAudioURLs_RejectsAMalformedTrackIDWithItsOwnCode(t *testing.T) {
	_, router := audioURLRoutes(storage.NoAudioLinks{}, handler.AudioURLSettings{})

	rec := request(t, router, http.MethodPost, "/audio-urls", jsonBody(t, resolveRequest{TrackIDs: []string{"not-a-uuid"}}))

	assertStatus(t, rec, http.StatusBadRequest)
	assertErrorCode(t, rec, "catalog.invalid_track_id")
}

func TestAudioURLs_RejectsAJSONNullBody(t *testing.T) {
	_, router := audioURLRoutes(storage.NoAudioLinks{}, handler.AudioURLSettings{})

	rec := request(t, router, http.MethodPost, "/audio-urls", jsonBody(t, nil))

	assertStatus(t, rec, http.StatusBadRequest)
}

func TestAudioURLs_ResponseIsNeverCached(t *testing.T) {
	repo, router := audioURLRoutes(storage.NoAudioLinks{}, handler.AudioURLSettings{})
	track := librarytest.SeedReadyTrack(t, repo, librarytest.UserId(), "Track", "Artist", "Album", "audio/ok.opus")

	rec := request(t, router, http.MethodPost, "/audio-urls", jsonBody(t, resolveRequest{TrackIDs: []string{track.ID().UUID().String()}}))

	assertStatus(t, rec, http.StatusOK)
	assertAudioCacheControl(t, rec, "private, no-store")
}

func TestAudioURLs_TheTimingLogLineNamesTheDurationAndTheClientBuild(t *testing.T) {
	ring := logging.CaptureRing(t, "info")
	repo, router := audioURLRoutes(storage.NoAudioLinks{}, handler.AudioURLSettings{})
	track := librarytest.SeedReadyTrack(t, repo, librarytest.UserId(), "Track", "Artist", "Album", "audio/ok.opus")
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/audio-urls", jsonBody(t, resolveRequest{TrackIDs: []string{track.ID().UUID().String()}}))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Altune-Platform", "Web")
	req.Header.Set("X-Altune-App-Version", "abc123/1.4.0")

	assertStatus(t, sendAs(router, req, librarytest.UserId()), http.StatusOK)

	var handled []logging.CapturedRecord
	for _, r := range ring.Snapshot() {
		if r.Message == "audio_urls.handled" {
			handled = append(handled, r)
		}
	}
	if len(handled) != 1 {
		t.Fatalf("audio_urls.handled lines = %d, want 1", len(handled))
	}
	attrs := handled[0].Attrs
	if _, ok := attrs[logging.KeyDurationMS]; !ok || attrs["platform"] != "web" || attrs["app_version"] != "abc123/1.4.0" {
		t.Errorf("attrs = %v, want duration_ms, platform=web and app_version=abc123/1.4.0", attrs)
	}
}

type failingSigner struct {
	*memory.AudioStore
}

func (failingSigner) SignsLinks() bool { return true }

func (failingSigner) PresignGet(context.Context, string, time.Duration) (string, error) {
	return "", errors.New("presign boom")
}

func TestCorrelationID_ReachesCatalogServiceLogs(t *testing.T) {
	ring := logging.CaptureRing(t, "info")

	repo := memory.NewTrackRepo()
	track := librarytest.SeedReadyTrack(t, repo, librarytest.UserId(), "Track", "Artist", "Album", "audio/ok.opus")
	router := chi.NewRouter()
	router.Use(httpserver.CorrelationID)
	router.Use(httpserver.RequestLogger(clock.Now))
	router.Use(asBearer)
	handler.MustNewAudioURLHandler(service.MustNewAudioURLService(repo, failingSigner{memory.NewAudioStore()}, clock.Now, &librarytest.Metrics{}), clock.Now, handler.AudioURLSettings{}).Routes(router)

	const inbound = "trace-abc12345"
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/audio-urls", jsonBody(t, resolveRequest{TrackIDs: []string{track.ID().UUID().String()}}))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Correlation-ID", inbound)
	rec := sendAs(router, req, librarytest.UserId())

	assertStatus(t, rec, http.StatusOK)
	echoed := rec.Header().Get("X-Correlation-ID")
	if echoed != inbound {
		t.Fatalf("response header X-Correlation-ID = %q, want inbound %q", echoed, inbound)
	}
	sawCatalogLog := false
	for _, r := range ring.Snapshot() {
		if r.Message != "audio_url.presign_failed" {
			continue
		}
		sawCatalogLog = true
		if r.Attrs["corr_id"] != echoed {
			t.Errorf("catalog log %q corr_id = %q, want echoed header %q", r.Message, r.Attrs["corr_id"], echoed)
		}
	}
	if !sawCatalogLog {
		t.Fatal("expected catalog's own audio_url.presign_failed log line, so the corr_id assertion is meaningful")
	}
}

func TestAudioURLs_ARefusedCatalogDatabaseAnswersTemporarilyUnavailable(t *testing.T) {
	router := chi.NewRouter()
	router.Use(asBearer)
	repo := persistence.NewPostgresTrackRepository(refusedPool(t), librarytest.DiscardDBCallMetrics())
	signer := &countingAudioStore{AudioStore: memory.NewAudioStore()}
	handler.MustNewAudioURLHandler(service.MustNewAudioURLService(repo, signer, clock.Now, &librarytest.Metrics{}), clock.Now, handler.AudioURLSettings{}).Routes(router)

	rec := request(t, router, http.MethodPost, "/audio-urls", jsonBody(t, resolveRequest{TrackIDs: []string{ids.Real().String()}}))

	assertCatalogTemporarilyUnavailable(t, rec)
}
