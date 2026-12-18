package handler

import (
	"altune/api/playback/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
	"errors"
	"net/http"
)

type QueueSaveLimit = httpserver.RateLimit

var ErrInvalidQueueSaveLimit = errors.New("the queue save limit needs a positive interval and burst")

const rateQueueState = "queue-state"

func newUserRateLimiter(limit QueueSaveLimit, now clock.Func, metrics ports.RateLimitMetrics) func(http.Handler) http.Handler {
	return requestuser.LimitPerUser(limit, now, errQueueRateLimited, metrics.QueueStateRateLimited)
}
