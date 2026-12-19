package core

type PreviewTarget struct {
	ISRC    ISRC
	Sources []CatalogSource
}

type PreviewComparison struct {
	Matched        bool
	BitErrorRate   float64
	OverlapSeconds float64
	Unavailable    string
}
