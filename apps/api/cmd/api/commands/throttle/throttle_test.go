package throttle_test

import (
	"altune/api/cmd/api/commands/throttle"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type answers struct {
	statuses []int
	calls    int
}

func (a *answers) RoundTrip(*http.Request) (*http.Response, error) {
	status := a.statuses[min(a.calls, len(a.statuses)-1)]
	a.calls++
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(""))}, nil
}

func get(t *testing.T, rt http.RoundTripper) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.deezer.com/album/1", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := rt.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
}

func TestWatch_RecordsTheFirstRefusalAndNamesTheHost(t *testing.T) {
	for _, status := range []int{403, 429} {
		var w throttle.Watch
		rt := w.Wrap(&answers{statuses: []int{200, status, 429}})

		get(t, rt)
		if err := w.Err(); err != nil {
			t.Fatalf("%d: a 200 recorded %v", status, err)
		}
		get(t, rt)
		get(t, rt)

		var refusal throttle.RefusalError
		if err := w.Err(); !errors.As(err, &refusal) || refusal.Status != status || refusal.Host != "api.deezer.com" {
			t.Fatalf("%d: Err = %v, want the first refusal from api.deezer.com", status, err)
		}
	}
}

func TestWatch_IgnoresOtherFailures(t *testing.T) {
	var w throttle.Watch
	rt := w.Wrap(&answers{statuses: []int{404, 500, 503}})

	get(t, rt)
	get(t, rt)
	get(t, rt)

	if err := w.Err(); err != nil {
		t.Fatalf("Err = %v, want none for 404, 500 and 503", err)
	}
}
