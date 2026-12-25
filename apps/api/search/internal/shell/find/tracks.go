package find

import (
	"altune/api/search/internal/core"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"errors"
	"fmt"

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
	slate, err := t.find(ctx, text)
	if err != nil {
		return nil, err
	}
	var recordings []music.RecordingIdentity
	for _, track := range findcore.TracksOf(slate, limit) {
		recordings = append(recordings, findcore.RecordingOf(track))
	}
	return recordings, nil
}

func (t *Tracks) FeaturedArtists(ctx context.Context, artist, title string) ([]core.FeaturedArtist, error) {
	slate, err := t.find(ctx, artist+" "+title)
	if err != nil {
		return nil, err
	}
	return findcore.FeaturedOf(slate, artist, title), nil
}

func (t *Tracks) find(ctx context.Context, text string) (findcore.Slate, error) {
	query, err := findcore.NewQuery(text)
	if err != nil {
		return findcore.Slate{}, fmt.Errorf("find tracks: %w", err)
	}
	slate, err := t.finder.Find(ctx, ids.SystemUserId(), query)
	if err != nil {
		return findcore.Slate{}, fmt.Errorf("find tracks: %w", err)
	}
	return slate, nil
}
