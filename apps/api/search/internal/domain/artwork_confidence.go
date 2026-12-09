package domain

const (
	ArtworkRankNone = iota
	ArtworkRankProvider
	ArtworkRankIdentity
)

func FirstNonEmptyArtwork(a, b SearchResult) (url string, source Provider) {
	if a.ImageURL != "" {
		return a.ImageURL, a.ArtworkSource
	}
	return b.ImageURL, b.ArtworkSource
}
