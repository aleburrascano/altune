package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"
)

type dated[T any] struct {
	value T
	at    time.Time
}

type StoreFacts struct {
	mu             sync.Mutex
	links          map[store.Key]store.StoredLink
	artists        map[core.MusicBrainzID]dated[store.Artist]
	groups         map[core.MusicBrainzID]dated[store.ReleaseGroup]
	recordings     map[core.MusicBrainzID]dated[store.Recording]
	releases       map[core.MusicBrainzID]dated[store.Releases]
	listens        map[core.MusicBrainzID]dated[store.ListenCount]
	covers         map[core.MusicBrainzID]dated[store.Cover]
	copyrights     map[store.Barcode]dated[store.Copyright]
	checks         map[core.ProviderExternalID]time.Time
	appears        map[core.ProviderExternalID][]appearance
	Err            error
	AppearancesErr error
	Block          bool
}

type appearance struct {
	candidate store.AppearanceCandidate
	link      artist.AppearanceLink
	checkedAt time.Time
}

func NewStoreFacts() *StoreFacts {
	return &StoreFacts{
		links:      map[store.Key]store.StoredLink{},
		artists:    map[core.MusicBrainzID]dated[store.Artist]{},
		groups:     map[core.MusicBrainzID]dated[store.ReleaseGroup]{},
		recordings: map[core.MusicBrainzID]dated[store.Recording]{},
		releases:   map[core.MusicBrainzID]dated[store.Releases]{},
		listens:    map[core.MusicBrainzID]dated[store.ListenCount]{},
		covers:     map[core.MusicBrainzID]dated[store.Cover]{},
		copyrights: map[store.Barcode]dated[store.Copyright]{},
		checks:     map[core.ProviderExternalID]time.Time{},
		appears:    map[core.ProviderExternalID][]appearance{},
	}
}

func (f *StoreFacts) Recall(ctx context.Context, keys []store.Key) (map[store.Key]store.Recalled, error) {
	if f.Block {
		<-ctx.Done()
		return nil, f.refusal(ctx)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.refusal(ctx); err != nil {
		return nil, err
	}
	out := map[store.Key]store.Recalled{}
	for _, key := range keys {
		link, ok := f.links[key]
		if !ok {
			continue
		}
		recalled := store.Recalled{Link: link}
		for _, id := range link.Link.Members() {
			recalled.Members = append(recalled.Members, f.memberOf(key.Kind, id))
		}
		out[key] = recalled
	}
	return out, nil
}

func (f *StoreFacts) memberOf(kind find.Kind, id core.MusicBrainzID) store.Member {
	member := store.Member{MusicBrainz: id}
	switch kind {
	case find.KindArtist:
	case find.KindTrack:
		if r, ok := f.recordings[id]; ok {
			member.Year, member.ISRCs, member.Credits = r.value.Year, slices.Clone(r.value.ISRCs), slices.Clone(r.value.Credits)
			for _, c := range r.value.Composers {
				member.Composers = append(member.Composers, c.Name)
			}
			slices.Sort(member.Composers)
			member.Composers = slices.Compact(member.Composers)
		}
	case find.KindAlbum:
		if g, ok := f.groups[id]; ok {
			member.Year, member.Release, member.Live = g.value.Year, g.value.Release, g.value.Live
		}
		if c, ok := f.covers[id]; ok && c.value.Found {
			member.Cover = c.value.URL
		}
	}
	return member
}

func (f *StoreFacts) ArtistFacts(ctx context.Context, channel core.ProviderExternalID) (store.ArtistFacts, error) {
	if f.Block {
		<-ctx.Done()
		return store.ArtistFacts{}, f.refusal(ctx)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.refusal(ctx); err != nil {
		return store.ArtistFacts{}, err
	}
	link, ok := f.links[store.Key{Kind: find.KindArtist, YouTube: channel}]
	if !ok {
		return store.ArtistFacts{}, nil
	}
	facts := store.ArtistFacts{Link: link, Found: true}
	members := link.Link.Members()
	if len(members) != 1 {
		return facts, nil
	}
	facts.MusicBrainz = members[0]
	a, ok := f.artists[members[0]]
	if !ok {
		return facts, nil
	}
	facts.Area, facts.Rating, facts.Detailed = a.value.Area, a.value.Rating, true
	facts.Apple, facts.Genius, facts.Wikidata = a.value.Apple, a.value.Genius, a.value.Wikidata
	if genres := catalog.GenresOf(a.value.Tags); len(genres) > 0 {
		facts.Genres = genres
	}
	return facts, nil
}

func (f *StoreFacts) AlbumFacts(ctx context.Context, id core.ProviderExternalID) (store.AlbumFacts, error) {
	if f.Block {
		<-ctx.Done()
		return store.AlbumFacts{}, f.refusal(ctx)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.refusal(ctx); err != nil {
		return store.AlbumFacts{}, err
	}
	link, ok := f.links[store.Key{Kind: find.KindAlbum, YouTube: id}]
	if !ok {
		return store.AlbumFacts{}, nil
	}
	facts := store.AlbumFacts{Link: link, Found: true}
	members := link.Link.Members()
	if len(members) != 1 {
		return facts, nil
	}
	facts.MusicBrainz = members[0]
	if g, ok := f.groups[members[0]]; ok {
		facts.Release, facts.Live, facts.Year, facts.Rating = g.value.Release, g.value.Live, g.value.Year, g.value.Rating
		facts.Genres = catalog.GenresOf(g.value.Tags)
	}
	if c, ok := f.covers[members[0]]; ok {
		facts.Cover = c.value.URL
	}
	r, ok := f.releases[members[0]]
	if !ok {
		return facts, nil
	}
	facts.Label = r.value.Label
	if c, ok := f.copyrights[r.value.Barcode]; ok {
		facts.Copyright = c.value.Text
	}
	return facts, nil
}

func (f *StoreFacts) Stored(ctx context.Context, key store.Key) (store.Stored, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.refusal(ctx); err != nil {
		return store.Stored{}, err
	}
	link, ok := f.links[key]
	if !ok {
		return store.Stored{}, nil
	}
	stored := store.Stored{Link: link, HasLink: true, Details: map[core.MusicBrainzID]store.Fetched{}, Listens: map[core.MusicBrainzID]store.Fetched{}}
	members := link.Link.Members()
	for _, id := range members {
		if r, ok := f.recordings[id]; ok && key.Kind == find.KindTrack {
			stored.Details[id] = store.FetchedAt(r.at)
		}
		stored.Missing = stored.Missing || !f.held(key.Kind, id)
		if l, ok := f.listens[id]; ok {
			stored.Listens[id] = store.FetchedAt(l.at)
		}
	}
	if key.Kind == find.KindArtist {
		stored.Appearances = f.storedAppearances(key.YouTube, members)
	}
	if key.Kind != find.KindAlbum || len(members) == 0 {
		return stored, nil
	}
	return f.withAlbumFacts(stored, members[0]), nil
}

func (f *StoreFacts) withAlbumFacts(stored store.Stored, group core.MusicBrainzID) store.Stored {
	if r, ok := f.releases[group]; ok {
		stored.Releases, stored.Barcode = store.FetchedAt(r.at), r.value.Barcode
	}
	if c, ok := f.covers[group]; ok {
		stored.Cover = store.FetchedAt(c.at)
	}
	if c, ok := f.copyrights[stored.Barcode]; ok && stored.Barcode != "" {
		stored.Copyright = store.FetchedAt(c.at)
	}
	return stored
}

func (f *StoreFacts) held(kind find.Kind, id core.MusicBrainzID) bool {
	switch kind {
	case find.KindTrack:
	case find.KindAlbum:
		_, ok := f.groups[id]
		return ok
	case find.KindArtist:
		_, ok := f.artists[id]
		return ok
	}
	return true
}

func (f *StoreFacts) save(ctx context.Context, write func()) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.refusal(ctx); err != nil {
		return err
	}
	write()
	return nil
}

func (f *StoreFacts) SaveLink(ctx context.Context, key store.Key, link store.Link, now time.Time) error {
	return f.save(ctx, func() { f.links[key] = store.StoredLink{Link: link, Version: store.RuleVersion, At: now} })
}

func (f *StoreFacts) SaveArtist(ctx context.Context, a store.Artist, now time.Time) error {
	return f.save(ctx, func() { f.artists[a.MusicBrainz] = dated[store.Artist]{a, now} })
}

func (f *StoreFacts) SaveReleaseGroup(ctx context.Context, group store.ReleaseGroup, now time.Time) error {
	return f.save(ctx, func() { f.groups[group.MusicBrainz] = dated[store.ReleaseGroup]{group, now} })
}

func (f *StoreFacts) DropReleaseGroup(id core.MusicBrainzID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.groups, id)
	return nil
}

func (f *StoreFacts) DropGenre(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, a := range f.artists {
		a.value.Tags = withoutGenre(a.value.Tags, name)
		f.artists[id] = a
	}
	for id, g := range f.groups {
		g.value.Tags = withoutGenre(g.value.Tags, name)
		f.groups[id] = g
	}
	return nil
}

func withoutGenre(tags []store.Tag, name string) []store.Tag {
	out := slices.Clone(tags)
	for i := range out {
		if out[i].Name == name {
			out[i].Genre = false
		}
	}
	return out
}

func (f *StoreFacts) SaveReleases(ctx context.Context, releaseGroup core.MusicBrainzID, releases store.Releases, now time.Time) error {
	return f.save(ctx, func() { f.releases[releaseGroup] = dated[store.Releases]{releases, now} })
}

func (f *StoreFacts) SaveRecording(ctx context.Context, recording store.Recording, now time.Time) error {
	return f.save(ctx, func() { f.recordings[recording.MusicBrainz] = dated[store.Recording]{recording, now} })
}

func (f *StoreFacts) SaveListens(ctx context.Context, counts []store.ListenCount, now time.Time) error {
	return f.save(ctx, func() {
		for _, c := range counts {
			f.listens[c.MusicBrainz] = dated[store.ListenCount]{c, now}
		}
	})
}

func (f *StoreFacts) SaveCover(ctx context.Context, releaseGroup core.MusicBrainzID, cover store.Cover, now time.Time) error {
	return f.save(ctx, func() { f.covers[releaseGroup] = dated[store.Cover]{cover, now} })
}

func (f *StoreFacts) SaveCopyright(ctx context.Context, barcode store.Barcode, copyright store.Copyright, now time.Time) error {
	return f.save(ctx, func() { f.copyrights[barcode] = dated[store.Copyright]{copyright, now} })
}

func (f *StoreFacts) storedAppearances(channel core.ProviderExternalID, members []core.MusicBrainzID) store.StoredAppearances {
	var out store.StoredAppearances
	if len(members) == 1 {
		out.Apple = f.artists[members[0]].value.Apple
	}
	at, ok := f.checks[channel]
	if !ok {
		return out
	}
	out.Checked = store.FetchedAt(at)
	out.Candidates = f.candidatesOf(channel)
	return out
}

func (f *StoreFacts) candidatesOf(channel core.ProviderExternalID) []store.StoredAppearance {
	var out []store.StoredAppearance
	for _, a := range f.appears[channel] {
		s := store.StoredAppearance{Candidate: a.candidate, Linked: a.link.Outcome() == artist.AppearanceLinked}
		if a.link.Outcome() != artist.AppearancePending {
			s.Checked = store.FetchedAt(a.checkedAt)
		}
		out = append(out, s)
	}
	return out
}

func (f *StoreFacts) Appearances(ctx context.Context, channel core.ProviderExternalID) (artist.Appearances, error) {
	if f.Block {
		<-ctx.Done()
		return artist.Appearances{}, f.refusal(ctx)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.refusal(ctx); err != nil {
		return artist.Appearances{}, err
	}
	if f.AppearancesErr != nil {
		return artist.Appearances{}, f.AppearancesErr
	}
	at, ok := f.checks[channel]
	if !ok {
		return artist.Appearances{}, nil
	}
	out := artist.Appearances{Checked: store.FetchedAt(at), Candidates: f.candidatesOf(channel)}
	for _, a := range f.appears[channel] {
		if a.link.Outcome() == artist.AppearanceLinked {
			out.Linked = append(out.Linked, a.link.Album())
		}
	}
	return out, nil
}

func (f *StoreFacts) SaveAppearances(ctx context.Context, channel core.ProviderExternalID, candidates []store.AppearanceCandidate, now time.Time) error {
	pending, err := artist.NewAppearanceLink(artist.AppearancePending, artist.AlbumHit{})
	if err != nil {
		return fmt.Errorf("memory store facts: %w", err)
	}
	return f.save(ctx, func() {
		before := f.appears[channel]
		next := make([]appearance, 0, len(candidates))
		for _, c := range candidates {
			kept := appearance{candidate: c, link: pending}
			if i := slices.IndexFunc(before, func(a appearance) bool { return a.candidate.Collection == c.Collection }); i >= 0 && before[i].candidate == c {
				kept = before[i]
			}
			next = append(next, kept)
		}
		f.appears[channel], f.checks[channel] = next, now
	})
}

func (f *StoreFacts) SaveAppearanceLink(ctx context.Context, channel core.ProviderExternalID, collection store.AppleCollectionID, link artist.AppearanceLink, now time.Time) error {
	return f.save(ctx, func() {
		for i, a := range f.appears[channel] {
			if a.candidate.Collection == collection {
				f.appears[channel][i].link, f.appears[channel][i].checkedAt = link, now
			}
		}
	})
}

func (f *StoreFacts) refusal(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("memory store facts: %w", err)
	}
	return f.Err
}
