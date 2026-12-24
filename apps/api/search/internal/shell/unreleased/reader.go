package unreleased

import (
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"context"
	"errors"
	"log/slog"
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

func NewReader(d ReaderDeps) (*Reader, error) { return &Reader{d: d}, nil }

func (r *Reader) Artist(ctx context.Context, req unreleased.Request) (unreleased.View, error) {
	return unreleased.View{}, nil
}

func (r *Reader) Search(ctx context.Context, req unreleased.SearchRequest) ([]unreleased.Item, error) {
	return nil, nil
}
