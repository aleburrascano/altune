package playbacktest

import (
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/ids/idstest"
	"altune/api/shared/logging"
	"altune/api/shared/requestuser"
	"context"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

func NewUser() ids.UserId {
	return ids.NewUserId(ids.Real())
}

func Track(name string) domain.TrackID {
	return domain.TrackID(idstest.Named(name).String())
}

func JoinTrackIds(trackIds []domain.TrackID) string {
	parts := make([]string, len(trackIds))
	for i, id := range trackIds {
		parts[i] = string(id)
	}
	return strings.Join(parts, ",")
}

func CaptureLogs(t testing.TB) *logging.Capture {
	t.Helper()
	return logging.CaptureJSON(t, slog.LevelDebug)
}

func AsUser(req *http.Request, user ids.UserId) *http.Request {
	return req.WithContext(requestuser.ContextWithUserID(req.Context(), user))
}

type NowPlaying struct {
	Tracks map[domain.TrackID]*ports.NowPlayingTrack
}

func (f *NowPlaying) Lookup(_ context.Context, _ ids.UserId, trackId domain.TrackID) (*ports.NowPlayingTrack, error) {
	track, ok := f.Tracks[trackId]
	if !ok {
		return nil, domain.ErrNowPlayingTrackNotFound
	}
	return track, nil
}

func NewQueueService(t testing.TB, repo ports.QueueStateRepository, nowPlaying ports.NowPlayingReader, now clock.Func) *service.QueueService {
	t.Helper()
	svc, err := service.NewQueueService(repo, nowPlaying, now)
	if err != nil {
		t.Fatalf("NewQueueService: %v", err)
	}
	return svc
}
