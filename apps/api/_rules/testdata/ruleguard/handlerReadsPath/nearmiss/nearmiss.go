package nearmiss

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func ParamOutsideHandler(r *http.Request) string {
	return chi.URLParam(r, "id")
}
