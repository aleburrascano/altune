package handler

import (
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"encoding/json"
	"log/slog"
)

type wireEvents struct{ events.Publisher }

func NewWireEvents(next events.Publisher) ports.TrackEvents {
	if next == nil {
		return nil
	}
	return wireEvents{Publisher: next}
}

func (w wireEvents) TrackAdded(ctx context.Context, userId ids.UserId, track *domain.Track) {
	raw, err := json.Marshal(TrackToDTO(track))
	if err != nil {
		slog.ErrorContext(ctx, "library.track_added_event_dropped", logging.KeyError, err)
		return
	}
	w.Publish(ctx, userId, events.TrackAddedToLibrary{TrackID: track.ID().String(), Track: raw})
}
