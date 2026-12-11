package probe

import "net/http"

func Form(r *http.Request) string {
	return r.FormValue("q")
}
