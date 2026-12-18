package spotify

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"altune/api/shared/resilience"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type SpotifyAdapter struct {
	client   *http.Client
	resolver *spotifyTokenResolver
}

const (
	spotifyUserAgent         = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	spotifyWebPlayerClientID = "d8a5ed958d274c2e8ee717e6a4b0971d"
	spotifyClientVersion     = "1.2.95.397.gd60c55ec"
	spotifySearchTimeout     = 5 * time.Second
	spotifyPathfinderURL     = "https://api-partner.spotify.com/pathfinder/v2/query"
	spotifySearchQueryHash   = "db61238974d27839a136c9dc02bfdbe3fab7635f21cf85976ebff9a1ee281345"
)

func NewSpotifyAdapter(client *http.Client, now clock.Func) *SpotifyAdapter {
	return &SpotifyAdapter{client: client, resolver: newSpotifyTokenResolver(client, now)}
}

func (a *SpotifyAdapter) Name() domain.Provider { return domain.ProviderSpotify }

func (a *SpotifyAdapter) SupportedKinds() map[domain.ResultKind]bool {
	return providers.AllSearchKinds()
}

func (a *SpotifyAdapter) SearchTimeout() time.Duration { return spotifySearchTimeout }

func (a *SpotifyAdapter) Search(ctx context.Context, query string, kinds map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	results, err := providers.WithAuthRetry(ctx, a.resolver.CachedResolver,
		func(ctx context.Context, sess *spotifySession) ([]domain.SearchResult, int, error) {
			return a.doSearch(ctx, sess, query)
		})
	if err != nil {
		return nil, err
	}

	out := make([]domain.SearchResult, 0, len(results))
	for _, r := range results {
		if kinds[r.Kind] {
			out = append(out, r)
		}
	}
	return out, nil
}

func (a *SpotifyAdapter) doSearch(ctx context.Context, sess *spotifySession, query string) ([]domain.SearchResult, int, error) {
	payload, err := json.Marshal(spotifySearchRequest{
		Variables: spotifySearchVariables{
			SearchTerm:                     query,
			Limit:                          10,
			NumberOfTopResults:             topResultsRequested,
			IncludeAudiobooks:              false,
			IncludeArtistHasConcertsField:  false,
			IncludePreReleases:             false,
			IncludeAlbumPreReleases:        false,
			IncludeAuthors:                 false,
			IncludeEpisodeContentRatingsV2: false,
			SectionFilters:                 []string{"GENERIC"},
		},
		OperationName: "searchDesktop",
		Extensions: spotifyExtensions{
			PersistedQuery: spotifyPersistedQuery{Version: 1, Sha256Hash: spotifySearchQueryHash},
		},
	})
	if err != nil {
		return nil, 0, fmt.Errorf("encode the spotify search request: %w", err)
	}

	var body spotifySearchResponse
	status, err := outbound.PostJSON(resilience.MarkRetrySafe(ctx), a.client, spotifyPathfinderURL, payload, &body, spotifyPathfinderHeaders(sess)...)
	if err != nil {
		return nil, status, err
	}

	if len(body.Errors) > 0 {
		return nil, status, fmt.Errorf("spotify graphql error: %s", body.Errors[0].Message)
	}

	sv2 := body.Data.SearchV2
	results := make([]domain.SearchResult, 0, len(sv2.TracksV2.Items)+len(sv2.AlbumsV2.Items)+len(sv2.Artists.Items))
	for _, t := range sv2.TracksV2.Items {
		if r, ok := mapSpotifyTrack(t.Item.Data); ok {
			results = append(results, r)
		}
	}
	for _, al := range sv2.AlbumsV2.Items {
		if r, ok := mapSpotifyAlbum(al.Data); ok {
			results = append(results, r)
		}
	}
	for _, ar := range sv2.Artists.Items {
		if r, ok := mapSpotifyArtist(ar.Data); ok {
			results = append(results, r)
		}
	}
	for _, top := range sv2.TopResultsV2.ItemsV2 {
		if markSpotifyTopPick(results, top.Item.Data.URI) {
			break
		}
	}
	return results, status, nil
}

func spotifyPathfinderHeaders(sess *spotifySession) []outbound.ReqOption {
	return []outbound.ReqOption{
		outbound.WithHeader("Content-Type", "application/json;charset=UTF-8"),
		outbound.WithHeader("Accept", "application/json"),
		outbound.WithHeader("Authorization", "Bearer "+sess.accessToken),
		outbound.WithHeader("client-token", sess.clientToken),
		outbound.WithHeader("app-platform", "WebPlayer"),
		outbound.WithHeader("User-Agent", spotifyUserAgent),
	}
}

func (*SpotifyAdapter) ArtworkSource() domain.Provider { return domain.ProviderSpotify }

func (a *SpotifyAdapter) GetArtistAlbums(ctx context.Context, _ domain.Provider, externalID string) ([]domain.SearchResult, error) {
	fetched := 0
	return providers.FetchPaged(spotifyMaxContentPages,
		func(page int) ([]domain.SearchResult, bool, error) {
			vars := map[string]any{
				"uri":    "spotify:artist:" + externalID,
				"offset": page * spotifyContentLimit,
				"limit":  spotifyContentLimit,
				"order":  "DATE_DESC",
			}
			var body spotifyDiscographyResponse
			if err := a.pathfinderContent(ctx, "queryArtistDiscographyAll", spotifyDiscographyAllHash, vars, &body); err != nil {
				return nil, false, err
			}
			groups := body.Data.ArtistUnion.Discography.All.Items
			if len(groups) == 0 {
				return nil, false, nil
			}
			items := make([]domain.SearchResult, 0, len(groups))
			for _, g := range groups {
				if len(g.Releases.Items) == 0 {
					continue
				}
				if r, ok := mapSpotifyRelease(g.Releases.Items[0]); ok {
					items = append(items, r)
				}
			}
			totalCount := body.Data.ArtistUnion.Discography.All.TotalCount
			if totalCount == 0 && len(groups) == spotifyContentLimit {
				slog.DebugContext(ctx, "spotify.artist_albums_totalcount_zero",
					"artist", externalID, "page_items", len(groups))
			}
			fetched += len(groups)
			return items, fetched < totalCount, nil
		},
		func(page int, err error) {
			slog.WarnContext(ctx, "spotify.artist_albums_page_failed",
				"provider", domain.ProviderSpotify.String(), "artist", externalID, "page", page, logging.KeyError, redact.Secrets(err.Error()))
		})
}

func (a *SpotifyAdapter) GetArtistTopTracks(ctx context.Context, _ domain.Provider, externalID string) ([]domain.SearchResult, error) {
	vars := map[string]any{"uri": "spotify:artist:" + externalID, "locale": ""}
	var body spotifyOverviewResponse
	if err := a.pathfinderContent(ctx, "queryArtistOverview", spotifyArtistOverviewHash, vars, &body); err != nil {
		return nil, err
	}
	items := body.Data.ArtistUnion.Discography.TopTracks.Items
	out := make([]domain.SearchResult, 0, len(items))
	for _, it := range items {
		if r, ok := mapSpotifyOverviewTrack(it.Track); ok {
			out = append(out, r)
		}
	}
	return out, nil
}

func (a *SpotifyAdapter) GetAlbumTracks(ctx context.Context, _ domain.Provider, externalID string) ([]domain.SearchResult, error) {
	fetched := 0
	return providers.FetchPaged(spotifyMaxContentPages,
		func(page int) ([]domain.SearchResult, bool, error) {
			vars := map[string]any{"uri": "spotify:album:" + externalID, "offset": page * spotifyContentLimit, "limit": spotifyContentLimit}
			var body spotifyAlbumTracksResponse
			if err := a.pathfinderContent(ctx, "queryAlbumTracks", spotifyAlbumTracksHash, vars, &body); err != nil {
				return nil, false, err
			}
			tracks := body.Data.AlbumUnion.TracksV2.Items
			if len(tracks) == 0 {
				return nil, false, nil
			}
			items := make([]domain.SearchResult, 0, len(tracks))
			for _, it := range tracks {
				if r, ok := mapSpotifyAlbumTrack(it.Track); ok {
					items = append(items, r)
				}
			}
			totalCount := body.Data.AlbumUnion.TracksV2.TotalCount
			if totalCount == 0 && len(tracks) == spotifyContentLimit {
				slog.DebugContext(ctx, "spotify.album_tracks_totalcount_zero",
					"album", externalID, "page_items", len(tracks))
			}
			fetched += len(tracks)
			return items, fetched < totalCount, nil
		},
		func(page int, err error) {
			slog.WarnContext(ctx, "spotify.album_tracks_page_failed",
				"provider", domain.ProviderSpotify.String(), "album", externalID, "page", page, logging.KeyError, redact.Secrets(err.Error()))
		})
}

func (a *SpotifyAdapter) pathfinderContent(ctx context.Context, operationName, hash string, vars map[string]any, out any) error {
	_, err := providers.WithAuthRetry(ctx, a.resolver.CachedResolver,
		func(ctx context.Context, sess *spotifySession) (struct{}, int, error) {
			status, err := a.doPathfinderContent(ctx, sess, operationName, hash, vars, out)
			return struct{}{}, status, err
		})
	return err
}

func (a *SpotifyAdapter) doPathfinderContent(ctx context.Context, sess *spotifySession, operationName, hash string, vars map[string]any, out any) (int, error) {
	payload, err := json.Marshal(spotifyPFRequest{
		Variables:     vars,
		OperationName: operationName,
		Extensions:    spotifyExtensions{PersistedQuery: spotifyPersistedQuery{Version: 1, Sha256Hash: hash}},
	})
	if err != nil {
		return 0, fmt.Errorf("encode the pathfinder %s request: %w", operationName, err)
	}
	status, raw, err := outbound.PostBytesCappedOK(resilience.MarkRetrySafe(ctx), a.client, spotifyPathfinderURL, bytes.NewReader(payload), outbound.BodyCap, spotifyPathfinderHeaders(sess)...)
	if err != nil {
		return status, err
	}
	var envelope struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(raw, &envelope); err == nil && len(envelope.Errors) > 0 {
		return status, fmt.Errorf("spotify graphql error: %s", envelope.Errors[0].Message)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return status, fmt.Errorf("decode %s response: %w", operationName, err)
	}
	return status, nil
}
