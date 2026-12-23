package find

import (
	"altune/api/search/internal/core"
	"fmt"
	"strings"
	"unicode/utf8"
)

type Query struct {
	text  string
	words []string
}

func NewQuery(text string) (Query, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Query{}, ErrEmptyQuery
	}
	if utf8.RuneCountInString(text) > core.MaxSearchQueryRunes {
		return Query{}, fmt.Errorf("%w: at most %d characters", ErrQueryTooLong, core.MaxSearchQueryRunes)
	}
	if len(strings.Fields(text)) > core.MaxSearchQueryTokens {
		return Query{}, fmt.Errorf("%w: at most %d words", ErrQueryTooLong, core.MaxSearchQueryTokens)
	}
	words := strings.Fields(fold(text))
	if len(words) == 0 {
		return Query{}, ErrEmptyQuery
	}
	return Query{text: text, words: words}, nil
}

func (q Query) Text() string { return q.text }
