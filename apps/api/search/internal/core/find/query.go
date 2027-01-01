package find

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const MaxSearchQueryRunes = 200

const MaxSearchQueryTokens = 32

type Query struct {
	text  string
	words []string
}

func NewQuery(text string) (Query, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Query{}, ErrEmptyQuery
	}
	if utf8.RuneCountInString(text) > MaxSearchQueryRunes {
		return Query{}, fmt.Errorf("%w: at most %d characters", ErrQueryTooLong, MaxSearchQueryRunes)
	}
	if len(strings.Fields(text)) > MaxSearchQueryTokens {
		return Query{}, fmt.Errorf("%w: at most %d words", ErrQueryTooLong, MaxSearchQueryTokens)
	}
	words := strings.Fields(fold(text))
	if len(words) == 0 {
		return Query{}, ErrEmptyQuery
	}
	return Query{text: text, words: words}, nil
}

func (q Query) Text() string { return q.text }
