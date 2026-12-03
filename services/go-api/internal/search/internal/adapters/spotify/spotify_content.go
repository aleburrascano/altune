package spotify

import (
	"altune/go-api/internal/platform/outbound"
	"altune/go-api/internal/search/internal/adapters/providers"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/shared/logging"
	"altune/go-api/internal/shared/music"
	"altune/go-api/internal/shared/redact"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
)

const (
	spotifyDiscographyAllHash = "5e07d323febb57b4a56a42abbf781490e58764aa45feb6e3dc0591564fc56599"
	spotifyArtistOverviewHash = "ae0e2958a4ab645b35ca19ac04d0495ae12d9c5d7b7286217674801a9aab281a"
	spotifyAlbumTracksHash    = "b9bfabef66ed756e5e13f68a942deb60bd4125ec1f1be8cc42769dc0259b4b10"
)

const spotifyContentLimit = 50

const spotifyMaxContentPages = 10

func (a *SpotifyAdapter) GetArtistAlbums(ctx context.Context, _ domain.ProviderName, externalID string) ([]domain.SearchResult, error) {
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

func (a *SpotifyAdapter) GetArtistTopTracks(ctx context.Context, _ domain.ProviderName, externalID string) ([]domain.SearchResult, error) {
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

func (a *SpotifyAdapter) GetAlbumTracks(ctx context.Context, _ domain.ProviderName, externalID string) ([]domain.SearchResult, error) {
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
	status, raw, err := outbound.PostBytesCappedOK(ctx, a.client, spotifyPathfinderURL, bytes.NewReader(payload), outbound.BodyCap, spotifyPathfinderHeaders(sess)...)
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

type spotifyPFRequest struct {
	Variables     map[string]any    `json:"variables"`
	OperationName string            `json:"operationName"`
	Extensions    spotifyExtensions `json:"extensions"`
}

type spotifyDiscographyResponse struct {
	Data struct {
		ArtistUnion struct {
			Discography struct {
				All struct {
					TotalCount int `json:"totalCount"`
					Items      []struct {
						Releases struct {
							Items []spotifyPFRelease `json:"items"`
						} `json:"releases"`
					} `json:"items"`
				} `json:"all"`
			} `json:"discography"`
		} `json:"artistUnion"`
	} `json:"data"`
}

type spotifyPFRelease struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	URI      string `json:"uri"`
	CoverArt struct {
		Sources []spotifyImage `json:"sources"`
	} `json:"coverArt"`
	Date struct {
		ISOString string `json:"isoString"`
		Year      int    `json:"year"`
	} `json:"date"`
	Tracks struct {
		TotalCount int `json:"totalCount"`
	} `json:"tracks"`
	SharingInfo struct {
		ShareURL string `json:"shareUrl"`
	} `json:"sharingInfo"`
}

type spotifyOverviewResponse struct {
	Data struct {
		ArtistUnion struct {
			Discography struct {
				TopTracks struct {
					Items []struct {
						Track spotifyPFTrack `json:"track"`
					} `json:"items"`
				} `json:"topTracks"`
			} `json:"discography"`
		} `json:"artistUnion"`
	} `json:"data"`
}

type spotifyPFTrack struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URI      string `json:"uri"`
	Duration struct {
		TotalMilliseconds int64 `json:"totalMilliseconds"`
	} `json:"duration"`
	ContentRating struct {
		Label string `json:"label"`
	} `json:"contentRating"`
	AlbumOfTrack struct {
		CoverArt struct {
			Sources []spotifyImage `json:"sources"`
		} `json:"coverArt"`
	} `json:"albumOfTrack"`
	Artists struct {
		Items []spotifyArtistRef `json:"items"`
	} `json:"artists"`
}

type spotifyAlbumTracksResponse struct {
	Data struct {
		AlbumUnion struct {
			TracksV2 struct {
				TotalCount int `json:"totalCount"`
				Items      []struct {
					Track spotifyAlbumTrack `json:"track"`
				} `json:"items"`
			} `json:"tracksV2"`
		} `json:"albumUnion"`
	} `json:"data"`
}

type spotifyAlbumTrack struct {
	Name        string `json:"name"`
	URI         string `json:"uri"`
	TrackNumber int    `json:"trackNumber"`
	DiscNumber  int    `json:"discNumber"`
	Duration    struct {
		TotalMilliseconds int64 `json:"totalMilliseconds"`
	} `json:"duration"`
	ContentRating struct {
		Label string `json:"label"`
	} `json:"contentRating"`
	Artists struct {
		Items []spotifyArtistRef `json:"items"`
	} `json:"artists"`
}

func mapSpotifyRelease(rel spotifyPFRelease) (domain.SearchResult, bool) {
	if rel.Name == "" || rel.ID == "" {
		return domain.SearchResult{}, false
	}
	r := domain.NewProviderResult(domain.ResultKindAlbum, rel.Name, "",
		spotifyBestImage(rel.CoverArt.Sources),
		domain.ProviderLink{Provider: domain.ProviderSpotify, ExternalID: domain.ProviderExternalID(rel.ID), URL: spotifyReleaseURL(rel.SharingInfo.ShareURL, rel.ID)},
		domain.Extras{})
	r.RecordType = spotifyRecordTypes.Parse(rel.Type)
	r.ReleaseDate = spotifyReleaseDate(rel.Date.ISOString, rel.Date.Year)
	r.TrackCount = rel.Tracks.TotalCount
	return r, true
}

func mapSpotifyOverviewTrack(t spotifyPFTrack) (domain.SearchResult, bool) {
	if t.Name == "" || t.ID == "" {
		return domain.SearchResult{}, false
	}
	artist := ""
	if len(t.Artists.Items) > 0 {
		artist = t.Artists.Items[0].Profile.Name
	}
	r := domain.NewProviderResult(domain.ResultKindTrack, t.Name, artist,
		spotifyBestImage(t.AlbumOfTrack.CoverArt.Sources),
		domain.ProviderLink{Provider: domain.ProviderSpotify, ExternalID: domain.ProviderExternalID(t.ID), URL: "https://open.spotify.com/track/" + t.ID},
		domain.Extras{})
	r.Explicit = spotifyExplicit(t.ContentRating.Label)
	r.Contributors = spotifyContributors(t.Artists.Items)
	if t.Duration.TotalMilliseconds > 0 {
		r.Duration = music.TrackLengthFromMillis(t.Duration.TotalMilliseconds)
	}
	return r, true
}

func mapSpotifyAlbumTrack(t spotifyAlbumTrack) (domain.SearchResult, bool) {
	id := spotifyIDFromURI(t.URI)
	if t.Name == "" || id == "" {
		return domain.SearchResult{}, false
	}
	artist := ""
	if len(t.Artists.Items) > 0 {
		artist = t.Artists.Items[0].Profile.Name
	}
	extras := domain.Extras{FeaturedArtists: spotifyFeaturedArtists(t)}
	r := domain.NewProviderResult(domain.ResultKindTrack, t.Name, artist, "",
		domain.ProviderLink{Provider: domain.ProviderSpotify, ExternalID: domain.ProviderExternalID(id), URL: "https://open.spotify.com/track/" + id},
		extras)
	r.TrackPosition = domain.TrackPosition{Disc: t.DiscNumber, Track: t.TrackNumber}
	r.Explicit = spotifyExplicit(t.ContentRating.Label)
	r.Contributors = spotifyContributors(t.Artists.Items)
	if t.Duration.TotalMilliseconds > 0 {
		r.Duration = music.TrackLengthFromMillis(t.Duration.TotalMilliseconds)
	}
	return r, true
}

func spotifyFeaturedArtists(t spotifyAlbumTrack) []domain.FeaturedArtist {
	var feats []domain.FeaturedArtist
	for _, c := range spotifyContributors(t.Artists.Items) {
		if c.Role == domain.ContributorFeatured {
			feats = append(feats, domain.FeaturedArtist{Name: c.Name, Role: domain.RoleFeatured})
		}
	}
	return feats
}

func spotifyReleaseURL(shareURL, id string) string {
	if shareURL != "" {
		if i := strings.IndexByte(shareURL, '?'); i >= 0 {
			shareURL = shareURL[:i]
		}
		return shareURL
	}
	return "https://open.spotify.com/album/" + id
}

func spotifyReleaseDate(iso string, year int) string {
	if len(iso) >= 10 {
		return iso[:10]
	}
	if year > 0 {
		return strconv.Itoa(year)
	}
	return ""
}
