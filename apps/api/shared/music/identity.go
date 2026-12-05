package music

import (
	"regexp"
	"strings"
)

var (
	bracketGroupRe  = regexp.MustCompile(`\s*[\(\[\{][^\)\]\}]*[\)\]\}]`)
	dashSeparatorRe = regexp.MustCompile(`\s+[-\x{2013}\x{2014}]\s+`)
)

func TrackIdentityKey(title, artist string) string {
	return titleKey(title) + "|" + NormalizeForMatch(artist)
}

func titleKey(title string) string {
	withoutBrackets := bracketGroupRe.ReplaceAllStringFunc(title, keepUnlessDecoration)
	parts := dashSeparatorRe.Split(withoutBrackets, -1)
	kept := parts[:1]
	for _, suffix := range parts[1:] {
		if !isDecoration(suffix) {
			kept = append(kept, suffix)
		}
	}
	return NormalizeForIdentity(strings.Join(kept, " "))
}

func keepUnlessDecoration(segment string) string {
	if isDecoration(segment) {
		return ""
	}
	return segment
}

func isDecoration(segment string) bool {
	words := NormalizeForIdentity(strings.Trim(segment, " ()[]{}-–—"))
	return isEditionLabel(words) || isReleaseMarker(words)
}
