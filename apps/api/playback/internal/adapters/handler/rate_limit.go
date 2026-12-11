package handler

import (
	"altune/api/playback/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
	"net/http"
	"time"
)

type QueueSaveLimit = httpserver.RateLimit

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
