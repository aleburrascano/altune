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

func (p SearchPass) Tier() SourceTier {
	if p == PassFallbackOnly {
		return TierFallbackOnly
	}
	return TierFirstThenFallback
}

func (p SearchPass) AfterSearch(fallbackSkipped bool) SearchPass {
	switch {
	case p == PassFallbackOnly:
		return PassFallbackOnly
	case fallbackSkipped:
		return PassFallbackSkipped
	default:
		return PassAllTiers
	}
}

func PreferredISRC(own ISRC, resolved ResolvedRecording) ISRC {
	if own != "" {
		return own
	}
	return resolved.ISRC
}

type SourceTier int

const (
	TierFirstThenFallback SourceTier = iota
	TierFallbackOnly
)

func PrefersExplicit(catalogExplicit *bool) bool {
	return catalogExplicit == nil || *catalogExplicit
}
