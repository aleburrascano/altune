package artist

import "errors"

var (
	ErrNotAChannel   = errors.New("the artist id is not a YouTube channel: UC and 22 letters, digits, - or _")
	ErrUnknownArtist = errors.New("YouTube Music has no artist page for the channel")
)
