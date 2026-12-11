package probe

import (
	"io"
	"net/http"
)

func Raw(r *http.Request) ([]byte, error) {
	return io.ReadAll(r.Body)
}
