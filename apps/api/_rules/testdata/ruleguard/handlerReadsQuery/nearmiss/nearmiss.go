package nearmiss

import "net/http"

func QueryOutsideHandler(r *http.Request) string {
	return r.URL.Query().Get("q")
}

func HeaderInsteadOfQuery(r *http.Request) string {
	return r.Header.Get("X-Client")
}
