package memory_test

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/contracttest"
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"testing"
)

func TestFeaturedResolverFake_Contract(t *testing.T) {
	contracttest.FeaturedResolverContract(t, func(_ *testing.T, feats []domain.FeaturedArtist, err error) ports.FeaturedArtistResolver {
		return memory.FeaturedResolver{ByTitle: map[string][]domain.FeaturedArtist{"Song": feats}, Err: err}
	})
}
