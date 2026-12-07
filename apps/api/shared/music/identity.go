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

const (
	identityKeySeparator = "|"
	brokenBar            = "¦"
)

func ArtistIdentityKey(name string) string {
	return foldedName(name)
}

func ExactTitleIdentityKey(title string) string {
	return foldedName(title)
}

func AlbumIdentityKey(title, artist string) string {
	return ExactTitleIdentityKey(title) + identityKeySeparator + ArtistIdentityKey(artist)
}

func AlbumKeyMatches(key, album, albumArtist, artist string) bool {
	wantTitle, wantArtist, _ := strings.Cut(key, identityKeySeparator)
	if wantTitle == "" || foldedName(album) != wantTitle {
		return false
	}
	if wantArtist == "" {
		return true
	}
	owner := foldedName(albumArtist)
	if owner == "" {
		owner = foldedName(artist)
	}
	return owner == wantArtist
}

func foldedName(name string) string {
	if folded := normalizeForIdentity(name); folded != "" {
		return folded
	}
	return strings.Join(strings.Fields(strings.ToLower(strings.ReplaceAll(name, identityKeySeparator, brokenBar))), " ")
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
	return normalizeForIdentity(strings.Join(kept, " "))
}

func keepUnlessDecoration(segment string) string {
	if isDecoration(segment) {
		return ""
	}
	return segment
}

func isDecoration(segment string) bool {
	words := normalizeForIdentity(strings.Trim(segment, " ()[]{}-–—"))
	return isEditionLabel(words) || isReleaseMarker(words)
}
