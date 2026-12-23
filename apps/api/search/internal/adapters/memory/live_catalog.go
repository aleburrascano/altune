package memory

import (
	"altune/api/search/internal/core/find"
	"context"
	"fmt"
	"slices"
)

type LiveCatalog struct {
	Items []find.Item
	Err   error
}

func (c *LiveCatalog) Search(ctx context.Context, query find.Query) (find.Answer, error) {
	if err := ctx.Err(); err != nil {
		return find.Answer{}, fmt.Errorf("memory live catalog: %w", err)
	}
	if c.Err != nil {
		return find.Answer{}, c.Err
	}
	return find.Answer{Query: query, Items: slices.Clone(c.Items)}, nil
}
