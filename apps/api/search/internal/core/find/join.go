package find

import (
	"altune/api/search/internal/core"
	"cmp"
	"slices"
)

type Copies struct {
	Query   Query
	Results []Result
}

func Join(answer Answer) Copies {
	results := make([]Result, 0, len(answer.Items))
	for _, item := range answer.Items {
		copyOf := slices.IndexFunc(results, func(result Result) bool { return sameMusic(result, item) })
		if copyOf < 0 {
			results = append(results, resultOf(item))
			continue
		}
		results[copyOf] = merged(results[copyOf], item)
	}
	return Copies{Query: answer.Query, Results: results}
}

func resultOf(item Item) Result {
	return Result{
		Kind:     item.Kind,
		Title:    item.Title,
		Artists:  slices.Clone(item.Artists),
		Album:    item.Album,
		Length:   item.Length,
		Year:     item.Year,
		Release:  item.Release,
		Explicit: item.Explicit,
		Image:    item.Image,
		Sources:  []core.ProviderLink{item.Source},
	}
}

func sameMusic(result Result, item Item) bool {
	if result.Kind != item.Kind {
		return false
	}
	if slices.ContainsFunc(result.Sources, func(source core.ProviderLink) bool { return sameSource(source, item.Source) }) {
		return true
	}
	if item.Kind == KindArtist {
		return plain(result.Title) == plain(item.Title) && !listedBy(result, item.Source.Provider)
	}
	if lead(item.Artists) == "" || lead(result.Artists) != lead(item.Artists) || plain(result.Title) != plain(item.Title) {
		return false
	}
	if item.Kind == KindAlbum {
		return SameReleaseType(result.Release, item.Release)
	}
	return !result.Length.Known() || !item.Length.Known() || result.Length.SameRecording(item.Length)
}

func sameSource(a, b core.ProviderLink) bool {
	return a.Provider == b.Provider && a.ExternalID == b.ExternalID
}

func listedBy(result Result, provider core.Provider) bool {
	return slices.ContainsFunc(result.Sources, func(source core.ProviderLink) bool { return source.Provider == provider })
}

func SameReleaseType(a, b core.RecordType) bool {
	if a == core.RecordTypeUnknown || b == core.RecordTypeUnknown {
		return true
	}
	return (a == core.RecordTypeSingle) == (b == core.RecordTypeSingle)
}

func merged(result Result, item Item) Result {
	if len(result.Artists) == 0 {
		result.Artists = slices.Clone(item.Artists)
	}
	result.Album = cmp.Or(result.Album, item.Album)
	result.Image = cmp.Or(result.Image, item.Image)
	result.Year = cmp.Or(result.Year, item.Year)
	result.Release = cmp.Or(result.Release, item.Release)
	if !result.Length.Known() {
		result.Length = item.Length
	}
	result.Explicit = result.Explicit || item.Explicit
	if !slices.ContainsFunc(result.Sources, func(source core.ProviderLink) bool { return sameSource(source, item.Source) }) {
		result.Sources = append(result.Sources, item.Source)
	}
	return result
}
