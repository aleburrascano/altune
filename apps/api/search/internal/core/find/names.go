package find

import (
	"altune/api/shared/music"
	"regexp"
)

var (
	releaseSuffix   = regexp.MustCompile(`(?i)\s-\s(single|ep)$`)
	creditBracket   = regexp.MustCompile(`(?i)[\(\[]\s*(feat\.?|ft\.?|featuring|with|explicit|clean|edited|prod)(\s[^\)\]]*)?[\)\]]`)
	trailingCredit  = regexp.MustCompile(`(?i)\s(feat\.|ft\.|featuring)\s.*$`)
	remasterBracket = regexp.MustCompile(`(?i)[\(\[][^\)\]]*remaster[^\)\]]*[\)\]]|\s-\s[^-]*remaster.*$`)
	deluxeWording   = regexp.MustCompile(`\bdeluxe( edition| version| album)?\b`)
)

func fold(text string) string {
	return music.NormalizeWords(music.Transliterate(text))
}

func plain(title string) string {
	stripped := releaseSuffix.ReplaceAllString(title, "")
	stripped = creditBracket.ReplaceAllString(stripped, "")
	stripped = trailingCredit.ReplaceAllString(stripped, "")
	stripped = remasterBracket.ReplaceAllString(stripped, "")
	if folded := deluxeWording.ReplaceAllString(fold(stripped), "deluxe"); folded != "" {
		return folded
	}
	return fold(title)
}

func lead(artists []string) string {
	if len(artists) == 0 {
		return ""
	}
	return fold(artists[0])
}
