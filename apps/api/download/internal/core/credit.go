package core

import (
	"altune/api/shared/music"
	"strings"
)

func CreditKey(name string) string {
	return music.NormalizeWords(strings.ReplaceAll(name, "$", "s"))
}

func CompactCreditKey(name string) string {
	return strings.ReplaceAll(CreditKey(name), " ", "")
}

func Credits(credited []string, artist string) bool {
	want := CreditKey(artist)
	if want == "" {
		return false
	}
	for _, name := range credited {
		if CreditKey(name) == want {
			return true
		}
	}
	return false
}
