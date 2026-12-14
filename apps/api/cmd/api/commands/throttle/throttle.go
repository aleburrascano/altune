package throttle

import (
	"altune/api/platform/outbound"
	"fmt"
	"net/http"
	"sync"
)

type RefusalError struct {
	Host   string
	Status int
}

func (r RefusalError) Error() string {
	if r.Status == http.StatusOK {
		return fmt.Sprintf("%s refused in the body of a 200 answer: the host is limiting this address, so the run stopped before it asks again; wait for the host to recover and rerun", r.Host)
	}
	return fmt.Sprintf("%s answered %d: the host is limiting or blocking this address, so the run stopped before it asks again; wait for the host to recover and rerun", r.Host, r.Status)
}

type Watch struct {
	mu      sync.Mutex
	refused error
}

func (w *Watch) Err() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.refused
}

func (w *Watch) Wrap(base http.RoundTripper) http.RoundTripper {
	return watched{base: base, watch: w}
}

func (w *Watch) note(host string, status int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.refused == nil {
		w.refused = RefusalError{Host: host, Status: status}
	}
}

type watched struct {
	base  http.RoundTripper
	watch *Watch
}

func (t watched) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if resp != nil && outbound.HostRefused(req.URL.Host, resp.StatusCode) {
		t.watch.note(req.URL.Host, resp.StatusCode)
	}
	if resp != nil {
		outbound.OnRefusal(req.Context(), func() { t.watch.note(req.URL.Host, http.StatusOK) })
	}
	if err != nil {
		return resp, fmt.Errorf("round trip %s: %w", req.URL.Host, err)
	}
	return resp, nil
}

func (t watched) RetriesRequests() bool { return outbound.TransportRetries(t.base) }
