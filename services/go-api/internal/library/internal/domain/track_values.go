package domain

import "time"

const (
	minPlausibleYear = 1860
	MaxTrackNumber   = 2147483647
)

type Year int

func NewYear(year int, now time.Time) (Year, error) {
	if year < minPlausibleYear || year > now.UTC().Year()+1 {
		return 0, NewValidationError("year is implausible")
	}
	return Year(year), nil
}

func (y Year) Int() int { return int(y) }

type TrackNumber int

func NewTrackNumber(n int) (TrackNumber, error) {
	if n <= 0 {
		return 0, NewValidationError("track_number must be positive")
	}
	if n > MaxTrackNumber {
		return 0, NewValidationError("track_number exceeds maximum (int4)")
	}
	return TrackNumber(n), nil
}

func (n TrackNumber) Int() int { return int(n) }
