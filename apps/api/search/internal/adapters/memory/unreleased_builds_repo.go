package memory

import (
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"context"
	"slices"
	"strings"
	"sync"
	"time"
)

var _ ports.UnreleasedBuilds = (*UnreleasedBuilds)(nil)

type UnreleasedBuilds struct {
	Err    error
	mu     sync.Mutex
	builds map[artist.Channel]unreleased.Build
	songs  map[artist.Channel][]unreleased.Song
}

func NewUnreleasedBuilds() *UnreleasedBuilds {
	return &UnreleasedBuilds{builds: map[artist.Channel]unreleased.Build{}, songs: map[artist.Channel][]unreleased.Song{}}
}

func (b *UnreleasedBuilds) Want(_ context.Context, channel artist.Channel, now time.Time) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Err != nil {
		return b.Err
	}
	if build, ok := b.builds[channel]; ok {
		b.builds[channel] = build.Asked(now)
		return nil
	}
	b.builds[channel] = unreleased.Wanted(now)
	return nil
}

func (b *UnreleasedBuilds) Build(_ context.Context, channel artist.Channel) (unreleased.Build, bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Err != nil {
		return unreleased.Build{}, false, b.Err
	}
	build, ok := b.builds[channel]
	return build, ok, nil
}

func (b *UnreleasedBuilds) Songs(_ context.Context, channel artist.Channel) ([]unreleased.Song, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Err != nil {
		return nil, b.Err
	}
	return slices.Clone(b.songs[channel]), nil
}

func (b *UnreleasedBuilds) Due(_ context.Context, now time.Time) (artist.Channel, unreleased.Build, bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Err != nil {
		return artist.Channel{}, unreleased.Build{}, false, b.Err
	}
	var (
		found   bool
		channel artist.Channel
		next    unreleased.Build
	)
	for c, build := range b.builds {
		if !build.Due(now) {
			continue
		}
		if !found || build.NextAt.Before(next.NextAt) || build.NextAt.Equal(next.NextAt) && c.ID() < channel.ID() {
			found, channel, next = true, c, build
		}
	}
	return channel, next, found, nil
}

func (b *UnreleasedBuilds) SaveBuild(_ context.Context, channel artist.Channel, build unreleased.Build, songs []unreleased.Song) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Err != nil {
		return b.Err
	}
	b.builds[channel] = b.keptAsk(channel, build)
	b.songs[channel] = slices.Clone(songs)
	return nil
}

func (b *UnreleasedBuilds) keptAsk(channel artist.Channel, build unreleased.Build) unreleased.Build {
	if stored, ok := b.builds[channel]; ok {
		build.RequestedAt = stored.RequestedAt
	}
	return build
}

func (b *UnreleasedBuilds) SaveTry(_ context.Context, channel artist.Channel, build unreleased.Build) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Err != nil {
		return b.Err
	}
	b.builds[channel] = b.keptAsk(channel, build)
	return nil
}

func (b *UnreleasedBuilds) Search(_ context.Context, query string, limit int) ([]unreleased.Hit, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Err != nil {
		return nil, b.Err
	}
	channels := make([]artist.Channel, 0, len(b.songs))
	for c := range b.songs {
		channels = append(channels, c)
	}
	slices.SortFunc(channels, func(x, y artist.Channel) int { return strings.Compare(string(x.ID()), string(y.ID())) })
	var hits []unreleased.Hit
	for _, c := range channels {
		for _, s := range b.songs[c] {
			if len(hits) == limit {
				return hits, nil
			}
			if strings.Contains(unreleased.SearchKey(s.Title), query) {
				hits = append(hits, unreleased.Hit{Song: s, Artist: b.builds[c].Name})
			}
		}
	}
	return hits, nil
}
