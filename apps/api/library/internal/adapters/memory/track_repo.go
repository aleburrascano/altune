package memory

import (
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"altune/api/shared/database"
	sharedids "altune/api/shared/ids"
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
)

type TrackRepo struct {
	*FeaturedArtistRepo

	Tracks map[string]*domain.Track

	claimable  map[string]bool
	libraryCap int

	ErrOnAdd    error
	ErrOnCount  error
	ErrOnGetBy  error
	ErrOnList   error
	ErrOnUpdate error
	ErrOnDelete error

	LastAlbumsQuery  domain.LibraryQuery
	LastArtistsQuery domain.LibraryQuery
}

var (
	_ ports.TrackAdder               = (*TrackRepo)(nil)
	_ ports.TrackCounter             = (*TrackRepo)(nil)
	_ ports.TrackAddUpdater          = (*TrackRepo)(nil)
	_ ports.TrackGetter              = (*TrackRepo)(nil)
	_ ports.TrackBatchGetter         = (*TrackRepo)(nil)
	_ ports.TrackLister              = (*TrackRepo)(nil)
	_ ports.TrackUpdater             = (*TrackRepo)(nil)
	_ ports.TrackDeleter             = (*TrackRepo)(nil)
	_ ports.TrackAudioDeleter        = (*TrackRepo)(nil)
	_ ports.TrackReadWriter          = (*TrackRepo)(nil)
	_ ports.TrackLookup              = (*TrackRepo)(nil)
	_ ports.LibraryViewRepository    = (*TrackRepo)(nil)
	_ ports.FeaturedArtistRepository = (*TrackRepo)(nil)
)

func NewTrackRepo() *TrackRepo {
	return NewCappedTrackRepo(domain.MaxTracksPerUser)
}

func NewCappedTrackRepo(libraryCap int) *TrackRepo {
	if libraryCap < 1 {
		panic("memory: NewCappedTrackRepo requires a positive cap")
	}
	repo := &TrackRepo{
		Tracks:     make(map[string]*domain.Track),
		claimable:  make(map[string]bool),
		libraryCap: libraryCap,
	}
	repo.FeaturedArtistRepo = &FeaturedArtistRepo{store: repo}
	return repo
}

func (r *TrackRepo) Add(_ context.Context, track *domain.Track) (*domain.Track, bool, error) {
	if r.ErrOnAdd != nil {
		return nil, false, r.ErrOnAdd
	}
	held := 0
	for _, t := range r.Tracks {
		if t.UserId() != track.UserId() {
			continue
		}
		if sameIdempotencyKey(t, track) || t.DedupKey() == track.DedupKey() {
			return t, false, nil
		}
		held++
	}
	if held >= r.libraryCap {
		return nil, false, domain.ErrLibraryFull
	}
	r.Tracks[track.ID().String()] = track
	r.claimable[track.ID().String()] = track.DownloadStatus() == domain.AcquisitionPending
	return track, true, nil
}

func (r *TrackRepo) Claimable(id domain.TrackId) bool {
	return r.claimable[id.String()]
}

func sameIdempotencyKey(a, b *domain.Track) bool {
	return a.IdempotencyKey() != nil && b.IdempotencyKey() != nil &&
		*a.IdempotencyKey() == *b.IdempotencyKey()
}

func (r *TrackRepo) GetByID(_ context.Context, id domain.TrackId, userId sharedids.UserId) (*domain.Track, error) {
	if r.ErrOnGetBy != nil {
		return nil, r.ErrOnGetBy
	}
	for _, t := range r.Tracks {
		if t.ID() == id && t.UserId() == userId {
			return domain.RestoreTrack(t.Snapshot()), nil
		}
	}
	return nil, domain.ErrTrackNotFound
}

func (r *TrackRepo) AudioRefInUse(_ context.Context, audioRef string, excludeTrackID domain.TrackId) (bool, error) {
	if r.ErrOnGetBy != nil {
		return false, r.ErrOnGetBy
	}
	for _, t := range r.Tracks {
		if t.ID() != excludeTrackID && t.AudioRef() != nil && *t.AudioRef() == audioRef {
			return true, nil
		}
	}
	return false, nil
}

func (r *TrackRepo) CountForUser(_ context.Context, userId sharedids.UserId, atMost int) (int, error) {
	if r.ErrOnCount != nil {
		return 0, r.ErrOnCount
	}
	held := 0
	for _, t := range r.Tracks {
		if t.UserId() != userId {
			continue
		}
		held++
		if held == atMost {
			break
		}
	}
	return held, nil
}

func (r *TrackRepo) ListForUser(_ context.Context, userId sharedids.UserId, limit, offset int) ([]*domain.Track, int, error) {
	if r.ErrOnList != nil {
		return nil, 0, r.ErrOnList
	}
	all := r.newestFirst(userId)
	total := len(all)
	if offset >= len(all) {
		return nil, total, nil
	}
	end := offset + limit
	if end > len(all) {
		end = len(all)
	}
	return all[offset:end], total, nil
}

func (r *TrackRepo) newestFirst(userId sharedids.UserId) []*domain.Track {
	var all []*domain.Track
	for _, t := range r.Tracks {
		if t.UserId() == userId {
			all = append(all, t)
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if !all[i].AddedAt().Equal(all[j].AddedAt()) {
			return all[i].AddedAt().After(all[j].AddedAt())
		}
		return all[i].ID().String() > all[j].ID().String()
	})
	return all
}

func (r *TrackRepo) ListByIDs(_ context.Context, userId sharedids.UserId, ids []domain.TrackId) ([]*domain.Track, error) {
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}
	var out []*domain.Track
	for _, id := range ids {
		if t, ok := r.Tracks[id.String()]; ok && t.UserId() == userId {
			out = append(out, t)
		}
	}
	return out, nil
}

func (r *TrackRepo) Update(_ context.Context, track *domain.Track, expectedVersion int) error {
	if r.ErrOnUpdate != nil {
		return r.ErrOnUpdate
	}
	existing, ok := r.Tracks[track.ID().String()]
	if !ok || existing.UserId() != track.UserId() {
		return fmt.Errorf("%w: track %s was deleted", domain.ErrTrackNotFound, track.ID().String())
	}
	if existing.Version() != expectedVersion {
		return fmt.Errorf("%w: track %s expected version %d, found %d",
			domain.ErrTrackVersionConflict, track.ID().String(), expectedVersion, existing.Version())
	}
	track.RecordVersion(expectedVersion + 1)
	r.Tracks[track.ID().String()] = track
	return nil
}

func rewrite(t *domain.Track, change func(*domain.TrackSnapshot)) {
	snapshot := t.Snapshot()
	change(&snapshot)
	*t = *domain.RestoreTrack(snapshot)
}

func (r *TrackRepo) Requeue(_ context.Context, id domain.TrackId) error {
	for _, t := range r.Tracks {
		if t.ID() != id {
			continue
		}
		failed := t.DownloadStatus() == domain.AcquisitionFailed
		if !failed && (t.FailureReason() == nil || *t.FailureReason() == "") {
			continue
		}
		rewrite(t, func(s *domain.TrackSnapshot) {
			if failed {
				s.DownloadStatus = domain.AcquisitionPending
			}
			s.FailureReason = nil
			s.Version++
		})
	}
	return nil
}

func (r *TrackRepo) UpdateFenced(ctx context.Context, track *domain.Track, expectedVersion, _ int, _ database.TxWork) error {
	return r.Update(ctx, track, expectedVersion)
}

func (r *TrackRepo) Delete(_ context.Context, id domain.TrackId, userId sharedids.UserId) (bool, *string, error) {
	if r.ErrOnDelete != nil {
		return false, nil, r.ErrOnDelete
	}
	key := id.String()
	t, ok := r.Tracks[key]
	if !ok || t.UserId() != userId {
		return false, nil, nil
	}
	audioRef := t.AudioRef()
	delete(r.Tracks, key)
	return true, audioRef, nil
}

func (r *TrackRepo) Seed(track *domain.Track) {
	r.Tracks[track.ID().String()] = track
}

func (r *TrackRepo) ListFilteredForUser(_ context.Context, userId sharedids.UserId, query domain.LibraryQuery) ([]*domain.Track, int, error) {
	if r.ErrOnList != nil {
		return nil, 0, r.ErrOnList
	}
	needle := strings.ToLower(query.Search)
	matched := r.userTracks(userId, func(t *domain.Track) bool {
		searched := containsFold(t.Title(), needle) || containsFold(t.Artist(), needle) || containsFold(t.Album(), needle)
		return searched && query.MatchesIdentity(t.Album(), derefText(t.AlbumArtist()), t.Artist())
	})
	slices.SortFunc(matched, trackOrder(query.Sort))
	start := min(query.Offset, len(matched))
	end := max(start, min(start+query.Limit, len(matched)))
	return matched[start:end], len(matched), nil
}

func (r *TrackRepo) userTracks(userId sharedids.UserId, keep func(*domain.Track) bool) []*domain.Track {
	var out []*domain.Track
	for _, t := range r.Tracks {
		if t.UserId() == userId && keep(t) {
			out = append(out, t)
		}
	}
	return out
}

func (r *TrackRepo) ListAlbumsForUser(_ context.Context, userId sharedids.UserId, query domain.LibraryQuery) ([]domain.AlbumGroup, error) {
	r.LastAlbumsQuery = query
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}
	needle := strings.ToLower(query.Search)
	tracks := r.userTracks(userId, func(t *domain.Track) bool {
		return t.Album() != "" &&
			(containsFold(t.Album(), needle) || containsFold(t.Artist(), needle) || containsFold(albumArtistOrNil(t), needle)) &&
			query.MatchesAlbumOwner(albumArtistOrNil(t), t.Artist())
	})
	groups := groupTracks(tracks, func(t *domain.Track) (string, string, string) {
		artist := albumArtist(t)
		return strings.ToLower(t.Album()) + "|||" + strings.ToLower(artist), t.Album(), artist
	})
	slices.SortFunc(groups, albumGroupOrder(query.Sort))
	out := make([]domain.AlbumGroup, 0, len(groups))
	for _, g := range pageGroups(groups, query) {
		out = append(out, domain.AlbumGroup{
			Key: g.key, Album: g.album, Artist: g.artist, ArtworkURL: g.artwork, Year: g.year,
			TrackCount: g.count, MostRecentAddedAt: g.latest,
		})
	}
	return out, nil
}

func (r *TrackRepo) ListArtistsForUser(_ context.Context, userId sharedids.UserId, query domain.LibraryQuery) ([]domain.ArtistGroup, error) {
	r.LastArtistsQuery = query
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}
	needle := strings.ToLower(query.Search)
	tracks := r.userTracks(userId, func(t *domain.Track) bool { return containsFold(t.Artist(), needle) })
	groups := groupTracks(tracks, func(t *domain.Track) (string, string, string) {
		return strings.ToLower(t.Artist()), "", t.Artist()
	})
	slices.SortFunc(groups, artistGroupOrder(query.Sort))
	out := make([]domain.ArtistGroup, 0, len(groups))
	for _, g := range pageGroups(groups, query) {
		out = append(out, domain.ArtistGroup{
			Key: g.key, Artist: g.artist, ArtworkURL: g.artwork, TrackCount: g.count, MostRecentAddedAt: g.latest,
		})
	}
	return out, nil
}
