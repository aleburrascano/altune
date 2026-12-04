package genius

import (
	"altune/go-api/internal/platform/outbound"
	"altune/go-api/internal/search/internal/adapters/providers"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/shared/music"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

var _ ports.GeniusSongCatalog = (*SongCatalog)(nil)

const songsPerPage = 50

type SongCatalog struct {
	client      *http.Client
	accessToken string
}

func NewSongCatalog(client *http.Client, accessToken string) *SongCatalog {
	return &SongCatalog{client: client, accessToken: accessToken}
}

type geniusArtist struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	ImageURL    string `json:"image_url"`
	HeaderImage string `json:"header_image_url"`
}

type geniusSong struct {
	ID              int          `json:"id"`
	Title           string       `json:"title"`
	URL             string       `json:"url"`
	ReleaseDate     *string      `json:"release_date"`
	SongArtImageURL string       `json:"song_art_image_url"`
	HeaderImageURL  string       `json:"header_image_url"`
	PrimaryArtist   geniusArtist `json:"primary_artist"`
}

func (c *SongCatalog) FindArtistID(ctx context.Context, artistName string, knownTitles []string) (int, bool, error) {
	queries := []string{artistName}
	for i, title := range knownTitles {
		if i >= maxHintSearches {
			break
		}
		queries = append(queries, artistName+" "+title)
	}
	want := music.NormalizeForIdentity(artistName)
	for _, q := range queries {
		hits, err := c.searchHits(ctx, q)
		if err != nil {
			return 0, false, err
		}
		for _, hit := range hits {
			if artist := hit.PrimaryArtist; artist.ID != 0 && music.NormalizeForIdentity(artist.Name) == want {
				return artist.ID, true, nil
			}
		}
	}
	return 0, false, nil
}

func (c *SongCatalog) searchHits(ctx context.Context, query string) ([]geniusSong, error) {
	var body struct {
		Response struct {
			Hits []struct {
				Result geniusSong `json:"result"`
			} `json:"hits"`
		} `json:"response"`
	}
	if err := c.get(ctx, "/search?q="+url.QueryEscape(query), &body); err != nil {
		return nil, err
	}
	songs := make([]geniusSong, len(body.Response.Hits))
	for i, hit := range body.Response.Hits {
		songs[i] = hit.Result
	}
	return songs, nil
}

func (c *SongCatalog) ArtistSongs(ctx context.Context, artistID, maxPages int) ([]domain.UnreleasedSong, error) {
	next := 1
	songs, err := providers.FetchPaged(maxPages,
		func(int) ([]domain.UnreleasedSong, bool, error) {
			pageSongs, following, err := c.songsPage(ctx, artistID, next)
			if err != nil {
				return nil, false, err
			}
			next = following
			var own []domain.UnreleasedSong
			for _, s := range pageSongs {
				if s.PrimaryArtist.ID == artistID {
					own = append(own, toUnreleasedSong(s))
				}
			}
			return own, following > 0, nil
		},
		func(int, error) {})
	var partial *domain.PartialResultError
	if errors.As(err, &partial) {
		return nil, partial.Err
	}
	return songs, err
}

func (c *SongCatalog) songsPage(ctx context.Context, artistID, page int) (songs []geniusSong, nextPage int, err error) {
	var body struct {
		Response struct {
			Songs    []geniusSong `json:"songs"`
			NextPage *int         `json:"next_page"`
		} `json:"response"`
	}
	path := fmt.Sprintf("/artists/%d/songs?sort=popularity&per_page=%d&page=%d", artistID, songsPerPage, page)
	if err := c.get(ctx, path, &body); err != nil {
		return nil, 0, err
	}
	if body.Response.NextPage != nil {
		nextPage = *body.Response.NextPage
	}
	return body.Response.Songs, nextPage, nil
}

type geniusSongDetailBody struct {
	Response struct {
		Song struct {
			AppleMusicID string `json:"apple_music_id"`
			Album        *struct {
				Name        string `json:"name"`
				CoverArtURL string `json:"cover_art_url"`
			} `json:"album"`
			Media []struct {
				Provider string `json:"provider"`
				URL      string `json:"url"`
			} `json:"media"`
		} `json:"song"`
	} `json:"response"`
}

func (c *SongCatalog) SongDetail(ctx context.Context, songID int) (domain.GeniusSongDetail, error) {
	var body geniusSongDetailBody
	if err := c.get(ctx, fmt.Sprintf("/songs/%d", songID), &body); err != nil {
		return domain.GeniusSongDetail{}, err
	}
	return body.detail(), nil
}

func (b geniusSongDetailBody) detail() domain.GeniusSongDetail {
	song := b.Response.Song
	detail := domain.GeniusSongDetail{OnStreamingSite: song.AppleMusicID != ""}
	if song.Album != nil {
		detail.AlbumTitle = song.Album.Name
	}
	if song.Album != nil && !isPlaceholderImage(song.Album.CoverArtURL) {
		detail.AlbumCoverURL = song.Album.CoverArtURL
	}
	for _, m := range song.Media {
		host := domain.AudioProvider(m.Provider)
		detail.HasMedia = detail.HasMedia || host == domain.AudioProviderYouTube || host == domain.AudioProviderSoundCloud
		detail.OnStreamingSite = detail.OnStreamingSite || domain.Provider(m.Provider) == domain.ProviderSpotify
		if link, ok := normalizeAudioLink(m.Provider, m.URL); ok && !slices.Contains(detail.AudioLinks, link) {
			detail.AudioLinks = append(detail.AudioLinks, link)
		}
	}
	return detail
}

func (c *SongCatalog) get(ctx context.Context, path string, dst any) error {
	return outbound.GetJSON(ctx, c.client, "https://api.genius.com"+path, dst,
		outbound.WithHeader("Authorization", "Bearer "+c.accessToken))
}

func toUnreleasedSong(s geniusSong) domain.UnreleasedSong {
	song := domain.UnreleasedSong{
		GeniusID:  domain.GeniusID(s.ID),
		Title:     s.Title,
		GeniusURL: s.URL,
		CoverURL:  songSpecificCover(s),
	}
	if s.ReleaseDate != nil {
		song.ReleaseDate = *s.ReleaseDate
	}
	return song
}

func songSpecificCover(s geniusSong) string {
	for _, img := range []string{s.SongArtImageURL, s.HeaderImageURL} {
		if img != "" && !isPlaceholderImage(img) && img != s.PrimaryArtist.ImageURL && img != s.PrimaryArtist.HeaderImage {
			return img
		}
	}
	return ""
}

func isPlaceholderImage(img string) bool {
	return strings.Contains(img, "default") || strings.Contains(img, "no_image")
}
