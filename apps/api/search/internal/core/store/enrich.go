package store

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"cmp"
	"slices"
	"time"
)

type Member struct {
	MusicBrainz core.MusicBrainzID
	Year        int
	Release     core.RecordType
	Live        bool
	Cover       string
	ISRCs       []string
	Composers   []string
	Credits     []Credit
}

type Fact struct {
	MusicBrainz core.MusicBrainzID
	Year        int
	Release     core.RecordType
	Live        bool
	Cover       string
	ISRCs       []string
	Composers   []string
	Credits     []Credit
}

type Recalled struct {
	Link    StoredLink
	Members []Member
}

func Merge(members []Member) (Fact, bool) {
	if len(members) == 0 {
		return Fact{}, false
	}
	first := members[0]
	for _, m := range members[1:] {
		if m.Year > 0 && (first.Year == 0 || m.Year < first.Year) {
			first = m
		}
	}
	fact := Fact{MusicBrainz: first.MusicBrainz, Year: first.Year, Release: first.Release, Live: first.Live, Cover: first.Cover, Composers: agreedComposers(members), Credits: first.Credits}
	for _, m := range members {
		fact.ISRCs = append(fact.ISRCs, m.ISRCs...)
	}
	slices.Sort(fact.ISRCs)
	fact.ISRCs = slices.Compact(fact.ISRCs)
	return fact, true
}

func agreedComposers(members []Member) []string {
	var agreed []string
	for _, m := range members {
		names := slices.Sorted(slices.Values(m.Composers))
		switch {
		case len(names) == 0:
			continue
		case agreed == nil:
			agreed = names
		case !slices.Equal(agreed, names):
			return nil
		}
	}
	return agreed
}

func KeyOf(result find.Result) (Key, bool) {
	for _, source := range result.Sources {
		if source.Provider == core.ProviderYouTube && source.ExternalID != "" {
			return Key{Kind: result.Kind, YouTube: source.ExternalID}, true
		}
	}
	return Key{}, false
}

func KeysOf(copies find.Copies) []Key {
	keys := make([]Key, 0, len(copies.Results))
	for _, result := range copies.Results {
		if key, ok := KeyOf(result); ok {
			keys = append(keys, key)
		}
	}
	return keys
}

func Enrich(copies find.Copies, recalled map[Key]Recalled, now time.Time) find.Copies {
	results := slices.Clone(copies.Results)
	for i, result := range results {
		results[i], _ = EnrichOne(result, recalled, now)
	}
	copies.Results = results
	return copies
}

func EnrichOne(result find.Result, recalled map[Key]Recalled, now time.Time) (find.Result, Fact) {
	key, ok := KeyOf(result)
	if !ok {
		return result, Fact{}
	}
	known, ok := recalled[key]
	if !ok || !Fresh(known.Link, now) {
		return result, Fact{}
	}
	result.Stored = true
	fact, ok := Merge(known.Members)
	if !ok {
		return result, Fact{}
	}
	result.MusicBrainz = fact.MusicBrainz
	result.ISRCs = fact.ISRCs
	for _, c := range fact.Credits {
		result.Credits = append(result.Credits, find.Credit{Name: c.Name, MusicBrainz: c.Artist})
	}
	result.Year = cmp.Or(result.Year, fact.Year)
	result.Image = cmp.Or(result.Image, fact.Cover)
	if fact.Release != core.RecordTypeUnknown {
		result.Release = fact.Release
	}
	return result, fact
}

func WantedOf(slate find.Slate) []Wanted {
	var shown []find.Result
	if slate.Top != nil {
		shown = append(shown, *slate.Top)
	}
	for _, section := range slate.Sections {
		shown = append(shown, section.Results...)
	}
	return WantedOfResults(shown)
}

func WantedOfResults(results []find.Result) []Wanted {
	var wanted []Wanted
	for _, result := range results {
		key, ok := KeyOf(result)
		if !ok || result.Stored || result.Title == "" {
			continue
		}
		wanted = append(wanted, wantedOf(key, result))
	}
	return wanted
}

func wantedOf(key Key, result find.Result) Wanted {
	w := Wanted{Key: key, Title: result.Title, Length: result.Length, Release: result.Release}
	if len(result.Artists) > 0 {
		w.Artist = result.Artists[0]
	}
	return w
}
