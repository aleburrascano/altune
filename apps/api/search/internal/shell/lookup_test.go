package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/shell"
	"altune/api/search/searchtest"
	"altune/api/shared/background"
	"errors"
	"slices"
	"testing"
)

func TestService_Warm_RecordsEachArtistOnce(t *testing.T) {
	store := &memory.UnreleasedStore{}
	var jobs background.Tracker
	svc := searchtest.MustUnreleased(shell.NewUnreleasedService(shell.NoGenius{}, &memory.ArtistCatalogTitles{}, shell.UnreleasedConfig{}, searchtest.UnreleasedWiring(t, shell.NoUnreleasedCache{}, searchtest.UnreleasedStored(store), searchtest.UnreleasedLifecycle(t.Context(), &jobs))))

	svc.Warm(t.Context(), []shell.ArtistToRefresh{
		{Provider: core.ProviderDeezer, ExternalID: "27", Name: "Drake"},
		{Provider: core.ProviderDeezer, ExternalID: "27", Name: "Drake"},
		{Provider: core.ProviderDeezer, ExternalID: "5", Name: "  "},
		{Provider: core.ProviderDeezer, ExternalID: "9", Name: "Yeat"},
	})
	jobs.Wait()

	if got := store.Calls(); !slices.Equal(got, []string{"record", "record"}) {
		t.Errorf("store calls = %v, want one record for Drake and one for Yeat", got)
	}
}

func TestService_Warm_StoreErrorIsOnlyLogged(t *testing.T) {
	store := &memory.UnreleasedStore{RecordErr: errors.New("db down")}
	var jobs background.Tracker
	svc := searchtest.MustUnreleased(shell.NewUnreleasedService(shell.NoGenius{}, &memory.ArtistCatalogTitles{}, shell.UnreleasedConfig{}, searchtest.UnreleasedWiring(t, shell.NoUnreleasedCache{}, searchtest.UnreleasedStored(store), searchtest.UnreleasedLifecycle(t.Context(), &jobs))))

	svc.Warm(t.Context(), []shell.ArtistToRefresh{{Provider: core.ProviderDeezer, ExternalID: "27", Name: "Drake"}})
	jobs.Wait()

	if got := store.Calls(); len(got) != 1 {
		t.Errorf("store calls = %v, want the one attempted record", got)
	}
}
