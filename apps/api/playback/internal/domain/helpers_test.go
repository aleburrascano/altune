package domain_test

import (
	"altune/api/playback/internal/adapters/handler"
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func joinIDs(trackIds []domain.TrackID) string {
	parts := make([]string, len(trackIds))
	for i, id := range trackIds {
		parts[i] = string(id)
	}
	return strings.Join(parts, ",")
}

const (
	maxQueueLength      = 10000
	maxQueueStringBytes = 4096
)

const (
	canonicalTrackA = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"
	canonicalTrackB = "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
)

func testUser() ids.UserId {
	return ids.NewUserId(ids.Real())
}

type storeSpy struct {
	stored   *domain.QueueState
	saved    *domain.QueueState
	position *domain.QueuePosition
}

func (s *storeSpy) Upsert(_ context.Context, state *domain.QueueState) error {
	s.saved = state
	return nil
}

func (s *storeSpy) UpdatePosition(_ context.Context, position *domain.QueuePosition) error {
	s.position = position
	return nil
}

func (s *storeSpy) GetForUser(context.Context, ids.UserId) (*domain.QueueState, error) {
	if s.stored == nil {
		return nil, domain.ErrQueueStateNotFound
	}
	return s.stored, nil
}

func (s *storeSpy) DeleteForUser(context.Context, ids.UserId) error {
	return nil
}

func (s *storeSpy) DeleteForUsers(context.Context, []ids.UserId) error {
	return nil
}

func saveQueue(t *testing.T, in service.SaveQueueStateInput) (*domain.QueueState, error) {
	t.Helper()
	store := &storeSpy{}
	err := newQueueService(t, store, noNowPlaying{}, clock.Now).Save(t.Context(), testUser(), in)
	return store.saved, errtest.Surface(err)
}

func savePosition(t *testing.T, in service.SaveQueuePositionInput) (*domain.QueuePosition, error) {
	t.Helper()
	store := &storeSpy{}
	err := newQueueService(t, store, noNowPlaying{}, clock.Now).SavePosition(t.Context(), testUser(), in)
	return store.position, errtest.Surface(err)
}

func validationCode(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		t.Fatal("expected a validation error, got nil")
	}
	var invalid *domain.ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("error = %T (%v), want a domain validation error", err, err)
	}
	return "playback." + string(invalid.Kind)
}

type noNowPlaying struct{}

func (noNowPlaying) Lookup(context.Context, ids.UserId, domain.TrackID) (*ports.NowPlayingTrack, error) {
	return nil, domain.ErrNowPlayingTrackNotFound
}

func newQueueService(t *testing.T, repo ports.QueueStateRepository, nowPlaying ports.NowPlayingReader, now clock.Func) *service.QueueService {
	t.Helper()
	svc, err := service.NewQueueService(repo, nowPlaying, now)
	if err != nil {
		t.Fatalf("NewQueueService: %v", err)
	}
	return svc
}

func newQueueHandler(t *testing.T, deps handler.QueueHandlerDeps) *handler.QueueHandler {
	t.Helper()
	h, err := handler.NewQueueHandler(deps)
	if err != nil {
		t.Fatalf("NewQueueHandler: %v", err)
	}
	return h
}

func roomyQueueSaveLimit() handler.QueueSaveLimit {
	return handler.QueueSaveLimit{Every: time.Second, Burst: 20}
}
