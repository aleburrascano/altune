package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"context"
	"fmt"
	"strings"
)

type DeezerEnrichmentService struct {
	enricher ports.DeezerEnricher
	cache    ports.DeezerEnrichmentCache
}

func NewDeezerEnrichmentService(
	enricher ports.DeezerEnricher,
	cache ports.DeezerEnrichmentCache,
) (*DeezerEnrichmentService, error) {
	for name, missing := range map[string]bool{
		"deezer enricher": enricher == nil,
		"deezer cache":    cache == nil,
	} {
		if missing {
			return nil, fmt.Errorf("%w: %s is nil", core.ErrDetailsCollaboratorRequired, name)
		}
	}
	return &DeezerEnrichmentService{enricher: enricher, cache: cache}, nil
}

func (s *DeezerEnrichmentService) Execute(
	ctx context.Context,
	kind core.ResultKind,
	title, subtitle string,
) (core.DeezerEnrichment, error) {
	if kind != core.ResultKindTrack && kind != core.ResultKindAlbum {
		return core.EmptyDeezerEnrichment(), nil
	}
	artist := strings.TrimSpace(subtitle)
	entityTitle := strings.TrimSpace(title)
	if entityTitle == "" {
		return core.EmptyDeezerEnrichment(), nil
	}

	return CachedLookup(ctx, s.cache, kindNameKey(kind, artist, entityTitle), core.EmptyDeezerEnrichment(),
		func(ctx context.Context) (core.DeezerEnrichment, bool, error) {
			id, err := s.enricher.ResolveID(ctx, kind, artist, entityTitle)
			if err != nil {
				return core.EmptyDeezerEnrichment(), false, fmt.Errorf("resolve the deezer id of %s %q by %q: %w", kind, entityTitle, artist, err)
			}
			if id == "" {
				return core.EmptyDeezerEnrichment(), false, nil
			}

			v, err := s.enricher.Lookup(ctx, kind, id)
			if err != nil {
				return core.EmptyDeezerEnrichment(), false, fmt.Errorf("look up deezer %s %q by %q: %w", kind, entityTitle, artist, err)
			}
			if v.IsZero() {
				return core.EmptyDeezerEnrichment(), false, nil
			}
			return v, true, nil
		})
}
