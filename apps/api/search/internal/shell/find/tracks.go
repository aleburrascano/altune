package find

import (
	"altune/api/search/internal/core"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"errors"

	findcore "altune/api/search/internal/core/find"
)

var ErrFinderRequired = errors.New("find tracks: a finder is required")

type finding interface {
	Find(ctx context.Context, user ids.UserId, query findcore.Query) (findcore.Slate, error)
}

type Tracks struct {
	finder finding
}

func NewTracks(finder finding) (*Tracks, error) {
	if finder == nil {
		return nil, ErrFinderRequired
	}
	return &Tracks{finder: finder}, nil
}

func (t *Tracks) FindRecordings(ctx context.Context, text string, limit int) ([]music.RecordingIdentity, error) {
	return nil, nil
}

func (t *Tracks) FeaturedArtists(ctx context.Context, artist, title string) ([]core.FeaturedArtist, error) {
	return nil, nil
}
