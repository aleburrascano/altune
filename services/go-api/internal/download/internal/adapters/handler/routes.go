package handler

import (
	"altune/go-api/internal/shared/apierror"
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

func admissionErrors(extra ...apierror.Code) apispec.Option {
	return apispec.Errors(append([]apierror.Code{
		apierror.CodeInternal,
		apierror.CodeCatalogInvalidTrackID,
		apierror.CodeCatalogTrackNotFound,
		apierror.CodeAcquisitionCooldownActive,
		apierror.CodeAcquisitionJobInFlight,
		apierror.CodeAcquisitionShuttingDown,
		apierror.CodeAcquisitionPaused,
	}, extra...)...)
}

func (rt Routes) Bounded(r chi.Router) {
	if rt.retry == nil || rt.reacquire == nil {
		return
	}
	apispec.Post(r, "/tracks/{trackId}/reacquire", rt.reacquire.HandleReacquire,
		apispec.NoBody(), apispec.Status(http.StatusAccepted), admissionErrors(apierror.CodeAcquisitionReacquireNotReady))
	apispec.Post(r, "/tracks/{trackId}/retry", rt.retry.HandleRetryAcquisition,
		apispec.NoBody(), apispec.Status(http.StatusAccepted), admissionErrors(apierror.CodeAcquisitionRetryNotFailed))
}

func (Routes) LongLived(chi.Router) {}
