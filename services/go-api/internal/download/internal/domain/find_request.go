package domain

import "altune/go-api/internal/shared/music"

type FindRequest struct {
	Title    string
	Artist   string
	Album    string
	ISRC     string
	Duration music.TrackLength
	Identity ResolvedRecording

	CatalogSources  []CatalogSource
	CatalogExplicit *bool

	KnownSourceURL string

	Tier SourceTier
}

type SourceTier int

const (
	TierFirstThenFallback SourceTier = iota
	TierFallbackOnly
)

func PrefersExplicit(catalogExplicit *bool) bool {
	return catalogExplicit == nil || *catalogExplicit
}
