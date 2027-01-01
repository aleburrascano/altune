package ytmusic

import (
	"altune/api/platform/outbound"
	"altune/api/shared/clock"
	"altune/api/shared/random"
	"altune/api/shared/resilience"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const (
	ytmusicTimeout         = 8 * time.Second
	ytmusicSearchTimeout   = 3 * time.Second
	ytmusicArtistTimeout   = 2 * ytmusicSearchTimeout
	ytmArtistCalls         = 3
	ytmChallengeBackoffGap = 250 * time.Millisecond
)

var ytmChallengeBackoff = resilience.MustCappedBackoff(ytmChallengeBackoffGap, ytmChallengeBackoffGap, resilience.BackoffSettings{})

func ytmHTTPClient(transport http.RoundTripper) *http.Client {
	return outbound.MustNewClient("ytmusic-api", outbound.Policy{Timeout: ytmusicTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}, transport)
}

type challengePause struct {
	sleep  clock.Sleeper
	jitter random.Unit
}

func newChallengePause(constructor string, sleep clock.Sleeper, jitter random.Unit) (challengePause, error) {
	switch {
	case sleep == nil:
		return challengePause{}, fmt.Errorf("%s: %w", constructor, ErrSleeperRequired)
	case jitter == nil:
		return challengePause{}, fmt.Errorf("%s: %w", constructor, ErrJitterRequired)
	}
	return challengePause{sleep: sleep, jitter: jitter}, nil
}

func (p challengePause) wait(ctx context.Context) error {
	return p.sleep(ctx, ytmChallengeBackoff.DelayAt(1, p.jitter()))
}

func ytmSearchRetry(ctx context.Context, client *http.Client, pause challengePause, query string, filter ytmFilter) (*ytmResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	res, err := ytmSearch(ctx, client, query, filter)
	if !isAuthChallenge(err) {
		return res, err
	}
	if err := pause.wait(ctx); err != nil {
		return nil, err
	}
	return ytmSearch(ctx, client, query, filter)
}

func ytmBrowseRetry(ctx context.Context, client *http.Client, pause challengePause, endpoint ytmBrowseEndpoint) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	page, err := ytmBrowse(ctx, client, endpoint)
	if !isAuthChallenge(err) {
		return page, err
	}
	if err := pause.wait(ctx); err != nil {
		return nil, err
	}
	return ytmBrowse(ctx, client, endpoint)
}

type upstreamStatusCoder interface {
	UpstreamStatus() int
}

func isAuthChallenge(err error) bool {
	var status upstreamStatusCoder
	return errors.As(err, &status) && outbound.IsAuthStatus(status.UpstreamStatus())
}

func largestYTThumbnail(thumbs []ytmThumbnail) string {
	if len(thumbs) == 0 {
		return ""
	}
	return thumbs[len(thumbs)-1].URL
}

var (
	ErrJitterRequired  = errors.New("ytmusic: the adapter needs a jitter source")
	ErrSleeperRequired = errors.New("ytmusic: the adapter needs a sleeper")
)
