package domain

import (
	"altune/api/shared/music"
	"regexp"
)

var creditSeparatorRe = regexp.MustCompile(`(?i)\s*(?:&|,|\s+x\s+|\b(?:featuring|feat|ft)\b\.?)\s*`)

func MatchName(s string) string {
	if norm := music.NormalizeForMatch(s); norm != "" {
		return norm
	}
	return music.FoldName(s)
}

func CreditNames(credit string) []string {
	var names []string
	for _, part := range creditSeparatorRe.Split(credit, -1) {
		if name := MatchName(part); name != "" {
			names = append(names, name)
		}
	}
	return names
}
