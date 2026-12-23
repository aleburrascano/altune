package store

import "time"

const (
	RetryBase = 2 * time.Second
	RetryCap  = time.Hour
)

func RetryAt(now time.Time, retryAfter time.Duration, attempt int, jitter float64) time.Time {
	return now
}
