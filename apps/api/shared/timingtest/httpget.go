package timingtest

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

const getTimeout = 10 * time.Second

func Get(t testing.TB, url string) (*http.Response, error) {
	t.Helper()
	return GetVia(t, &http.Client{Timeout: getTimeout}, url)
}

func GetVia(t testing.TB, client *http.Client, url string) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	if err != nil {
		t.Fatalf("build GET %s: %v", url, err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}
	return resp, nil
}
