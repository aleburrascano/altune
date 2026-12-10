package domain

const MaxTrackNumber = 2147483647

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
