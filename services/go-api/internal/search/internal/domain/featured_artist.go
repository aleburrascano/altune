package domain

import (
	"altune/go-api/internal/shared/music"
	"regexp"
	"strconv"
	"strings"
)

type FeaturedArtist struct {
	DeezerID DeezerArtistID
	MBID     MusicBrainzID
	Name     string
	Role     string
}

const RoleFeatured = "featured"

func (f FeaturedArtist) IdentityKey() string {
	if f.MBID != "" {
		return "mb:" + string(f.MBID)
	}
	if f.DeezerID != 0 {
		return "dz:" + strconv.FormatInt(int64(f.DeezerID), 10)
	}
	return "name:" + NormalizeFeaturedName(f.Name)
}

func NormalizeFeaturedName(s string) string {
	return music.FoldName(s)
}

var (
	bracketedRe    = regexp.MustCompile(`[(\[]([^()\[\]]*)[)\]]`)
	dashTailRe     = regexp.MustCompile(`\s[-–—]\s+(.*)$`)
	dashCutRe      = regexp.MustCompile(`\s[-–—]\s.*$`)
	withCreditRe   = regexp.MustCompile(`(?i)^\s*with\s+(.+)$`)
	featuredCredit = music.FeaturedCredit
)

func FeaturedFromText(title, subtitle string) []FeaturedArtist {
	for _, text := range []string{title, subtitle} {
		if out := creditsIn(text); len(out) > 0 {
			return out
		}
	}
	return nil
}

func creditsIn(text string) []FeaturedArtist {
	var segments []string
	for _, m := range bracketedRe.FindAllStringSubmatch(text, -1) {
		segments = append(segments, m[1])
	}
	if m := dashTailRe.FindStringSubmatch(text); m != nil {
		segments = append(segments, m[1])
	}
	for _, seg := range segments {
		if w := withCreditRe.FindStringSubmatch(seg); w != nil {
			return featuredNames(w[1])
		}
	}
	for _, seg := range append(segments, dashCutRe.ReplaceAllString(text, "")) {
		if m := featuredCredit.FindStringSubmatch(seg); m != nil {
			return featuredNames(dashCutRe.ReplaceAllString(m[1], ""))
		}
	}
	return nil
}

func featuredNames(credit string) []FeaturedArtist {
	var out []FeaturedArtist
	for _, name := range music.SplitCredit(credit) {
		if name = strings.TrimSpace(name); name != "" {
			out = append(out, FeaturedArtist{Name: name, Role: RoleFeatured})
		}
	}
	return out
}
