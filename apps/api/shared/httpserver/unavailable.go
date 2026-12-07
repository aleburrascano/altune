package httpserver

import (
	"altune/api/shared/apierror"
	"context"
	"errors"
	"fmt"
	"net/http"
)

type unavailableCodeKey struct{}

var errNotAnUnavailableCode = errors.New("code is not of kind unavailable")

func UnavailableAs(code apierror.Code) func(http.Handler) http.Handler {
	if code.Kind() != apierror.KindUnavailable {
		panic(fmt.Sprintf("httpserver.UnavailableAs(%s): %v", code, errNotAnUnavailableCode))
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), unavailableCodeKey{}, code)))
		})
	}
}

func unavailableCodeOf(ctx context.Context) apierror.Code {
	if code, ok := ctx.Value(unavailableCodeKey{}).(apierror.Code); ok {
		return code
	}
	return apierror.CodeServiceUnavailable
}
