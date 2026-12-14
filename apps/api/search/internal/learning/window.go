package learning

import (
	"altune/api/search/internal/adapters/capture"
	"errors"
	"time"
)

var (
	ErrNoNewTaps  = errors.New("refit: no tap is newer than the live model's training cutoff")
	ErrNoSeenTaps = errors.New("refit: no tap is at or before the live model's training cutoff, so no comparison model can be fitted on the data the live model had")
)

func splitByTime(records []capture.Record, cutoff time.Time) (seen, fresh []capture.Record) {
	for _, rec := range records {
		if rec.TappedAt.After(cutoff) {
			fresh = append(fresh, rec)
			continue
		}
		seen = append(seen, rec)
	}
	return seen, fresh
}

func requireWindow(records []capture.Record, cutoff time.Time) (seen, fresh []capture.Record, err error) {
	seen, fresh = splitByTime(records, cutoff)
	switch {
	case len(fresh) == 0:
		return nil, nil, ErrNoNewTaps
	case len(seen) == 0:
		return nil, nil, ErrNoSeenTaps
	}
	return seen, fresh, nil
}

func newestTap(records []capture.Record) time.Time {
	var newest time.Time
	for _, rec := range records {
		if rec.TappedAt.After(newest) {
			newest = rec.TappedAt
		}
	}
	return newest
}
