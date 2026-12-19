package shell

import (
	"altune/api/search/internal/core"
	"context"
)

type NoMBFeatured struct{}

func (NoMBFeatured) SearchStructured(context.Context, string, string, map[core.ResultKind]bool) ([]core.SearchResult, error) {
	return nil, errFeaturedSourceAbsent
}

type NoDeezerFeatured struct{}

func (NoDeezerFeatured) ResolveID(context.Context, core.ResultKind, string, string) (string, error) {
	return "", errFeaturedSourceAbsent
}

func (NoDeezerFeatured) LookupTrackFeatured(context.Context, string) ([]core.FeaturedArtist, error) {
	return nil, errFeaturedSourceAbsent
}
