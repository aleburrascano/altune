package musicbrainz_test

import (
	"altune/api/search/internal/adapters/musicbrainz"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/resilience"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func mbServer(t *testing.T, handler http.HandlerFunc) *musicbrainz.MusicBrainzAdapter {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	client := &http.Client{
		Timeout:   2 * time.Second,
		Transport: &contracttest.RewriteTransport{Base: srv.URL},
	}
	return musicbrainz.NewMusicBrainzAdapter(client, "AltuneTest/1.0 ( test@altune )")
}

func lookupRecording(a *musicbrainz.MusicBrainzAdapter) func(context.Context) error {
	return func(ctx context.Context) error {
		_, _, err := a.RecordingByMBID(ctx, "rec-1")
		return errtest.Surface(err)
	}
}

func notFoundClient() *http.Client {
	return &http.Client{Transport: contracttest.FakeRoundTripper{Fn: func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusNotFound,
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Header:     make(http.Header),
			Request:    r,
		}, nil
	}}}
}

func TestMusicBrainzAdapter_PacesNothingItself(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lookup := lookupRecording(musicbrainz.NewMusicBrainzAdapter(notFoundClient(), "test"))
		start := clock.Now()

		for range 5 {
			_ = lookup(t.Context())
		}

		if elapsed := clock.Now().Sub(start); elapsed != 0 {
			t.Fatalf("five back-to-back lookups took %v, want no wait of the adapter's own because the transport paces the host", elapsed)
		}
	})
}

func TestMusicBrainzAdapter_PassesATransportQueueTimeoutThroughClassified(t *testing.T) {
	shed := fmt.Errorf("%w: %w", resilience.ErrQueueTimeout, context.DeadlineExceeded)
	client := &http.Client{Transport: contracttest.FakeRoundTripper{Fn: func(*http.Request) (*http.Response, error) {
		return nil, shed
	}}}

	err := lookupRecording(musicbrainz.NewMusicBrainzAdapter(client, "test"))(t.Context())

	if !errors.Is(err, core.ErrProviderRateLimitQueueTimeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want the shed to stay a queue timeout and a DeadlineExceeded", err)
	}
}
