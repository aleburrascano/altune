package service

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"log/slog"
	"slices"
	"time"
)

const trackNumberFillTimeout = 10 * time.Second

type OwnableItem struct {
	Kind          string
	Title         string
	Artist        string
	Album         string
	ISRC          string
	TrackPosition domain.TrackPosition
	Extras        *domain.Extras
}

func (it OwnableItem) extras() domain.Extras {
	if it.Extras == nil {
		return domain.Extras{}
	}
	return *it.Extras
}

type OwnershipEnrichmentService struct {
	ownership    ports.OwnershipReader
	trackNumbers ports.TrackNumberFiller
	bg           *background.Tracker
}

type AbsentTrackNumberFiller struct{}

func (AbsentTrackNumberFiller) FillTrackNumber(context.Context, ids.UserId, ids.TrackId, int) error {
	return nil
}

func NewOwnershipEnrichmentService(
	bg *background.Tracker,
	ownership ports.OwnershipReader,
	trackNumbers ports.TrackNumberFiller,
) (*OwnershipEnrichmentService, error) {
	if bg == nil || ownership == nil || trackNumbers == nil {
		return nil, domain.ErrOwnershipCollaboratorRequired
	}
	return &OwnershipEnrichmentService{
		ownership:    ownership,
		trackNumbers: trackNumbers,
		bg:           bg,
	}, nil
}

func (s *OwnershipEnrichmentService) StampOwnership(
	ctx context.Context,
	userId ids.UserId,
	items []OwnableItem,
) {
	s.stampOwnedItems(ctx, userId, items)
}

func (s *OwnershipEnrichmentService) stampOwnedItems(
	ctx context.Context,
	userId ids.UserId,
	items []OwnableItem,
) map[string]ports.OwnedTrack {
	owned, err := s.ownership.OwnedByTitleArtist(ctx, userId)
	if err != nil {
		slog.WarnContext(ctx, "ownership.lookup_failed", logging.KeyError, err)
		return nil
	}
	counts := s.countsFor(ctx, userId, items)
	for _, item := range items {
		stampOwned(item, owned)
		stampOwnedCount(item, counts)
	}
	return owned
}

func (s *OwnershipEnrichmentService) countsFor(ctx context.Context, userId ids.UserId, items []OwnableItem) domain.OwnedCounts {
	if !slices.ContainsFunc(items, countsOwnership) {
		return domain.OwnedCounts{}
	}
	counts, err := s.ownership.OwnedCounts(ctx, userId)
	if err != nil {
		slog.WarnContext(ctx, "ownership.counts_failed", logging.KeyError, err)
		return domain.OwnedCounts{}
	}
	return counts
}

func countsOwnership(item OwnableItem) bool {
	return item.Extras != nil && (item.Kind == domain.ResultKindAlbum.String() || item.Kind == domain.ResultKindArtist.String())
}

func stampOwnedCount(item OwnableItem, counts domain.OwnedCounts) {
	if !countsOwnership(item) {
		return
	}
	if item.Kind == domain.ResultKindAlbum.String() {
		item.Extras.OwnedCount = counts.ForAlbum(item.Title, item.Artist)
		return
	}
	item.Extras.OwnedCount = counts.ForArtist(item.Title)
}

func stampOwned(item OwnableItem, owned map[string]ports.OwnedTrack) {
	if item.Kind != domain.ResultKindTrack.String() || item.Extras == nil {
		return
	}
	match, ok := ownedMatch(item, owned)
	if !ok {
		return
	}
	item.Extras.OwnedTrackID = domain.OwnedTrackID(match.TrackID)
	item.Extras.OwnedAcquisitionStatus = match.AcquisitionStatus
}

func ownedMatch(item OwnableItem, owned map[string]ports.OwnedTrack) (ports.OwnedTrack, bool) {
	itemISRC := music.CanonicalISRC(item.ISRC)
	if match, ok := owned[domain.OwnershipISRCKey(itemISRC)]; itemISRC != "" && ok {
		return match, true
	}
	match, ok := owned[music.TrackIdentityKey(item.Title, item.Artist)]
	if !ok || (itemISRC != "" && match.ISRC != "" && match.ISRC != itemISRC) {
		return ports.OwnedTrack{}, false
	}
	return match, true
}

func (s *OwnershipEnrichmentService) EnrichAlbumTracks(
	ctx context.Context,
	userId ids.UserId,
	items []OwnableItem,
) <-chan struct{} {
	owned := s.stampOwnedItems(ctx, userId, items)
	return s.fillTrackNumbers(ctx, userId, pendingTrackNumbers(items, owned))
}

func (s *OwnershipEnrichmentService) fillTrackNumbers(
	ctx context.Context,
	userId ids.UserId,
	pending map[string]int,
) <-chan struct{} {
	done := make(chan struct{})
	if len(pending) == 0 {
		close(done)
		return done
	}

	launched := s.bg.LaunchWithin(ctx, "track_number.fill", trackNumberFillTimeout, func(bgCtx context.Context) {
		defer close(done)
		s.fillPending(bgCtx, userId, pending)
	})
	if !launched {
		close(done)
	}
	return done
}

func (s *OwnershipEnrichmentService) fillPending(
	ctx context.Context,
	userId ids.UserId,
	pending map[string]int,
) {
	for trackId, position := range pending {
		if ctx.Err() != nil {
			slog.WarnContext(ctx, "track_number.fill_abandoned",
				"pending", len(pending), logging.KeyError, ctx.Err())
			return
		}
		id, err := ids.ParseTrackId(trackId)
		if err != nil {
			slog.WarnContext(ctx, "track_number.fill_failed", logging.KeyTrackID, trackId, logging.KeyError, err)
			continue
		}
		if err := s.trackNumbers.FillTrackNumber(ctx, userId, id, position); err != nil {
			slog.WarnContext(ctx, "track_number.fill_failed", logging.KeyTrackID, trackId, logging.KeyError, err)
		}
	}
}

func pendingTrackNumbers(items []OwnableItem, owned map[string]ports.OwnedTrack) map[string]int {
	byTrackID := make(map[string]ports.OwnedTrack, len(owned))
	for _, track := range owned {
		byTrackID[track.TrackID] = track
	}
	pending := map[string]int{}
	for _, item := range items {
		extras := item.extras()
		track, isOwned := byTrackID[string(extras.OwnedTrackID)]
		if !isOwned || track.TrackNumber != nil {
			continue
		}
		position := item.TrackPosition.Track
		if position <= 0 || !matchesByISRC(track, item.ISRC) || !isSameNamedAlbum(track.Album, item.Album) {
			continue
		}
		pending[track.TrackID] = position
	}
	return pending
}

func matchesByISRC(track ports.OwnedTrack, itemISRC string) bool {
	stored := music.CanonicalISRC(track.ISRC)
	return music.IsCanonicalISRC(stored) && stored == music.CanonicalISRC(itemISRC)
}

func isSameNamedAlbum(storedAlbum, pageAlbum string) bool {
	storedKey := music.TrackIdentityKey(storedAlbum, "")
	return storedKey != music.TrackIdentityKey("", "") && storedKey == music.TrackIdentityKey(pageAlbum, "")
}
