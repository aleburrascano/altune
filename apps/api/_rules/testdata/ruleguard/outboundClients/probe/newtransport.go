package probe

import "net/http"

func NewTransport() *http.Transport {
	return new(http.Transport)
}
