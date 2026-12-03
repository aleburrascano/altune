package handler_test

import (
	"altune/go-api/internal/download/internal/adapters/handler"
	"altune/go-api/internal/download/internal/adapters/memory"
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/service"
	"altune/go-api/internal/shared/apierror"
	"altune/go-api/internal/shared/apispec"
	"altune/go-api/internal/shared/clock"
	"encoding/json"
	"errors"
	"testing"

	"github.com/go-chi/chi/v5"
)

func mountedRoutes(rt handler.Routes) []string {
	r := chi.NewRouter()
	rt.Bounded(r)
	rt.LongLived(r)
	var mounted []string
	for _, route := range r.Routes() {
		mounted = append(mounted, route.Pattern)
	}
	return mounted
}

func TestRoutes_BoundedMountsReacquireAndRetryAndLongLivedMountsNothing(t *testing.T) {
	repo := memory.NewLedger()
	store := memory.MustNewCooldownStore(clock.Now)
	rt := handler.NewRoutes(
		handler.NewRetryHandler(repo, &retryFakeScheduler{}, service.NewRetryAdmission(store)),
		handler.NewReacquireHandler(repo, &reacquireFakeScheduler{}, service.NewReacquireAdmission(store)),
	)

	got := mountedRoutes(rt)

	want := map[string]bool{"/tracks/{trackId}/reacquire": true, "/tracks/{trackId}/retry": true}
	if len(got) != len(want) {
		t.Fatalf("mounted = %v, want exactly %v", got, want)
	}
	for _, pattern := range got {
		if !want[pattern] {
			t.Errorf("mounted %q, want only %v", pattern, want)
		}
	}
	r := chi.NewRouter()
	rt.LongLived(r)
	if len(r.Routes()) != 0 {
		t.Errorf("LongLived mounted %v, want none", r.Routes())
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

func mappedCode(t *testing.T, err error) string {
	t.Helper()
	var coded *apierror.CodedError
	if !errors.As(handler.MapError(err), &coded) {
		t.Fatalf("MapError(%v) is not a coded error", err)
	}
	return coded.Code().String()
}

func TestRoutes_TheSpecListsEveryCodeTheHandlersAnswer(t *testing.T) {
	repo := memory.NewLedger()
	store := memory.MustNewCooldownStore(clock.Now)
	rt := handler.NewRoutes(
		handler.NewRetryHandler(repo, &retryFakeScheduler{}, service.NewRetryAdmission(store)),
		handler.NewReacquireHandler(repo, &reacquireFakeScheduler{}, service.NewReacquireAdmission(store)),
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

	shared := []error{domain.ErrCooldownActive, domain.ErrTrackJobInFlight, domain.ErrSchedulerShutdown, domain.ErrAcquisitionPaused, domain.ErrTrackNotFound}
	for _, err := range shared {
		code := mappedCode(t, err)
		if !retry[code] || !reacquire[code] {
			t.Errorf("%v answers %s, and the spec lists it for retry=%v reacquire=%v", err, code, retry[code], reacquire[code])
		}
	}
	if code := mappedCode(t, domain.ErrRetryNotFailed); !retry[code] {
		t.Errorf("retry answers %s for a track that has not failed, and the spec does not list it", code)
	}
	if code := mappedCode(t, domain.ErrReacquireNotReady); !reacquire[code] {
		t.Errorf("reacquire answers %s for a track with no audio, and the spec does not list it", code)
	}
}

func TestRoutes_TheZeroValueMountsNothing(t *testing.T) {
	if got := mountedRoutes(handler.Routes{}); len(got) != 0 {
		t.Errorf("mounted = %v, want none from the zero Routes", got)
	}
}
