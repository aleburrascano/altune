package album

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"errors"
	"fmt"
	"log/slog"

	albumcore "altune/api/search/internal/core/album"
)

var (
	ErrLoggerRequired = errors.New("album library: a logger is required")
	ErrReaderRequired = errors.New("album library: an ownership reader is required")
	errNotAttached    = errors.New("album library: no ownership reader is attached yet")
)

type Library struct {
	reader ports.OwnershipReader
	logger *slog.Logger
}

func NewLibrary(logger *slog.Logger) (*Library, error) {
	if logger == nil {
		return nil, ErrLoggerRequired
	}
	return &Library{logger: logger}, nil
}

func (l *Library) Attach(reader ports.OwnershipReader) error {
	if reader == nil {
		return ErrReaderRequired
	}
	l.reader = reader
	return nil
}

func (l *Library) OwnAlbum(ctx context.Context, known albumcore.Known) (albumcore.Known, error) {
	if l.reader == nil {
		l.logger.WarnContext(ctx, "search.album.ownership_failed", slog.String(logging.KeyError, errNotAttached.Error()))
		return known, nil
	}
	rows, err := l.reader.OwnedByTitleArtist(ctx, known.Listener)
	if err != nil {
		l.logger.WarnContext(ctx, "search.album.ownership_failed", slog.Int("tracks", len(known.Page.Tracks)), slog.String(logging.KeyError, err.Error()))
		return known, nil
	}
	owned := make(map[string]albumcore.Owned, len(known.Page.Tracks))
	for _, track := range known.Page.Tracks {
		key := albumcore.OwnershipKey(track)
		row, ok := rows[key]
		if !ok {
			continue
		}
		o, err := ownedOf(row)
		if err != nil {
			l.logger.WarnContext(ctx, "search.album.owned_track_unread", slog.String(logging.KeyError, err.Error()))
			continue
		}
		owned[key] = o
	}
	known.Owned = owned
	return known, nil
}

func (l *Library) Owned(ctx context.Context, listener ids.UserId) (map[string]albumcore.Owned, bool) {
	if l.reader == nil {
		l.logger.WarnContext(ctx, "search.album.ownership_failed", slog.String(logging.KeyError, errNotAttached.Error()))
		return nil, false
	}
	rows, err := l.reader.OwnedByTitleArtist(ctx, listener)
	if err != nil {
		l.logger.WarnContext(ctx, "search.album.ownership_failed", slog.String(logging.KeyError, err.Error()))
		return nil, false
	}
	owned := make(map[string]albumcore.Owned, len(rows))
	for key, row := range rows {
		o, err := ownedOf(row)
		if err != nil {
			l.logger.WarnContext(ctx, "search.album.owned_track_unread", slog.String(logging.KeyError, err.Error()))
			continue
		}
		owned[key] = o
	}
	return owned, true
}

func ownedOf(row ports.OwnedTrack) (albumcore.Owned, error) {
	track, err := ids.ParseTrackId(row.TrackID)
	if err != nil {
		return albumcore.Owned{}, fmt.Errorf("read an owned track's id: %w", err)
	}
	status, err := music.ParseAcquisitionStatus(row.AcquisitionStatus)
	if err != nil {
		return albumcore.Owned{}, fmt.Errorf("read an owned track's status: %w", err)
	}
	return albumcore.Owned{Track: track, Status: status}, nil
}
