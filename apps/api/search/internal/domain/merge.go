package domain

import (
	"altune/api/shared/music"
)

type ReleaseGroup struct {
	Releases   []SearchResult
	IDVerified bool
}

type MergedRelease struct {
	Result      SearchResult
	Providers   map[Provider]bool
	HasStrongID bool
	IDVerified  bool
}

func MergeReleases(groups []ReleaseGroup, model Matcher) []MergedRelease {
	rm := releaseMerger{
		near:    NewCandidates(),
		model:   model,
		coverOf: make(map[*MergedRelease]SearchResult),
	}
	for _, group := range groups {
		for _, variant := range group.Releases {
			rm.add(group.IDVerified, variant)
		}
	}

	out := make([]MergedRelease, 0, len(rm.order))
	for _, m := range rm.order {
		out = append(out, *m)
	}
	return out
}

type releaseMerger struct {
	near     *Candidates
	model    Matcher
	profiles []ItemProfile
	coverOf  map[*MergedRelease]SearchResult
	order    []*MergedRelease
}

func (rm *releaseMerger) add(idVerified bool, variant SearchResult) {
	if music.NormalizeForMatch(variant.Title) == "" {
		return
	}
	m := rm.place(variant)
	for _, s := range variant.Sources {
		m.Providers[s.Provider] = true
	}
	m.HasStrongID = m.HasStrongID || hasStrongID(variant)
	m.IDVerified = m.IDVerified || idVerified
}

func (rm *releaseMerger) place(variant SearchResult) *MergedRelease {
	profile := ProfileOf(variant)
	for _, i := range rm.near.Near(profile) {
		if _, same := SameItem(rm.profiles[i], profile, rm.model); !same {
			continue
		}
		m := rm.order[i]
		rm.coverOf[m] = absorbVariant(m, rm.coverOf[m], variant)
		rm.profiles[i] = ProfileOf(m.Result)
		rm.near.Add(i, rm.profiles[i])
		return m
	}
	m := &MergedRelease{Result: variant, Providers: map[Provider]bool{}}
	rm.near.Add(len(rm.order), profile)
	rm.profiles = append(rm.profiles, profile)
	rm.order = append(rm.order, m)
	rm.coverOf[m] = variant
	return m
}

func absorbVariant(m *MergedRelease, cover, variant SearchResult) SearchResult {
	m.Result = bestOfRelease(m.Result, variant)
	cover = coverSupplier(cover, variant)
	m.Result.ImageURL, m.Result.ArtworkSource = cover.ImageURL, cover.ArtworkSource
	return cover
}

func bestOfRelease(a, b SearchResult) SearchResult {
	a.Subtitle = FirstNonEmpty(a.Subtitle, b.Subtitle)
	a.ReleaseDate = bestReleaseDate(a.ReleaseDate, b.ReleaseDate)
	a.Year = yearOfDate(a.ReleaseDate, FirstNonZero(a.Year, b.Year))
	a.TrackCount = maxInt(a.TrackCount, b.TrackCount)
	if !a.Duration.Known() {
		a.Duration = b.Duration
	}
	a.Album = FirstNonEmpty(a.Album, b.Album)
	a.ISRC = FirstNonEmpty(a.ISRC, b.ISRC)
	a.UPC = FirstNonEmpty(a.UPC, b.UPC)
	a.CarryCodes(a, b)
	a.RecordingMBID = FirstNonEmpty(a.RecordingMBID, b.RecordingMBID)
	a.ReleaseMBID = FirstNonEmpty(a.ReleaseMBID, b.ReleaseMBID)
	a.ReleaseGroupMBID = FirstNonEmpty(a.ReleaseGroupMBID, b.ReleaseGroupMBID)
	a.ArtistMBID = FirstNonEmpty(a.ArtistMBID, b.ArtistMBID)
	if a.TrackPosition == (TrackPosition{}) {
		a.TrackPosition = b.TrackPosition
	}
	if len(a.Contributors) == 0 {
		a.Contributors = b.Contributors
	}
	if a.Explicit == nil {
		a.Explicit = b.Explicit
	}
	a.Sources = UnionSources(a.Sources, b.Sources)
	a.RecordType = mergeReleaseRecordType(a.RecordType, b.RecordType)
	if !a.ResolutionTier.Stamped {
		a.ResolutionTier = b.ResolutionTier
	}
	a.Extras = a.Extras.Or(b.Extras)
	return a
}

func yearOfDate(releaseDate string, fallback int) int {
	dated := SearchResult{ReleaseDate: releaseDate}
	NormalizeReleaseYear(&dated)
	return FirstNonZero(dated.Year, fallback)
}

func coverSupplier(current, variant SearchResult) SearchResult {
	if variant.ArtworkConfidenceRank() > current.ArtworkConfidenceRank() || current.ImageURL == "" {
		return variant
	}
	return current
}

func bestReleaseDate(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	if len(b) > len(a) {
		return b
	}
	return a
}

func mergeReleaseRecordType(a, b RecordType) RecordType {
	if rt := mergeRecordType(a, b); rt != "" {
		return rt
	}
	return b
}

func mergeRecordType(a, b RecordType) RecordType {
	if ParseRecordType(string(b)).Rank() > ParseRecordType(string(a)).Rank() {
		return b
	}
	return a
}

func hasStrongID(r SearchResult) bool {
	return r.HasEntityMBID() || r.ISRC != "" || r.UPC != ""
}

func UnionSources(a, b []ProviderLink) []ProviderLink {
	seen := make(map[string]bool, len(a)+len(b))
	out := make([]ProviderLink, 0, len(a)+len(b))
	for _, s := range append(append([]ProviderLink{}, a...), b...) {
		key := SourceKey(s.Provider, s.ExternalID)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, s)
	}
	return out
}

func SourceKey[T ~string](provider Provider, id T) string {
	return provider.String() + ":" + string(id)
}

func FirstNonEmpty[T ~string](a, b T) T {
	if a != "" {
		return a
	}
	return b
}

func FirstNonZero[T int | int64](a, b T) T {
	if a != 0 {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func NormalizeRecordType(m MergedRelease) RecordType {
	if m.Result.TrackCount == 1 {
		return RecordTypeSingle
	}
	switch ParseRecordType(string(m.Result.RecordType)) {
	case RecordTypeSingle:
		return RecordTypeSingle
	case RecordTypeEP:
		return RecordTypeEP
	case RecordTypeUnknown, RecordTypeAlbum, RecordTypeCompilation:
		return RecordTypeAlbum
	}
	return RecordTypeAlbum
}

func KeepRelease(m MergedRelease) bool {
	return m.IDVerified
}

func FilterKept(releases []MergedRelease) []MergedRelease {
	out := make([]MergedRelease, 0, len(releases))
	for _, m := range releases {
		if KeepRelease(m) {
			out = append(out, m)
		}
	}
	return out
}
