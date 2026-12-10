package handler

import (
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
)

func observeErrors(extra ...apierror.Code) apispec.Option {
	return apispec.Errors(append([]apierror.Code{
		apierror.CodeInternal,
		apierror.CodeObservePrincipalRequired,
	}, extra...)...)
}
