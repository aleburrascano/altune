package history

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"fmt"
	"strings"
	"unicode/utf8"
)

type SearchQuery struct {
	Raw   string
	Kinds ResultKindSet
	Limit int
}

func NewSearchQuery(raw string, kinds ResultKindSet, limit int) (*SearchQuery, error) {
	if raw == "" {
		return nil, fmt.Errorf("raw query cannot be empty")
	}
	if utf8.RuneCountInString(raw) > find.MaxSearchQueryRunes {
		return nil, fmt.Errorf("raw query must be at most %d characters", find.MaxSearchQueryRunes)
	}
	if len(strings.Fields(raw)) > find.MaxSearchQueryTokens {
		return nil, fmt.Errorf("raw query must be at most %d words", find.MaxSearchQueryTokens)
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

type ResultKindSet map[core.ResultKind]bool

func AllKinds() ResultKindSet {
	return ResultKindSet{
		core.ResultKindTrack:  true,
		core.ResultKindAlbum:  true,
		core.ResultKindArtist: true,
	}
}
