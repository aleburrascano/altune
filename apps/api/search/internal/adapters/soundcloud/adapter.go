package soundcloud

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type SoundCloudAPIAdapter struct {
	client   *http.Client
	resolver *clientIDResolver
	fallback searchFallback
	baseURL  string
}

type searchFallback interface {
	Search(ctx context.Context, query string, kinds map[domain.ResultKind]bool) ([]domain.SearchResult, error)
}

const (
	scAPIBaseURL         = "https://api-v2.soundcloud.com"
	scSearchLimit        = 20
	scMaxResults         = 40
	scArtistContentLimit = 50
	scRelatedLimit       = 20
	scSearchTimeout      = 3 * time.Second
	scUserAgent          = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
)

var errNoFallback = errors.New("soundcloud search has no fallback")

type NoFallback struct{}

func (NoFallback) Search(context.Context, string, map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	return nil, errNoFallback
}

func NewSoundCloudAPIAdapter(client *http.Client, fallback searchFallback, now clock.Func) (*SoundCloudAPIAdapter, error) {
	if client == nil || fallback == nil || now == nil {
		return nil, domain.ErrSoundCloudCollaboratorRequired
	}
	return &SoundCloudAPIAdapter{
		client:   client,
		resolver: newClientIDResolver(client, now),
		fallback: fallback,
		baseURL:  scAPIBaseURL,
	}, nil
}

func (a *SoundCloudAPIAdapter) Name() domain.Provider { return domain.ProviderSoundCloud }

func (a *SoundCloudAPIAdapter) SupportedKinds() map[domain.ResultKind]bool {
	return providers.AllSearchKinds()
}

func (a *SoundCloudAPIAdapter) SearchTimeout() time.Duration { return scSearchTimeout }

func (a *SoundCloudAPIAdapter) resolveAndFetch(ctx context.Context, fetch func(clientID string) (int, error)) error {
	_, err := providers.WithAuthRetry(ctx, a.resolver.CachedResolver,
		func(_ context.Context, id string) (struct{}, int, error) {
			status, ferr := fetch(id)
			return struct{}{}, status, ferr
		})
	return err
}

func (a *SoundCloudAPIAdapter) getJSON(ctx context.Context, u string, dst any) (int, error) {
	status, body, err := outbound.GetBytes(ctx, a.client, u, outbound.WithHeader("User-Agent", scUserAgent))
	if err != nil {
		return status, fmt.Errorf("soundcloud api-v2: %w", err)
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return status, fmt.Errorf("decode response: %w", err)
	}
	return status, nil
}

func (*SoundCloudAPIAdapter) ArtworkSource() domain.Provider { return domain.ProviderSoundCloud }

func (a *SoundCloudAPIAdapter) GetArtistTopTracks(ctx context.Context, _ domain.Provider, externalID string) ([]domain.SearchResult, error) {
	userID, err := a.resolveUserID(ctx, externalID)
	if err != nil || userID == "" {
		return nil, err
	}
	return scFetchList(ctx, a, func(clientID string) string {
		return fmt.Sprintf(
			"%s/users/%s/toptracks?client_id=%s&limit=%d",
			a.baseURL, url.PathEscape(userID), url.QueryEscape(clientID), scArtistContentLimit,
		)
	}, mapSoundCloudAPITrack)
}

func (a *SoundCloudAPIAdapter) GetAlbumTracks(ctx context.Context, _ domain.Provider, externalID string) ([]domain.SearchResult, error) {
	tracks, err := a.fetchPlaylistTracks(ctx, externalID)
	if err == nil && len(tracks) > 0 {
		return tracks, nil
	}
	if err != nil && !errors.Is(err, errSCNotFound) {
		return nil, err
	}
	return a.fetchSingleAsTracklist(ctx, externalID)
}

var errSCNotFound = errors.New("soundcloud: not found")

func (a *SoundCloudAPIAdapter) fetchPlaylistTracks(ctx context.Context, playlistID string) ([]domain.SearchResult, error) {
	var out []domain.SearchResult
	err := a.resolveAndFetch(ctx, func(clientID string) (int, error) {
		u := fmt.Sprintf("%s/playlists/%s?client_id=%s",
			a.baseURL, url.PathEscape(playlistID), url.QueryEscape(clientID))
		var pl struct {
			Tracks []scAPITrack `json:"tracks"`
		}
		status, err := a.getJSON(ctx, u, &pl)
		if err != nil && status == http.StatusNotFound {
			return status, fmt.Errorf("playlist %s: %w", playlistID, errSCNotFound)
		}
		if err != nil {
			return status, err
		}
		out = make([]domain.SearchResult, 0, len(pl.Tracks))
		for _, t := range pl.Tracks {
			if r, ok := mapSoundCloudAPITrack(t); ok {
				out = append(out, r)
			}
		}
		return status, nil
	})
	return out, err
}

func (a *SoundCloudAPIAdapter) fetchSingleAsTracklist(ctx context.Context, trackID string) ([]domain.SearchResult, error) {
	var out []domain.SearchResult
	err := a.resolveAndFetch(ctx, func(clientID string) (int, error) {
		u := fmt.Sprintf("%s/tracks/%s?client_id=%s",
			a.baseURL, url.PathEscape(trackID), url.QueryEscape(clientID))
		var t scAPITrack
		status, err := a.getJSON(ctx, u, &t)
		if err != nil {
			return status, err
		}
		if r, ok := mapSoundCloudAPITrack(t); ok {
			out = []domain.SearchResult{r}
		}
		return status, nil
	})
	return out, err
}

func (a *SoundCloudAPIAdapter) GetArtistAlbums(ctx context.Context, _ domain.Provider, externalID string) ([]domain.SearchResult, error) {
	userID, err := a.resolveUserID(ctx, externalID)
	if err != nil || userID == "" {
		return nil, err
	}
	albums, inPlaylist, err := a.fetchArtistPlaylists(ctx, userID)
	if err != nil {
		return nil, err
	}
	singles, err := a.fetchArtistStandaloneSingles(ctx, userID, inPlaylist)
	if err != nil {
		slog.WarnContext(ctx, "soundcloud.singles_skipped", "soundcloud_user_id", userID, logging.KeyError, err)
		return albums, nil
	}
	return append(albums, singles...), nil
}

func (a *SoundCloudAPIAdapter) resolveUserID(ctx context.Context, ref string) (string, error) {
	if ref == "" || isAllDigits(ref) {
		return ref, nil
	}
	permalink := ref
	if !strings.HasPrefix(permalink, "http") {
		permalink = "https://soundcloud.com/" + ref
	}
	var userID string
	err := a.resolveAndFetch(ctx, func(clientID string) (int, error) {
		u := fmt.Sprintf("%s/resolve?url=%s&client_id=%s",
			a.baseURL, url.QueryEscape(permalink), url.QueryEscape(clientID))
		var user scAPIUser
		status, err := a.getJSON(ctx, u, &user)
		if err != nil {
			return status, err
		}
		if user.ID == 0 {
			return status, fmt.Errorf("resolve %q did not yield a user", permalink)
		}
		userID = strconv.FormatInt(user.ID, 10)
		return status, nil
	})
	return userID, err
}

func (a *SoundCloudAPIAdapter) fetchArtistPlaylists(ctx context.Context, userID string) ([]domain.SearchResult, map[int64]bool, error) {
	var albums []domain.SearchResult
	inPlaylist := map[int64]bool{}
	err := a.resolveAndFetch(ctx, func(clientID string) (int, error) {
		u := fmt.Sprintf("%s/users/%s/albums?client_id=%s&limit=%d",
			a.baseURL, url.PathEscape(userID), url.QueryEscape(clientID), scArtistContentLimit)
		var body struct {
			Collection []scAPIAlbum `json:"collection"`
		}
		status, err := a.getJSON(ctx, u, &body)
		if err != nil {
			return status, err
		}
		albums = make([]domain.SearchResult, 0, len(body.Collection))
		for _, pl := range body.Collection {
			for _, tr := range pl.Tracks {
				if tr.ID != 0 {
					inPlaylist[tr.ID] = true
				}
			}
			if r, ok := mapSoundCloudAPIAlbum(pl); ok {
				albums = append(albums, r)
			}
		}
		return status, nil
	})
	if err != nil {
		return nil, nil, err
	}
	return albums, inPlaylist, nil
}

func (a *SoundCloudAPIAdapter) fetchArtistStandaloneSingles(ctx context.Context, userID string, inPlaylist map[int64]bool) ([]domain.SearchResult, error) {
	var singles []domain.SearchResult
	err := a.resolveAndFetch(ctx, func(clientID string) (int, error) {
		u := fmt.Sprintf("%s/users/%s/tracks?client_id=%s&limit=%d",
			a.baseURL, url.PathEscape(userID), url.QueryEscape(clientID), scArtistContentLimit)
		var body struct {
			Collection []scAPITrack `json:"collection"`
		}
		status, err := a.getJSON(ctx, u, &body)
		if err != nil {
			return status, err
		}
		singles = make([]domain.SearchResult, 0, len(body.Collection))
		for _, t := range body.Collection {
			if inPlaylist[t.ID] {
				continue
			}
			if r, ok := mapSoundCloudStandaloneSingle(t); ok {
				singles = append(singles, r)
			}
		}
		return status, nil
	})
	if err != nil {
		return nil, err
	}
	return singles, nil
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func (a *SoundCloudAPIAdapter) Search(ctx context.Context, query string, kinds map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	var results []domain.SearchResult
	attempted := 0
	var failed []domain.ResultKind
	var errs []error
	collect := func(kind domain.ResultKind, items []domain.SearchResult, err error) {
		attempted++
		if err != nil {
			failed = append(failed, kind)
			errs = append(errs, err)
			return
		}
		results = append(results, items...)
	}

	if kinds[domain.ResultKindTrack] {
		tracks, err := a.searchTracksOrFallback(ctx, query, kinds)
		collect(domain.ResultKindTrack, tracks, err)
	}
	if kinds[domain.ResultKindAlbum] {
		albums, err := a.searchAlbums(ctx, query)
		collect(domain.ResultKindAlbum, albums, err)
	}
	if kinds[domain.ResultKindArtist] {
		artists, err := a.searchArtists(ctx, query)
		collect(domain.ResultKindArtist, artists, err)
	}

	return results, providers.KindsOutcome(a.Name().String(), attempted, failed, errs)
}

func (a *SoundCloudAPIAdapter) searchTracksOrFallback(ctx context.Context, query string, kinds map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	tracks, err := a.searchTracks(ctx, query)
	if err == nil || ctx.Err() != nil {
		return tracks, err
	}
	fb, ferr := a.fallback.Search(ctx, query, kinds)
	if errors.Is(ferr, errNoFallback) {
		return tracks, err
	}
	slog.WarnContext(ctx, "soundcloud.apiv2_fallback",
		logging.SearchTextAttr(query), logging.KeyError, redact.Secrets(logging.ScrubSearchErr(err, query)))
	if ferr != nil {
		return nil, err
	}
	return fb, nil
}

func (a *SoundCloudAPIAdapter) searchTracks(ctx context.Context, query string) ([]domain.SearchResult, error) {
	results, err := providers.WithAuthRetry(ctx, a.resolver.CachedResolver,
		func(ctx context.Context, id string) ([]domain.SearchResult, int, error) {
			return a.doSearch(ctx, id, query)
		})
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (a *SoundCloudAPIAdapter) doSearch(ctx context.Context, clientID, query string) ([]domain.SearchResult, int, error) {
	results := make([]domain.SearchResult, 0, scMaxResults)
	next := fmt.Sprintf(
		"%s/search/tracks?q=%s&client_id=%s&limit=%d&offset=0",
		a.baseURL, url.QueryEscape(query), url.QueryEscape(clientID), scSearchLimit,
	)

	for page := 0; ctx.Err() == nil && next != "" && len(results) < scMaxResults && page < scMaxSearchPages; page++ {
		page, nextHref, status, err := a.fetchSearchPage(ctx, next)
		if err != nil && len(results) > 0 {
			return results, status, nil
		}
		if err != nil {
			return nil, status, err
		}
		results = append(results, page...)
		next = a.sameHostNextURL(nextHref, clientID)
	}
	return results, http.StatusOK, nil
}

func (a *SoundCloudAPIAdapter) fetchSearchPage(ctx context.Context, u string) (tracks []domain.SearchResult, nextHref string, status int, err error) {
	var body scSearchResponse
	status, err = a.getJSON(ctx, u, &body)
	if err != nil {
		return nil, "", status, err
	}

	tracks = make([]domain.SearchResult, 0, len(body.Collection))
	for _, t := range body.Collection {
		if r, ok := mapSoundCloudAPITrack(t); ok {
			tracks = append(tracks, r)
		}
	}
	return tracks, body.NextHref, status, nil
}

func (a *SoundCloudAPIAdapter) searchAlbums(ctx context.Context, query string) ([]domain.SearchResult, error) {
	return scFetchList(ctx, a, func(clientID string) string {
		return fmt.Sprintf(
			"%s/search/albums?q=%s&client_id=%s&limit=%d",
			a.baseURL, url.QueryEscape(query), url.QueryEscape(clientID), scSearchLimit,
		)
	}, mapSoundCloudAPIAlbum)
}

func (a *SoundCloudAPIAdapter) searchArtists(ctx context.Context, query string) ([]domain.SearchResult, error) {
	return scFetchList(ctx, a, func(clientID string) string {
		return fmt.Sprintf(
			"%s/search/users?q=%s&client_id=%s&limit=%d",
			a.baseURL, url.QueryEscape(query), url.QueryEscape(clientID), scSearchLimit,
		)
	}, mapSoundCloudAPIUser)
}

func (a *SoundCloudAPIAdapter) searchArtworkCandidates(ctx context.Context, kind domain.ResultKind, query string) ([]domain.SearchResult, error) {
	switch kind {
	case domain.ResultKindArtist:
		return a.searchArtists(ctx, query)
	case domain.ResultKindAlbum:
		return a.searchAlbums(ctx, query)
	case domain.ResultKindUnknown, domain.ResultKindTrack, domain.ResultKindPlaylist:
		return a.searchArtworkTracks(ctx, query)
	}
	return a.searchArtworkTracks(ctx, query)
}

func (a *SoundCloudAPIAdapter) Resolve(ctx context.Context, kind domain.ResultKind, title, subtitle, mbid string) (string, error) {
	if strings.TrimSpace(title) == "" {
		return "", nil
	}
	query := title
	if subtitle != "" {
		query = subtitle + " " + title
	}

	results, err := a.searchArtworkCandidates(ctx, kind, query)
	if err != nil {
		return providers.ArtworkFailure(a.ArtworkSource(), err)
	}
	for _, r := range results {
		if r.ImageURL != "" && scArtworkMatches(kind, title, subtitle, r) {
			return r.ImageURL, nil
		}
	}
	return "", nil
}

func (a *SoundCloudAPIAdapter) searchArtworkTracks(ctx context.Context, query string) ([]domain.SearchResult, error) {
	var out []domain.SearchResult
	err := a.resolveAndFetch(ctx, func(clientID string) (int, error) {
		u := fmt.Sprintf(
			"%s/search/tracks?q=%s&client_id=%s&limit=%d&offset=0",
			a.baseURL, url.QueryEscape(query), url.QueryEscape(clientID), scSearchLimit,
		)
		page, _, status, err := a.fetchSearchPage(ctx, u)
		out = page
		return status, err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (a *SoundCloudAPIAdapter) GetRelatedTracks(ctx context.Context, _ domain.Provider, externalID string) ([]domain.SearchResult, error) {
	return scFetchList(ctx, a, func(clientID string) string {
		return fmt.Sprintf(
			"%s/tracks/%s/related?client_id=%s&limit=%d",
			a.baseURL, url.PathEscape(externalID), url.QueryEscape(clientID), scRelatedLimit,
		)
	}, mapSoundCloudAPITrack)
}

func (a *SoundCloudAPIAdapter) sameHostNextURL(nextHref, clientID string) string {
	if nextHref == "" {
		return ""
	}
	base, err := url.Parse(a.baseURL)
	if err != nil {
		return ""
	}
	next, err := url.Parse(nextHref)
	if err != nil {
		return ""
	}
	if !sameHost(base, next) {
		return ""
	}
	return appendClientID(nextHref, clientID)
}
