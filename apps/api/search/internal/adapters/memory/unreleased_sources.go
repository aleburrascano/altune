package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/core/unreleased"
	"altune/api/shared/ids"
	"context"
	"slices"
	"sync"
	"time"
)

type SourceCall string

const (
	CallReleased SourceCall = "released titles"
	CallCredited SourceCall = "credited titles"
	CallPage     SourceCall = "page of an item"
	CallFind     SourceCall = "find the artist"
	CallList     SourceCall = "list the songs"
	CallDetail   SourceCall = "song detail"
	CallSheet    SourceCall = "sheet songs"
)

type UnreleasedSources struct {
	mu            sync.Mutex
	calls         map[SourceCall]int
	outsideLane   int
	noDeadline    int
	deadlines     []time.Time
	Catalogs      map[artist.Channel]unreleased.Catalog
	CatalogErr    error
	Credited      map[store.AppleArtistID][]string
	CreditedErr   error
	Pages         map[store.WikidataID]store.GeniusPage
	PagesErr      error
	GeniusArtists map[store.GeniusPage]unreleased.GeniusArtistID
	GeniusLists   map[unreleased.GeniusArtistID][]unreleased.GeniusSong
	Details       map[core.GeniusID]unreleased.Detail
	DetailErrs    map[core.GeniusID]error
	GeniusErr     error
	Left          unreleased.Budget
	Sheets        map[string][]unreleased.Song
	SheetsPartial bool
	SheetsErr     error
}

func (u *UnreleasedSources) call(ctx context.Context, name SourceCall) error {
	if err := ctx.Err(); err != nil {
		return refusal(ctx, nil)
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.calls == nil {
		u.calls = map[SourceCall]int{}
	}
	u.calls[name]++
	if !inLane(ctx) {
		u.outsideLane++
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		u.noDeadline++
		return nil
	}
	u.deadlines = append(u.deadlines, deadline)
	return nil
}

func (u *UnreleasedSources) Deadlines() ([]time.Time, int) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return slices.Clone(u.deadlines), u.noDeadline
}

func (u *UnreleasedSources) Calls(name SourceCall) int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.calls[name]
}

func (u *UnreleasedSources) CallsOutsideLane() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.outsideLane
}

func (u *UnreleasedSources) Released(ctx context.Context, channel artist.Channel) (unreleased.Catalog, error) {
	if err := u.call(ctx, CallReleased); err != nil {
		return unreleased.Catalog{}, err
	}
	if u.CatalogErr != nil {
		return unreleased.Catalog{}, u.CatalogErr
	}
	return u.Catalogs[channel], nil
}

func (u *UnreleasedSources) CreditedTitles(ctx context.Context, apple store.AppleArtistID) ([]string, error) {
	if err := u.call(ctx, CallCredited); err != nil {
		return nil, err
	}
	if u.CreditedErr != nil {
		return nil, u.CreditedErr
	}
	return slices.Clone(u.Credited[apple]), nil
}

func (u *UnreleasedSources) GeniusPageOf(ctx context.Context, item store.WikidataID) (store.GeniusPage, error) {
	if err := u.call(ctx, CallPage); err != nil {
		return "", err
	}
	if u.PagesErr != nil {
		return "", u.PagesErr
	}
	return u.Pages[item], nil
}

func (u *UnreleasedSources) FindArtist(ctx context.Context, _ string, page store.GeniusPage) (unreleased.GeniusArtistID, bool, error) {
	if err := u.call(ctx, CallFind); err != nil {
		return 0, false, err
	}
	if u.GeniusErr != nil {
		return 0, false, u.GeniusErr
	}
	id, ok := u.GeniusArtists[page]
	return id, ok, nil
}

func (u *UnreleasedSources) ArtistSongs(ctx context.Context, id unreleased.GeniusArtistID) ([]unreleased.GeniusSong, error) {
	if err := u.call(ctx, CallList); err != nil {
		return nil, err
	}
	if u.GeniusErr != nil {
		return nil, u.GeniusErr
	}
	return slices.Clone(u.GeniusLists[id]), nil
}

func (u *UnreleasedSources) SongDetail(ctx context.Context, song core.GeniusID) (unreleased.Detail, error) {
	if err := u.call(ctx, CallDetail); err != nil {
		return unreleased.Detail{}, err
	}
	if err := u.DetailErrs[song]; err != nil {
		return unreleased.Detail{}, err
	}
	return u.Details[song], nil
}

func (u *UnreleasedSources) Budget() unreleased.Budget {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.Left
}

func (u *UnreleasedSources) SheetSongs(ctx context.Context, artistName string) ([]unreleased.Song, bool, error) {
	if err := u.call(ctx, CallSheet); err != nil {
		return nil, false, err
	}
	if u.SheetsErr != nil {
		return nil, false, u.SheetsErr
	}
	return slices.Clone(u.Sheets[artistName]), !u.SheetsPartial, nil
}

type OwnedSongs struct {
	Songs  map[ids.UserId]map[string]album.Owned
	Failed bool
}

func (o OwnedSongs) Owned(_ context.Context, listener ids.UserId) (map[string]album.Owned, bool) {
	if o.Failed {
		return nil, false
	}
	return o.Songs[listener], true
}
