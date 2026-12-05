package memory

import (
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"context"
	"encoding/json"
)

const emptyTrackBody = "{}"

type trackEvents struct{ events.Publisher }

var _ ports.TrackEvents = trackEvents{}

func NewTrackEvents(next events.Publisher) ports.TrackEvents {
	if next == nil {
		return nil
	}
	return trackEvents{Publisher: next}
}

func (e trackEvents) TrackAdded(ctx context.Context, userId ids.UserId, track *domain.Track) {
	e.Publish(ctx, userId, events.TrackAddedToLibrary{TrackID: track.ID().String(), Track: json.RawMessage(emptyTrackBody)})
}
