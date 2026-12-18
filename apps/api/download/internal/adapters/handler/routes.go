package handler

import (
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Routes struct {
	retry     *RetryHandler
	reacquire *ReacquireHandler
	limiter   func(http.Handler) http.Handler
}

func NewRoutes(retry *RetryHandler, reacquire *ReacquireHandler, now clock.Func) Routes {
	return Routes{retry: retry, reacquire: reacquire, limiter: newWriteRateLimiter(now)}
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
		apierror.CodeAcquisitionRateLimited,
	}, extra...)...)
}

func (rt Routes) Bounded(r chi.Router) {
	if rt.retry == nil || rt.reacquire == nil {
		return
	}
	limited := r.With(rt.limiter)
	apispec.Post(limited, "/tracks/{trackId}/reacquire", rt.reacquire.HandleReacquire,
		apispec.Auth(apispec.AuthUser), apispec.Rate(rateDownloadWrite), apispec.Write(apispec.WriteNatural), apispec.NoBody(), apispec.Status(http.StatusAccepted), admissionErrors(apierror.CodeAcquisitionReacquireNotReady))
	apispec.Post(limited, "/tracks/{trackId}/retry", rt.retry.HandleRetryAcquisition,
		apispec.Auth(apispec.AuthUser), apispec.Rate(rateDownloadWrite), apispec.Write(apispec.WriteNatural), apispec.NoBody(), apispec.Status(http.StatusAccepted), admissionErrors(apierror.CodeAcquisitionRetryNotFailed))
}
