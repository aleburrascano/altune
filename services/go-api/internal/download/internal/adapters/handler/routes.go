package handler

import (
	"altune/go-api/internal/shared/apispec"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Routes struct {
	retry     *RetryHandler
	reacquire *ReacquireHandler
}

func NewRoutes(retry *RetryHandler, reacquire *ReacquireHandler) Routes {
	return Routes{retry: retry, reacquire: reacquire}
}

func (rt Routes) Bounded(r chi.Router) {
	if rt.retry == nil || rt.reacquire == nil {
		return
	}
	apispec.Post(r, "/tracks/{trackId}/reacquire", rt.reacquire.HandleReacquire, apispec.Status(http.StatusAccepted))
	apispec.Post(r, "/tracks/{trackId}/retry", rt.retry.HandleRetryAcquisition, apispec.Status(http.StatusAccepted))
}

func (Routes) LongLived(chi.Router) {}
