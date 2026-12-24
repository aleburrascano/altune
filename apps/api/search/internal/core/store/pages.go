package store

import (
	"strings"
	"unicode"
)

type GeniusPage string

func (p GeniusPage) Valid() bool {
	return p != "" && !strings.ContainsFunc(string(p), func(r rune) bool { return r == '/' || unicode.IsSpace(r) })
}

type WikidataID string

func (w WikidataID) Valid() bool {
	digits, ok := strings.CutPrefix(string(w), "Q")
	if !ok || digits == "" || digits[0] == '0' {
		return false
	}
	return !strings.ContainsFunc(digits, func(r rune) bool { return r < '0' || r > '9' })
}
