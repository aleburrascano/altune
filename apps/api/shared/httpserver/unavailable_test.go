package httpserver_test

import (
	"altune/api/shared/apierror"
	"altune/api/shared/background"
	"altune/api/shared/httpserver"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func answerWith(t *testing.T, err error, wrap func(http.Handler) http.Handler) *httptest.ResponseRecorder {
	t.Helper()
	var h http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpserver.HandleServiceError(w, r, fmt.Errorf("load things: %w", err))
	})
	if wrap != nil {
		h = wrap(h)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil))
	return rec
}

func TestHandleServiceError_ATransientDatabaseErrorAnswers503WithTheModulesCode(t *testing.T) {
	transient := map[string]error{
		"refused connection": &pgconn.ConnectError{},
		"too many clients":   &pgconn.PgError{Code: "53300"},
		"admin shutdown":     &pgconn.PgError{Code: "57P01"},
		"network error":      &net.OpError{Op: "dial", Err: errors.New("refused")},
		"closed connection":  pgconn.ErrConnClosed,
		"unexpected eof":     io.ErrUnexpectedEOF,
	}
	for name, cause := range transient {
		t.Run(name+" with a module code", func(t *testing.T) {
			rec := answerWith(t, cause, httpserver.UnavailableAs(apierror.CodePlaybackUnavailable))

			p := decodeProblem(t, rec)

			if rec.Code != http.StatusServiceUnavailable || p.Code != apierror.CodePlaybackUnavailable.String() {
				t.Errorf("answered %d %+v, want 503 %s", rec.Code, p, apierror.CodePlaybackUnavailable)
			}
			if p.Detail != apierror.CodePlaybackUnavailable.Title() {
				t.Errorf("detail = %q, want the code title, with nothing of the cause %v", p.Detail, cause)
			}
		})
		t.Run(name+" with no module code", func(t *testing.T) {
			rec := answerWith(t, cause, nil)

			if p := decodeProblem(t, rec); rec.Code != http.StatusServiceUnavailable || p.Code != apierror.CodeServiceUnavailable.String() {
				t.Errorf("answered %d %+v, want 503 %s", rec.Code, p, apierror.CodeServiceUnavailable)
			}
		})
	}
}

func TestHandleServiceError_ACodedErrorKeepsItsCodeUnderAModuleCode(t *testing.T) {
	coded := apierror.NewError(apierror.CodeCatalogTrackNotFound, "no such track")

	rec := answerWith(t, coded, httpserver.UnavailableAs(apierror.CodePlaybackUnavailable))

	if p := decodeProblem(t, rec); rec.Code != http.StatusNotFound || p.Code != apierror.CodeCatalogTrackNotFound.String() {
		t.Errorf("answered %d %+v, want 404 catalog.track_not_found", rec.Code, p)
	}
}

func TestHandleServiceError_AnErrorThatIsNotTransientStays500(t *testing.T) {
	for name, cause := range map[string]error{
		"plain error":     errors.New("boom"),
		"constraint":      &pgconn.PgError{Code: "23505"},
		"syntax":          &pgconn.PgError{Code: "42601"},
		"unrelated wraps": fmt.Errorf("outer: %w", errors.New("inner")),
	} {
		t.Run(name, func(t *testing.T) {
			rec := answerWith(t, cause, httpserver.UnavailableAs(apierror.CodePlaybackUnavailable))

			if rec.Code != http.StatusInternalServerError {
				t.Errorf("answered %d, want 500", rec.Code)
			}
		})
	}
}

func TestUnavailableAs_RefusesACodeThatIsNotUnavailable(t *testing.T) {
	err := background.Try("test.unavailable_as", func() { httpserver.UnavailableAs(apierror.CodeRequestInvalid) })

	if err == nil {
		t.Error("UnavailableAs(request.invalid_body) did not panic at construction")
	}
}
