package memory

import (
	"altune/api/library/internal/core"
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

func (e trackEvents) TrackAdded(ctx context.Context, userId ids.UserId, track *core.Track) {
	e.Publish(ctx, userId, events.TrackAddedToLibrary{TrackID: track.ID().String(), Track: json.RawMessage(emptyTrackBody)})
}
