package memory

import (
	"altune/api/library/internal/core"
	"context"
)

type FeaturedResolver struct {
	ByTitle map[string][]core.FeaturedArtist
	Err     error
}

func (f FeaturedResolver) Resolve(_ context.Context, _, title string) ([]core.FeaturedArtist, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	return f.ByTitle[title], nil
}
