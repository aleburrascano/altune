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
}

type Fact struct {
	MusicBrainz core.MusicBrainzID
	Year        int
	Release     core.RecordType
	Live        bool
	Cover       string
	ISRCs       []string
	Composers   []string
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
	fact := Fact{MusicBrainz: first.MusicBrainz, Year: first.Year, Release: first.Release, Cover: first.Cover, Composers: agreedComposers(members)}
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
		key, ok := KeyOf(result)
		if !ok {
			continue
		}
		known, ok := recalled[key]
		if !ok || !Fresh(known.Link, now) {
			continue
		}
		results[i] = enriched(result, known.Members)
	}
	copies.Results = results
	return copies
}

func EnrichOne(result find.Result, recalled map[Key]Recalled, now time.Time) (find.Result, Fact) {
	return result, Fact{}
}

func enriched(result find.Result, members []Member) find.Result {
	result.Stored = true
	fact, ok := Merge(members)
	if !ok {
		return result
	}
	result.MusicBrainz = fact.MusicBrainz
	result.Year = cmp.Or(result.Year, fact.Year)
	result.Image = cmp.Or(result.Image, fact.Cover)
	if fact.Release != core.RecordTypeUnknown {
		result.Release = fact.Release
	}
	return result
}

func WantedOf(slate find.Slate) []Wanted {
	var shown []find.Result
	if slate.Top != nil {
		shown = append(shown, *slate.Top)
	}
	for _, section := range slate.Sections {
		shown = append(shown, section.Results...)
	}
	var wanted []Wanted
	for _, result := range shown {
		key, ok := KeyOf(result)
		if !ok || result.Stored || result.Title == "" {
			continue
		}
		wanted = append(wanted, wantedOf(key, result))
	}
	return wanted
}

func WantedOfResults(results []find.Result) []Wanted {
	return nil
}

func wantedOf(key Key, result find.Result) Wanted {
	w := Wanted{Key: key, Title: result.Title, Length: result.Length, Release: result.Release}
	if len(result.Artists) > 0 {
		w.Artist = result.Artists[0]
	}
	return w
}
