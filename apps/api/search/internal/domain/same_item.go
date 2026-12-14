package domain

import "slices"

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
		return EntityResolutionISRC, sharesAny(a.ISRCSet(), b.ISRCSet())
	}
	return EntityResolutionUPC, sharesAny(a.UPCSet(), b.UPCSet())
}

func (m Matcher) recordingVerdict(a, b SearchResult) (same, decided bool) {
	if id, other := a.IdentityMBID(), b.IdentityMBID(); id != "" && other != "" {
		if id != other {
			return false, true
		}
		if a.Kind == ResultKindAlbum && differentUPCs(a, b) {
			return false, false
		}
		return true, true
	}
	if a.Kind != ResultKindTrack || len(m.recordings) == 0 {
		return false, false
	}
	return m.recordings.BetweenAny(a.ISRCSet(), b.ISRCSet())
}

func differentUPCs(a, b SearchResult) bool {
	first, second := a.UPCSet(), b.UPCSet()
	return len(first) > 0 && len(second) > 0 && !sharesAny(first, second)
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
	for _, id := range globalIDsOf(p.result) {
		c.byID[id] = append(c.byID[id], index)
	}
}

func (c *Candidates) Near(p ItemProfile) []int {
	var near []int
	for _, w := range p.words {
		near = append(near, c.byWord[w]...)
	}
	for _, id := range globalIDsOf(p.result) {
		near = append(near, c.byID[id]...)
	}
	slices.Sort(near)
	return slices.Compact(near)
}

func globalIDsOf(r SearchResult) []string {
	switch r.Kind {
	case ResultKindTrack:
		return r.ISRCSet()
	case ResultKindAlbum:
		return r.UPCSet()
	case ResultKindUnknown, ResultKindArtist, ResultKindPlaylist:
		return nil
	}
	return nil
}
