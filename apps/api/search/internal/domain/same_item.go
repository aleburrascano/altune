package domain

import (
	"altune/api/shared/music"
	"slices"
)

func SameItem(a, b ItemProfile, m Matcher) (EntityResolutionTier, bool) {
	ra, rb := a.result, b.result
	if ra.Kind != rb.Kind || (ra.Kind != ResultKindTrack && ra.Kind != ResultKindAlbum) {
		return EntityResolutionNone, false
	}
	if tier, ok := sharedGlobalID(ra, rb); ok {
		return tier, true
	}
	if same, decided := m.recordingVerdict(ra, rb); decided {
		return EntityResolutionMBID, same
	}
	if !m.ready {
		return EntityResolutionNone, false
	}
	return EntityResolutionNone, m.Score(FeaturesOf(a, b)) >= m.cutoff
}

func sharedGlobalID(a, b SearchResult) (EntityResolutionTier, bool) {
	if a.Kind == ResultKindTrack {
		isrc := music.CanonicalISRC(a.ISRC)
		return EntityResolutionISRC, isrc != "" && isrc == music.CanonicalISRC(b.ISRC)
	}
	return EntityResolutionUPC, a.UPC != "" && a.UPC == b.UPC
}

func (m Matcher) recordingVerdict(a, b SearchResult) (same, decided bool) {
	if id, other := a.IdentityMBID(), b.IdentityMBID(); id != "" && other != "" {
		return id == other, true
	}
	if a.Kind != ResultKindTrack || len(m.recordings) == 0 {
		return false, false
	}
	first, known := m.recordings[music.CanonicalISRC(a.ISRC)]
	second, otherKnown := m.recordings[music.CanonicalISRC(b.ISRC)]
	if !known || !otherKnown {
		return false, false
	}
	return first == second, true
}

type Candidates struct {
	byWord map[string][]int
	byID   map[string][]int
}

func NewCandidates() *Candidates {
	return &Candidates{byWord: map[string][]int{}, byID: map[string][]int{}}
}

func (c *Candidates) Add(index int, p ItemProfile) {
	for _, w := range p.words {
		c.byWord[w] = append(c.byWord[w], index)
	}
	if id := globalIDOf(p.result); id != "" {
		c.byID[id] = append(c.byID[id], index)
	}
}

func (c *Candidates) Near(p ItemProfile) []int {
	var near []int
	for _, w := range p.words {
		near = append(near, c.byWord[w]...)
	}
	if id := globalIDOf(p.result); id != "" {
		near = append(near, c.byID[id]...)
	}
	slices.Sort(near)
	return slices.Compact(near)
}

func globalIDOf(r SearchResult) string {
	switch r.Kind {
	case ResultKindTrack:
		return music.CanonicalISRC(r.ISRC)
	case ResultKindAlbum:
		return r.UPC
	case ResultKindUnknown, ResultKindArtist, ResultKindPlaylist:
		return ""
	}
	return ""
}
