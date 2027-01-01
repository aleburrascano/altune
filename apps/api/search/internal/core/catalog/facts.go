package catalog

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"cmp"
	"slices"
	"strings"
)

const (
	secondaryLive        = "live"
	secondaryCompilation = "compilation"
	primaryAlbum         = "album"
	primaryEP            = "ep"
	primarySingle        = "single"
	ratingScale          = 100
	starScale            = 5
)

func ReleaseTypeOf(primary string, secondary []string) core.RecordType {
	if hasSecondary(secondary, secondaryCompilation) {
		return core.RecordTypeCompilation
	}
	switch strings.ToLower(strings.TrimSpace(primary)) {
	case primaryAlbum:
		return core.RecordTypeAlbum
	case primaryEP:
		return core.RecordTypeEP
	case primarySingle:
		return core.RecordTypeSingle
	}
	return core.RecordTypeUnknown
}

func LiveOf(secondary []string) bool {
	return hasSecondary(secondary, secondaryLive)
}

func hasSecondary(secondary []string, name string) bool {
	return slices.ContainsFunc(secondary, func(s string) bool { return strings.EqualFold(strings.TrimSpace(s), name) })
}

func GenresOf(tags []store.Tag) []string {
	genres := slices.DeleteFunc(slices.Clone(tags), func(t store.Tag) bool { return !t.Genre })
	slices.SortStableFunc(genres, func(a, b store.Tag) int {
		return cmp.Or(cmp.Compare(b.Votes, a.Votes), cmp.Compare(a.Name, b.Name))
	})
	out := make([]string, 0, len(genres))
	for _, g := range genres {
		out = append(out, g.Name)
	}
	return out
}

type Rating struct {
	Value int
	Votes int
	Known bool
}

func RatingOf(r Rating) store.Rating {
	if !r.Known {
		return store.Rating{}
	}
	return store.Rating{Value: float64(r.Value) * starScale / ratingScale, Votes: r.Votes, Known: true}
}
