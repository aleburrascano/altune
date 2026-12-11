package probe

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func Show(r *http.Request) string {
	return chi.URLParam(r, "id")
}
