package memory

import (
	"altune/api/library/internal/core"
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

	Tracks map[string]*core.Track

	claimable  map[string]bool
	libraryCap int

	ErrOnAdd    error
	ErrOnCount  error
	ErrOnGetBy  error
	ErrOnList   error
	ErrOnUpdate error
	ErrOnDelete error

	LastAlbumsQuery  core.LibraryQuery
	LastArtistsQuery core.LibraryQuery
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
	return NewCappedTrackRepo(core.MaxTracksPerUser)
}

func NewCappedTrackRepo(libraryCap int) *TrackRepo {
	if libraryCap < 1 {
		panic("memory: NewCappedTrackRepo requires a positive cap")
	}
	repo := &TrackRepo{
		Tracks:     make(map[string]*core.Track),
		claimable:  make(map[string]bool),
		libraryCap: libraryCap,
	}
	repo.FeaturedArtistRepo = &FeaturedArtistRepo{store: repo}
	return repo
}

func (r *TrackRepo) Add(_ context.Context, track *core.Track) (*core.Track, bool, error) {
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
		return nil, false, core.ErrLibraryFull
	}
	r.Tracks[track.ID().String()] = track
	r.claimable[track.ID().String()] = track.DownloadStatus() == core.AcquisitionPending
	return track, true, nil
}

func (r *TrackRepo) Claimable(id core.TrackId) bool {
	return r.claimable[id.String()]
}

func sameIdempotencyKey(a, b *core.Track) bool {
	return a.IdempotencyKey() != nil && b.IdempotencyKey() != nil &&
		*a.IdempotencyKey() == *b.IdempotencyKey()
}

func (r *TrackRepo) GetByID(_ context.Context, id core.TrackId, userId sharedids.UserId) (*core.Track, error) {
	if r.ErrOnGetBy != nil {
		return nil, r.ErrOnGetBy
	}
	for _, t := range r.Tracks {
		if t.ID() == id && t.UserId() == userId {
			return core.RestoreTrack(t.Snapshot()), nil
		}
	}
	return nil, core.ErrTrackNotFound
}

func (r *TrackRepo) AudioRefInUse(_ context.Context, audioRef string, excludeTrackID core.TrackId) (bool, error) {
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

func (r *TrackRepo) ListForUser(_ context.Context, userId sharedids.UserId, limit, offset int) ([]*core.Track, int, error) {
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

func (r *TrackRepo) newestFirst(userId sharedids.UserId) []*core.Track {
	var all []*core.Track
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

func (r *TrackRepo) ListByIDs(_ context.Context, userId sharedids.UserId, ids []core.TrackId) ([]*core.Track, error) {
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}
	var out []*core.Track
	for _, id := range ids {
		if t, ok := r.Tracks[id.String()]; ok && t.UserId() == userId {
			out = append(out, t)
		}
	}
	return out, nil
}

func (r *TrackRepo) Update(_ context.Context, track *core.Track, expectedVersion int) error {
	if r.ErrOnUpdate != nil {
		return r.ErrOnUpdate
	}
	existing, ok := r.Tracks[track.ID().String()]
	if !ok || existing.UserId() != track.UserId() {
		return fmt.Errorf("%w: track %s was deleted", core.ErrTrackNotFound, track.ID().String())
	}
	if existing.Version() != expectedVersion {
		return fmt.Errorf("%w: track %s expected version %d, found %d",
			core.ErrTrackVersionConflict, track.ID().String(), expectedVersion, existing.Version())
	}
	track.RecordVersion(expectedVersion + 1)
	r.Tracks[track.ID().String()] = track
	return nil
}

func rewrite(t *core.Track, change func(*core.TrackSnapshot)) {
	snapshot := t.Snapshot()
	change(&snapshot)
	*t = *core.RestoreTrack(snapshot)
}

func (r *TrackRepo) Requeue(_ context.Context, id core.TrackId) error {
	for _, t := range r.Tracks {
		if t.ID() != id {
			continue
		}
		failed := t.DownloadStatus() == core.AcquisitionFailed
		if !failed && (t.FailureReason() == nil || *t.FailureReason() == "") {
			continue
		}
		rewrite(t, func(s *core.TrackSnapshot) {
			if failed {
				s.DownloadStatus = core.AcquisitionPending
			}
			s.FailureReason = nil
			s.Version++
		})
	}
	return nil
}

func (r *TrackRepo) UpdateFenced(ctx context.Context, track *core.Track, guard core.WriteGuard, _ database.TxWork) error {
	return r.Update(ctx, track, guard.Version)
}

func (r *TrackRepo) RefuseAcquisition(_ context.Context, id core.TrackId, userId sharedids.UserId, fence int) error {
	t, ok := r.Tracks[id.String()]
	if !ok || t.UserId() != userId {
		return fmt.Errorf("%w: track %s", core.ErrTrackNotFound, id.String())
	}
	if held := t.AcquisitionFence(); fence > 0 && held > 0 && held != fence {
		return fmt.Errorf("%w: track %s held by attempt %d, caller holds %d", core.ErrTrackFenceSuperseded, id.String(), held, fence)
	}
	refused := core.RestoreTrack(t.Snapshot())
	if err := refused.FailAcquisition(string(core.FailureAcquisitionRefused)); err != nil {
		return err
	}
	refused.RecordVersion(t.Version() + 1)
	r.Tracks[id.String()] = refused
	return nil
}

func (r *TrackRepo) Delete(_ context.Context, id core.TrackId, userId sharedids.UserId) (bool, *string, error) {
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

func (r *TrackRepo) Seed(track *core.Track) {
	r.Tracks[track.ID().String()] = track
}

func (r *TrackRepo) ListFilteredForUser(_ context.Context, userId sharedids.UserId, query core.LibraryQuery) ([]*core.Track, int, error) {
	if r.ErrOnList != nil {
		return nil, 0, r.ErrOnList
	}
	needle := strings.ToLower(query.Search)
	matched := r.userTracks(userId, func(t *core.Track) bool {
		searched := containsFold(t.Title(), needle) || containsFold(t.Artist(), needle) || containsFold(t.Album(), needle)
		return searched && query.MatchesIdentity(t.Album(), derefText(t.AlbumArtist()), t.Artist())
	})
	slices.SortFunc(matched, trackOrder(query.Sort))
	start := min(query.Offset, len(matched))
	end := max(start, min(start+query.Limit, len(matched)))
	return matched[start:end], len(matched), nil
}

func (r *TrackRepo) userTracks(userId sharedids.UserId, keep func(*core.Track) bool) []*core.Track {
	var out []*core.Track
	for _, t := range r.Tracks {
		if t.UserId() == userId && keep(t) {
			out = append(out, t)
		}
	}
	return out
}

func (r *TrackRepo) ListAlbumsForUser(_ context.Context, userId sharedids.UserId, query core.LibraryQuery) ([]core.AlbumGroup, error) {
	r.LastAlbumsQuery = query
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}
	needle := strings.ToLower(query.Search)
	tracks := r.userTracks(userId, func(t *core.Track) bool {
		return t.Album() != "" &&
			(containsFold(t.Album(), needle) || containsFold(t.Artist(), needle) || containsFold(albumArtistOrNil(t), needle)) &&
			query.MatchesAlbumOwner(albumArtistOrNil(t), t.Artist())
	})
	groups := groupTracks(tracks, func(t *core.Track) (string, string, string) {
		artist := albumArtist(t)
		return strings.ToLower(t.Album()) + "|||" + strings.ToLower(artist), t.Album(), artist
	})
	slices.SortFunc(groups, albumGroupOrder(query.Sort))
	out := make([]core.AlbumGroup, 0, len(groups))
	for _, g := range pageGroups(groups, query) {
		out = append(out, core.AlbumGroup{
			Key: g.key, Album: g.album, Artist: g.artist, ArtworkURL: g.artwork, Year: g.year,
			TrackCount: g.count, MostRecentAddedAt: g.latest,
		})
	}
	return out, nil
}

func (r *TrackRepo) ListArtistsForUser(_ context.Context, userId sharedids.UserId, query core.LibraryQuery) ([]core.ArtistGroup, error) {
	r.LastArtistsQuery = query
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}
	needle := strings.ToLower(query.Search)
	tracks := r.userTracks(userId, func(t *core.Track) bool { return containsFold(t.Artist(), needle) })
	groups := groupTracks(tracks, func(t *core.Track) (string, string, string) {
		return strings.ToLower(t.Artist()), "", t.Artist()
	})
	slices.SortFunc(groups, artistGroupOrder(query.Sort))
	out := make([]core.ArtistGroup, 0, len(groups))
	for _, g := range pageGroups(groups, query) {
		out = append(out, core.ArtistGroup{
			Key: g.key, Artist: g.artist, ArtworkURL: g.artwork, TrackCount: g.count, MostRecentAddedAt: g.latest,
		})
	}
	return out, nil
}
