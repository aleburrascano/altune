package ytmusic

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"context"
	"errors"
	"fmt"
	"net/http"
)

var _ ports.ReleasedTitles = (*ReleasedTitles)(nil)

const maxSongListPages = 20

var (
	ytmPlaylistShelf      = ytmPath{"contents", "twoColumnBrowseResultsRenderer", "secondaryContents", "sectionListRenderer", "contents", 0, "musicPlaylistShelfRenderer", "contents"}
	ytmContinuationItems  = ytmPath{"onResponseReceivedActions", 0, "appendContinuationItemsAction", "continuationItems"}
	ytmContinuationToken  = ytmPath{"continuationItemRenderer", "continuationEndpoint", "continuationCommand", "token"}
	ytmListItemTitleRuns  = ytmPath{"musicResponsiveListItemRenderer", "flexColumns", 0, "musicResponsiveListItemFlexColumnRenderer", "text"}
	errYTMNoArtistForList = errors.New("ytmusic: the channel has no artist page")
)

type ReleasedTitles struct {
	client *http.Client
}

func NewReleasedTitles(transport http.RoundTripper) *ReleasedTitles {
	return &ReleasedTitles{client: ytmHTTPClient(transport)}
}

type releasedList struct {
	titles []string
	seen   map[string]bool
}

func (l *releasedList) add(title string) {
	if title == "" || l.seen[title] {
		return
	}
	l.seen[title] = true
	l.titles = append(l.titles, title)
}

func (r *ReleasedTitles) Released(ctx context.Context, channel artist.Channel) (unreleased.Catalog, error) {
	raw, err := ytmBrowse(ctx, r.client, ytmBrowseEndpoint{BrowseID: string(channel.ID())})
	if err != nil {
		return unreleased.Catalog{}, releasedError(err)
	}
	page, err := parseYTMArtistPage(raw)
	if errors.Is(err, artist.ErrUnknownArtist) {
		return unreleased.Catalog{}, fmt.Errorf("ytmusic released titles: %w", errYTMNoArtistForList)
	}
	if err != nil {
		return unreleased.Catalog{}, fmt.Errorf("ytmusic released titles: %w", err)
	}
	list := &releasedList{seen: map[string]bool{}}
	for _, song := range page.TopSongs {
		list.add(song.Title)
	}
	if err := r.songList(ctx, page.AllSongs, list); err != nil {
		return unreleased.Catalog{}, err
	}
	albums, err := r.releases(ctx, page.Albums, core.RecordTypeAlbum, page.Header.Name)
	if err != nil {
		return unreleased.Catalog{}, err
	}
	singles, err := r.releases(ctx, page.Singles, core.RecordTypeSingle, page.Header.Name)
	if err != nil {
		return unreleased.Catalog{}, err
	}
	catalog := unreleased.Catalog{Name: page.Header.Name}
	for _, item := range append(albums, singles...) {
		list.add(item.Title)
		if item.Release == core.RecordTypeSingle {
			continue
		}
		catalog.Albums = append(catalog.Albums, item.Title)
		if err := r.albumTracks(ctx, item, list); err != nil {
			return unreleased.Catalog{}, err
		}
	}
	catalog.Titles = list.titles
	return catalog, nil
}

func (r *ReleasedTitles) songList(ctx context.Context, endpoint ytmBrowseEndpoint, list *releasedList) error {
	if endpoint.BrowseID == "" {
		return nil
	}
	raw, err := ytmBrowse(ctx, r.client, endpoint)
	if err != nil {
		return releasedError(err)
	}
	token := addListItems(ytmList(ytmGet(raw, ytmPlaylistShelf)), list)
	for asked := 0; token != "" && asked < maxSongListPages; asked++ {
		raw, err := ytmPost(ctx, r.client, "browse", map[string]any{"continuation": token})
		if err != nil {
			return releasedError(err)
		}
		token = addListItems(ytmList(ytmGet(raw, ytmContinuationItems)), list)
	}
	return nil
}

func addListItems(items []any, list *releasedList) string {
	next := ""
	for _, item := range items {
		if token := ytmStr(item, ytmContinuationToken); token != "" {
			next = token
			continue
		}
		list.add(ytmRunsText(ytmGet(item, ytmListItemTitleRuns)))
	}
	return next
}

func (r *ReleasedTitles) releases(ctx context.Context, shelf ytmReleaseShelf, kind core.RecordType, artistName string) ([]find.Item, error) {
	if shelf.More.BrowseID == "" {
		return shelf.Items, nil
	}
	raw, err := ytmBrowse(ctx, r.client, shelf.More)
	if err != nil {
		return nil, releasedError(err)
	}
	items, err := parseYTMReleaseGrid(raw, kind, artistName)
	if err != nil {
		return nil, fmt.Errorf("ytmusic released titles: %w", err)
	}
	return items, nil
}

func (r *ReleasedTitles) albumTracks(ctx context.Context, item find.Item, list *releasedList) error {
	raw, err := ytmBrowse(ctx, r.client, ytmBrowseEndpoint{BrowseID: string(item.Source.ExternalID)})
	if err != nil {
		return releasedError(err)
	}
	for _, section := range ytmList(ytmGet(raw, ytmAlbumShelves)) {
		for _, track := range ytmList(ytmGet(section, ytmPath{"musicShelfRenderer", "contents"})) {
			list.add(ytmRunsText(ytmGet(track, ytmListItemTitleRuns)))
		}
	}
	return nil
}

func releasedError(err error) error {
	var refused refusal
	switch {
	case errors.Is(err, outbound.ErrBackgroundHalted), errors.As(err, &refused) && refused.Refused():
		return &store.RefusedError{Err: err}
	case errors.Is(err, outbound.ErrNoSpareCapacity):
		return fmt.Errorf("ytmusic released titles: %w: %w", store.ErrBusy, err)
	}
	return fmt.Errorf("ytmusic released titles: %w", err)
}
