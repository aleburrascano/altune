package ports

import (
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"context"
)

type EventSubscriber interface {
	Subscribe(userId ids.UserId) (ch <-chan events.Event, cancel func())
	Replay(ctx context.Context, userId ids.UserId, afterID uint64) []events.Event
	ResumeGapped(userId ids.UserId, afterID uint64) bool
	HighestIssuedID() uint64
	LatestID(userId ids.UserId) uint64
}
