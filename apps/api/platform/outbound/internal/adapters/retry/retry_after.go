package retry

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	longestRetryWait = 30 * time.Second
	longestHold      = time.Hour
)

func parseRetryAfter(h string, now time.Time) time.Duration {
	return parseRetryAfterUpTo(h, now, longestRetryWait)
}

func parseRetryAfterUpTo(h string, now time.Time, longest time.Duration) time.Duration {
	h = strings.TrimSpace(h)
	if h == "" {
		return 0
	}
	if secs, err := strconv.Atoi(h); err == nil {
		return time.Duration(min(max(secs, 0), int(longest/time.Second))) * time.Second
	}
	when, err := http.ParseTime(h)
	if err != nil {
		return 0
	}
	return min(max(when.Sub(now), 0), longest)
}
