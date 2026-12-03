package probe

import "net/http"

func NewClient() *http.Client {
	return new(http.Client)
}
