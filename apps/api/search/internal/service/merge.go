package service

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/music"
	"math"
)

type Entity struct {
	Result   domain.SearchResult
	BestRank map[domain.Provider]int
}

const maxMergeResultsPerProvider = 100

func capPerProvider(perProvider [][]domain.SearchResult) [][]domain.SearchResult {
	capped := make([][]domain.SearchResult, len(perProvider))
	for i, group := range perProvider {
		capped[i] = group[:min(len(group), maxMergeResultsPerProvider)]
	}
	return capped
}

type merged struct {
	entities []Entity
	profiles []domain.ItemProfile
	artists  []string
	near     *domain.Candidates
	model    domain.Matcher
	rules    artistNameRules
}

func Merge(perProvider [][]domain.SearchResult, model domain.Matcher) []Entity {
	perProvider = capPerProvider(perProvider)
	m := &merged{near: domain.NewCandidates(), model: model, rules: artistNameRulesOf(perProvider)}
	for _, group := range perProvider {
		for rank, c := range group {
			m.place(c, rank)
		}
	}
	return m.entities
}

func (m *merged) place(c domain.SearchResult, rank int) {
	providers := providersOf(c)
	profile := domain.ProfileOf(c)
	i, tier, ok := m.target(profile)
	if !ok {
		m.entities = append(m.entities, newEntity(c, providers, rank))
		m.index(len(m.entities)-1, profile)
		return
	}
	m.entities[i].Result = mergeInto(m.entities[i].Result, c, tier)
	m.index(i, domain.ProfileOf(m.entities[i].Result))
	recordBestRank(&m.entities[i], providers, rank)
}

func (m *merged) index(i int, p domain.ItemProfile) {
	for len(m.profiles) <= i {
		m.profiles = append(m.profiles, domain.ItemProfile{})
		m.artists = append(m.artists, "")
	}
	m.profiles[i] = p
	if p.Result().Kind == domain.ResultKindArtist {
		m.artists[i] = domain.MatchName(p.Result().Title)
		return
	}
	m.near.Add(i, p)
}

func (m *merged) target(c domain.ItemProfile) (int, domain.EntityResolutionTier, bool) {
	if c.Result().Kind == domain.ResultKindArtist {
		i, ok := m.artistTarget(c.Result())
		return i, domain.EntityResolutionNone, ok
	}
	for _, i := range m.near.Near(c) {
		if tier, same := domain.SameItem(m.profiles[i], c, m.model); same {
			return i, tier, true
		}
	}
	return 0, domain.EntityResolutionNone, false
}

func (m *merged) artistTarget(c domain.SearchResult) (int, bool) {
	name := domain.MatchName(c.Title)
	if name == "" {
		return 0, false
	}
	best, found := 0, false
	for i := range m.entities {
		e := m.entities[i].Result
		if e.Kind != domain.ResultKindArtist || m.artists[i] != name || m.rules.blockNameJoin(e, c) {
			continue
		}
		if !found || e.FanCount > m.entities[best].Result.FanCount {
			best, found = i, true
		}
	}
	return best, found
}

func newEntity(c domain.SearchResult, providers map[domain.Provider]bool, rank int) Entity {
	ranks := make(map[domain.Provider]int, len(providers))
	for p := range providers {
		ranks[p] = rank
	}
	return Entity{Result: c, BestRank: ranks}
}

type artistNameRules struct {
	lesser map[string]bool
}

func artistNameRulesOf(perProvider [][]domain.SearchResult) artistNameRules {
	return artistNameRules{lesser: lesserSameNameArtists(perProvider)}
}

func (n artistNameRules) blockNameJoin(e, c domain.SearchResult) bool {
	return n.lesser[artistSourceKey(c)] || n.lesser[artistSourceKey(e)]
}

func lesserSameNameArtists(perProvider [][]domain.SearchResult) map[string]bool {
	lesser := make(map[string]bool)
	for _, group := range perProvider {
		lead := make(map[string]domain.SearchResult)
		for _, r := range group {
			if r.Kind != domain.ResultKindArtist || len(r.Sources) == 0 {
				continue
			}
			name := domain.MatchName(r.Title)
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

func artistSourceKey(r domain.SearchResult) string {
	if len(r.Sources) == 0 {
		return ""
	}
	return domain.SourceKey(r.Sources[0].Provider, r.Sources[0].ExternalID)
}

func recordBestRank(e *Entity, providers map[domain.Provider]bool, rank int) {
	for p := range providers {
		if prev, exists := e.BestRank[p]; !exists || rank < prev {
			e.BestRank[p] = rank
		}
	}
}

func hasConflictingISRCs(a, b domain.SearchResult) bool {
	aISRC, bISRC := music.CanonicalISRC(a.ISRC), music.CanonicalISRC(b.ISRC)
	return aISRC != "" && bISRC != "" && aISRC != bISRC
}

func mergeInto(canonical, other domain.SearchResult, matchTier domain.EntityResolutionTier) domain.SearchResult {
	canonical, other = orderByCompleteness(canonical, other)
	tier := effectiveTier(canonical, other, matchTier)
	sources := domain.UnionSources(canonical.Sources, other.Sources)
	imageURL, imageSource := mergedArtwork(canonical, other, tier)
	merged := domain.SearchResult{
		Kind:           canonical.Kind,
		Title:          canonical.Title,
		Subtitle:       mergedCredit(canonical, other),
		ImageURL:       imageURL,
		ArtworkSource:  imageSource,
		Confidence:     confidenceFor(tier, len(sources)),
		Sources:        sources,
		Popularity:     math.Max(canonical.Popularity, other.Popularity),
		Extras:         canonical.Extras.Or(other.Extras),
		ResolutionTier: domain.StampResolutionTier(tier),
	}
	carryIdentity(&merged, canonical, other)
	merged.Explicit = mergedExplicit(canonical.Explicit, other.Explicit)
	alignExplicitWithISRC(&merged, canonical, other)
	carryFields(&merged, canonical, other)
	carryCodes(&merged, canonical, other)
	return merged
}

func carryCodes(merged *domain.SearchResult, canonical, other domain.SearchResult) {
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

func mergedCredit(canonical, other domain.SearchResult) string {
	if onlyFromSoundCloud(canonical) && !onlyFromSoundCloud(other) && other.Subtitle != "" {
		return other.Subtitle
	}
	return canonical.Subtitle
}

func onlyFromSoundCloud(r domain.SearchResult) bool {
	provs := providersOf(r)
	return len(provs) == 1 && provs[domain.ProviderSoundCloud]
}

func orderByCompleteness(canonical, other domain.SearchResult) (domain.SearchResult, domain.SearchResult) {
	if completenessOf(other) > completenessOf(canonical) {
		return other, canonical
	}
	return canonical, other
}

func carryIdentity(merged *domain.SearchResult, canonical, other domain.SearchResult) {
	merged.ISRC = domain.FirstNonEmpty(canonical.ISRC, other.ISRC)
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
	return domain.BoolPtr(*a || *b)
}

func alignExplicitWithISRC(merged *domain.SearchResult, canonical, other domain.SearchResult) {
	if !hasConflictingISRCs(canonical, other) {
		return
	}
	source := canonical
	if music.CanonicalISRC(merged.ISRC) == music.CanonicalISRC(other.ISRC) {
		source = other
	}
	merged.Explicit = source.Explicit
}

func firstKnownPosition(a, b domain.TrackPosition) domain.TrackPosition {
	if a == (domain.TrackPosition{}) {
		return b
	}
	return a
}

func carryFields(merged *domain.SearchResult, canonical, other domain.SearchResult) {
	merged.RecordType = domain.FirstNonEmpty(canonical.RecordType, other.RecordType)
	merged.UPC = domain.FirstNonEmpty(canonical.UPC, other.UPC)
	merged.ArtworkPath = domain.FirstNonEmpty(canonical.ArtworkPath, other.ArtworkPath)
	merged.TrackPosition = firstKnownPosition(canonical.TrackPosition, other.TrackPosition)
	merged.Contributors = canonical.Contributors
	if len(merged.Contributors) == 0 {
		merged.Contributors = other.Contributors
	}
	merged.Year = domain.FirstNonZero(canonical.Year, other.Year)
	merged.ReleaseDate = domain.FirstNonEmpty(canonical.ReleaseDate, other.ReleaseDate)
	merged.TrackCount = domain.FirstNonZero(canonical.TrackCount, other.TrackCount)
	merged.ProviderRank = max(canonical.ProviderRank, other.ProviderRank)
	merged.FanCount = max(canonical.FanCount, other.FanCount)
	merged.Album = domain.FirstNonEmpty(canonical.Album, other.Album)
	merged.Duration = canonical.Duration
	if !merged.Duration.Known() {
		merged.Duration = other.Duration
	}
	merged.DeezerAlbumID = domain.FirstNonEmpty(canonical.DeezerAlbumID, other.DeezerAlbumID)
}

func effectiveTier(canonical, other domain.SearchResult, matchTier domain.EntityResolutionTier) domain.EntityResolutionTier {
	prev := canonical.ResolutionTier
	if !prev.Stamped {
		prev = other.ResolutionTier
	}
	return max(prev.Tier, matchTier)
}

func confidenceFor(tier domain.EntityResolutionTier, sourceCount int) domain.Confidence {
	switch tier {
	case domain.EntityResolutionISRC, domain.EntityResolutionUPC:
		return domain.ConfidenceHigh
	case domain.EntityResolutionNone, domain.EntityResolutionMBID, domain.EntityResolutionBridge:
	}
	if sourceCount > 1 {
		return domain.ConfidenceMedium
	}
	return domain.ConfidenceLow
}

func provenIdentity(a, b domain.SearchResult) (proven domain.SearchResult, ok bool) {
	aProven := a.ResolutionTier.Stamped && a.ResolutionTier.Tier != domain.EntityResolutionNone
	bProven := b.ResolutionTier.Stamped && b.ResolutionTier.Tier != domain.EntityResolutionNone
	switch {
	case aProven && !bProven:
		return a, true
	case bProven && !aProven:
		return b, true
	default:
		return domain.SearchResult{}, false
	}
}

func completenessOf(r domain.SearchResult) int {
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

func providersOf(r domain.SearchResult) map[domain.Provider]bool {
	m := make(map[domain.Provider]bool, len(r.Sources))
	for _, s := range r.Sources {
		m[s.Provider] = true
	}
	return m
}

func mergedArtwork(canonical, other domain.SearchResult, tier domain.EntityResolutionTier) (url string, source domain.Provider) {
	if tier == domain.EntityResolutionNone {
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
	return domain.FirstNonEmptyArtwork(canonical, other)
}
