package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/expiringcache"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/parallel"
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

const (
	relatedTimeout     = 2 * time.Second
	RelatedTopN        = 5
	relatedPerGroup    = 10
	maxProviderLookups = 5

	relatedMemoTTL        = time.Minute
	relatedMemoMaxEntries = 4096
)

type FindRelatedService struct {
	sources   map[core.ResultKind][]LookupSource
	perResult int
	memo      *expiringcache.Memo[relatedMemoKey, []core.SearchResult]
}

func NewFindRelatedService(now clock.Func, sources ...LookupSource) (*FindRelatedService, error) {
	if now == nil {
		return nil, fmt.Errorf("%w: a clock is nil", core.ErrRelatedCollaboratorRequired)
	}
	byKind := make(map[core.ResultKind][]LookupSource, len(sources))
	perResult := 0
	for i, source := range sources {
		if source == nil {
			return nil, fmt.Errorf("%w: source %d is nil", core.ErrRelatedCollaboratorRequired, i)
		}
		kind := source.resultKind()
		byKind[kind] = append(byKind[kind], source)
		perResult = max(perResult, len(byKind[kind]))
	}
	return &FindRelatedService{
		sources:   byKind,
		perResult: perResult,
		memo:      expiringcache.New[relatedMemoKey, []core.SearchResult]("related-tracks", relatedMemoTTL, relatedMemoMaxEntries, now),
	}, nil
}

func (s *FindRelatedService) Execute(
	ctx context.Context,
	userId ids.UserId,
	organicResults []core.SearchResult,
) []core.RelatedGroup {
	ctx, cancel := context.WithTimeout(ctx, relatedTimeout)
	defer cancel()

	topN := min(RelatedTopN, len(organicResults))
	if topN == 0 {
		return nil
	}

	fan := &relatedFanOut{lookups: parallel.New("related.lookup", s.perResult*topN), memo: s.memo}
	for _, result := range organicResults[:topN] {
		for _, source := range s.sources[result.Kind] {
			source.dispatch(ctx, fan, userId, result)
		}
	}
	groups := dedupRelatedAgainstOrganic(fan.wait(), organicResults)

	hits, misses := s.memo.Stats()
	slog.InfoContext(ctx, "related.complete", "groups", len(groups), "memoized", fan.memoHits, "memo_hits", hits, "memo_misses", misses)
	return groups
}

type relatedFanOut struct {
	lookups       *parallel.Limited
	memo          *expiringcache.Memo[relatedMemoKey, []core.SearchResult]
	mu            sync.Mutex
	groups        []core.RelatedGroup
	providerCalls atomic.Int32
	memoHits      int
}

func (f *relatedFanOut) memoize(lookup relatedGroupLookup, items []core.SearchResult) []core.SearchResult {
	f.memo.Put(lookup.memoKey(), items)
	return items
}

func (f *relatedFanOut) serveMemoized(lookup relatedGroupLookup) bool {
	items, memoized := f.memo.Get(lookup.memoKey())
	if !memoized {
		return false
	}
	f.memoHits++
	if len(items) > 0 {
		f.addGroup(lookup, items)
	}
	return true
}

type relatedPanicLog struct {
	event, key, value string
}

type relatedGroupLookup struct {
	relationship core.RelationshipKind
	relatedTo    string
	owner        ids.UserId
	subject      string
	panicLog     relatedPanicLog
}

func (l relatedGroupLookup) memoKey() relatedMemoKey {
	return relatedMemoKey{relationship: l.relationship, owner: l.owner, subject: l.subject}
}

func libraryMatchesLookup(userId ids.UserId, result core.SearchResult) relatedGroupLookup {
	return relatedGroupLookup{
		relationship: core.RelationshipLibraryMatches,
		relatedTo:    result.Title,
		owner:        userId,
		subject:      result.Album + "\x00" + music.PlainNameKey(result.Subtitle),
		panicLog:     relatedPanicLog{event: "related.library_lookup_panic", key: "album", value: result.Album},
	}
}

func albumTracksLookup(albumID string, result core.SearchResult) relatedGroupLookup {
	return relatedGroupLookup{
		relationship: core.RelationshipAlbumTracks,
		relatedTo:    result.Title,
		subject:      albumID,
		panicLog:     relatedPanicLog{event: "related.album_tracks_panic", key: "album_id", value: albumID},
	}
}

func artistAlbumsLookup(artistID string, result core.SearchResult) relatedGroupLookup {
	return relatedGroupLookup{
		relationship: core.RelationshipArtistAlbums,
		relatedTo:    result.Title,
		subject:      artistID,
		panicLog:     relatedPanicLog{event: "related.artist_albums_panic", key: "artist_id", value: artistID},
	}
}

func (f *relatedFanOut) reserveProviderCall() bool {
	return tryReserveProviderCall(&f.providerCalls, maxProviderLookups)
}

func (f *relatedFanOut) fetchRelatedGroup(
	ctx context.Context,
	lookup relatedGroupLookup,
	fetch func(ctx context.Context) ([]core.SearchResult, error),
) {
	f.lookups.Go(ctx, func() {
		defer background.RecoverContext(ctx, lookup.panicLog.event, lookup.panicLog.key, lookup.panicLog.value)
		items, err := fetch(ctx)
		if err != nil {
			slog.DebugContext(ctx, "related.group_lookup_failed", logging.KeyError, err)
			return
		}
		if len(items) == 0 {
			return
		}
		f.addGroup(lookup, items)
	})
}

func (f *relatedFanOut) addGroup(lookup relatedGroupLookup, items []core.SearchResult) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.groups = append(f.groups, core.RelatedGroup{
		Relationship: lookup.relationship,
		RelatedTo:    lookup.relatedTo,
		Items:        items,
	})
}

func (f *relatedFanOut) wait() []core.RelatedGroup {
	_ = f.lookups.Wait()
	return f.groups
}

type relatedMemoKey struct {
	relationship core.RelationshipKind
	owner        ids.UserId
	subject      string
}

func truncateRelated(items []core.SearchResult) []core.SearchResult {
	if len(items) > relatedPerGroup {
		return items[:relatedPerGroup]
	}
	return items
}

func tryReserveProviderCall(calls *atomic.Int32, limit int) bool {
	for {
		cur := calls.Load()
		if cur >= int32(limit) {
			return false
		}
		if calls.CompareAndSwap(cur, cur+1) {
			return true
		}
	}
}

func extractDeezerID(r core.SearchResult) string {
	for _, src := range r.Sources {
		if core.IsCanonicalContentProvider(src.Provider) {
			return string(src.ExternalID)
		}
	}
	return ""
}

func matchesToSearchResults(matches []ports.RelatedTrackMatch) []core.SearchResult {
	results := make([]core.SearchResult, 0, len(matches))
	for _, m := range matches {
		imageURL := ""
		if m.ArtworkURL != nil {
			imageURL = core.SafeImageURL(*m.ArtworkURL)
		}
		results = append(results, core.SearchResult{
			Kind:       core.ResultKindTrack,
			Title:      m.Title,
			Subtitle:   m.Artist,
			ImageURL:   imageURL,
			Confidence: core.ConfidenceLow,
			Sources:    []core.ProviderLink{},
			Album:      m.Album,
			Extras:     core.Extras{Album: m.Album, Source: "library"},
		})
	}
	return results
}

func dedupRelatedAgainstOrganic(groups []core.RelatedGroup, organic []core.SearchResult) []core.RelatedGroup {
	seen := make(map[string]bool, len(organic))
	for _, r := range organic {
		seen[core.TitleSubtitleKey(r.Title, r.Subtitle)] = true
	}

	var filtered []core.RelatedGroup
	for _, g := range groups {
		var items []core.SearchResult
		for _, item := range g.Items {
			key := core.TitleSubtitleKey(item.Title, item.Subtitle)
			if !seen[key] {
				seen[key] = true
				items = append(items, item)
			}
		}
		if len(items) > 0 {
			g.Items = items
			filtered = append(filtered, g)
		}
	}
	return filtered
}

func (f *relatedFanOut) fetchGuardedGroup(
	ctx context.Context,
	lookup relatedGroupLookup,
	breaker *CircuitBreaker,
	call func(ctx context.Context) ([]core.SearchResult, error),
) {
	if f.serveMemoized(lookup) {
		return
	}
	if !f.reserveProviderCall() {
		return
	}
	f.fetchRelatedGroup(ctx, lookup, func(ctx context.Context) ([]core.SearchResult, error) {
		items, err := GuardedFetch(ctx, breaker, core.CanonicalContentProvider, func() ([]core.SearchResult, error) {
			return call(ctx)
		})
		if IsPartialResult(err) {
			return truncateRelated(items), nil
		}
		if err != nil {
			return nil, fmt.Errorf("guarded fetch: %w", err)
		}
		return f.memoize(lookup, truncateRelated(items)), nil
	})
}
