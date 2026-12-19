package musicbrainz

import (
	"altune/api/search/internal/core"
	"regexp"
	"strings"
)

var mbFeatJoinRe = regexp.MustCompile(`(?i)\b(?:feat|ft|featuring|with)\b`)

func extractMBFeatured(credits []mbArtistRef) []core.FeaturedArtist {
	out := make([]core.FeaturedArtist, 0, len(credits))
	featured := false
	for _, c := range credits {
		if fa, ok := mbCreditToFeatured(c); featured && ok {
			out = append(out, fa)
		}
		if mbFeatJoinRe.MatchString(c.JoinPhrase) {
			featured = true
		}
	}
	return out
}

func mbCreditToFeatured(c mbArtistRef) (core.FeaturedArtist, bool) {
	name := strings.TrimSpace(c.Name)
	fa := core.FeaturedArtist{Role: core.RoleFeatured}
	if c.Artist != nil {
		fa.MBID = core.MusicBrainzID(c.Artist.ID)
	}
	if name == "" && c.Artist != nil {
		name = strings.TrimSpace(c.Artist.Name)
	}
	fa.Name = name
	return fa, name != ""
}
