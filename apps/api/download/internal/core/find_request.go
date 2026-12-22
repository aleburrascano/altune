package core

import "altune/api/shared/music"

type FindRequest struct {
	Title    string
	Artist   string
	Album    string
	ISRC     ISRC
	Duration music.TrackLength
	Identity ResolvedRecording

	CatalogSources  []CatalogSource
	CatalogExplicit *bool

	KnownSourceURL string

	Tier SourceTier
}

type SearchPass int

const (
	PassAllTiers SearchPass = iota
	PassFallbackSkipped
	PassFallbackOnly
)

type SourceTier int

const (
	TierFirstThenFallback SourceTier = iota
	TierFallbackOnly
)

func PrefersExplicit(catalogExplicit *bool) bool {
	return catalogExplicit == nil || *catalogExplicit
}
