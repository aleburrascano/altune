package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"context"
	"fmt"
)

func required(name string) error {
	return fmt.Errorf("%w: %s is nil", core.ErrRelatedCollaboratorRequired, name)
}

type LookupSource interface {
	resultKind() core.ResultKind
	dispatch(ctx context.Context, fan *relatedFanOut, userId ids.UserId, result core.SearchResult)
}

type libraryMatchesSource struct {
	querier ports.RelationshipQuerier
}

func LibraryMatches(querier ports.RelationshipQuerier) (LookupSource, error) {
	if querier == nil {
		return nil, required("querier")
	}
	return libraryMatchesSource{querier: querier}, nil
}

func (libraryMatchesSource) resultKind() core.ResultKind { return core.ResultKindTrack }

func (s libraryMatchesSource) dispatch(ctx context.Context, fan *relatedFanOut, userId ids.UserId, result core.SearchResult) {
	album := result.Album
	if album == "" {
		return
	}
	lookup := libraryMatchesLookup(userId, result)
	if fan.serveMemoized(lookup) {
		return
	}
	fan.fetchRelatedGroup(ctx, lookup, func(ctx context.Context) ([]core.SearchResult, error) {
		matches, err := s.querier.FindRelatedByAlbumArtist(ctx, userId, album, result.Subtitle, relatedPerGroup)
		if err != nil {
			return nil, fmt.Errorf("find library matches of album %q: %w", album, err)
		}
		return fan.memoize(lookup, matchesToSearchResults(matches)), nil
	})
}

type albumTracksSource struct {
	provider ports.AlbumContentProvider
	breaker  *CircuitBreaker
}

func AlbumTracksSource(provider ports.AlbumContentProvider, breaker *CircuitBreaker) (LookupSource, error) {
	if provider == nil {
		return nil, required("album provider")
	}
	if breaker == nil {
		return nil, required("breaker")
	}
	return albumTracksSource{provider: provider, breaker: breaker}, nil
}

func (albumTracksSource) resultKind() core.ResultKind { return core.ResultKindTrack }

func (s albumTracksSource) dispatch(ctx context.Context, fan *relatedFanOut, _ ids.UserId, result core.SearchResult) {
	albumID := result.DeezerAlbumID
	if albumID == "" {
		return
	}
	fan.fetchGuardedGroup(ctx, albumTracksLookup(string(albumID), result), s.breaker, func(ctx context.Context) ([]core.SearchResult, error) {
		return s.provider.GetAlbumTracks(ctx, core.CanonicalContentProvider, string(albumID))
	})
}

type artistAlbumsSource struct {
	provider ports.ArtistContentProvider
	breaker  *CircuitBreaker
}

func ArtistAlbumsSource(provider ports.ArtistContentProvider, breaker *CircuitBreaker) (LookupSource, error) {
	if provider == nil {
		return nil, required("artist provider")
	}
	if breaker == nil {
		return nil, required("breaker")
	}
	return artistAlbumsSource{provider: provider, breaker: breaker}, nil
}

func (artistAlbumsSource) resultKind() core.ResultKind { return core.ResultKindArtist }

func (s artistAlbumsSource) dispatch(ctx context.Context, fan *relatedFanOut, _ ids.UserId, result core.SearchResult) {
	artistID := extractDeezerID(result)
	if artistID == "" {
		return
	}
	fan.fetchGuardedGroup(ctx, artistAlbumsLookup(artistID, result), s.breaker, func(ctx context.Context) ([]core.SearchResult, error) {
		return s.provider.GetArtistAlbums(ctx, core.CanonicalContentProvider, artistID)
	})
}
