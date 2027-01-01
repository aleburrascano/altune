package history

import (
	"altune/api/shared/music"
	"fmt"
	"strings"
)

const RingSize = 100

type Query struct {
	raw  string
	norm string
}

func NewQuery(text string) (Query, error) {
	q, err := NewSearchQuery(strings.TrimSpace(text), AllKinds(), 1)
	if err != nil {
		return Query{}, fmt.Errorf("%w", err)
	}
	return Query{raw: q.Raw, norm: music.NormalizeForMatch(SearchText(q.Raw))}, nil
}

func (q Query) Raw() string { return q.raw }

func (q Query) Norm() string { return q.norm }
