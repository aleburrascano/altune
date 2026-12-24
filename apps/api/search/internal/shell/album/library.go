package album

import (
	"altune/api/search/internal/ports"
	"context"
	"errors"
	"log/slog"

	albumcore "altune/api/search/internal/core/album"
)

var (
	ErrLoggerRequired = errors.New("album library: a logger is required")
	ErrReaderRequired = errors.New("album library: an ownership reader is required")
)

type Library struct {
	reader ports.OwnershipReader
	logger *slog.Logger
}

func NewLibrary(logger *slog.Logger) (*Library, error) {
	return &Library{logger: logger}, nil
}

func (l *Library) Attach(reader ports.OwnershipReader) error {
	l.reader = reader
	return nil
}

func (l *Library) OwnAlbum(ctx context.Context, known albumcore.Known) (albumcore.Known, error) {
	return known, nil
}
