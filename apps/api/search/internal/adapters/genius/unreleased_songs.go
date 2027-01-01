package genius

import (
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

var _ ports.GeniusSongs = (*UnreleasedSongs)(nil)

var (
	ErrUnreleasedClientRequired = errors.New("genius unreleased songs: an HTTP client is required")
	ErrUnreleasedTokenRequired  = errors.New("genius unreleased songs: an access token is required")
	ErrUnreleasedClockRequired  = errors.New("genius unreleased songs: a clock is required")
)

const (
	geniusAPI       = "https://api.genius.com"
	maxSongPages    = 10
	songsPerPage    = 50
	artistPagesPath = "/artists/"
)

type UnreleasedSongs struct {
	client *http.Client
	token  string
	now    clock.Func
	mu     sync.Mutex
	budget unreleased.Budget
}

func NewUnreleasedSongs(client *http.Client, accessToken string, now clock.Func) (*UnreleasedSongs, error) {
	switch {
	case client == nil:
		return nil, ErrUnreleasedClientRequired
	case accessToken == "":
		return nil, ErrUnreleasedTokenRequired
	case now == nil:
		return nil, ErrUnreleasedClockRequired
	}
	return &UnreleasedSongs{client: client, token: accessToken, now: now}, nil
}

type creditedArtist struct {
	ID          int    `json:"id"`
	URL         string `json:"url"`
	ImageURL    string `json:"image_url"`
	HeaderImage string `json:"header_image_url"`
}

type dateComponents struct {
	Year  int `json:"year"`
	Month int `json:"month"`
	Day   int `json:"day"`
}

type listedSong struct {
	ID              int              `json:"id"`
	Title           string           `json:"title"`
	URL             string           `json:"url"`
	SongArtImageURL string           `json:"song_art_image_url"`
	HeaderImageURL  string           `json:"header_image_url"`
	Released        *dateComponents  `json:"release_date_components"`
	PrimaryArtist   creditedArtist   `json:"primary_artist"`
	PrimaryArtists  []creditedArtist `json:"primary_artists"`
	FeaturedArtists []creditedArtist `json:"featured_artists"`
}

func (g *UnreleasedSongs) FindArtist(ctx context.Context, name string, page store.GeniusPage) (unreleased.GeniusArtistID, bool, error) {
	var body struct {
		Response struct {
			Hits []struct {
				Result listedSong `json:"result"`
			} `json:"hits"`
		} `json:"response"`
	}
	if err := g.get(ctx, "/search?q="+url.QueryEscape(name), &body); err != nil {
		return 0, false, err
	}
	for _, hit := range body.Response.Hits {
		if a := hit.Result.PrimaryArtist; a.ID > 0 && pageOf(a.URL) != "" && strings.EqualFold(pageOf(a.URL), string(page)) {
			return unreleased.GeniusArtistID(a.ID), true, nil
		}
	}
	return 0, false, nil
}

func pageOf(artistURL string) string {
	u, err := url.Parse(artistURL)
	if err != nil {
		return ""
	}
	page, ok := strings.CutPrefix(strings.TrimSuffix(u.Path, "/"), artistPagesPath)
	if !ok || strings.Contains(page, "/") {
		return ""
	}
	return page
}

func (g *UnreleasedSongs) ArtistSongs(ctx context.Context, artist unreleased.GeniusArtistID) ([]unreleased.GeniusSong, error) {
	var songs []unreleased.GeniusSong
	page := 1
	for asked := 0; page > 0 && asked < maxSongPages; asked++ {
		var body struct {
			Response struct {
				Songs    []listedSong `json:"songs"`
				NextPage *int         `json:"next_page"`
			} `json:"response"`
		}
		path := fmt.Sprintf("/artists/%d/songs?sort=popularity&per_page=%d&page=%d", artist, songsPerPage, page)
		if err := g.get(ctx, path, &body); err != nil {
			return nil, err
		}
		for _, s := range body.Response.Songs {
			if s.ID > 0 && s.Title != "" {
				songs = append(songs, s.credited())
			}
		}
		page = 0
		if next := body.Response.NextPage; next != nil {
			page = *next
		}
	}
	return songs, nil
}

func (s listedSong) credited() unreleased.GeniusSong {
	song := unreleased.Song{Genius: unreleased.GeniusID(s.ID), Title: s.Title, GeniusURL: s.URL, CoverURL: s.cover()}
	if d := s.Released; d != nil {
		song.Released = unreleased.Date{Year: d.Year, Month: d.Month, Day: d.Day}
	}
	lead := unreleased.GeniusArtistID(s.PrimaryArtist.ID)
	var featured []unreleased.GeniusArtistID
	for _, a := range append(append([]creditedArtist{}, s.PrimaryArtists...), s.FeaturedArtists...) {
		if id := unreleased.GeniusArtistID(a.ID); id > 0 && id != lead {
			featured = append(featured, id)
		}
	}
	return unreleased.GeniusSong{Song: song, Lead: lead, Featured: featured}
}

func (s listedSong) cover() string {
	for _, img := range []string{s.SongArtImageURL, s.HeaderImageURL} {
		if img != "" && !isPlaceholderImage(img) && img != s.PrimaryArtist.ImageURL && img != s.PrimaryArtist.HeaderImage {
			return img
		}
	}
	return ""
}

func (g *UnreleasedSongs) SongDetail(ctx context.Context, song unreleased.GeniusID) (unreleased.Detail, error) {
	var body geniusSongDetailBody
	if err := g.get(ctx, fmt.Sprintf("/songs/%d", song), &body); err != nil {
		return unreleased.Detail{}, err
	}
	return body.detail(), nil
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

func (b geniusSongDetailBody) detail() unreleased.Detail {
	song := b.Response.Song
	detail := unreleased.Detail{Released: song.AppleMusicID != ""}
	if song.Album != nil {
		detail.Album = song.Album.Name
	}
	if song.Album != nil && !isPlaceholderImage(song.Album.CoverArtURL) {
		detail.AlbumCover = song.Album.CoverArtURL
	}
	for _, m := range song.Media {
		host := unreleased.AudioProvider(m.Provider)
		detail.HasMedia = detail.HasMedia || host == unreleased.AudioProviderYouTube || host == unreleased.AudioProviderSoundCloud
		detail.Released = detail.Released || core.Provider(m.Provider) == core.ProviderSpotify
		if link, ok := normalizeAudioLink(m.Provider, m.URL); ok && !slices.Contains(detail.AudioLinks, link) {
			detail.AudioLinks = append(detail.AudioLinks, link)
		}
	}
	return detail
}

func isPlaceholderImage(img string) bool {
	return strings.Contains(img, "default") || strings.Contains(img, "no_image")
}

func (g *UnreleasedSongs) Budget() unreleased.Budget {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.budget
}

func (g *UnreleasedSongs) note(header http.Header) {
	if header == nil {
		return
	}
	remaining, errRemaining := strconv.Atoi(header.Get("X-Ratelimit-Remaining"))
	reset, errReset := strconv.Atoi(header.Get("X-Ratelimit-Reset"))
	if errRemaining != nil || errReset != nil || reset < 0 {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.budget = unreleased.Budget{Remaining: remaining, ResetAt: g.now().Add(time.Duration(reset) * time.Second), Known: true}
}

func (g *UnreleasedSongs) get(ctx context.Context, path string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, geniusAPI+path, http.NoBody)
	if err != nil {
		return fmt.Errorf("genius: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	answer, err := providers.FillCall(g.client, req)
	g.note(answer.Header)
	if err != nil {
		return fmt.Errorf("genius: %w", err)
	}
	if answer.Status == http.StatusNotFound {
		return fmt.Errorf("genius %s: %w", path, errNotFound)
	}
	if err := json.Unmarshal(answer.Body, dst); err != nil {
		return fmt.Errorf("decode genius %s: %w", path, err)
	}
	return nil
}

var errNotFound = errors.New("not found")
