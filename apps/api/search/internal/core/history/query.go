package history

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/shared/music"
	"fmt"
)

const RingSize = 100

type Query struct {
	raw  string
	norm string
}

func NewQuery(text string) (Query, error) {
	q, err := find.NewQuery(text)
	if err != nil {
		return Query{}, fmt.Errorf("%w", err)
	}
	return Query{raw: q.Text(), norm: music.NormalizeForMatch(core.SearchText(q.Text()))}, nil
}

func (q Query) Raw() string { return q.raw }

func (q Query) Norm() string { return q.norm }
