package matchertrain

import (
	"altune/api/cmd/api/commands/discographyreplay"
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"altune/api/shared/music"
	"slices"
	"strconv"
)

const (
	sourceSearch      = "search"
	sourceDiscography = "discography"
)

type SourceStats struct {
	Groups               int
	Items                int
	Positives            int
	PositivesWithoutWord int
	ConfirmedNegatives   int
	UnconfirmedNegatives int
}

type labeled struct {
	profile search.ItemProfile
	id      string
}

type builder struct {
	recordings           search.RecordingIndex
	unconfirmedNegatives bool
	samples              []sample
	stats                map[string]*SourceStats
}

func newBuilder(recordings search.RecordingIndex, unconfirmedNegatives bool) *builder {
	return &builder{
		recordings:           recordings,
		unconfirmedNegatives: unconfirmedNegatives,
		stats: map[string]*SourceStats{
			sourceSearch:      {},
			sourceDiscography: {},
		},
	}
}

func globalID(r search.SearchResult) string {
	if r.Kind == search.ResultKindTrack {
		return music.CanonicalISRC(r.ISRC)
	}
	if r.Kind == search.ResultKindAlbum {
		return r.UPC
	}
	return ""
}

func (b *builder) addSearch(rec searchreplay.Record) {
	var items []search.SearchResult
	for _, group := range searchreplay.WithFacts(rec.Providers, rec.Facts) {
		items = append(items, group...)
	}
	b.addGroup(sourceSearch, sourceSearch+"\x00"+rec.QueryNorm, items)
}

func (b *builder) addPage(page discographyreplay.Page) {
	listings := make([][]search.SearchResult, len(page.Listings))
	for i, l := range page.Listings {
		listings[i] = l.Releases
	}
	var items []search.SearchResult
	for _, group := range searchreplay.WithFacts(listings, page.Facts) {
		items = append(items, group...)
	}
	b.addGroup(sourceDiscography, sourceDiscography+"\x00"+page.Seed, items)
}

func (b *builder) addGroup(source, group string, results []search.SearchResult) {
	st := b.stats[source]
	st.Groups++
	var items []labeled
	for _, r := range results {
		if id := globalID(r); id != "" {
			items = append(items, labeled{profile: search.ProfileOf(r), id: id})
		}
	}
	st.Items += len(items)
	byWord := map[string][]int{}
	for i, it := range items {
		seen := map[int]bool{}
		for _, w := range it.profile.Words() {
			for _, j := range byWord[w] {
				if !seen[j] {
					seen[j] = true
					b.addPair(st, group, items[j], it)
				}
			}
			byWord[w] = append(byWord[w], i)
		}
	}
	b.countMissedPositives(st, items)
}

func (b *builder) addPair(st *SourceStats, group string, x, y labeled) {
	kind := x.profile.Result().Kind
	if kind != y.profile.Result().Kind {
		return
	}
	if x.id == y.id {
		st.Positives++
		b.samples = append(b.samples, sample{x: search.FeaturesOf(x.profile, y.profile), y: 1, group: group})
		return
	}
	if b.confirmedDifferent(x, y) {
		st.ConfirmedNegatives++
		b.samples = append(b.samples, sample{x: search.FeaturesOf(x.profile, y.profile), y: 0, group: group})
		return
	}
	st.UnconfirmedNegatives++
	if b.unconfirmedNegatives {
		b.samples = append(b.samples, sample{x: search.FeaturesOf(x.profile, y.profile), y: 0, group: group})
	}
}

func (b *builder) confirmedDifferent(x, y labeled) bool {
	rx, ry := x.profile.Result(), y.profile.Result()
	if mx, my := rx.IdentityMBID(), ry.IdentityMBID(); mx != "" && my != "" {
		return mx != my
	}
	if rx.Kind != search.ResultKindTrack {
		return false
	}
	first, known := b.recordings[x.id]
	second, otherKnown := b.recordings[y.id]
	return known && otherKnown && first != second
}

func (b *builder) countMissedPositives(st *SourceStats, items []labeled) {
	byID := map[string][]labeled{}
	for _, it := range items {
		key := strconv.Itoa(int(it.profile.Result().Kind)) + it.id
		byID[key] = append(byID[key], it)
	}
	for _, same := range byID {
		for i := range same {
			for j := i + 1; j < len(same); j++ {
				if !sharesWord(same[i].profile.Words(), same[j].profile.Words()) {
					st.PositivesWithoutWord++
					st.Positives++
				}
			}
		}
	}
}

func sharesWord(a, b []string) bool {
	return slices.ContainsFunc(a, func(w string) bool { return slices.Contains(b, w) })
}
