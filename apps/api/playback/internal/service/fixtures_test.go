package service_test

import (
	"altune/api/playback/internal/adapters/memory"
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/ids/idstest"
	"altune/api/shared/logging"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func captureLogs(t *testing.T) *logging.Capture {
	t.Helper()
	return logging.CaptureJSON(t, slog.LevelDebug)
}

func trk(name string) domain.TrackID {
	return domain.TrackID(idstest.Named(name).String())
}

func trkId(name string) ids.TrackId {
	return ids.TrackIdFromUUID(idstest.Named(name))
}

func joinIDs(trackIds []domain.TrackID) string {
	parts := make([]string, len(trackIds))
	for i, id := range trackIds {
		parts[i] = string(id)
	}
	return strings.Join(parts, ",")
}

func testUser() ids.UserId {
	return ids.NewUserId(ids.Real())
}

type fakeNowPlaying struct {
	Tracks map[domain.TrackID]*ports.NowPlayingTrack
}

func (f *fakeNowPlaying) Lookup(_ context.Context, _ ids.UserId, trackId domain.TrackID) (*ports.NowPlayingTrack, error) {
	track, ok := f.Tracks[trackId]
	if !ok {
		return nil, domain.ErrNowPlayingTrackNotFound
	}
	return track, nil
}

func auditRecord(t *testing.T, logs *logging.Capture, msg string) map[string]any {
	t.Helper()
	var found map[string]any
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var rec map[string]any
		if err := json.Unmarshal([]byte(line), &rec); err != nil || rec["msg"] != msg {
			continue
		}
		if found != nil {
			t.Fatalf("%q emitted more than once; logs=%s", msg, logs.String())
		}
		found = rec
	}
	if found == nil {
		t.Fatalf("no %q audit record; logs=%s", msg, logs.String())
	}
	return found
}

type undeletableQueueRepo struct {
	*memory.QueueStateRepo
	Err error
}

func (r *undeletableQueueRepo) DeleteForUser(_ context.Context, _ ids.UserId) error {
	return r.Err
}

func (r *undeletableQueueRepo) DeleteForUsers(_ context.Context, _ []ids.UserId) error {
	return r.Err
}

func newQueueService(t *testing.T, repo ports.QueueStateRepository, nowPlaying ports.NowPlayingReader, now clock.Func) *service.QueueService {
	t.Helper()
	svc, err := service.NewQueueService(repo, nowPlaying, now)
	if err != nil {
		t.Fatalf("NewQueueService: %v", err)
	}
	return svc
}
