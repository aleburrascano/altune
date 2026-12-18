package monitoringfromdownload_test

import (
	"altune/api/app/internal/adapters/monitoringfromdownload"
	"altune/api/download"
	"context"
	"testing"
	"time"
)

type fakeSessions struct {
	since     time.Time
	signedOut bool
}

func (f fakeSessions) Status(context.Context) download.Status {
	return download.Status{YouTubeSignedOutSince: f.since, YouTubeSignedOut: f.signedOut}
}

func TestSourceSessions_ReadsTheSignedOutMomentFromTheDownloadStatus(t *testing.T) {
	since := time.Date(2026, 11, 20, 9, 30, 0, 0, time.UTC)

	got, signedOut := monitoringfromdownload.NewSourceSessions(fakeSessions{since: since, signedOut: true}).YouTubeSignedOutSince(t.Context())

	if !signedOut || !got.Equal(since) {
		t.Errorf("YouTubeSignedOutSince = (%v, %v), want (%v, true)", got, signedOut, since)
	}
}
