package memory

import (
	"altune/api/search/internal/core/find"
	"context"
)

type LiveCatalog struct {
	Items []find.Item
	Err   error
}

func (c *LiveCatalog) Search(ctx context.Context, query find.Query) (find.Answer, error) {
	return find.Answer{}, nil
}
