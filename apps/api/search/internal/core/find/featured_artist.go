package find

import "altune/api/search/internal/core"

type FeaturedArtist struct {
	MBID core.MusicBrainzID
	Name string
	Role string
}
