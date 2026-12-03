package probe

import "net/http"

func TransportLiteral() *http.Transport {
	return &http.Transport{}
}
