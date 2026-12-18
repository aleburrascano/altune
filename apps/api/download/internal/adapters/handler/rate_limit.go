package handler

import (
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
	"net/http"
	"time"
)

const rateDownloadWrite = "download-write"

const (
	downloadWriteRateBurst    = 30
	downloadWriteRateInterval = 2 * time.Second
)

var downloadWriteRateLimit = httpserver.RateLimit{Every: downloadWriteRateInterval, Burst: downloadWriteRateBurst}

func newWriteRateLimiter(now clock.Func) func(http.Handler) http.Handler {
	return requestuser.LimitPerUser(downloadWriteRateLimit, now, errWriteRateLimited, nil)
}
