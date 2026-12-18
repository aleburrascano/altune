package handler_test

import (
	"altune/api/playback/internal/adapters/handler"
	"altune/api/playback/internal/adapters/memory"
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/requestuser"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type recordingRepo struct {
	saved       *domain.QueueState
	position    *domain.QueuePosition
	positionErr error
}

func (r *recordingRepo) Upsert(_ context.Context, state *domain.QueueState) error {
	r.saved = state
	return nil
}

func (r *recordingRepo) UpdatePosition(_ context.Context, position *domain.QueuePosition) error {
	r.position = position
	return r.positionErr
}

func (r *recordingRepo) GetForUser(_ context.Context, _ ids.UserId) (*domain.QueueState, error) {
	if r.saved == nil {
		return nil, domain.ErrQueueStateNotFound
	}
	return r.saved, nil
}

func (r *recordingRepo) EraseForUser(_ context.Context, _ ids.UserId) error {
	r.saved = nil
	return nil
}

func (r *recordingRepo) EraseForUsers(_ context.Context, _ []ids.UserId) error {
	r.saved = nil
	return nil
}

type absentNowPlaying struct{}

func (absentNowPlaying) Lookup(_ context.Context, _ ids.UserId, _ domain.TrackID) (*ports.NowPlayingTrack, error) {
	return nil, domain.ErrNowPlayingTrackNotFound
}

type nowPlayingReader interface {
	Lookup(ctx context.Context, userId ids.UserId, trackId domain.TrackID) (*ports.NowPlayingTrack, error)
}

type sourceDTO struct {
	Kind       string `json:"kind"`
	PlaylistId string `json:"playlist_id,omitempty"`
	Name       string `json:"name,omitempty"`
	Query      string `json:"query,omitempty"`
}

func newHandler(t *testing.T, repo ports.QueueStateRepository) *handler.QueueHandler {
	t.Helper()
	return newQueueHandler(t, handler.QueueHandlerDeps{Service: newQueueService(t, repo, absentNowPlaying{}, clock.Now), Limit: roomyQueueSaveLimit(), Clock: clock.Now, Metrics: noopRateLimitMetrics{}})
}

func wireBody(t *testing.T, request any) string {
	t.Helper()
	raw, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("encode %+v: %v", request, err)
	}
	return string(raw)
}

func saveBody(t *testing.T, request handler.SaveQueueRequest) string {
	t.Helper()
	return wireBody(t, request)
}

func positionBody(t *testing.T, request handler.SaveQueuePositionRequest) string {
	t.Helper()
	return wireBody(t, request)
}

func savePut(t *testing.T, body string) *http.Request {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/queue-state", strings.NewReader(body))
	ctx := requestuser.ContextWithUserID(req.Context(), ids.NewUserId(ids.Real()))
	return req.WithContext(ctx)
}

func deleteReq(t *testing.T) *http.Request {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, "/queue-state", nil)
	ctx := requestuser.ContextWithUserID(req.Context(), ids.NewUserId(ids.Real()))
	return req.WithContext(ctx)
}

func TestHandleForget_DeleteRouteErasesPersistedState(t *testing.T) {
	repo := &recordingRepo{saved: &domain.QueueState{}}
	h := newHandler(t, repo)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, deleteReq(t))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("erasure must succeed with 204, got status %d body %q", rec.Code, rec.Body.String())
	}
	if repo.saved != nil {
		t.Fatalf("persisted queue state must be erased, still have %+v", repo.saved)
	}
}

func TestHandleSave_UnknownKindRejectedNotEmpty204(t *testing.T) {
	repo := &recordingRepo{}
	h := newHandler(t, repo)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, savePut(t, saveBody(t, handler.SaveQueueRequest{RepeatMode: "off", Source: &handler.QueueSourceRequest{Kind: "album", PlaylistId: "xyz"}, SourceId: "album:xyz"})))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown kind must be a validation error, got status %d body %q", rec.Code, rec.Body.String())
	}
	if repo.saved != nil {
		t.Fatalf("nothing should be persisted for a rejected source, got %+v", repo.saved)
	}
}

func TestHandleSave_ASourceWithAnEmptyOrMissingKindIsRejectedWithTheUnknownKindCode(t *testing.T) {
	for name, source := range map[string]string{
		"empty kind":   `{"kind":""}`,
		"missing kind": `{"playlist_id":"xyz"}`,
		"empty object": `{}`,
	} {
		t.Run(name, func(t *testing.T) {
			repo := &recordingRepo{}
			h := newHandler(t, repo)
			rec := httptest.NewRecorder()

			h.Routes().ServeHTTP(rec, savePut(t, `{"track_ids":[],"repeat_mode":"off","source":`+source+`,"source_id":"library"}`))

			if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "playback.unknown_source_kind") {
				t.Fatalf("status %d body %q, want 400 with playback.unknown_source_kind", rec.Code, rec.Body.String())
			}
			if repo.saved != nil {
				t.Fatalf("nothing should be persisted, got %+v", repo.saved)
			}
		})
	}
}

func TestHandleSave_ANullSourceFallsBackToTheLegacySourceId(t *testing.T) {
	repo := &recordingRepo{}
	h := newHandler(t, repo)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, savePut(t, `{"track_ids":[],"repeat_mode":"off","source":null,"source_id":"library"}`))

	if rec.Code != http.StatusNoContent || repo.saved == nil || repo.saved.SourceId != "library" {
		t.Fatalf("status %d saved %+v, want 204 and source_id library", rec.Code, repo.saved)
	}
}

func TestHandleSave_KnownSourcePersists(t *testing.T) {
	repo := &recordingRepo{}
	h := newHandler(t, repo)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, savePut(t, saveBody(t, handler.SaveQueueRequest{RepeatMode: "off", Source: &handler.QueueSourceRequest{Kind: handler.QueueSourceKindPlaylist, PlaylistId: "a:b", Name: "x"}})))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("valid source must be saved, got status %d body %q", rec.Code, rec.Body.String())
	}
	if repo.saved == nil {
		t.Fatal("expected state to be persisted")
	}
	if got := repo.saved.SourceId; got != "playlist:a%3Ab:x" {
		t.Errorf("stored source_id = %q, want the playlist id and name kept, escaped: %q", got, "playlist:a%3Ab:x")
	}
}

type staleRepo struct {
	recordingRepo
}

func (r *staleRepo) Upsert(_ context.Context, _ *domain.QueueState) error {
	return fmt.Errorf("upsert: %w", domain.ErrStaleQueueWrite)
}

func TestHandleSave_RejectedStaleWriteIsConflictNot204(t *testing.T) {
	h := newHandler(t, &staleRepo{})
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, savePut(t, validSaveBody(t)))

	if rec.Code != http.StatusConflict {
		t.Fatalf("a save the stale-write guard rejected must be a 409, got status %d body %q", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"playback.stale_queue_write"`) {
		t.Errorf("expected the stale-write error code in the body, got %q", rec.Body.String())
	}
}

func TestHandleSave_GarbageLegacySourceIdRejectedNotPersisted(t *testing.T) {
	repo := &recordingRepo{}
	h := newHandler(t, repo)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, savePut(t, saveBody(t, handler.SaveQueueRequest{RepeatMode: "off", SourceId: "mixtape:7"})))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("garbage legacy source_id must be a validation error, got status %d body %q", rec.Code, rec.Body.String())
	}
	if repo.saved != nil {
		t.Fatalf("nothing should be persisted for a rejected legacy source_id, got %+v", repo.saved)
	}
}

func TestHandleSave_LegacySourceIdPassesThrough(t *testing.T) {
	repo := &recordingRepo{}
	h := newHandler(t, repo)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, savePut(t, validSaveBody(t)))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("legacy source_id must be saved, got status %d body %q", rec.Code, rec.Body.String())
	}
	if repo.saved == nil || repo.saved.SourceId != "library" {
		t.Errorf("legacy source_id not preserved: %+v", repo.saved)
	}
}

var clientPlaylistIdFormat = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func clientPlaylistId(storedId string) string {
	if clientPlaylistIdFormat.MatchString(storedId) {
		return storedId
	}
	return ""
}

func resavedSource(t *testing.T, resumed json.RawMessage) *handler.QueueSourceRequest {
	t.Helper()
	var source *sourceDTO
	if err := json.Unmarshal(resumed, &source); err != nil {
		t.Fatalf("decode source %s: %v", resumed, err)
	}
	if source == nil {
		return nil
	}
	resaved := &handler.QueueSourceRequest{Kind: handler.QueueSourceKind(source.Kind), Name: source.Name, Query: source.Query}
	if source.Kind == "playlist" {
		resaved.PlaylistId = domain.PlaylistID(clientPlaylistId(source.PlaylistId))
	}
	return resaved
}

func resumedSource(t *testing.T, h *handler.QueueHandler) json.RawMessage {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/queue-state", nil)
	req = req.WithContext(requestuser.ContextWithUserID(req.Context(), ids.NewUserId(ids.Real())))
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode resume body %q: %v", rec.Body.String(), err)
	}
	source, present := body["source"]
	if !present {
		return json.RawMessage("null")
	}
	return source
}

func TestQueueState_ResumedPlaylistWithoutAClientIdKeepsSaving(t *testing.T) {
	for name, storedSourceId := range map[string]string{
		"legacy id-less token":      "playlist::",
		"id outside client shape":   "playlist:a%3Ab:x",
		"id-less token with a name": "playlist::Road+trip",
	} {
		t.Run(name, func(t *testing.T) {
			h := newHandler(t, &recordingRepo{saved: &domain.QueueState{
				TrackIds: []domain.TrackID{"00000000-0000-4000-8000-000000000001"}, NaturalOrder: []domain.TrackID{"00000000-0000-4000-8000-000000000001"}, SourceId: domain.SourceID(storedSourceId),
			}})
			rec := httptest.NewRecorder()

			track := domain.TrackID("00000000-0000-4000-8000-000000000001")
			body := saveBody(t, handler.SaveQueueRequest{
				TrackIds: []domain.TrackID{track}, RepeatMode: "off", NaturalOrder: []domain.TrackID{track}, Source: resavedSource(t, resumedSource(t, h)),
			})
			h.Routes().ServeHTTP(rec, savePut(t, body))

			if rec.Code != http.StatusNoContent {
				t.Fatalf("resaving a resumed queue must succeed, got status %d body %q for %s",
					rec.Code, rec.Body.String(), body)
			}
			if got := string(resumedSource(t, h)); got != "null" {
				t.Errorf("the resave stored a source that resumes into another rejected save: %s", got)
			}
		})
	}
}

func TestHandleGet_StillSendsSourceIdWhichTheSpecNoLongerRequires(t *testing.T) {
	h := newHandler(t, &recordingRepo{saved: &domain.QueueState{SourceId: "playlist:abc:Road+trip"}})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/queue-state", nil)
	req = req.WithContext(requestuser.ContextWithUserID(req.Context(), ids.NewUserId(ids.Real())))
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	if string(body["source_id"]) != `"playlist:abc:Road+trip"` {
		t.Errorf("source_id = %s, want it sent as before for the released builds that decode it", body["source_id"])
	}
	if _, present := body["source"]; !present {
		t.Errorf("the response lost source: %s", rec.Body.String())
	}
}

func TestQueueStateSpec_SourceIdIsOptional(t *testing.T) {
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Required   []string                   `json:"required"`
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(playbackSpec(t), &doc); err != nil {
		t.Fatal(err)
	}

	schema := doc.Components.Schemas["QueueStateResponse"]

	if _, ok := schema.Properties["source_id"]; !ok || slices.Contains(schema.Required, "source_id") {
		t.Errorf("QueueStateResponse source_id: declared=%v, required=%v; want declared and optional", ok, schema.Required)
	}
}

func TestHandleGet_IdlessPlaylistRowResumesWithNoSource(t *testing.T) {
	h := newHandler(t, &recordingRepo{saved: &domain.QueueState{SourceId: "playlist::"}})

	got := string(resumedSource(t, h))

	if got != "null" {
		t.Errorf("a stored token naming no playlist must resume as no source, got %s", got)
	}
}

func TestHandleSave_IdlessPlaylistSourceIsStoredAsNoSource(t *testing.T) {
	repo := &recordingRepo{}
	h := newHandler(t, repo)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, savePut(t, saveBody(t, handler.SaveQueueRequest{RepeatMode: "off", Source: &handler.QueueSourceRequest{Kind: handler.QueueSourceKindPlaylist, Name: "Road trip"}})))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("a playlist source naming no playlist must not fail the save, got status %d body %q", rec.Code, rec.Body.String())
	}
	if repo.saved == nil || repo.saved.SourceId != "" {
		t.Errorf("a playlist source naming no playlist must be stored as no source, got %+v", repo.saved)
	}
}

func TestHandleSave_IdlessPlaylistLegacySourceIdIsStoredAsNoSource(t *testing.T) {
	repo := &recordingRepo{}
	h := newHandler(t, repo)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, savePut(t, saveBody(t, handler.SaveQueueRequest{RepeatMode: "off", SourceId: "playlist::"})))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("a legacy source_id naming no playlist must not fail the save, got status %d body %q", rec.Code, rec.Body.String())
	}
	if repo.saved == nil || repo.saved.SourceId != "" {
		t.Errorf("a legacy source_id naming no playlist must be stored as no source, got %+v", repo.saved)
	}
}

type failingNowPlaying struct{}

func (failingNowPlaying) Lookup(_ context.Context, _ ids.UserId, _ domain.TrackID) (*ports.NowPlayingTrack, error) {
	return nil, errors.New("lookup now-playing track: context deadline exceeded")
}

func getResume(t *testing.T, nowPlaying nowPlayingReader) (int, map[string]json.RawMessage) {
	t.Helper()
	repo := &recordingRepo{saved: &domain.QueueState{
		TrackIds:     []domain.TrackID{"00000000-0000-4000-8000-000000000001", "00000000-0000-4000-8000-000000000002"},
		CurrentIdx:   1,
		NaturalOrder: []domain.TrackID{"00000000-0000-4000-8000-000000000001", "00000000-0000-4000-8000-000000000002"},
	}}
	h := newQueueHandler(t, handler.QueueHandlerDeps{Service: newQueueService(t, repo, nowPlaying, clock.Now), Limit: roomyQueueSaveLimit(), Clock: clock.Now, Metrics: noopRateLimitMetrics{}})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/queue-state", nil)
	req = req.WithContext(requestuser.ContextWithUserID(req.Context(), ids.NewUserId(ids.Real())))
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}
	return rec.Code, body
}

func TestHandleGet_FailedNowPlayingLookupIsDistinguishableFromAbsentTrack(t *testing.T) {
	failedCode, failed := getResume(t, failingNowPlaying{})
	absentCode, absent := getResume(t, absentNowPlaying{})

	if failedCode != http.StatusOK || absentCode != http.StatusOK {
		t.Fatalf("resume must still succeed with 200 either way, got failed=%d absent=%d", failedCode, absentCode)
	}
	if v, ok := failed["current_track"]; ok {
		t.Errorf("a failed lookup must not invent a current_track, got %s", v)
	}
	if got := string(failed["current_index"]); got != "1" {
		t.Errorf("a failed lookup must still return the queue state, current_index=%q", got)
	}
	if got := string(failed["current_track_unavailable"]); got != "true" {
		t.Errorf("a failed lookup must set current_track_unavailable=true, got %q", got)
	}
	if v, ok := absent["current_track_unavailable"]; ok {
		t.Errorf("an absent track is not a failure; current_track_unavailable must be omitted, got %s", v)
	}
}

func positionPut(t *testing.T, body string) *http.Request {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/queue-state/position", strings.NewReader(body))
	return req.WithContext(requestuser.ContextWithUserID(req.Context(), ids.NewUserId(ids.Real())))
}

func TestHandleSavePosition_MovesThePositionAndKeepsTheQueue(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	user := ids.NewUserId(ids.Real())
	tracks := make([]domain.TrackID, 8)
	for i := range tracks {
		tracks[i] = domain.TrackID(fmt.Sprintf("00000000-0000-4000-8000-00000000000%d", i+1))
	}
	repo.Seed(&domain.QueueState{UserId: user, TrackIds: tracks, NaturalOrder: tracks, RepeatMode: domain.RepeatAll, SourceId: "library", UpdatedAt: clock.Now().Add(-time.Minute)})
	rec := httptest.NewRecorder()

	newHandler(t, repo).Routes().ServeHTTP(rec, asUser(positionPut(t, positionBody(t, handler.SaveQueuePositionRequest{CurrentIdx: 7, CurrentTrackId: "00000000-0000-4000-8000-000000000008", PositionMs: 93000})), user))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("position save must be 204, got %d body %q", rec.Code, rec.Body.String())
	}
	got, err := repo.GetForUser(t.Context(), user)
	if err != nil || got == nil {
		t.Fatalf("GetForUser: state=%v err=%v", got, err)
	}
	if got.CurrentIdx != 7 || got.PositionMs != 93000 {
		t.Errorf("stored position = idx %d, %d ms; want idx 7, 93000 ms", got.CurrentIdx, got.PositionMs)
	}
	if !slices.Equal(got.TrackIds, tracks) || !slices.Equal(got.NaturalOrder, tracks) || got.RepeatMode != domain.RepeatAll || got.SourceId != "library" {
		t.Errorf("a position-only save changed the rest of the queue: %+v", got)
	}
}

func TestHandleSavePosition_InvalidBodyIsBadRequest(t *testing.T) {
	for name, body := range map[string]string{
		"missing track id":  positionBody(t, handler.SaveQueuePositionRequest{PositionMs: 1}),
		"negative position": positionBody(t, handler.SaveQueuePositionRequest{CurrentTrackId: "00000000-0000-4000-8000-000000000001", PositionMs: -5}),
		"malformed json":    `{"current_index":`,
	} {
		t.Run(name, func(t *testing.T) {
			repo := &recordingRepo{}
			rec := httptest.NewRecorder()

			newHandler(t, repo).Routes().ServeHTTP(rec, positionPut(t, body))

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("got status %d body %q, want 400", rec.Code, rec.Body.String())
			}
			if repo.position != nil {
				t.Fatalf("an invalid position reached the repository: %+v", repo.position)
			}
		})
	}
}

func TestHandleSavePosition_UnappliedSaveIsConflictWithItsCode(t *testing.T) {
	for want, err := range map[string]error{
		`{"type":"urn:altune:problem:playback.stale_queue_write","title":"A newer queue snapshot is already stored","status":409,"detail":"queue state not saved: a newer snapshot is already stored","code":"playback.stale_queue_write"}`:                                           fmt.Errorf("update: %w", domain.ErrStaleQueueWrite),
		`{"type":"urn:altune:problem:playback.queue_position_mismatch","title":"Queue position does not match the stored queue","status":409,"detail":"queue position not saved: the stored queue does not hold that track at that index","code":"playback.queue_position_mismatch"}`: fmt.Errorf("update: %w", domain.ErrQueuePositionMismatch),
	} {
		t.Run(want, func(t *testing.T) {
			rec := httptest.NewRecorder()

			newHandler(t, &recordingRepo{positionErr: err}).Routes().ServeHTTP(rec, positionPut(t, positionBody(t, handler.SaveQueuePositionRequest{CurrentTrackId: "00000000-0000-4000-8000-000000000001", PositionMs: 1})))

			if rec.Code != http.StatusConflict {
				t.Fatalf("got status %d body %q, want 409", rec.Code, rec.Body.String())
			}
			if got := strings.TrimSpace(rec.Body.String()); got != want {
				t.Errorf("body = %s, want %s", got, want)
			}
		})
	}
}

type noopRateLimitMetrics struct{}

func (noopRateLimitMetrics) QueueStateRateLimited() {}

func TestNewQueueHandler_RequiresItsClockAndMetrics(t *testing.T) {
	svc := newQueueService(t, &recordingRepo{}, absentNowPlaying{}, clock.Now)
	cases := map[string]struct {
		build func() (*handler.QueueHandler, error)
		want  error
	}{
		"service": {func() (*handler.QueueHandler, error) {
			return handler.NewQueueHandler(handler.QueueHandlerDeps{Limit: roomyQueueSaveLimit(), Clock: clock.Now, Metrics: noopRateLimitMetrics{}})
		}, domain.ErrCollaboratorRequired},
		"clock": {func() (*handler.QueueHandler, error) {
			return handler.NewQueueHandler(handler.QueueHandlerDeps{Service: svc, Limit: roomyQueueSaveLimit(), Metrics: noopRateLimitMetrics{}})
		}, domain.ErrCollaboratorRequired},
		"metrics": {func() (*handler.QueueHandler, error) {
			return handler.NewQueueHandler(handler.QueueHandlerDeps{Service: svc, Limit: roomyQueueSaveLimit(), Clock: clock.Now})
		}, domain.ErrCollaboratorRequired},
		"queue save limit": {func() (*handler.QueueHandler, error) {
			return handler.NewQueueHandler(handler.QueueHandlerDeps{Service: svc, Clock: clock.Now, Metrics: noopRateLimitMetrics{}})
		}, domain.ErrInvalidSetting},
	}
	for name, tt := range cases {
		t.Run(name, func(t *testing.T) {
			h, err := tt.build()

			if !errors.Is(err, tt.want) || h != nil {
				t.Fatalf("a nil %s = (%v, %v), want %v and no handler", name, h, err, tt.want)
			}
			if !strings.Contains(err.Error(), "NewQueueHandler") {
				t.Fatalf("error %q does not name the constructor", err)
			}
		})
	}
}

func TestHandleSavePosition_SharesTheQueueStateRateLimit(t *testing.T) {
	h := newQueueHandler(t, handler.QueueHandlerDeps{Service: newQueueService(t, &recordingRepo{}, absentNowPlaying{}, clock.Now), Limit: handler.QueueSaveLimit{Every: time.Hour, Burst: 1}, Clock: clock.Now, Metrics: noopRateLimitMetrics{}})
	user := ids.NewUserId(ids.Real())
	as := func(req *http.Request) *http.Request {
		return req.WithContext(requestuser.ContextWithUserID(req.Context(), user))
	}

	first := httptest.NewRecorder()
	h.Routes().ServeHTTP(first, as(savePut(t, validSaveBody(t))))
	second := httptest.NewRecorder()
	h.Routes().ServeHTTP(second, as(positionPut(t, positionBody(t, handler.SaveQueuePositionRequest{CurrentTrackId: "00000000-0000-4000-8000-000000000001", PositionMs: 1}))))

	if first.Code != http.StatusNoContent || second.Code != http.StatusTooManyRequests {
		t.Fatalf("full save then position save = %d, %d; want 204, 429 from one shared bucket", first.Code, second.Code)
	}
}

func TestHandleGet_ResponseIsUncached(t *testing.T) {
	h := newQueueHandler(t, handler.QueueHandlerDeps{Service: newQueueService(t, &recordingRepo{saved: &domain.QueueState{
		TrackIds:     []domain.TrackID{"00000000-0000-4000-8000-000000000001"},
		NaturalOrder: []domain.TrackID{"00000000-0000-4000-8000-000000000001"},
	}}, absentNowPlaying{}, clock.Now), Limit: roomyQueueSaveLimit(), Clock: clock.Now, Metrics: noopRateLimitMetrics{}})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/queue-state", nil)
	req = req.WithContext(requestuser.ContextWithUserID(req.Context(), ids.NewUserId(ids.Real())))
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	if got := rec.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Errorf("Cache-Control = %q, want %q", got, "private, no-store")
	}
}

type unavailableRepo struct {
	recordingRepo
}

func (unavailableRepo) Upsert(_ context.Context, _ *domain.QueueState) error {
	return fmt.Errorf("upsert: %w", domain.ErrQueueStateUnavailable)
}

func TestHandleSave_UnavailableWireFormat(t *testing.T) {
	rec := httptest.NewRecorder()

	newHandler(t, &unavailableRepo{}).Routes().ServeHTTP(rec, savePut(t, validSaveBody(t)))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503, body %q", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Retry-After"); got != "1" {
		t.Errorf("Retry-After = %q, want 1", got)
	}
	const want = `{"type":"urn:altune:problem:playback.unavailable","title":"Queue state temporarily unavailable","status":503,"detail":"queue state temporarily unavailable","code":"playback.unavailable"}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}

type lookAlikeRepo struct {
	recordingRepo
}

func (lookAlikeRepo) Upsert(_ context.Context, _ *domain.QueueState) error {
	return errors.New("queue state temporarily unavailable")
}

func TestHandleSave_LookAlikeUnavailableTextIsNot503(t *testing.T) {
	rec := httptest.NewRecorder()

	newHandler(t, &lookAlikeRepo{}).Routes().ServeHTTP(rec, savePut(t, validSaveBody(t)))

	if rec.Code == http.StatusServiceUnavailable {
		t.Fatalf("a plain error with the same text must not map to 503, body %q", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "playback.unavailable") {
		t.Errorf("body = %q, must not carry the unavailable code", rec.Body.String())
	}
}

type cancelingPositionRepo struct {
	recordingRepo
	cancel context.CancelFunc
}

func (r *cancelingPositionRepo) UpdatePosition(ctx context.Context, _ *domain.QueuePosition) error {
	r.cancel()
	<-ctx.Done()
	return ctx.Err()
}

type levelRecorder struct {
	mu     sync.Mutex
	levels []slog.Level
}

func (l *levelRecorder) Enabled(context.Context, slog.Level) bool { return true }

func (l *levelRecorder) Handle(_ context.Context, rec slog.Record) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.levels = append(l.levels, rec.Level)
	return nil
}

func (l *levelRecorder) WithAttrs([]slog.Attr) slog.Handler { return l }

func (l *levelRecorder) WithGroup(string) slog.Handler { return l }

func (l *levelRecorder) errorCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, lv := range l.levels {
		if lv >= slog.LevelError {
			n++
		}
	}
	return n
}

func recordLogLevels(t *testing.T) *levelRecorder {
	t.Helper()
	rec := &levelRecorder{}
	logging.UseHandler(t, rec)
	return rec
}

func TestHandleSavePosition_ClientCancelIsNotAnErrorOr5xx(t *testing.T) {
	logs := recordLogLevels(t)
	req := positionPut(t, positionBody(t, handler.SaveQueuePositionRequest{CurrentTrackId: "00000000-0000-4000-8000-000000000001", PositionMs: 1}))
	ctx, cancel := context.WithCancel(req.Context())
	defer cancel()
	rec := httptest.NewRecorder()

	newHandler(t, &cancelingPositionRepo{cancel: cancel}).Routes().ServeHTTP(rec, req.WithContext(ctx))

	if rec.Code >= http.StatusInternalServerError {
		t.Fatalf("a client disconnect returned %d, want no 5xx (body %q)", rec.Code, rec.Body.String())
	}
	if n := logs.errorCount(); n != 0 {
		t.Fatalf("a client disconnect logged %d ERROR record(s), want 0", n)
	}
}

func TestHandleSavePosition_CanceledErrorWithLiveContextStays500(t *testing.T) {
	rec := httptest.NewRecorder()

	newHandler(t, &recordingRepo{positionErr: fmt.Errorf("update: %w", context.Canceled)}).Routes().ServeHTTP(rec, positionPut(t, positionBody(t, handler.SaveQueuePositionRequest{CurrentTrackId: "00000000-0000-4000-8000-000000000001", PositionMs: 1})))

	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), `"code":"internal"`) {
		t.Fatalf("a cancel the client did not cause must stay 500 internal, got %d body %q", rec.Code, rec.Body.String())
	}
}

type exactPositionRepo struct {
	recordingRepo
}

func (r *exactPositionRepo) UpdatePosition(_ context.Context, position *domain.QueuePosition) error {
	stored := r.saved
	if stored == nil || position.CurrentIdx >= len(stored.TrackIds) || stored.TrackIds[position.CurrentIdx] != position.CurrentTrackId {
		return domain.ErrQueuePositionMismatch
	}
	r.position = position
	return nil
}

func asUser(req *http.Request, user ids.UserId) *http.Request {
	return req.WithContext(requestuser.ContextWithUserID(req.Context(), user))
}

func TestHandleSavePosition_CaseDifferingTrackIdIsNotAConflict(t *testing.T) {
	h := newHandler(t, &exactPositionRepo{})
	user := ids.NewUserId(ids.Real())
	saved := httptest.NewRecorder()
	h.Routes().ServeHTTP(saved, asUser(savePut(t, saveBody(t, handler.SaveQueueRequest{TrackIds: []domain.TrackID{"3F2504E0-4F89-11D3-9A0C-0305E82C3301"}, RepeatMode: "off"})), user))
	if saved.Code != http.StatusNoContent {
		t.Fatalf("save got status %d body %q, want 204", saved.Code, saved.Body.String())
	}

	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, asUser(positionPut(t, positionBody(t, handler.SaveQueuePositionRequest{CurrentTrackId: "3f2504e0-4f89-11d3-9a0c-0305e82c3301", PositionMs: 1})), user))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("a position write for the same track in another case got status %d body %q, want 204", rec.Code, rec.Body.String())
	}
}

func TestHandleSave_GarbageTrackIdsAreRejectedNotStored(t *testing.T) {
	for name, request := range map[string]handler.SaveQueueRequest{
		"unparseable id":           {TrackIds: []domain.TrackID{"not-a-uuid"}, RepeatMode: "off"},
		"empty elements":           {TrackIds: []domain.TrackID{"a", "", ""}, RepeatMode: "off", NaturalOrder: []domain.TrackID{"x"}},
		"natural order of another": {TrackIds: []domain.TrackID{"3f2504e0-4f89-11d3-9a0c-0305e82c3301"}, RepeatMode: "off", NaturalOrder: []domain.TrackID{"6ba7b810-9dad-11d1-80b4-00c04fd430c8"}},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &recordingRepo{}
			rec := httptest.NewRecorder()

			newHandler(t, repo).Routes().ServeHTTP(rec, savePut(t, saveBody(t, request)))

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("got status %d body %q, want 400", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), `"code":"playback.`) {
				t.Errorf("want a playback validation code, got %q", rec.Body.String())
			}
			if repo.saved != nil {
				t.Fatalf("a rejected queue was stored: %+v", repo.saved)
			}
		})
	}
}

func TestHandleSavePosition_GarbageTrackIdIsBadRequest(t *testing.T) {
	repo := &recordingRepo{}
	rec := httptest.NewRecorder()

	newHandler(t, repo).Routes().ServeHTTP(rec, positionPut(t, positionBody(t, handler.SaveQueuePositionRequest{CurrentTrackId: "not-a-uuid", PositionMs: 1})))

	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"code":"playback.malformed_track_id"`) {
		t.Fatalf("got status %d body %q, want 400 playback.malformed_track_id", rec.Code, rec.Body.String())
	}
	if repo.position != nil {
		t.Fatalf("a garbage track id reached the repository: %+v", repo.position)
	}
}

func TestHandleSave_BadSourceWinsOverBadRepeatMode(t *testing.T) {
	rec := httptest.NewRecorder()

	newHandler(t, &recordingRepo{}).Routes().ServeHTTP(rec, savePut(t, saveBody(t, handler.SaveQueueRequest{RepeatMode: "sideways", SourceId: "mixtape:7"})))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got status %d body %q, want 400", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"playback.unrecognized_source_id"`) {
		t.Errorf("the source error must win over the repeat-mode error, got %q", rec.Body.String())
	}
}

func TestHandleSave_UnknownRepeatModeIsRejectedNotStored(t *testing.T) {
	repo := &recordingRepo{}
	rec := httptest.NewRecorder()

	newHandler(t, repo).Routes().ServeHTTP(rec, savePut(t, saveBody(t, handler.SaveQueueRequest{RepeatMode: "bogus", SourceId: "library"})))

	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"code":"playback.unknown_repeat_mode"`) {
		t.Fatalf("got status %d body %q, want 400 playback.unknown_repeat_mode", rec.Code, rec.Body.String())
	}
	if repo.saved != nil {
		t.Fatalf("a queue with an unknown repeat mode was stored: %+v", repo.saved)
	}
}

func TestHandleSave_TheStructuredSourceWinsOverTheLegacySourceId(t *testing.T) {
	repo := &recordingRepo{}
	rec := httptest.NewRecorder()

	newHandler(t, repo).Routes().ServeHTTP(rec, savePut(t, saveBody(t, handler.SaveQueueRequest{RepeatMode: "off", Source: &handler.QueueSourceRequest{Kind: handler.QueueSourceKindPlaylist, PlaylistId: "a:b", Name: "road trip"}, SourceId: "library"})))

	if rec.Code != http.StatusNoContent || repo.saved == nil || repo.saved.SourceId != "playlist:a%3Ab:road+trip" {
		t.Fatalf("status %d saved %+v, want 204 and the structured source formatted over the legacy fallback", rec.Code, repo.saved)
	}
}

func TestHandleSave_RefusedSourceIdStaysOutOfTheLogs(t *testing.T) {
	buf := logging.CaptureJSON(t, slog.LevelDebug)
	rec := httptest.NewRecorder()
	track := domain.TrackID("00000000-0000-4000-8000-000000000001")
	body := saveBody(t, handler.SaveQueueRequest{
		TrackIds: []domain.TrackID{track}, RepeatMode: "off", SourceId: "mixtape:late night sad songs", NaturalOrder: []domain.TrackID{track},
	})

	newHandler(t, &recordingRepo{}).Routes().ServeHTTP(rec, savePut(t, body))

	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"code":"playback.unrecognized_source_id"`) {
		t.Fatalf("got status %d body %q, want 400 playback.unrecognized_source_id", rec.Code, rec.Body.String())
	}
	if buf.Len() == 0 {
		t.Fatal("the refusal logged nothing, so this test proves nothing")
	}
	for _, leaked := range []string{"late night sad songs", "mixtape"} {
		if strings.Contains(buf.String(), leaked) || strings.Contains(rec.Body.String(), leaked) {
			t.Errorf("the refused source_id %q reached the logs or the response; logs=%s", leaked, buf.String())
		}
	}
}

func TestHandleForget_AuditRecordNamesTheSelfServiceTrigger(t *testing.T) {
	buf := logging.CaptureJSON(t, slog.LevelInfo)
	rec := httptest.NewRecorder()

	newHandler(t, &recordingRepo{}).Routes().ServeHTTP(rec, deleteReq(t))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("got status %d body %q, want 204", rec.Code, rec.Body.String())
	}
	var audit map[string]any
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		var entry map[string]any
		if json.Unmarshal([]byte(line), &entry) == nil && entry["msg"] == "playback.queue_state_forgotten" {
			audit = entry
		}
	}
	if audit == nil {
		t.Fatalf("no playback.queue_state_forgotten record; logs=%s", buf.String())
	}
	if audit["trigger"] != "self" {
		t.Errorf("trigger = %v, want self; record=%v", audit["trigger"], audit)
	}
}

func newQueueService(t *testing.T, repo ports.QueueStateRepository, nowPlaying ports.NowPlayingReader, now clock.Func) *service.QueueService {
	t.Helper()
	svc, err := service.NewQueueService(repo, nowPlaying, now)
	if err != nil {
		t.Fatalf("NewQueueService: %v", err)
	}
	return svc
}

func newQueueHandler(t *testing.T, deps handler.QueueHandlerDeps) *handler.QueueHandler {
	t.Helper()
	h, err := handler.NewQueueHandler(deps)
	if err != nil {
		t.Fatalf("NewQueueHandler: %v", err)
	}
	return h
}

func roomyQueueSaveLimit() handler.QueueSaveLimit {
	return handler.QueueSaveLimit{Every: time.Second, Burst: 20}
}
