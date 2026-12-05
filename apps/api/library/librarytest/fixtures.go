package librarytest

import (
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"altune/api/shared/ids"
)

func NewTrackId() ids.TrackId { return ids.Source(ids.Real).NewTrackId() }

func NewPlaylistId() domain.PlaylistId {
	return domain.PlaylistId{EntityId: ids.Source(ids.Real).NewEntityId()}
}

type discardedMetrics struct{}

func (discardedMetrics) DBCallTimedOut()  {}
func (discardedMetrics) FSCallRefused()   {}
func (discardedMetrics) FSCallAbandoned() {}

func DiscardDBCallMetrics() ports.DBCallMetrics { return discardedMetrics{} }

func DiscardFSCallMetrics() ports.FSCallMetrics { return discardedMetrics{} }
