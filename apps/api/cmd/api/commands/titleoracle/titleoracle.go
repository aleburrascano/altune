package titleoracle

import (
	"altune/api/search"
	"altune/api/shared/music"
	"regexp"
	"strconv"
	"strings"
)

var creditSplit = regexp.MustCompile(`(?i)\s*(?:,|&|;|/|\sfeat\.?\s|\sft\.?\s|\sfeaturing\s|\swith\s|\sx\s)\s*`)

func Key(r search.SearchResult) string {
	title := music.NormalizeWords(r.Title)
	if title == "" {
		return ""
	}
	return strconv.Itoa(int(r.Kind)) + "|" + title + "|" + music.NormalizeForMatch(leadCredit(r.Subtitle))
}

func leadCredit(subtitle string) string {
	lead, _, _ := strings.Cut(creditSplit.ReplaceAllString(subtitle, "\x00"), "\x00")
	return lead
}
