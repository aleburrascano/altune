package service

import (
	"altune/api/search/internal/domain"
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
			return nil, fmt.Errorf("%w: %s is nil", domain.ErrDetailsCollaboratorRequired, name)
		}
	}
	return &DeezerEnrichmentService{enricher: enricher, cache: cache}, nil
}

func (s *DeezerEnrichmentService) Execute(
	ctx context.Context,
	kind domain.ResultKind,
	title, subtitle string,
) (domain.DeezerEnrichment, error) {
	if kind != domain.ResultKindTrack && kind != domain.ResultKindAlbum {
		return domain.EmptyDeezerEnrichment(), nil
	}
	artist := strings.TrimSpace(subtitle)
	entityTitle := strings.TrimSpace(title)
	if entityTitle == "" {
		return domain.EmptyDeezerEnrichment(), nil
	}

	return CachedLookup(ctx, s.cache, kindNameKey(kind, artist, entityTitle), domain.EmptyDeezerEnrichment(),
		func(ctx context.Context) (domain.DeezerEnrichment, bool, error) {
			id, err := s.enricher.ResolveID(ctx, kind, artist, entityTitle)
			if err != nil {
				return domain.EmptyDeezerEnrichment(), false, fmt.Errorf("resolve the deezer id of %s %q by %q: %w", kind, entityTitle, artist, err)
			}
			if id == "" {
				return domain.EmptyDeezerEnrichment(), false, nil
			}

			v, err := s.enricher.Lookup(ctx, kind, id)
			if err != nil {
				return domain.EmptyDeezerEnrichment(), false, fmt.Errorf("look up deezer %s %q by %q: %w", kind, entityTitle, artist, err)
			}
			if v.IsZero() {
				return domain.EmptyDeezerEnrichment(), false, nil
			}
			return v, true, nil
		})
}
