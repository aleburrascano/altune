package ytmusic

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/parallel"
	"altune/api/shared/random"
	"altune/api/shared/redact"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

const (
	ytmWatchURL  = "https://music.youtube.com/watch?v="
	ytmBrowseURL = "https://music.youtube.com/browse/"
	ytmArtistURL = "https://music.youtube.com/channel/"
)

type LiveCatalog struct {
	client *http.Client
	pause  challengePause
	logger *slog.Logger
}

var ErrLiveCatalogLoggerRequired = errors.New("ytmusic live catalog: a logger is required")

func NewLiveCatalog(transport http.RoundTripper, sleep clock.Sleeper, jitter random.Unit, logger *slog.Logger) (*LiveCatalog, error) {
	if logger == nil {
		return nil, ErrLiveCatalogLoggerRequired
	}
	pause, err := newChallengePause("NewLiveCatalog", sleep, jitter)
	if err != nil {
		return nil, err
	}
	return &LiveCatalog{client: ytmHTTPClient(transport), pause: pause, logger: logger}, nil
}

func (c *LiveCatalog) Search(ctx context.Context, query find.Query) (find.Answer, error) {
	ctx, cancel := context.WithTimeout(ctx, ytmusicSearchTimeout)
	defer cancel()
	result, err := ytmSearchRetry(ctx, c.client, c.pause, query.Text(), ytmNoFilter)
	if err != nil {
		return find.Answer{}, sourceError(err)
	}
	if !result.Searched {
		return find.Answer{}, &find.SourceError{Reason: find.SourceFailed, Err: errYTMNoSearchResults}
	}
	c.fillLengths(ctx, result)
	return find.Answer{Query: query, Items: itemsOf(result)}, nil
}

func (c *LiveCatalog) ArtistPage(ctx context.Context, channel artist.Channel) (artist.Page, error) {
	ctx, cancel := context.WithTimeout(ctx, ytmusicArtistTimeout)
	defer cancel()
	raw, err := ytmBrowseRetry(ctx, c.client, c.pause, ytmBrowseEndpoint{BrowseID: string(channel.ID())})
	if err != nil {
		return artist.Page{}, sourceError(err)
	}
	parsed, err := parseYTMArtistPage(raw)
	if err != nil {
		return artist.Page{}, err
	}
	var albums, singles artist.Releases
	var lengths map[string]int
	g := parallel.New("search.youtube.artist_page_panic", ytmArtistCalls)
	g.Go(ctx, func() { albums = c.fullList(ctx, parsed.Albums, core.RecordTypeAlbum, parsed.Header.Name) })
	g.Go(ctx, func() { singles = c.fullList(ctx, parsed.Singles, core.RecordTypeSingle, parsed.Header.Name) })
	g.Go(ctx, func() { lengths = c.queueLengths(ctx, songIDs(parsed.TopSongs)) })
	if err := g.Wait(); err != nil {
		return artist.Page{}, &find.SourceError{Reason: find.SourceFailed, Err: err}
	}
	songs := make([]find.Item, 0, len(parsed.TopSongs))
	for _, song := range parsed.TopSongs {
		song.Duration = lengths[song.VideoID]
		songs = appendComplete(songs, []*ytmTrack{song}, trackItem)
	}
	return artist.Page{
		Channel: channel, Header: parsed.Header, TopSongs: songs,
		Albums: albums, Singles: singles, Fans: parsed.Fans,
	}, nil
}

func (c *LiveCatalog) AlbumPage(ctx context.Context, id album.ID) (album.Page, error) {
	ctx, cancel := context.WithTimeout(ctx, ytmusicSearchTimeout)
	defer cancel()
	raw, err := ytmBrowseRetry(ctx, c.client, c.pause, ytmBrowseEndpoint{BrowseID: string(id.ExternalID())})
	if err != nil {
		return album.Page{}, sourceError(err)
	}
	return parseYTMAlbumPage(raw, id)
}

func (c *LiveCatalog) fullList(ctx context.Context, shelf ytmReleaseShelf, kind core.RecordType, artistName string) artist.Releases {
	if shelf.More.BrowseID == "" {
		return artist.Releases{Items: shelf.Items}
	}
	page, err := ytmBrowse(ctx, c.client, shelf.More)
	var items []find.Item
	if err == nil {
		items, err = parseYTMReleaseGrid(page, kind, artistName)
	}
	if err == nil {
		return artist.Releases{Items: items}
	}
	c.logger.WarnContext(ctx, "search.youtube.release_list_failed", slog.String(logging.KeySource, "youtube_browse"), slog.String(logging.KeyError, redact.Secrets(err.Error())))
	return artist.Releases{Items: shelf.Items, Partial: true}
}

func songIDs(songs []*ytmTrack) []string {
	ids := make([]string, 0, len(songs))
	for _, song := range songs {
		if song.VideoID != "" {
			ids = append(ids, song.VideoID)
		}
	}
	return ids
}

func (c *LiveCatalog) queueLengths(ctx context.Context, videoIDs []string) map[string]int {
	if len(videoIDs) == 0 {
		return nil
	}
	lengths, err := ytmQueueLengths(ctx, c.client, videoIDs)
	if err != nil {
		c.logger.WarnContext(ctx, "search.youtube.queue_lengths_failed", slog.String(logging.KeySource, "youtube_queue"), slog.String(logging.KeyError, redact.Secrets(err.Error())))
		return nil
	}
	return lengths
}

func (c *LiveCatalog) fillLengths(ctx context.Context, result *ytmResult) {
	missing := missingLengths(result)
	if len(missing) == 0 {
		return
	}
	lengths := c.queueLengths(ctx, missing)
	for _, t := range result.Tracks {
		t.Duration = cmp.Or(t.Duration, lengths[t.VideoID])
	}
	for _, v := range result.Videos {
		v.Duration = cmp.Or(v.Duration, lengths[v.VideoID])
	}
}

func missingLengths(result *ytmResult) []string {
	var missing []string
	for _, t := range result.Tracks {
		if t.Duration <= 0 && t.VideoID != "" {
			missing = append(missing, t.VideoID)
		}
	}
	for _, v := range result.Videos {
		if v.Duration <= 0 && v.VideoID != "" {
			missing = append(missing, v.VideoID)
		}
	}
	return missing
}

type refusal interface{ Refused() bool }

type timeout interface{ Timeout() bool }

func sourceError(err error) error {
	if errors.Is(err, context.Canceled) {
		return fmt.Errorf("ytmusic: %w", err)
	}
	var refused refusal
	if errors.As(err, &refused) && refused.Refused() {
		return &find.SourceError{Reason: find.SourceRefused, Err: err}
	}
	var timedOut timeout
	if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &timedOut) && timedOut.Timeout() {
		return &find.SourceError{Reason: find.SourceTimedOut, Err: err}
	}
	return &find.SourceError{Reason: find.SourceFailed, Err: err}
}

func itemsOf(result *ytmResult) []find.Item {
	items := make([]find.Item, 0, len(result.Artists)+len(result.Tracks)+len(result.Videos)+len(result.Albums))
	items = appendComplete(items, result.Artists, artistItem)
	items = appendComplete(items, result.Tracks, trackItem)
	items = appendComplete(items, result.Videos, videoItem)
	return appendComplete(items, result.Albums, albumItem)
}

func appendComplete[T any](items []find.Item, found []T, item func(T) find.Item) []find.Item {
	for _, f := range found {
		if it := item(f); it.Title != "" && it.Source.ExternalID != "" {
			items = append(items, it)
		}
	}
	return items
}

func artistItem(a *ytmArtistItem) find.Item {
	return find.Item{Kind: find.KindArtist, Title: a.Artist, Image: largestYTThumbnail(a.Thumbnails), Source: link(a.BrowseID, ytmArtistURL)}
}

func trackItem(track *ytmTrack) find.Item {
	return find.Item{
		Kind: find.KindTrack, Title: track.Title, Artists: names(track.Artists), Album: track.Album.Name,
		Length: music.KnownTrackLength(float64(track.Duration)), Explicit: track.IsExplicit,
		Image: largestYTThumbnail(track.Thumbnails), Source: link(track.VideoID, ytmWatchURL),
	}
}

func videoItem(video *ytmVideo) find.Item {
	return find.Item{
		Kind: find.KindTrack, Title: video.Title, Artists: names(video.Artists),
		Length: music.KnownTrackLength(float64(video.Duration)),
		Image:  largestYTThumbnail(video.Thumbnails), Source: link(video.VideoID, ytmWatchURL),
	}
}

func albumItem(album *ytmAlbum) find.Item {
	return find.Item{
		Kind: find.KindAlbum, Title: album.Title, Artists: names(album.Artists),
		Year: year(album.Year), Release: core.ParseRecordType(strings.ToLower(strings.TrimSpace(album.Type))),
		Explicit: album.IsExplicit, Image: largestYTThumbnail(album.Thumbnails), Source: link(album.BrowseID, ytmBrowseURL),
	}
}

func link(id, base string) core.ProviderLink {
	return core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: core.ProviderExternalID(id), URL: base + id}
}

func names(artists []ytmArtistRef) []string {
	out := make([]string, 0, len(artists))
	for _, artist := range artists {
		if artist.Name != "" {
			out = append(out, artist.Name)
		}
	}
	return out
}

func year(text string) int {
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || n <= 0 {
		return 0
	}
	return n
}
