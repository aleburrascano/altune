package probe

import "net/http"

func Inbound(r *http.Request) string {
	return r.Header.Get("X-Correlation-ID")
}
