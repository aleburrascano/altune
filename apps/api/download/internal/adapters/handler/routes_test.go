package handler_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/handler"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/jobs"
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

type nothingRunning struct{}

func (nothingRunning) List(context.Context, ids.UserId) (core.RunningDownloads, error) {
	return core.RunningDownloads{}, nil
}

func mountedRoutes(rt handler.Routes) []string {
	r := chi.NewRouter()
	rt.Bounded(r)
	var mounted []string
	for _, route := range r.Routes() {
		mounted = append(mounted, route.Pattern)
	}
	return mounted
}

func TestRoutes_BoundedMountsTheListReacquireAndRetry(t *testing.T) {
	repo := memory.NewLedger()
	store := memory.MustNewCooldownStore(downloadtest.FixedNow)
	rt := handler.NewRoutes(
		handler.NewRunningDownloadsHandler(nothingRunning{}),
		handler.NewRetryHandler(repo, &retryFakeScheduler{}, jobs.NewRetryAdmission(store, clock.NewTimeout)),
		handler.NewReacquireHandler(repo, &reacquireFakeScheduler{}, jobs.NewReacquireAdmission(store, clock.NewTimeout)),
		downloadtest.FixedNow,
	)

	got := mountedRoutes(rt)

	want := map[string]bool{"/downloads": true, "/tracks/{trackId}/reacquire": true, "/tracks/{trackId}/retry": true}
	if len(got) != len(want) {
		t.Fatalf("mounted = %v, want exactly %v", got, want)
	}
	for _, pattern := range got {
		if !want[pattern] {
			t.Errorf("mounted %q, want only %v", pattern, want)
		}
	}
}

func declaredErrorCodes(t *testing.T, operation map[string]any) map[string]bool {
	t.Helper()
	codes := map[string]bool{}
	responses, _ := operation["responses"].(map[string]any)
	for _, response := range responses {
		content, _ := response.(map[string]any)["content"].(map[string]any)
		problem, ok := content["application/problem+json"].(map[string]any)
		if !ok {
			continue
		}
		schema, _ := problem["schema"].(map[string]any)
		allOf, _ := schema["allOf"].([]any)
		if len(allOf) != 2 {
			t.Fatalf("problem schema = %v, want allOf of the Problem ref and the narrowed code", schema)
		}
		narrowed, _ := allOf[1].(map[string]any)
		properties, _ := narrowed["properties"].(map[string]any)
		code, _ := properties["code"].(map[string]any)
		values, _ := code["enum"].([]any)
		for _, value := range values {
			codes[value.(string)] = true
		}
	}
	return codes
}

func wireCode(t *testing.T, err error) string {
	t.Helper()
	var coded *apierror.CodedError
	if !errors.As(err, &coded) {
		t.Fatalf("%v is not a coded error", err)
	}
	return coded.Code().String()
}

func TestRoutes_TheSpecListsEveryCodeTheHandlersAnswer(t *testing.T) {
	repo := memory.NewLedger()
	store := memory.MustNewCooldownStore(downloadtest.FixedNow)
	rt := handler.NewRoutes(
		handler.NewRunningDownloadsHandler(nothingRunning{}),
		handler.NewRetryHandler(repo, &retryFakeScheduler{}, jobs.NewRetryAdmission(store, clock.NewTimeout)),
		handler.NewReacquireHandler(repo, &reacquireFakeScheduler{}, jobs.NewReacquireAdmission(store, clock.NewTimeout)),
		downloadtest.FixedNow,
	)
	r := chi.NewRouter()
	r.Route("/v1", rt.Bounded)
	raw, err := apispec.Build(r)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	var doc struct {
		Paths map[string]map[string]map[string]any `json:"paths"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	retry := declaredErrorCodes(t, doc.Paths["/v1/tracks/{trackId}/retry"]["post"])
	reacquire := declaredErrorCodes(t, doc.Paths["/v1/tracks/{trackId}/reacquire"]["post"])

	if code := wireCode(t, handler.MapError(core.ErrTrackNotFound)); !retry[code] || !reacquire[code] {
		t.Errorf("a missing track answers %s, and the spec lists it for retry=%v reacquire=%v", code, retry[code], reacquire[code])
	}
	for outcome, refusal := range everyRefusal() {
		code := wireCode(t, handler.RefusalOf(refusal))
		wantRetry, wantReacquire := outcome != core.AdmissionTrackHasNoAudio, outcome != core.AdmissionTrackNotFailed
		if retry[code] != wantRetry || reacquire[code] != wantReacquire {
			t.Errorf("%s is in the spec for retry=%v reacquire=%v, want %v and %v", code, retry[code], reacquire[code], wantRetry, wantReacquire)
		}
	}
}

func TestRoutes_TheThirtyFirstQuickRetryOrReacquireOfOneUserIsRefused(t *testing.T) {
	repo := memory.NewLedger()
	store := memory.MustNewCooldownStore(downloadtest.FixedNow)
	now := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	rt := handler.NewRoutes(
		handler.NewRunningDownloadsHandler(nothingRunning{}),
		handler.NewRetryHandler(repo, &retryFakeScheduler{}, jobs.NewRetryAdmission(store, clock.NewTimeout)),
		handler.NewReacquireHandler(repo, &reacquireFakeScheduler{}, jobs.NewReacquireAdmission(store, clock.NewTimeout)),
		func() time.Time { return now },
	)
	r := chi.NewRouter()
	user := ids.NewUserId(ids.Real())
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			next.ServeHTTP(w, req.WithContext(requestuser.ContextWithUserID(req.Context(), user)))
		})
	})
	rt.Bounded(r)
	post := func(i int) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		path := []string{"/tracks/not-a-track/retry", "/tracks/not-a-track/reacquire"}[i%2]
		r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, nil))
		return rec
	}

	for i := range 30 {
		if rec := post(i); rec.Code == http.StatusTooManyRequests {
			t.Fatalf("call %d of the burst of 30 was refused", i+1)
		}
	}
	rec := post(30)

	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "acquisition.rate_limited") {
		t.Fatalf("call 31 = %d %s, want 429 acquisition.rate_limited", rec.Code, rec.Body.String())
	}
	now = now.Add(2 * time.Second)
	if rec := post(31); rec.Code == http.StatusTooManyRequests {
		t.Errorf("a call 2s after the burst = 429, want one more allowed")
	}
}

func TestRoutes_TheZeroValueMountsNothing(t *testing.T) {
	if got := mountedRoutes(handler.Routes{}); len(got) != 0 {
		t.Errorf("mounted = %v, want none from the zero Routes", got)
	}
}
