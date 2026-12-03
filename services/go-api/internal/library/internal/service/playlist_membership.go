package service

import (
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/internal/ports"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/events"
	sharedids "altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

const MaxPlaylistBatchSize = 500

type PlaylistMembershipService struct {
	playlistRepo ports.PlaylistMembershipRepository
	trackRepo    ports.TrackLookup
	events       events.Publisher
	now          clock.Func
}

func NewPlaylistMembershipService(playlistRepo ports.PlaylistMembershipRepository, trackRepo ports.TrackLookup, publisher events.Publisher, now clock.Func) (*PlaylistMembershipService, error) {
	switch {
	case playlistRepo == nil:
		return nil, fmt.Errorf("NewPlaylistMembershipService: the playlist repository: %w", domain.ErrPlaylistCollaboratorRequired)
	case trackRepo == nil:
		return nil, fmt.Errorf("NewPlaylistMembershipService: the track lookup: %w", domain.ErrPlaylistCollaboratorRequired)
	case publisher == nil:
		return nil, fmt.Errorf("NewPlaylistMembershipService: the events publisher: %w", domain.ErrPlaylistCollaboratorRequired)
	case now == nil:
		return nil, fmt.Errorf("NewPlaylistMembershipService: %w", domain.ErrPlaylistClockRequired)
	}
	return &PlaylistMembershipService{playlistRepo: playlistRepo, trackRepo: trackRepo, events: publisher, now: now}, nil
}

func MustNewPlaylistMembershipService(playlistRepo ports.PlaylistMembershipRepository, trackRepo ports.TrackLookup, publisher events.Publisher, now clock.Func) *PlaylistMembershipService {
	s, err := NewPlaylistMembershipService(playlistRepo, trackRepo, publisher, now)
	if err != nil {
		panic(err)
	}
	return s
}

func (s *PlaylistMembershipService) loadHolding(ctx context.Context, playlistId domain.PlaylistId, userId sharedids.UserId, candidates []domain.TrackId, op string) (domain.PlaylistHolding, error) {
	holding, found, err := s.playlistRepo.Holding(ctx, playlistId, userId, candidates)
	if err != nil {
		return domain.PlaylistHolding{}, wrapRepoError(ctx, op, err)
	}
	if !found {
		return domain.PlaylistHolding{}, domain.ErrPlaylistNotFound
	}
	return holding, nil
}

func membershipWriteError(ctx context.Context, op string, err error) error {
	if errors.Is(err, domain.ErrPlaylistNotOwned) {
		return domain.ErrPlaylistNotFound
	}
	if errors.Is(err, domain.ErrTrackMissing) {
		return domain.ErrTrackNotFound
	}
	if errors.Is(err, domain.ErrTrackAlreadyInPlaylist) || errors.Is(err, domain.ErrPlaylistFull) {
		return err
	}
	return wrapRepoError(ctx, op, err)
}

func trackIdStrings(ids []domain.TrackId) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}

func (s *PlaylistMembershipService) AddTrack(ctx context.Context, userId sharedids.UserId, playlistId domain.PlaylistId, trackId domain.TrackId) error {
	holding, err := s.loadHolding(ctx, playlistId, userId, []domain.TrackId{trackId}, "add track to playlist")
	if err != nil {
		return err
	}
	if _, err := s.trackRepo.GetByID(ctx, trackId, userId); err != nil {
		return wrapRepoError(ctx, "add track to playlist", err)
	}
	if err := holding.Admit(trackId); err != nil {
		return membershipWriteError(ctx, "add track to playlist", err)
	}
	if err := s.playlistRepo.AddTrack(ctx, userId, playlistId, trackId); err != nil {
		return membershipWriteError(ctx, "add track to playlist", err)
	}

	slog.InfoContext(ctx, "track added to playlist",
		"playlist_id", playlistId.String(), logging.KeyTrackID, trackId.String())
	s.events.Publish(ctx, userId, events.TrackAddedToPlaylist{
		PlaylistID: playlistId.String(),
		TrackID:    trackId.String(),
	})
	return nil
}

func (s *PlaylistMembershipService) AddTracks(ctx context.Context, userId sharedids.UserId, playlistId domain.PlaylistId, trackIds []domain.TrackId) (int, error) {
	if len(trackIds) > MaxPlaylistBatchSize {
		return 0, domain.NewValidationError("too many tracks in one request")
	}

	holding, err := s.loadHolding(ctx, playlistId, userId, trackIds, "add tracks to playlist")
	if err != nil {
		return 0, err
	}

	owned, err := s.ownedDistinct(ctx, userId, trackIds)
	if err != nil {
		return 0, wrapRepoError(ctx, "add tracks to playlist", err)
	}
	candidates, err := admitted(ctx, &holding, owned)
	if err != nil {
		return 0, err
	}
	if len(candidates) == 0 {
		return 0, nil
	}

	added, err := s.playlistRepo.AddTracks(ctx, userId, playlistId, candidates)
	if err != nil {
		return 0, membershipWriteError(ctx, "add tracks to playlist", err)
	}
	if len(added) == 0 {
		return 0, nil
	}

	slog.InfoContext(ctx, "tracks added to playlist",
		"playlist_id", playlistId.String(), "added", len(added), "requested", len(trackIds))
	s.events.Publish(ctx, userId, events.TracksAddedToPlaylist{
		PlaylistID: playlistId.String(),
		TrackIDs:   trackIdStrings(added),
	})
	return len(added), nil
}

func admitted(ctx context.Context, holding *domain.PlaylistHolding, candidates []domain.TrackId) ([]domain.TrackId, error) {
	out := make([]domain.TrackId, 0, len(candidates))
	for _, id := range candidates {
		err := holding.Admit(id)
		if errors.Is(err, domain.ErrTrackAlreadyInPlaylist) {
			continue
		}
		if err != nil {
			return nil, membershipWriteError(ctx, "add tracks to playlist", err)
		}
		out = append(out, id)
	}
	return out, nil
}

func (s *PlaylistMembershipService) ownedDistinct(ctx context.Context, userId sharedids.UserId, trackIds []domain.TrackId) ([]domain.TrackId, error) {
	tracks, err := s.trackRepo.ListByIDs(ctx, userId, trackIds)
	if err != nil {
		return nil, err
	}
	owned := make(map[domain.TrackId]bool, len(tracks))
	for _, t := range tracks {
		owned[t.ID()] = true
	}
	out := make([]domain.TrackId, 0, len(owned))
	for _, id := range trackIds {
		if owned[id] {
			out = append(out, id)
			delete(owned, id)
		}
	}
	return out, nil
}

func (s *PlaylistMembershipService) RemoveTrack(ctx context.Context, userId sharedids.UserId, playlistId domain.PlaylistId, trackId domain.TrackId) error {
	removed, err := s.playlistRepo.RemoveTrack(ctx, userId, playlistId, trackId)
	if err != nil {
		return membershipWriteError(ctx, "remove track from playlist", err)
	}
	if !removed {
		return nil
	}
	slog.InfoContext(ctx, "track removed from playlist",
		"playlist_id", playlistId.String(), logging.KeyTrackID, trackId.String())
	s.events.Publish(ctx, userId, events.TrackRemovedFromPlaylist{
		PlaylistID: playlistId.String(),
		TrackID:    trackId.String(),
	})
	return nil
}

func (s *PlaylistMembershipService) RemoveTracks(ctx context.Context, userId sharedids.UserId, playlistId domain.PlaylistId, trackIds []domain.TrackId) (int, error) {
	if len(trackIds) > MaxPlaylistBatchSize {
		return 0, domain.NewValidationError("too many tracks in one request")
	}

	removed, err := s.playlistRepo.RemoveTracks(ctx, userId, playlistId, trackIds)
	if err != nil {
		return 0, membershipWriteError(ctx, "remove tracks from playlist", err)
	}
	if len(removed) == 0 {
		return 0, nil
	}

	slog.InfoContext(ctx, "tracks removed from playlist",
		"playlist_id", playlistId.String(),
		"track_ids", trackIdStrings(removed), "removed", len(removed), "requested", len(trackIds))

	s.events.Publish(ctx, userId, events.TracksRemovedFromPlaylist{
		PlaylistID: playlistId.String(),
		TrackIDs:   trackIdStrings(removed),
	})
	return len(removed), nil
}

func (s *PlaylistMembershipService) Reorder(ctx context.Context, userId sharedids.UserId, playlistId domain.PlaylistId, trackIds []domain.TrackId) error {
	current, found, err := s.playlistRepo.GetTrackOrder(ctx, playlistId, userId)
	if err != nil {
		return wrapRepoError(ctx, "reorder playlist", err)
	}
	if !found {
		return domain.ErrPlaylistNotFound
	}

	playlist := &domain.Playlist{ID: playlistId, UserId: userId, Tracks: make([]domain.PlaylistTrack, len(current))}
	for i, id := range current {
		playlist.Tracks[i] = domain.PlaylistTrack{TrackId: id, Position: i}
	}
	if err := playlist.Reorder(trackIds, s.now()); err != nil {
		return fmt.Errorf("reorder playlist: %w", err)
	}

	if err := s.playlistRepo.ReorderTracks(ctx, userId, playlistId, playlist.Tracks); err != nil {
		return membershipWriteError(ctx, "reorder playlist", err)
	}
	s.events.Publish(ctx, userId, events.PlaylistReordered{
		PlaylistID: playlistId.String(),
		TrackIDs:   trackIdStrings(trackIds),
	})
	return nil
}
