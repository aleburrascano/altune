package memory

import (
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"context"
	"time"
)

var _ ports.UnreleasedBuilds = (*UnreleasedBuilds)(nil)

type UnreleasedBuilds struct {
	Err error
}

func NewUnreleasedBuilds() *UnreleasedBuilds {
	return &UnreleasedBuilds{}
}

func (b *UnreleasedBuilds) Want(ctx context.Context, channel artist.Channel, now time.Time) error {
	return nil
}

func (b *UnreleasedBuilds) Build(ctx context.Context, channel artist.Channel) (unreleased.Build, bool, error) {
	return unreleased.Build{}, false, nil
}

func (b *UnreleasedBuilds) Songs(ctx context.Context, channel artist.Channel) ([]unreleased.Song, error) {
	return nil, nil
}

func (b *UnreleasedBuilds) Due(ctx context.Context, now time.Time) (artist.Channel, unreleased.Build, bool, error) {
	return artist.Channel{}, unreleased.Build{}, false, nil
}

func (b *UnreleasedBuilds) SaveBuild(ctx context.Context, channel artist.Channel, build unreleased.Build, songs []unreleased.Song) error {
	return nil
}

func (b *UnreleasedBuilds) SaveTry(ctx context.Context, channel artist.Channel, build unreleased.Build) error {
	return nil
}

func (b *UnreleasedBuilds) Search(ctx context.Context, query string, limit int) ([]unreleased.Hit, error) {
	return nil, nil
}
