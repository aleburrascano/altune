package monitoringfromdownload

import (
	"altune/api/download"
	"altune/api/platform/monitoring"
	"context"
	"time"
)

type YouTubeSessionSource interface {
	Status(ctx context.Context) download.Status
}

type sourceSessions struct {
	source YouTubeSessionSource
}

func NewSourceSessions(source YouTubeSessionSource) monitoring.SourceSessions {
	return sourceSessions{source: source}
}

func (s sourceSessions) YouTubeSignedOutSince(ctx context.Context) (time.Time, bool) {
	status := s.source.Status(ctx)
	return status.YouTubeSignedOutSince, status.YouTubeSignedOut
}
