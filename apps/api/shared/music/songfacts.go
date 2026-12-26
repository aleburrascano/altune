package music

import (
	"fmt"
	"regexp"
	"strings"
)

var isrcFormattingRemover = strings.NewReplacer("-", "", " ", "")

func CanonicalISRC(isrc string) string {
	return strings.ToUpper(isrcFormattingRemover.Replace(strings.TrimSpace(isrc)))
}

const (
	editionKinds = `original|album|single|mono|stereo|deluxe|bonus(?:\s+track)?`
	editionNouns = `version|edition`
)

var editionLabelRe = regexp.MustCompile(fmt.Sprintf(`(?i)^\s*(?:%s)(?:\s+(?:%s))?\s*$`, editionKinds, editionNouns))

var releaseMarkerRe = regexp.MustCompile(`(?i)^\s*(?:(?:\d{4}\s+)?(?:digitally\s+)?remaster(?:ed)?(?:\s+\d{4})?|radio\s+edit|explicit|clean)\s*$`)

func isReleaseMarker(text string) bool {
	return releaseMarkerRe.MatchString(text)
}

func isEditionLabel(text string) bool {
	return editionLabelRe.MatchString(text)
}

var editionWordingRe = regexp.MustCompile(fmt.Sprintf(`(?i)\b(%s)\s+(?:%s)\b`, editionKinds, editionNouns))

func ShortenEditionLabels(text string) string {
	return editionWordingRe.ReplaceAllString(text, "$1")
}
