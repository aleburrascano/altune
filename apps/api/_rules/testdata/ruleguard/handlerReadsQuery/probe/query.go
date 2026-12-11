package probe

import "net/http"

func Search(r *http.Request) string {
	return r.URL.Query().Get("q")
}
