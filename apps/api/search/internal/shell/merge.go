package shell

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"math"
)

type Entity struct {
	Result   core.SearchResult
	BestRank map[core.Provider]int
}

const maxMergeResultsPerProvider = 100

func capPerProvider(perProvider [][]core.SearchResult) [][]core.SearchResult {
	capped := make([][]core.SearchResult, len(perProvider))
	for i, group := range perProvider {
		capped[i] = group[:min(len(group), maxMergeResultsPerProvider)]
	}
	return capped
}

type merged struct {
	entities []Entity
	profiles []core.ItemProfile
	artists  []string
	near     *core.Candidates
	model    core.Matcher
	rules    artistNameRules
}

func Merge(perProvider [][]core.SearchResult, model core.Matcher) []Entity {
	perProvider = capPerProvider(perProvider)
	m := &merged{near: core.NewCandidates(), model: model, rules: artistNameRulesOf(perProvider)}
	for _, group := range perProvider {
		for rank, c := range group {
			m.place(c, rank)
		}
	}
	return m.entities
}

func (m *merged) place(c core.SearchResult, rank int) {
	providers := providersOf(c)
	profile := core.ProfileOf(c)
	i, tier, ok := m.target(profile)
	if !ok {
		m.entities = append(m.entities, newEntity(c, providers, rank))
		m.index(len(m.entities)-1, profile)
		return
	}
	m.entities[i].Result = mergeInto(m.entities[i].Result, c, tier)
	m.index(i, core.ProfileOf(m.entities[i].Result))
	recordBestRank(&m.entities[i], providers, rank)
}

func (m *merged) index(i int, p core.ItemProfile) {
	for len(m.profiles) <= i {
		m.profiles = append(m.profiles, core.ItemProfile{})
		m.artists = append(m.artists, "")
	}
	m.profiles[i] = p
	if p.Result().Kind == core.ResultKindArtist {
		m.artists[i] = core.MatchName(p.Result().Title)
		return
	}
	m.near.Add(i, p)
}

func (m *merged) target(c core.ItemProfile) (int, core.EntityResolutionTier, bool) {
	if c.Result().Kind == core.ResultKindArtist {
		i, ok := m.artistTarget(c.Result())
		return i, core.EntityResolutionNone, ok
	}
	for _, i := range m.near.Near(c) {
		if tier, same := core.SameItem(m.profiles[i], c, m.model); same {
			return i, tier, true
		}
	}
	return 0, core.EntityResolutionNone, false
}

func (m *merged) artistTarget(c core.SearchResult) (int, bool) {
	name := core.MatchName(c.Title)
	if name == "" {
		return 0, false
	}
	best, found := 0, false
	for i := range m.entities {
		e := m.entities[i].Result
		if e.Kind != core.ResultKindArtist || m.artists[i] != name || m.rules.blockNameJoin(e, c) {
			continue
		}
		if !found || e.FanCount > m.entities[best].Result.FanCount {
			best, found = i, true
		}
	}
	return best, found
}

func newEntity(c core.SearchResult, providers map[core.Provider]bool, rank int) Entity {
	ranks := make(map[core.Provider]int, len(providers))
	for p := range providers {
		ranks[p] = rank
	}
	return Entity{Result: c, BestRank: ranks}
}

type artistNameRules struct {
	lesser map[string]bool
}

func artistNameRulesOf(perProvider [][]core.SearchResult) artistNameRules {
	return artistNameRules{lesser: lesserSameNameArtists(perProvider)}
}

func (n artistNameRules) blockNameJoin(e, c core.SearchResult) bool {
	return n.lesser[artistSourceKey(c)] || n.lesser[artistSourceKey(e)]
}

func lesserSameNameArtists(perProvider [][]core.SearchResult) map[string]bool {
	lesser := make(map[string]bool)
	for _, group := range perProvider {
		lead := make(map[string]core.SearchResult)
		for _, r := range group {
			if r.Kind != core.ResultKindArtist || len(r.Sources) == 0 {
				continue
			}
			name := core.MatchName(r.Title)
			best, seen := lead[name]
			if seen && r.FanCount <= best.FanCount {
				lesser[artistSourceKey(r)] = true
				continue
			}
			if seen {
				lesser[artistSourceKey(best)] = true
			}
			lead[name] = r
		}
	}
	return lesser
}

func artistSourceKey(r core.SearchResult) string {
	if len(r.Sources) == 0 {
		return ""
	}
	return core.SourceKey(r.Sources[0].Provider, r.Sources[0].ExternalID)
}

func recordBestRank(e *Entity, providers map[core.Provider]bool, rank int) {
	for p := range providers {
		if prev, exists := e.BestRank[p]; !exists || rank < prev {
			e.BestRank[p] = rank
		}
	}
}

func hasConflictingISRCs(a, b core.SearchResult) bool {
	aISRC, bISRC := music.CanonicalISRC(a.ISRC), music.CanonicalISRC(b.ISRC)
	return aISRC != "" && bISRC != "" && aISRC != bISRC
}

func mergeInto(canonical, other core.SearchResult, matchTier core.EntityResolutionTier) core.SearchResult {
	canonical, other = orderByCompleteness(canonical, other)
	tier := effectiveTier(canonical, other, matchTier)
	sources := core.UnionSources(canonical.Sources, other.Sources)
	imageURL, imageSource := mergedArtwork(canonical, other, tier)
	merged := core.SearchResult{
		Kind:           canonical.Kind,
		Title:          canonical.Title,
		Subtitle:       mergedCredit(canonical, other),
		ImageURL:       imageURL,
		ArtworkSource:  imageSource,
		Confidence:     confidenceFor(tier, len(sources)),
		Sources:        sources,
		Popularity:     math.Max(canonical.Popularity, other.Popularity),
		Extras:         canonical.Extras.Or(other.Extras),
		ResolutionTier: core.StampResolutionTier(tier),
	}
	carryIdentity(&merged, canonical, other)
	merged.Explicit = mergedExplicit(canonical.Explicit, other.Explicit)
	alignExplicitWithISRC(&merged, canonical, other)
	carryFields(&merged, canonical, other)
	carryCodes(&merged, canonical, other)
	return merged
}

func carryCodes(merged *core.SearchResult, canonical, other core.SearchResult) {
	if !hasConflictingISRCs(canonical, other) {
		merged.CarryCodes(canonical, other)
		return
	}
	source := canonical
	if music.CanonicalISRC(merged.ISRC) == music.CanonicalISRC(other.ISRC) {
		source = other
	}
	merged.CarryCodes(source)
}

func mergedCredit(canonical, other core.SearchResult) string {
	if onlyFromSoundCloud(canonical) && !onlyFromSoundCloud(other) && other.Subtitle != "" {
		return other.Subtitle
	}
	return canonical.Subtitle
}

func onlyFromSoundCloud(r core.SearchResult) bool {
	provs := providersOf(r)
	return len(provs) == 1 && provs[core.ProviderSoundCloud]
}

func orderByCompleteness(canonical, other core.SearchResult) (core.SearchResult, core.SearchResult) {
	if completenessOf(other) > completenessOf(canonical) {
		return other, canonical
	}
	return canonical, other
}

func carryIdentity(merged *core.SearchResult, canonical, other core.SearchResult) {
	merged.ISRC = core.FirstNonEmpty(canonical.ISRC, other.ISRC)
	if !hasConflictingISRCs(canonical, other) {
		return
	}
	merged.ISRC = canonical.ISRC
	if proven, ok := provenIdentity(canonical, other); ok {
		merged.ISRC = proven.ISRC
	}
}

func mergedExplicit(a, b *bool) *bool {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	return core.BoolPtr(*a || *b)
}

func alignExplicitWithISRC(merged *core.SearchResult, canonical, other core.SearchResult) {
	if !hasConflictingISRCs(canonical, other) {
		return
	}
	source := canonical
	if music.CanonicalISRC(merged.ISRC) == music.CanonicalISRC(other.ISRC) {
		source = other
	}
	merged.Explicit = source.Explicit
}

func firstKnownPosition(a, b core.TrackPosition) core.TrackPosition {
	if a == (core.TrackPosition{}) {
		return b
	}
	return a
}

func carryFields(merged *core.SearchResult, canonical, other core.SearchResult) {
	merged.RecordType = core.FirstNonEmpty(canonical.RecordType, other.RecordType)
	merged.UPC = core.FirstNonEmpty(canonical.UPC, other.UPC)
	merged.ArtworkPath = core.FirstNonEmpty(canonical.ArtworkPath, other.ArtworkPath)
	merged.TrackPosition = firstKnownPosition(canonical.TrackPosition, other.TrackPosition)
	merged.Contributors = canonical.Contributors
	if len(merged.Contributors) == 0 {
		merged.Contributors = other.Contributors
	}
	merged.Year = core.FirstNonZero(canonical.Year, other.Year)
	merged.ReleaseDate = core.FirstNonEmpty(canonical.ReleaseDate, other.ReleaseDate)
	merged.TrackCount = core.FirstNonZero(canonical.TrackCount, other.TrackCount)
	merged.ProviderRank = max(canonical.ProviderRank, other.ProviderRank)
	merged.FanCount = max(canonical.FanCount, other.FanCount)
	merged.Album = core.FirstNonEmpty(canonical.Album, other.Album)
	merged.Duration = canonical.Duration
	if !merged.Duration.Known() {
		merged.Duration = other.Duration
	}
	merged.DeezerAlbumID = core.FirstNonEmpty(canonical.DeezerAlbumID, other.DeezerAlbumID)
}

func effectiveTier(canonical, other core.SearchResult, matchTier core.EntityResolutionTier) core.EntityResolutionTier {
	prev := canonical.ResolutionTier
	if !prev.Stamped {
		prev = other.ResolutionTier
	}
	return max(prev.Tier, matchTier)
}

func confidenceFor(tier core.EntityResolutionTier, sourceCount int) core.Confidence {
	switch tier {
	case core.EntityResolutionISRC, core.EntityResolutionUPC:
		return core.ConfidenceHigh
	case core.EntityResolutionNone, core.EntityResolutionMBID, core.EntityResolutionBridge:
	}
	if sourceCount > 1 {
		return core.ConfidenceMedium
	}
	return core.ConfidenceLow
}

func provenIdentity(a, b core.SearchResult) (proven core.SearchResult, ok bool) {
	aProven := a.ResolutionTier.Stamped && a.ResolutionTier.Tier != core.EntityResolutionNone
	bProven := b.ResolutionTier.Stamped && b.ResolutionTier.Tier != core.EntityResolutionNone
	switch {
	case aProven && !bProven:
		return a, true
	case bProven && !aProven:
		return b, true
	default:
		return core.SearchResult{}, false
	}
}

func completenessOf(r core.SearchResult) int {
	n := 0
	if r.ImageURL != "" {
		n++
	}
	if r.ISRC != "" {
		n++
	}
	if r.UPC != "" {
		n++
	}
	if r.Duration.Known() {
		n++
	}
	if r.Album != "" {
		n++
	}
	return n
}

func providersOf(r core.SearchResult) map[core.Provider]bool {
	m := make(map[core.Provider]bool, len(r.Sources))
	for _, s := range r.Sources {
		m[s.Provider] = true
	}
	return m
}

func mergedArtwork(canonical, other core.SearchResult, tier core.EntityResolutionTier) (url string, source core.Provider) {
	if tier == core.EntityResolutionNone {
		switch {
		case canonical.HasArtworkIdentity() && !other.HasArtworkIdentity():
			return canonical.ImageURL, canonical.ArtworkSource
		case other.HasArtworkIdentity() && !canonical.HasArtworkIdentity():
			return other.ImageURL, other.ArtworkSource
		}
	}
	if other.ArtworkConfidenceRank() > canonical.ArtworkConfidenceRank() {
		return other.ImageURL, other.ArtworkSource
	}
	return core.FirstNonEmptyArtwork(canonical, other)
}
