package libraryfromsearch_test

import (
	"altune/api/library/librarytest"
	"testing"
)

func TestFeaturedArtistCredits_ResolverContractOverDiscovery(t *testing.T) {
	librarytest.FeaturedResolverContract(t, resolverOverCatalogCredits)
}
