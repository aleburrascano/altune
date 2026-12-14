package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/shared/music"
	"slices"
)

const (
	sourceSearch      = "search"
	sourceDiscography = "discography"
)

type SourceStats struct {
	Groups               int
	Items                int
	Positives            int
	RecordingPositives   int
	PositivesWithoutWord int
	ConfirmedNegatives   int
	UnconfirmedNegatives int
}

type labeled struct {
	profile domain.ItemProfile
	id      string
}

type builder struct {
	recordings           domain.RecordingIndex
	unconfirmedNegatives bool
	samples              []sample
	stats                map[string]*SourceStats
}

func newBuilder(recordings domain.RecordingIndex, unconfirmedNegatives bool) *builder {
	return &builder{
		recordings:           recordings,
		unconfirmedNegatives: unconfirmedNegatives,
		stats: map[string]*SourceStats{
			sourceSearch:      {},
			sourceDiscography: {},
		},
	}
}

func pairID(r domain.SearchResult) string {
	if r.Kind == domain.ResultKindTrack {
		return music.CanonicalISRC(r.ISRC)
	}
	if r.Kind == domain.ResultKindAlbum {
		return r.UPC
	}
	return ""
}

func (b *builder) addSearch(rec capture.Record) {
	var items []domain.SearchResult
	for _, group := range WithFacts(rec.Providers, rec.Facts) {
		items = append(items, group...)
	}
	b.addGroup(sourceSearch, sourceSearch+"\x00"+rec.QueryNorm, items)
}

func (b *builder) addPage(page capture.Page) {
	listings := make([][]domain.SearchResult, len(page.Listings))
	for i, l := range page.Listings {
		listings[i] = l.Releases
	}
	var items []domain.SearchResult
	for _, group := range WithFacts(listings, page.Facts) {
		items = append(items, group...)
	}
	b.addGroup(sourceDiscography, sourceDiscography+"\x00"+page.Seed, items)
}

func (b *builder) addGroup(source, group string, results []domain.SearchResult) {
	st := b.stats[source]
	st.Groups++
	var items []labeled
	for _, r := range results {
		if id := pairID(r); id != "" {
			items = append(items, labeled{profile: domain.ProfileOf(r), id: id})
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
	same, known := b.verdict(x, y)
	switch {
	case known && same:
		st.countPositive(x.id != y.id)
		b.samples = append(b.samples, sample{x: domain.FeaturesOf(x.profile, y.profile), y: 1, group: group})
	case known:
		st.ConfirmedNegatives++
		b.samples = append(b.samples, sample{x: domain.FeaturesOf(x.profile, y.profile), y: 0, group: group})
	default:
		st.UnconfirmedNegatives++
		if b.unconfirmedNegatives {
			b.samples = append(b.samples, sample{x: domain.FeaturesOf(x.profile, y.profile), y: 0, group: group})
		}
	}
}

func (b *builder) verdict(x, y labeled) (same, known bool) {
	if x.id == y.id {
		return true, true
	}
	rx, ry := x.profile.Result(), y.profile.Result()
	if mx, my := rx.IdentityMBID(), ry.IdentityMBID(); mx != "" && my != "" {
		return mx == my, true
	}
	if rx.Kind != domain.ResultKindTrack {
		return false, false
	}
	return b.recordings.Between(x.id, y.id)
}

func (b *builder) countMissedPositives(st *SourceStats, items []labeled) {
	for i := range items {
		for j := i + 1; j < len(items); j++ {
			x, y := items[i], items[j]
			if x.profile.Result().Kind != y.profile.Result().Kind || sharesWord(x.profile.Words(), y.profile.Words()) {
				continue
			}
			if same, known := b.verdict(x, y); known && same {
				st.PositivesWithoutWord++
				st.countPositive(x.id != y.id)
			}
		}
	}
}

func (s *SourceStats) countPositive(byRecording bool) {
	s.Positives++
	s.RecordingPositives += recordingStep[byRecording]
}

var recordingStep = map[bool]int{false: 0, true: 1}

func sharesWord(a, b []string) bool {
	return slices.ContainsFunc(a, func(w string) bool { return slices.Contains(b, w) })
}
