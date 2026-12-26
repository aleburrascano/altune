package core

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type SearchQuery struct {
	Raw   string
	Kinds ResultKindSet
	Limit int
}

const MaxSearchQueryRunes = 200

const MaxSearchQueryTokens = 32

func NewSearchQuery(raw string, kinds ResultKindSet, limit int) (*SearchQuery, error) {
	if raw == "" {
		return nil, fmt.Errorf("raw query cannot be empty")
	}
	if utf8.RuneCountInString(raw) > MaxSearchQueryRunes {
		return nil, fmt.Errorf("raw query must be at most %d characters", MaxSearchQueryRunes)
	}
	if len(strings.Fields(raw)) > MaxSearchQueryTokens {
		return nil, fmt.Errorf("raw query must be at most %d words", MaxSearchQueryTokens)
	}
	if len(kinds) == 0 {
		return nil, fmt.Errorf("kinds cannot be empty")
	}
	if limit < 1 || limit > 50 {
		return nil, fmt.Errorf("limit must be between 1 and 50")
	}
	return &SearchQuery{
		Raw:   raw,
		Kinds: kinds,
		Limit: limit,
	}, nil
}

type ResultKindSet map[ResultKind]bool

func AllKinds() ResultKindSet {
	return ResultKindSet{
		ResultKindTrack:  true,
		ResultKindAlbum:  true,
		ResultKindArtist: true,
	}
}
