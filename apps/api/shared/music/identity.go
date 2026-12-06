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

const identityKeySeparator = "|"

func ArtistIdentityKey(name string) string {
	return NormalizeForIdentity(name)
}

func AlbumIdentityKey(title, artist string) string {
	return NormalizeForIdentity(title) + identityKeySeparator + NormalizeForIdentity(artist)
}

func AlbumKeyMatches(key, album, albumArtist, artist string) bool {
	wantTitle, wantArtist, _ := strings.Cut(key, identityKeySeparator)
	if wantTitle == "" || NormalizeForIdentity(album) != wantTitle {
		return false
	}
	if wantArtist == "" {
		return true
	}
	owner := NormalizeForIdentity(albumArtist)
	if owner == "" {
		owner = NormalizeForIdentity(artist)
	}
	return owner == wantArtist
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
