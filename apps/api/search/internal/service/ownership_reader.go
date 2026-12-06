package service

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"fmt"
	"log/slog"
)

type ownershipReader struct {
	tracks ports.OwnedTrackLister
}

func NewOwnershipReader(tracks ports.OwnedTrackLister) ports.OwnershipReader {
	return ownershipReader{tracks: tracks}
}

func (r ownershipReader) OwnedByTitleArtist(ctx context.Context, userId ids.UserId) (map[string]ports.OwnedTrack, error) {
	tracks, err := r.tracks.ListOwnedTracks(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("read owned tracks: %w", err)
	}
	owned := make(map[string]ports.OwnedTrack, len(tracks))
	for _, track := range tracks {
		track.ISRC = music.CanonicalISRC(track.ISRC)
		claim(ctx, owned, domain.OwnershipISRCKey(track.ISRC), track)
		claim(ctx, owned, music.TrackIdentityKey(track.Title, track.Artist), track)
	}
	return owned, nil
}

func (r ownershipReader) OwnedCounts(ctx context.Context, userId ids.UserId) (domain.OwnedCounts, error) {
	tracks, err := r.tracks.ListOwnedTracks(ctx, userId)
	if err != nil {
		return domain.OwnedCounts{}, fmt.Errorf("read owned tracks: %w", err)
	}
	entries := make([]domain.OwnedEntry, len(tracks))
	for i, track := range tracks {
		entries[i] = domain.OwnedEntry{Album: track.Album, AlbumArtist: track.AlbumArtist, Artist: track.Artist}
	}
	return domain.NewOwnedCounts(entries), nil
}

func claim(ctx context.Context, owned map[string]ports.OwnedTrack, key string, track ports.OwnedTrack) {
	if key == "" {
		return
	}
	if kept, taken := owned[key]; taken {
		slog.DebugContext(ctx, "ownership.duplicate_key",
			"kept_track_id", kept.TrackID, "dropped_track_id", track.TrackID)
		return
	}
	owned[key] = track
}
