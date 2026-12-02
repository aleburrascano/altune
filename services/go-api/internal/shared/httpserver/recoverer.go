package httpserver

import (
	"altune/go-api/internal/shared/apierror"
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/logging"
	"errors"
	"net/http"
)

const panicRecoveredEvent = "panic.recovered"

func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := newStatusWriter(w)
		panicked := background.Try(panicRecoveredEvent, func() { next.ServeHTTP(sw, r) })
		if panicked == nil {
			return
		}
		var recovered *background.PanicError
		if !errors.As(panicked, &recovered) {
			panic(panicked)
		}
		if err, ok := recovered.Value.(error); ok && errors.Is(err, http.ErrAbortHandler) {
			panic(recovered.Value)
		}
		background.LogPanic(innermostContext(r.Context()), recovered,
			logging.KeyMethod, r.Method, logging.KeyPath, r.URL.Path)
		if !sw.hasWrittenHeader {
			writeProblem(r.Context(), sw, newProblem(r, apierror.CodeInternal, internalServerErrorDetail))
		}
	})
}
