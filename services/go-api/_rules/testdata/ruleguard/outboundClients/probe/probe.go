package probe

import "net/http"

func ClientLiteral() *http.Client {
	return &http.Client{}
}
