package egress

import (
	"altune/api/platform/outbound/internal/adapters/retry"
	"errors"
	"fmt"
	"net/http"
)

var errRetryRecorderRequired = errors.New("live transport needs a retry recorder, pass a no-op func to switch it off")

func NewLiveTransport(onRetry func(host string)) (http.RoundTripper, error) {
	if onRetry == nil {
		return nil, errRetryRecorderRequired
	}
	o := retry.SystemOptions()
	o.OnRetry = onRetry
	transport, err := retryOver(baseTransport(), o)
	if err != nil {
		return nil, fmt.Errorf("build the live transport: %w", err)
	}
	return transport, nil
}
