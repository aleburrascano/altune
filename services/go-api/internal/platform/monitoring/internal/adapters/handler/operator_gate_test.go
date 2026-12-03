package handler_test

import (
	"altune/go-api/internal/platform/monitoring/internal/adapters/handler"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/logging"
	"altune/go-api/internal/shared/requestuser"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func gatedAs(t *testing.T, principalID string, caller *ids.UserId) (*httptest.ResponseRecorder, bool) {
	reached := false
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true })
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/observe/health", nil)
	if caller != nil {
		req = req.WithContext(requestuser.ContextWithUserID(req.Context(), *caller))
	}
	rec := httptest.NewRecorder()
	handler.OperatorGate(principalID)(next).ServeHTTP(rec, req)
	return rec, reached
}

func TestOperatorGate_AdmitsThePrincipal(t *testing.T) {
	principal := ids.NewUserId(uuid.New())

	rec, reached := gatedAs(t, principal.String(), &principal)

	if !reached || rec.Code != http.StatusOK {
		t.Errorf("principal: reached=%v status=%d, want admitted", reached, rec.Code)
	}
}

func TestOperatorGate_RefusesAnotherSubjectWithACodedError(t *testing.T) {
	stranger := ids.NewUserId(uuid.New())

	rec, reached := gatedAs(t, ids.NewUserId(uuid.New()).String(), &stranger)

	if reached || rec.Code != http.StatusForbidden {
		t.Fatalf("stranger: reached=%v status=%d, want 403 before the route", reached, rec.Code)
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode denial: %v", err)
	}
	if body.Code != "observe.principal_required" {
		t.Errorf("code = %q, want observe.principal_required", body.Code)
	}
}

func TestOperatorGate_EmptyPrincipalAdmitsNobody(t *testing.T) {
	caller := ids.UserId{}

	rec, reached := gatedAs(t, "", &caller)

	if reached || rec.Code != http.StatusForbidden {
		t.Errorf("empty principal: reached=%v status=%d, want 403", reached, rec.Code)
	}
}

func TestOperatorGate_DenialLogsActorPathAndCode(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelInfo)
	stranger := ids.NewUserId(uuid.New())

	gatedAs(t, ids.NewUserId(uuid.New()).String(), &stranger)

	line := logs.String()
	for _, want := range []string{`"msg":"observe.access_denied"`, stranger.String(), `"path":"/observe/health"`, `"code":"observe.principal_required"`} {
		if !strings.Contains(line, want) {
			t.Errorf("denial log %s lacks %s", line, want)
		}
	}
}
