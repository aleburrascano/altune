package itunes

import (
	"altune/api/search/internal/core"
	"strings"
)

func StripAlbumTypeSuffix(title string) string {
	for _, suffix := range []string{" - Single", " - EP"} {
		if len(title) >= len(suffix) && strings.EqualFold(title[len(title)-len(suffix):], suffix) {
			return strings.TrimSpace(title[:len(title)-len(suffix)])
		}
	}
	return title
}

func iTunesRecordType(collectionName string) core.RecordType {
	lower := strings.ToLower(collectionName)
	switch {
	case strings.Contains(lower, " - single"):
		return core.RecordTypeSingle
	case strings.Contains(lower, " - ep"):
		return core.RecordTypeEP
	default:
		return core.RecordTypeAlbum
	}
}
