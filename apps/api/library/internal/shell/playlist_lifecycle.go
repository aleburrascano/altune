package shell

import (
	"altune/api/library/internal/core"
	"altune/api/library/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

const MaxPlaylistsPerUser = 1_000

type PlaylistLifecycleService struct {
	playlistRepo ports.PlaylistLifecycleRepository
	events       events.Publisher
	now          clock.Func
	source       ids.Source
}

func NewPlaylistLifecycleService(playlistRepo ports.PlaylistLifecycleRepository, publisher events.Publisher, now clock.Func, source ids.Source) (*PlaylistLifecycleService, error) {
	switch {
	case playlistRepo == nil:
		return nil, fmt.Errorf("NewPlaylistLifecycleService: the playlist repository: %w", core.ErrPlaylistCollaboratorRequired)
	case publisher == nil:
		return nil, fmt.Errorf("NewPlaylistLifecycleService: the events publisher: %w", core.ErrPlaylistCollaboratorRequired)
	case now == nil:
		return nil, fmt.Errorf("NewPlaylistLifecycleService: %w", core.ErrPlaylistClockRequired)
	case source == nil:
		return nil, fmt.Errorf("NewPlaylistLifecycleService: %w", core.ErrPlaylistIDSourceRequired)
	}
	return &PlaylistLifecycleService{playlistRepo: playlistRepo, events: publisher, now: now, source: source}, nil
}

func MustNewPlaylistLifecycleService(playlistRepo ports.PlaylistLifecycleRepository, publisher events.Publisher, now clock.Func, source ids.Source) *PlaylistLifecycleService {
	s, err := NewPlaylistLifecycleService(playlistRepo, publisher, now, source)
	if err != nil {
		panic(err)
	}
	return s
}

func (s *PlaylistLifecycleService) Create(ctx context.Context, userId ids.UserId, name string, idempotencyKey *string) (*core.Playlist, bool, error) {
	existing, found, err := s.replayKeyed(ctx, userId, idempotencyKey)
	if err != nil {
		return nil, false, err
	}
	if found {
		return existing, false, nil
	}
	playlist, err := core.NewPlaylist(userId, name, s.now(), s.source)
	if err != nil {
		return nil, false, fmt.Errorf("new playlist: %w", err)
	}
	if err := s.requirePlaylistSpace(ctx, userId); err != nil {
		return nil, false, err
	}
	stored, created, err := s.store(ctx, playlist, idempotencyKey)
	if err != nil {
		return nil, false, wrapRepoError(ctx, "create playlist", err)
	}
	if !created {
		return stored, false, nil
	}
	slog.InfoContext(ctx, "playlist created",
		"playlist_id", stored.ID.String())
	s.events.Publish(ctx, userId, events.PlaylistCreated{
		PlaylistID: stored.ID.String(),
		Name:       stored.Name,
	})
	return stored, true, nil
}

func (s *PlaylistLifecycleService) replayKeyed(ctx context.Context, userId ids.UserId, idempotencyKey *string) (*core.Playlist, bool, error) {
	if idempotencyKey == nil {
		return nil, false, nil
	}
	if err := core.ValidateIdempotencyKey(*idempotencyKey); err != nil {
		return nil, false, fmt.Errorf("validate idempotency key: %w", err)
	}
	existing, found, err := s.playlistRepo.GetByIdempotencyKey(ctx, userId, *idempotencyKey)
	if err != nil {
		return nil, false, wrapRepoError(ctx, "find playlist by idempotency key", err)
	}
	return existing, found, nil
}

func (s *PlaylistLifecycleService) store(ctx context.Context, playlist *core.Playlist, idempotencyKey *string) (*core.Playlist, bool, error) {
	if idempotencyKey != nil {
		return s.playlistRepo.CreateKeyed(ctx, playlist, *idempotencyKey)
	}
	if err := s.playlistRepo.Create(ctx, playlist); err != nil {
		return nil, false, err
	}
	return playlist, true, nil
}

func (s *PlaylistLifecycleService) requirePlaylistSpace(ctx context.Context, userId ids.UserId) error {
	held, err := s.playlistRepo.CountForUser(ctx, userId, MaxPlaylistsPerUser)
	if err != nil {
		return wrapRepoError(ctx, "count playlists", err)
	}
	if held >= MaxPlaylistsPerUser {
		slog.WarnContext(ctx, "catalog.too_many_playlists", "cap", MaxPlaylistsPerUser)
		return core.ErrTooManyPlaylists
	}
	return nil
}

func (s *PlaylistLifecycleService) List(ctx context.Context, userId ids.UserId, sort core.PlaylistSort, search string, limit, offset int) ([]core.PlaylistWithSummary, error) {
	limit, err := core.NormalizePage(limit, offset)
	if err != nil {
		return nil, fmt.Errorf("normalize page: %w", err)
	}
	result, err := s.playlistRepo.ListForUser(ctx, userId, sort, search, limit, offset)
	if err != nil {
		return nil, wrapRepoError(ctx, "list playlists", err)
	}
	return result, nil
}

func (s *PlaylistLifecycleService) Get(ctx context.Context, userId ids.UserId, playlistId core.PlaylistId) (*core.Playlist, []*core.Track, error) {
	playlist, tracks, err := s.playlistRepo.GetWithTracks(ctx, playlistId, userId)
	if err != nil {
		return nil, nil, wrapRepoError(ctx, "get playlist with tracks", err)
	}
	if playlist == nil {
		return nil, nil, core.ErrPlaylistNotFound
	}
	return playlist, tracks, nil
}

func (s *PlaylistLifecycleService) Delete(ctx context.Context, userId ids.UserId, playlistId core.PlaylistId) error {
	deleted, err := s.playlistRepo.Delete(ctx, playlistId, userId)
	if err != nil {
		return wrapRepoError(ctx, "delete playlist", err)
	}
	if !deleted {
		return core.ErrPlaylistNotFound
	}
	slog.InfoContext(ctx, "playlist deleted",
		"playlist_id", playlistId.String())
	s.events.Publish(ctx, userId, events.PlaylistDeleted{PlaylistID: playlistId.String()})
	return nil
}

func (s *PlaylistLifecycleService) Rename(ctx context.Context, userId ids.UserId, playlistId core.PlaylistId, name string) (*core.Playlist, core.PlaylistSummary, error) {
	playlist, summary, err := s.playlistRepo.GetByID(ctx, playlistId, userId)
	if err != nil {
		return nil, core.PlaylistSummary{}, wrapRepoError(ctx, "rename playlist", err)
	}
	if playlist == nil {
		return nil, core.PlaylistSummary{}, core.ErrPlaylistNotFound
	}
	if err := playlist.Rename(name, s.now()); err != nil {
		return nil, core.PlaylistSummary{}, fmt.Errorf("rename: %w", err)
	}
	if err := s.playlistRepo.Update(ctx, playlist); err != nil {
		return nil, core.PlaylistSummary{}, renameWriteError(ctx, err)
	}
	s.events.Publish(ctx, userId, events.PlaylistRenamed{
		PlaylistID: playlistId.String(),
		Name:       playlist.Name,
	})
	return playlist, summary, nil
}

func renameWriteError(ctx context.Context, err error) error {
	if errors.Is(err, core.ErrPlaylistNotOwned) {
		return core.ErrPlaylistNotFound
	}
	return wrapRepoError(ctx, "rename playlist", err)
}
