package handler

import (
	"altune/api/playback/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
	"errors"
	"net/http"
	"time"
)

type QueueSaveLimit = httpserver.RateLimit

var ErrInvalidQueueSaveLimit = errors.New("the queue save limit needs a positive interval and burst")

const (
	rateQueueState = "queue-state"

	queueStateRateInterval = 2 * time.Second
	queueStateRateBurst    = 20
)

func DefaultQueueSaveLimit() QueueSaveLimit {
	return QueueSaveLimit{Every: queueStateRateInterval, Burst: queueStateRateBurst}
}

func newUserRateLimiter(limit QueueSaveLimit, now clock.Func, metrics ports.RateLimitMetrics) func(http.Handler) http.Handler {
	return requestuser.LimitPerUser(limit, now, errQueueRateLimited, metrics.QueueStateRateLimited)
}
