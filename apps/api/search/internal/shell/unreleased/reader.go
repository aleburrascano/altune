package unreleased

import (
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

var ErrOwnedRequired = errors.New("unreleased reader: the owned songs are required")

type ReaderDeps struct {
	Builds ports.UnreleasedBuilds
	Owned  ports.OwnedSongs
	Now    clock.Func
	Logger *slog.Logger
}

type Reader struct {
	d ReaderDeps
}

func NewReader(d ReaderDeps) (*Reader, error) {
	switch {
	case d.Builds == nil:
		return nil, ErrBuildsRequired
	case d.Owned == nil:
		return nil, ErrOwnedRequired
	case d.Now == nil:
		return nil, ErrClockRequired
	case d.Logger == nil:
		return nil, ErrLoggerRequired
	}
	return &Reader{d: d}, nil
}

func (r *Reader) Artist(ctx context.Context, req unreleased.Request) (unreleased.View, error) {
	now := r.d.Now()
	build, found, err := r.d.Builds.Build(ctx, req.Channel)
	if err != nil {
		return unreleased.View{}, fmt.Errorf("%w: %w", unreleased.ErrStoreFailed, err)
	}
	if !found || build.Unasked(now) {
		r.want(ctx, req.Channel, now)
	}
	if !found {
		return unreleased.View{Pending: true}, nil
	}
	stored, err := r.d.Builds.Songs(ctx, req.Channel)
	if err != nil {
		return unreleased.View{}, fmt.Errorf("%w: %w", unreleased.ErrStoreFailed, err)
	}
	songs, count := unreleased.ViewOf(stored, req.Q, req.Limit)
	hits := make([]unreleased.Hit, len(songs))
	for i, s := range songs {
		hits[i] = unreleased.Hit{Song: s, Artist: build.Name}
	}
	return unreleased.View{Items: r.owned(ctx, req.Listener, hits), Count: count, Pending: build.Pending(now)}, nil
}

func (r *Reader) want(ctx context.Context, channel artist.Channel, now time.Time) {
	if err := r.d.Builds.Want(ctx, channel, now); err != nil {
		r.d.Logger.WarnContext(ctx, "search.unreleased.want_failed", slog.String(logging.KeyError, err.Error()))
	}
}

func (r *Reader) Search(ctx context.Context, req unreleased.SearchRequest) ([]unreleased.Item, error) {
	query, ok := unreleased.SearchQuery(req.Q)
	if !ok {
		return []unreleased.Item{}, nil
	}
	hits, err := r.d.Builds.Search(ctx, query, unreleased.SearchLimit)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", unreleased.ErrStoreFailed, err)
	}
	return r.owned(ctx, req.Listener, hits), nil
}

func (r *Reader) owned(ctx context.Context, listener ids.UserId, hits []unreleased.Hit) []unreleased.Item {
	saved, ok := r.d.Owned.Owned(ctx, listener)
	items := make([]unreleased.Item, len(hits))
	for i, h := range hits {
		items[i] = unreleased.Item{Song: h.Song, Artist: h.Artist}
		if !ok {
			continue
		}
		if o, owns := saved[unreleased.OwnershipKey(h.Song, h.Artist)]; owns {
			items[i].Owned, items[i].Owns = o, true
		}
	}
	return items
}
