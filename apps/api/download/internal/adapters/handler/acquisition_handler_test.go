package handler_test

import (
	"altune/api/download/internal/adapters/handler"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/jobs"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/requestuser"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func TestHandleRetryAcquisition_CooldownSendsRetryAfter(t *testing.T) {
	repo := memory.NewLedger()
	track := failedTrack(retryTestUserId)
	repo.Seed(track)
	router := buildRetryRouter(repo, &retryFakeScheduler{})
	path := "/tracks/" + track.ID.UUID().String() + "/retry"

	retryAssertStatus(t, retryServe(t, router, http.MethodPost, path), http.StatusAccepted)

	assertCooldownRefusal(t, retryServe(t, router, http.MethodPost, path), cooldownWindow)
}

func TestHandleReacquire_CooldownSendsRetryAfter(t *testing.T) {
	repo := memory.NewLedger()
	track := readyTrack(reacquireTestUserId)
	repo.Seed(track)
	router := buildReacquireRouter(repo, &reacquireFakeScheduler{})
	path := "/tracks/" + track.ID.UUID().String() + "/reacquire"

	retryAssertStatus(t, retryServe(t, router, http.MethodPost, path), http.StatusAccepted)

	assertCooldownRefusal(t, retryServe(t, router, http.MethodPost, path), cooldownWindow)
}

func TestHandleRetryAcquisition_CooldownRetryAfterIsTimeLeft(t *testing.T) {
	repo := memory.NewLedger()
	track := failedTrack(retryTestUserId)
	repo.Seed(track)
	manual := clocktest.NewManual(clock.Now())
	store := memory.MustNewCooldownStore(manual.Func())
	h := handler.NewRetryHandler(repo, &retryFakeScheduler{}, jobs.NewRetryAdmission(store, clock.NewTimeout))
	router := chi.NewRouter()
	router.Use(signedInAs(retryTestUserId))
	router.Post("/tracks/{trackId}/retry", h.HandleRetryAcquisition)
	path := "/tracks/" + track.ID.UUID().String() + "/retry"

	retryAssertStatus(t, retryServe(t, router, http.MethodPost, path), http.StatusAccepted)
	manual.Advance(45*time.Second + 500*time.Millisecond)

	rec := retryServe(t, router, http.MethodPost, path)
	assertCooldownActive(t, rec)
	if got := retryAfterSeconds(t, rec.Header().Get("Retry-After")); got != 15 {
		t.Errorf("Retry-After = %d, want 15 (time left, rounded up)", got)
	}
}

const cooldownWindow = time.Minute

func assertCooldownRefusal(t *testing.T, rec *httptest.ResponseRecorder, window time.Duration) {
	t.Helper()
	assertCooldownActive(t, rec)
	secs := retryAfterSeconds(t, rec.Header().Get("Retry-After"))
	if secs < 1 || secs > int(window.Seconds()) {
		t.Errorf("Retry-After = %d, want between 1 and %d", secs, int(window.Seconds()))
	}
}

func assertCooldownActive(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429 within the cooldown (body: %s)", rec.Code, rec.Body)
	}
	var env struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode body: %v (raw: %s)", err, rec.Body)
	}
	if env.Code != "acquisition.cooldown_active" {
		t.Errorf("code = %q, want acquisition.cooldown_active", env.Code)
	}
}

func retryAfterSeconds(t *testing.T, header string) int {
	t.Helper()
	secs, err := strconv.Atoi(header)
	if err != nil {
		t.Fatalf("Retry-After = %q, want whole seconds: %v", header, err)
	}
	return secs
}

func TestHandleRetryAcquisition_ShuttingDownSurfaces503AndKeepsCooldown(t *testing.T) {
	repo := memory.NewLedger()
	scheduler := &retryFakeScheduler{refuse: core.ScheduleShuttingDown}
	track := failedTrack(retryTestUserId)
	repo.Seed(track)
	router := buildRetryRouter(repo, scheduler)
	path := "/tracks/" + track.ID.UUID().String() + "/retry"

	rec := retryServe(t, router, http.MethodPost, path)
	assertShuttingDown(t, rec.Code, rec.Body.Bytes())

	scheduler.refuse = 0
	retryAssertStatus(t, retryServe(t, router, http.MethodPost, path), http.StatusAccepted)
	if len(scheduler.scheduled) != 1 {
		t.Errorf("scheduled = %d, want 1 (only the post-drain retry queued)", len(scheduler.scheduled))
	}
}

func TestHandleReacquire_ShuttingDownSurfaces503AndKeepsCooldown(t *testing.T) {
	repo := memory.NewLedger()
	scheduler := &reacquireFakeScheduler{refuse: core.ScheduleShuttingDown}
	track := readyTrack(reacquireTestUserId)
	repo.Seed(track)
	router := buildReacquireRouter(repo, scheduler)
	path := "/tracks/" + track.ID.UUID().String() + "/reacquire"

	rec := retryServe(t, router, http.MethodPost, path)
	assertShuttingDown(t, rec.Code, rec.Body.Bytes())

	scheduler.refuse = 0
	retryAssertStatus(t, retryServe(t, router, http.MethodPost, path), http.StatusAccepted)
	if len(scheduler.replaced) != 1 {
		t.Errorf("replaced = %d, want 1 (only the post-drain reacquire queued)", len(scheduler.replaced))
	}
}

func assertShuttingDown(t *testing.T, status int, body []byte) {
	t.Helper()
	if status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 while shutting down (body: %s)", status, body)
	}
	var env struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("decode body: %v (raw: %s)", err, body)
	}
	if env.Code != "acquisition.shutting_down" {
		t.Errorf("code = %q, want acquisition.shutting_down", env.Code)
	}
}

type admitAlways struct{}

func (admitAlways) Admit(_ context.Context, _ *core.TrackSnapshot, schedule func() (core.ScheduleOutcome, error)) (core.Admission, error) {
	_, err := schedule()
	return core.Admission{Outcome: core.AdmissionGranted}, err
}

func TestHandleRetryAcquisition_UsesTheInjectedAdmission(t *testing.T) {
	repo := memory.NewLedger()
	track := pendingTrack(retryTestUserId)
	repo.Seed(track)
	scheduler := &retryFakeScheduler{}
	h := handler.NewRetryHandler(repo, scheduler, admitAlways{})
	router := chi.NewRouter()
	router.Use(signedInAs(retryTestUserId))
	router.Post("/tracks/{trackId}/retry", h.HandleRetryAcquisition)

	rec := retryServe(t, router, http.MethodPost, "/tracks/"+track.ID.UUID().String()+"/retry")

	retryAssertStatus(t, rec, http.StatusAccepted)
	if len(scheduler.scheduled) != 1 {
		t.Errorf("scheduled = %d tracks, want 1", len(scheduler.scheduled))
	}
}

func TestHandleReacquire_UsesTheInjectedAdmission(t *testing.T) {
	repo := memory.NewLedger()
	track := pendingTrack(reacquireTestUserId)
	repo.Seed(track)
	scheduler := &reacquireFakeScheduler{}
	h := handler.NewReacquireHandler(repo, scheduler, admitAlways{})
	router := chi.NewRouter()
	router.Use(signedInAs(reacquireTestUserId))
	router.Post("/tracks/{trackId}/reacquire", h.HandleReacquire)

	rec := retryServe(t, router, http.MethodPost, "/tracks/"+track.ID.UUID().String()+"/reacquire")

	retryAssertStatus(t, rec, http.StatusAccepted)
	if len(scheduler.replaced) != 1 {
		t.Errorf("replaced = %d tracks, want 1", len(scheduler.replaced))
	}
}

var (
	reacquireTestUserUUID = uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	reacquireTestUserId   = ids.NewUserId(reacquireTestUserUUID)
)

type reacquireFakeScheduler struct {
	replaced []ids.TrackId
	refuse   core.ScheduleOutcome
}

func (s *reacquireFakeScheduler) ScheduleReplace(_ context.Context, _ ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error) {
	if s.refuse != 0 {
		return s.refuse, nil
	}
	s.replaced = append(s.replaced, trackId)
	return core.ScheduleAccepted, nil
}

func buildReacquireRouter(trackRepo *memory.Ledger, scheduler *reacquireFakeScheduler) chi.Router {
	h := handler.NewReacquireHandler(trackRepo, scheduler, jobs.NewReacquireAdmission(memory.MustNewCooldownStore(clock.Now), clock.NewTimeout))
	r := chi.NewRouter()
	r.Use(signedInAs(reacquireTestUserId))
	r.Post("/tracks/{trackId}/reacquire", h.HandleReacquire)
	return r
}

func TestHandleReacquire(t *testing.T) {
	tests := []struct {
		name         string
		setup        func(*memory.Ledger) string
		wantStatus   int
		wantReplaced bool
	}{
		{
			name: "streamable track returns 202 and schedules replace",
			setup: func(repo *memory.Ledger) string {
				track := readyTrack(reacquireTestUserId)
				repo.Seed(track)
				return track.ID.UUID().String()
			},
			wantStatus:   http.StatusAccepted,
			wantReplaced: true,
		},
		{
			name: "pending track (no audio) returns 409",
			setup: func(repo *memory.Ledger) string {
				track := pendingTrack(reacquireTestUserId)
				repo.Seed(track)
				return track.ID.UUID().String()
			},
			wantStatus: http.StatusConflict,
		},
		{
			name: "failed track (no audio) returns 409",
			setup: func(repo *memory.Ledger) string {
				track := failedTrack(reacquireTestUserId)
				repo.Seed(track)
				return track.ID.UUID().String()
			},
			wantStatus: http.StatusConflict,
		},
		{
			name: "not found returns 404",
			setup: func(repo *memory.Ledger) string {
				return ids.Real().String()
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "invalid track ID returns 400",
			setup: func(repo *memory.Ledger) string {
				return "not-a-uuid"
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewLedger()
			scheduler := &reacquireFakeScheduler{}
			trackId := tt.setup(repo)
			router := buildReacquireRouter(repo, scheduler)

			rec := retryServe(t, router, http.MethodPost, "/tracks/"+trackId+"/reacquire")

			retryAssertStatus(t, rec, tt.wantStatus)

			if tt.wantReplaced && len(scheduler.replaced) == 0 {
				t.Error("expected scheduler to be called, but no track was scheduled for replace")
			}
			if !tt.wantReplaced && len(scheduler.replaced) > 0 {
				t.Errorf("expected no scheduling, but %d tracks were scheduled for replace", len(scheduler.replaced))
			}
		})
	}
}

func TestHandleReacquire_Cooldown(t *testing.T) {
	repo := memory.NewLedger()
	scheduler := &reacquireFakeScheduler{}
	track := readyTrack(reacquireTestUserId)
	repo.Seed(track)
	router := buildReacquireRouter(repo, scheduler)
	path := "/tracks/" + track.ID.UUID().String() + "/reacquire"

	first := retryServe(t, router, http.MethodPost, path)
	retryAssertStatus(t, first, http.StatusAccepted)

	second := retryServe(t, router, http.MethodPost, path)
	retryAssertStatus(t, second, http.StatusTooManyRequests)

	if len(scheduler.replaced) != 1 {
		t.Errorf("expected exactly one scheduled replace, got %d", len(scheduler.replaced))
	}
}

func TestHandleReacquire_CooldownUsesStandardErrorEnvelope(t *testing.T) {
	repo := memory.NewLedger()
	scheduler := &reacquireFakeScheduler{}
	track := readyTrack(reacquireTestUserId)
	repo.Seed(track)
	router := buildReacquireRouter(repo, scheduler)
	path := "/tracks/" + track.ID.UUID().String() + "/reacquire"

	retryAssertStatus(t, retryServe(t, router, http.MethodPost, path), http.StatusAccepted)

	rec := retryServe(t, router, http.MethodPost, path)
	retryAssertStatus(t, rec, http.StatusTooManyRequests)

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v (raw: %s)", err, rec.Body.String())
	}
	if _, legacy := body["error"]; legacy {
		t.Errorf("429 body uses legacy {\"error\":...} envelope, want standard {\"detail\",\"code\"}: %s", rec.Body.String())
	}
	if detail, _ := body["detail"].(string); detail == "" {
		t.Errorf("429 body missing \"detail\", want standard envelope: %s", rec.Body.String())
	}
	if code, _ := body["code"].(string); code == "" {
		t.Errorf("429 body missing \"code\", want standard envelope: %s", rec.Body.String())
	}
}

var (
	retryTestUserUUID = uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	retryTestUserId   = ids.NewUserId(retryTestUserUUID)
)

func signedInAs(userID ids.UserId) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "" {
				r = r.WithContext(requestuser.ContextWithUserID(r.Context(), userID))
			}
			next.ServeHTTP(w, r)
		})
	}
}

func pendingTrack(userId ids.UserId) memory.LedgerTrack {
	return memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: userId, Title: "Song", Artist: "Artist", Album: "Album", Status: core.TrackPending,
	}}
}

func failedTrack(userId ids.UserId) memory.LedgerTrack {
	track := pendingTrack(userId)
	track.Status = core.TrackFailed
	return track
}

func readyTrack(userId ids.UserId) memory.LedgerTrack {
	track := pendingTrack(userId)
	audioRef := "audio/ready.opus"
	track.AudioRef, track.Status, track.Streamable = &audioRef, core.TrackReady, true
	return track
}

type retryFakeScheduler struct {
	scheduled []ids.TrackId
	corrIDs   []string
	refuse    core.ScheduleOutcome
}

func (s *retryFakeScheduler) Schedule(ctx context.Context, _ ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error) {
	if s.refuse != 0 {
		return s.refuse, nil
	}
	s.scheduled = append(s.scheduled, trackId)
	s.corrIDs = append(s.corrIDs, logging.CorrelationIDFromContext(ctx).String())
	return core.ScheduleAccepted, nil
}

func TestHandleRetryAcquisition_TheSchedulerSeesTheRequestsCorrelationID(t *testing.T) {
	track := failedTrack(retryTestUserId)
	repo := memory.NewLedger()
	repo.Seed(track)
	scheduler := &retryFakeScheduler{}
	h := handler.NewRetryHandler(repo, scheduler, jobs.NewRetryAdmission(memory.MustNewCooldownStore(clock.Now), clock.NewTimeout))
	router := chi.NewRouter()
	router.Use(httpserver.CorrelationID, signedInAs(retryTestUserId))
	router.Post("/tracks/{trackId}/retry", h.HandleRetryAcquisition)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/tracks/"+track.ID.UUID().String()+"/retry", nil)
	req.Header.Set("Authorization", "Bearer fake-token")
	req.Header.Set("X-Correlation-ID", "3fa85f64")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	retryAssertStatus(t, rec, http.StatusAccepted)
	if len(scheduler.corrIDs) != 1 || scheduler.corrIDs[0] != "3fa85f64" {
		t.Errorf("correlation ids seen by the scheduler = %q, want the request's 3fa85f64", scheduler.corrIDs)
	}
	if got := rec.Header().Get("X-Correlation-ID"); got != "3fa85f64" {
		t.Errorf("reply header = %q, want the request's id echoed", got)
	}
}

func retryServe(t *testing.T, router chi.Router, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	req.Header.Set("Authorization", "Bearer fake-token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func retryAssertStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Errorf("status = %d, want %d (body: %s)", rec.Code, want, rec.Body.String())
	}
}

func buildRetryRouter(trackRepo *memory.Ledger, scheduler *retryFakeScheduler) chi.Router {
	h := handler.NewRetryHandler(trackRepo, scheduler, jobs.NewRetryAdmission(memory.MustNewCooldownStore(clock.Now), clock.NewTimeout))
	r := chi.NewRouter()
	r.Use(signedInAs(retryTestUserId))
	r.Post("/tracks/{trackId}/retry", h.HandleRetryAcquisition)
	return r
}

type unreachableLedger struct{ *memory.Ledger }

func (unreachableLedger) Get(context.Context, ids.TrackId, ids.UserId) (*core.TrackSnapshot, error) {
	return nil, errors.New("database unavailable")
}

func TestHandleRetryAcquisition_ALedgerFailureIsA500AndSchedulesNothing(t *testing.T) {
	track := failedTrack(retryTestUserId)
	scheduler := &retryFakeScheduler{}
	h := handler.NewRetryHandler(unreachableLedger{memory.NewLedger(track)}, scheduler, jobs.NewRetryAdmission(memory.MustNewCooldownStore(clock.Now), clock.NewTimeout))
	router := chi.NewRouter()
	router.Use(signedInAs(retryTestUserId))
	router.Post("/tracks/{trackId}/retry", h.HandleRetryAcquisition)

	rec := retryServe(t, router, http.MethodPost, "/tracks/"+track.ID.UUID().String()+"/retry")

	retryAssertStatus(t, rec, http.StatusInternalServerError)
	if len(scheduler.scheduled) != 0 {
		t.Errorf("scheduled = %d, want none when the track could not be read", len(scheduler.scheduled))
	}
}

func TestHandleRetryAcquisition(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(*memory.Ledger) string
		wantStatus    int
		wantScheduled bool
	}{
		{
			name: "failed track returns 202 and schedules retry",
			setup: func(repo *memory.Ledger) string {
				track := failedTrack(retryTestUserId)
				repo.Seed(track)
				return track.ID.UUID().String()
			},
			wantStatus:    http.StatusAccepted,
			wantScheduled: true,
		},
		{
			name: "not found returns 404",
			setup: func(repo *memory.Ledger) string {
				return ids.Real().String()
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "pending track (not failed) returns 409",
			setup: func(repo *memory.Ledger) string {
				track := pendingTrack(retryTestUserId)
				repo.Seed(track)
				return track.ID.UUID().String()
			},
			wantStatus: http.StatusConflict,
		},
		{
			name: "ready track (not failed) returns 409",
			setup: func(repo *memory.Ledger) string {
				track := readyTrack(retryTestUserId)
				repo.Seed(track)
				return track.ID.UUID().String()
			},
			wantStatus: http.StatusConflict,
		},
		{
			name: "invalid track ID returns 400",
			setup: func(repo *memory.Ledger) string {
				return "not-a-uuid"
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewLedger()
			scheduler := &retryFakeScheduler{}
			trackId := tt.setup(repo)
			router := buildRetryRouter(repo, scheduler)

			rec := retryServe(t, router, http.MethodPost, "/tracks/"+trackId+"/retry")

			retryAssertStatus(t, rec, tt.wantStatus)

			if tt.wantScheduled && len(scheduler.scheduled) == 0 {
				t.Error("expected scheduler to be called, but no track was scheduled")
			}
			if !tt.wantScheduled && len(scheduler.scheduled) > 0 {
				t.Errorf("expected no scheduling, but %d tracks were scheduled", len(scheduler.scheduled))
			}
		})
	}
}

type ownedRoute struct {
	name       string
	path       string
	actionable func(ids.UserId) memory.LedgerTrack
	mount      func(ledger *memory.Ledger, cooldowns *memory.CooldownStore, as ids.UserId) (chi.Router, func() int)
}

func ownedRoutes() []ownedRoute {
	return []ownedRoute{
		{
			name:       "retry",
			path:       "/retry",
			actionable: failedTrack,
			mount: func(ledger *memory.Ledger, cooldowns *memory.CooldownStore, as ids.UserId) (chi.Router, func() int) {
				scheduler := &retryFakeScheduler{}
				r := chi.NewRouter()
				r.Use(signedInAs(as))
				r.Post("/tracks/{trackId}/retry", handler.NewRetryHandler(ledger, scheduler, jobs.NewRetryAdmission(cooldowns, clock.NewTimeout)).HandleRetryAcquisition)
				return r, func() int { return len(scheduler.scheduled) }
			},
		},
		{
			name:       "reacquire",
			path:       "/reacquire",
			actionable: readyTrack,
			mount: func(ledger *memory.Ledger, cooldowns *memory.CooldownStore, as ids.UserId) (chi.Router, func() int) {
				scheduler := &reacquireFakeScheduler{}
				r := chi.NewRouter()
				r.Use(signedInAs(as))
				r.Post("/tracks/{trackId}/reacquire", handler.NewReacquireHandler(ledger, scheduler, jobs.NewReacquireAdmission(cooldowns, clock.NewTimeout)).HandleReacquire)
				return r, func() int { return len(scheduler.replaced) }
			},
		},
	}
}

func TestHandlers_AnotherUsersTrackIsAnsweredExactlyLikeAMissingOne(t *testing.T) {
	for _, route := range ownedRoutes() {
		t.Run(route.name, func(t *testing.T) {
			owner, intruder := ids.NewUserId(ids.Real()), ids.NewUserId(ids.Real())
			track := route.actionable(owner)
			ledger := memory.NewLedger(track)
			cooldowns := memory.MustNewCooldownStore(clock.Now)
			asIntruder, intruderScheduled := route.mount(ledger, cooldowns, intruder)

			missing := retryServe(t, asIntruder, http.MethodPost, "/tracks/"+ids.Real().String()+route.path)
			theirs := retryServe(t, asIntruder, http.MethodPost, "/tracks/"+track.ID.UUID().String()+route.path)

			retryAssertStatus(t, theirs, http.StatusNotFound)
			if theirs.Body.String() != missing.Body.String() || !reflect.DeepEqual(theirs.Header(), missing.Header()) {
				t.Errorf("another user's track answered %v %q, a missing track %v %q: the two must be indistinguishable",
					theirs.Header(), theirs.Body.String(), missing.Header(), missing.Body.String())
			}
			if n := intruderScheduled(); n != 0 {
				t.Errorf("another user's request scheduled %d jobs on the owner's track", n)
			}

			asOwner, ownerScheduled := route.mount(ledger, cooldowns, owner)
			retryAssertStatus(t, retryServe(t, asOwner, http.MethodPost, "/tracks/"+track.ID.UUID().String()+route.path), http.StatusAccepted)
			if n := ownerScheduled(); n != 1 {
				t.Errorf("the owner's request scheduled %d jobs, want 1: another user's request must not use up the owner's cooldown", n)
			}
		})
	}
}

func TestHandlers_RefusalsAreProblemDocumentsWithACode(t *testing.T) {
	routes := map[string]func() (chi.Router, string){
		"reacquire": func() (chi.Router, string) {
			return buildReacquireRouter(memory.NewLedger(), &reacquireFakeScheduler{}), "reacquire"
		},
		"retry": func() (chi.Router, string) {
			return buildRetryRouter(memory.NewLedger(), &retryFakeScheduler{}), "retry"
		},
	}
	refusals := map[string]struct {
		id         string
		wantStatus int
		wantCode   string
	}{
		"malformed id":  {"not-a-uuid", http.StatusBadRequest, "catalog.invalid_track_id"},
		"unknown track": {ids.Real().String(), http.StatusNotFound, "catalog.track_not_found"},
	}
	for routeName, build := range routes {
		for refusalName, want := range refusals {
			t.Run(routeName+"/"+refusalName, func(t *testing.T) {
				router, suffix := build()
				rec := retryServe(t, router, http.MethodPost, "/tracks/"+want.id+"/"+suffix)
				retryAssertStatus(t, rec, want.wantStatus)
				if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
					t.Errorf("Content-Type = %q, want application/problem+json", ct)
				}
				var body struct {
					Code string `json:"code"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Code != want.wantCode {
					t.Errorf("body %s: code %q (decode error %v), want %q", rec.Body.String(), body.Code, err, want.wantCode)
				}
			})
		}
	}
}

func captureDefaultLog(t *testing.T) *logging.Capture {
	t.Helper()
	return logging.CaptureJSON(t, slog.LevelInfo)
}

func logRecords(t *testing.T, out *logging.Capture) []map[string]any {
	t.Helper()
	var records []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if line == "" {
			continue
		}
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("log line %q is not JSON: %v", line, err)
		}
		records = append(records, record)
	}
	return records
}

func TestHandleRetryAcquisition_ALedgerFailureIsLoggedOnceByTheBoundaryWithTheTrack(t *testing.T) {
	out := captureDefaultLog(t)
	track := failedTrack(retryTestUserId)
	h := handler.NewRetryHandler(unreachableLedger{memory.NewLedger(track)}, &retryFakeScheduler{}, jobs.NewRetryAdmission(memory.MustNewCooldownStore(clock.Now), clock.NewTimeout))
	router := chi.NewRouter()
	router.Use(signedInAs(retryTestUserId))
	router.Post("/tracks/{trackId}/retry", h.HandleRetryAcquisition)

	retryServe(t, router, http.MethodPost, "/tracks/"+track.ID.UUID().String()+"/retry")

	records := logRecords(t, out)
	if len(records) != 1 {
		t.Fatalf("log records = %d, want exactly the boundary's one: %s", len(records), out.String())
	}
	if records[0]["msg"] != "request.failed" || records[0]["level"] != "ERROR" {
		t.Errorf("record = %v, want request.failed at ERROR", records[0])
	}
	if got, _ := records[0]["error"].(string); !strings.Contains(got, track.ID.UUID().String()) || !strings.Contains(got, "database unavailable") {
		t.Errorf("error = %q, want the track id and the cause", got)
	}
}

func TestHandleRetryAcquisition_AMissingTrackIsLoggedOnceByTheBoundaryAsARejection(t *testing.T) {
	out := captureDefaultLog(t)
	router := buildRetryRouter(memory.NewLedger(), &retryFakeScheduler{})

	rec := retryServe(t, router, http.MethodPost, "/tracks/"+ids.Real().String()+"/retry")

	retryAssertStatus(t, rec, http.StatusNotFound)
	records := logRecords(t, out)
	if len(records) != 1 || records[0]["msg"] != "request.rejected" || records[0]["level"] != "INFO" {
		t.Errorf("records = %v, want exactly one request.rejected at INFO", records)
	}
}
