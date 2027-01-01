package artist

import "errors"

var (
	ErrNotAChannel   = errors.New("the artist id is not a YouTube channel: UC and 22 letters, digits, - or _")
	ErrUnknownArtist = errors.New("YouTube Music has no artist page for the channel")

	ErrLinkedWithoutAlbum = errors.New("a linked appearance needs a YouTube album id")
	ErrAlbumWithoutLink   = errors.New("only a linked appearance holds a YouTube album")
	ErrUnknownAppearance  = errors.New("the appearance outcome is not pending, linked, none or ambiguous")
)
