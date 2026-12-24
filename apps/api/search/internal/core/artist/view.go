package artist

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"slices"
	"time"
)

type SectionKind int

const (
	SectionTopSongs SectionKind = iota + 1
	SectionAlbums
	SectionEPs
	SectionSingles
	SectionLive
	SectionCompilations
	SectionFansAlsoLike
	SectionAppearsOn
)

type Section struct {
	Kind    SectionKind
	Results []find.Result
}

type About struct {
	Channel     Channel
	Name        string
	Image       string
	Description string
	Audience    string
	Views       int64
	Area        string
	Genres      []string
	Rating      store.Rating
	Stored      bool
}

type View struct {
	Artist         About
	Sections       []Section
	Partial        []SectionKind
	AppearancesDue bool
}

type sorted struct {
	albums, eps, singles, live, compilations []find.Result
}

func ViewOf(known Known) View {
	page, now := known.Page, known.Stored.At
	releases := sortReleases(page, known.Stored.Releases, now)
	candidates := []Section{
		{Kind: SectionTopSongs, Results: resultsOf(page.TopSongs, TopSongsShown)},
		{Kind: SectionAlbums, Results: releases.albums},
		{Kind: SectionEPs, Results: releases.eps},
		{Kind: SectionSingles, Results: releases.singles},
		{Kind: SectionLive, Results: releases.live},
		{Kind: SectionCompilations, Results: releases.compilations},
		{Kind: SectionAppearsOn, Results: appearsOn(page, known.Stored.Appearances.Linked)},
		{Kind: SectionFansAlsoLike, Results: resultsOf(page.Fans, FansShown)},
	}
	sections := make([]Section, 0, len(candidates))
	for _, s := range candidates {
		if len(s.Results) > 0 {
			sections = append(sections, s)
		}
	}
	about := aboutOf(page, known.Stored.Artist, now)
	due := about.Stored && known.Stored.Artist.MusicBrainz != "" && appearancesDue(known.Stored.Appearances, now)
	return View{Artist: about, Sections: sections, Partial: partialOf(page), AppearancesDue: due}
}

func appearancesDue(a Appearances, now time.Time) bool {
	if !a.Checked.FreshAt(now) {
		return true
	}
	return slices.ContainsFunc(a.Candidates, func(c store.StoredAppearance) bool { return store.AppearanceDue(c, now) })
}

func sortReleases(page Page, recalled map[store.Key]store.Recalled, now time.Time) sorted {
	var out sorted
	for _, item := range page.Albums.Items {
		result, fact := store.EnrichOne(find.ResultOf(item), recalled, now)
		switch {
		case fact.Live:
			out.live = append(out.live, result)
		case result.Release == core.RecordTypeCompilation:
			out.compilations = append(out.compilations, result)
		default:
			out.albums = append(out.albums, result)
		}
	}
	for _, item := range page.Singles.Items {
		result, _ := store.EnrichOne(find.ResultOf(item), recalled, now)
		into := &out.singles
		if item.Release == core.RecordTypeEP {
			into = &out.eps
		}
		*into = append(*into, result)
	}
	return out
}

func resultsOf(items []find.Item, shown int) []find.Result {
	items = items[:min(len(items), shown)]
	out := make([]find.Result, len(items))
	for i, item := range items {
		out[i] = find.ResultOf(item)
	}
	return out
}

func partialOf(page Page) []SectionKind {
	partial := []SectionKind{}
	if page.Albums.Partial {
		partial = append(partial, SectionAlbums, SectionLive, SectionCompilations)
	}
	if page.Singles.Partial {
		partial = append(partial, SectionEPs, SectionSingles)
	}
	return partial
}

func aboutOf(page Page, facts store.ArtistFacts, now time.Time) About {
	h := page.Header
	about := About{
		Channel: page.Channel, Name: h.Name, Image: h.Image, Description: h.Description, Audience: h.Audience, Views: h.Views,
	}
	if !facts.Found || !store.Fresh(facts.Link, now) {
		return about
	}
	about.Stored = true
	about.Area, about.Genres, about.Rating = facts.Area, facts.Genres, facts.Rating
	return about
}

func WantedOf(view View) []store.Wanted {
	var wanted []store.Wanted
	if (!view.Artist.Stored || view.AppearancesDue) && view.Artist.Name != "" {
		wanted = append(wanted, store.Wanted{Key: store.Key{Kind: find.KindArtist, YouTube: view.Artist.Channel.ID()}, Title: view.Artist.Name})
	}
	for _, s := range view.Sections {
		if s.Kind == SectionTopSongs || s.Kind == SectionFansAlsoLike || s.Kind == SectionAppearsOn {
			continue
		}
		wanted = append(wanted, store.WantedOfResults(s.Results)...)
	}
	return wanted
}
