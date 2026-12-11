package httpserver

import (
	"altune/api/shared/correlation"
	"altune/api/shared/logging"
	"net/http"
)

const CorrelationIDHeader = "X-Correlation-ID"

func CorrelationID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := correlation.Parse(r.Header.Get(CorrelationIDHeader))
		if err != nil {
			id = correlation.New()
		}
		ctx := logging.ContextWithCorrelationID(r.Context(), id)
		w.Header().Set(CorrelationIDHeader, id.String())
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
