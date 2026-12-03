package musicbrainz

import (
	"altune/go-api/internal/search/internal/domain"
	"regexp"
	"strings"
)

var mbFeatJoinRe = regexp.MustCompile(`(?i)\b(?:feat|ft|featuring|with)\b`)

func extractMBFeatured(credits []mbArtistRef) []domain.FeaturedArtist {
	out := make([]domain.FeaturedArtist, 0, len(credits))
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

func mbCreditToFeatured(c mbArtistRef) (domain.FeaturedArtist, bool) {
	name := strings.TrimSpace(c.Name)
	fa := domain.FeaturedArtist{Role: domain.RoleFeatured}
	if c.Artist != nil {
		fa.MBID = domain.MusicBrainzID(c.Artist.ID)
	}
	if name == "" && c.Artist != nil {
		name = strings.TrimSpace(c.Artist.Name)
	}
	fa.Name = name
	return fa, name != ""
}
