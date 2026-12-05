package nearmiss

import "net/http"

func Serve() (*http.Server, *http.Cookie) {
	return &http.Server{}, new(http.Cookie)
}
