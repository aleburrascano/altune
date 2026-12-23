package store

import "time"

const (
	RetryBase = 2 * time.Second
	RetryCap  = time.Hour
)

const retrySpread = 0.2

func RetryAt(now time.Time, retryAfter time.Duration, attempt int, jitter float64) time.Time {
	backoff := RetryBase
	for i := 1; i < attempt && backoff < RetryCap; i++ {
		backoff *= 2
	}
	spread := 1 - retrySpread + 2*retrySpread*min(max(jitter, 0), 1)
	wait := max(time.Duration(float64(backoff)*spread), retryAfter)
	return now.Add(min(wait, RetryCap))
}
