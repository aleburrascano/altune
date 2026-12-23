package handler_test

import (
	"altune/api/download/internal/adapters/handler"
	"altune/api/download/internal/core"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type runningStoreDown struct{}

func (runningStoreDown) List(context.Context, ids.UserId) (core.RunningDownloads, error) {
	return core.RunningDownloads{}, fmt.Errorf("find the running jobs: %w", core.ErrStoreUnavailable)
}

func TestHandleList_AStoreThatIsDownAnswersUnavailable(t *testing.T) {
	ctx := requestuser.ContextWithUserID(t.Context(), ids.NewUserId(ids.Real()))
	rec := httptest.NewRecorder()

	handler.NewRunningDownloadsHandler(runningStoreDown{}).HandleList(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/downloads", nil))

	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "service.unavailable") {
		t.Errorf("answer = %d %s, want 503 service.unavailable", rec.Code, rec.Body)
	}
}
