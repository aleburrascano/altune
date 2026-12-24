package album

import "errors"

var (
	ErrNotAnAlbum   = errors.New("the album id is not a YouTube Music album: MPREb_ and 11 letters, digits, - or _")
	ErrUnknownAlbum = errors.New("YouTube Music has no album page for the id")
)
