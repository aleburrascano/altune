package music

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

const isrcLength = 12

var isrcFormattingRemover = strings.NewReplacer("-", "", " ", "")

func CanonicalISRC(isrc string) string {
	return strings.ToUpper(isrcFormattingRemover.Replace(strings.TrimSpace(isrc)))
}

func IsCanonicalISRC(value string) bool {
	if len(value) != isrcLength {
		return false
	}
	for _, r := range value {
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

func PlainNameKey(name string) string {
	var key strings.Builder
	for _, r := range strings.ReplaceAll(strings.ToLower(name), "&", "and") {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			key.WriteRune(r)
		}
	}
	return key.String()
}

var creditSeparatorRe = regexp.MustCompile(`(?i)\s*(?:&|,|;|\s/\s|\s\+\s|\bfeat\.?(?:\s|$)|\bft\.?(?:\s|$)|\bfeaturing\b|\bwith\b|\bx\b|\band\b)\s*`)

func SplitCredit(credit string) []string {
	return creditSeparatorRe.Split(credit, -1)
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
