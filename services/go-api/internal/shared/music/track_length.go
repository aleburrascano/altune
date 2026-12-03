package music

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

var ErrImplausibleTrackLength = errors.New("track length must be a finite number of seconds from 0 to 7 days")

const (
	maxTrackLengthSeconds      = 7 * 24 * 60 * 60
	millisPerSecond            = 1000
	sameRecordingSlackSeconds  = 5
	sameRecordingShareOfLength = 0.03
)

type TrackLength struct{ seconds float64 }

func TrackLengthOf(seconds float64) (TrackLength, error) {
	if math.IsNaN(seconds) || seconds < 0 || seconds > maxTrackLengthSeconds {
		return TrackLength{}, ErrImplausibleTrackLength
	}
	return TrackLength{seconds: seconds}, nil
}

func KnownTrackLength(seconds float64) TrackLength {
	length, err := TrackLengthOf(seconds)
	if err != nil {
		return TrackLength{}
	}
	return length
}

func TrackLengthFromOptionalSeconds(seconds *float64) TrackLength {
	if seconds == nil {
		return TrackLength{}
	}
	return KnownTrackLength(*seconds)
}

func TrackLengthFromMillis(millis int64) TrackLength {
	return KnownTrackLength(float64(millis) / millisPerSecond)
}

func (l TrackLength) WholeSeconds() int { return int(l.seconds) }

func (l TrackLength) MarshalJSON() ([]byte, error) {
	out, err := json.Marshal(l.seconds)
	if err != nil {
		return nil, fmt.Errorf("marshal track length: %w", err)
	}
	return out, nil
}

func (l *TrackLength) UnmarshalJSON(encoded []byte) error {
	var seconds float64
	if err := json.Unmarshal(encoded, &seconds); err != nil {
		return fmt.Errorf("unmarshal track length: %w", err)
	}
	*l = KnownTrackLength(seconds)
	return nil
}

func (l TrackLength) Known() bool { return l.seconds > 0 }

func (l TrackLength) Seconds() float64 { return l.seconds }

func (l TrackLength) OptionalSeconds() *float64 {
	if !l.Known() {
		return nil
	}
	seconds := l.seconds
	return &seconds
}

func (l TrackLength) allowance() float64 {
	return math.Max(sameRecordingSlackSeconds, l.seconds*sameRecordingShareOfLength)
}

func (l TrackLength) SameVersion(other TrackLength) bool {
	if other.seconds > l.seconds {
		return other.SameRecording(l)
	}
	return l.SameRecording(other)
}

func (l TrackLength) SameRecording(actual TrackLength) bool {
	if !l.Known() || !actual.Known() {
		return false
	}
	return math.Abs(l.seconds-actual.seconds) <= l.allowance()
}
