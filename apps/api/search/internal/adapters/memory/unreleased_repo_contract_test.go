package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"strconv"
	"sync/atomic"
	"testing"
)

type recordedArtists struct {
	*memory.UnreleasedStore
	next atomic.Int64
}

func (r *recordedArtists) NewUnrecordedArtist(*testing.T) ports.UnreleasedArtistKey {
	return ports.UnreleasedArtistKey{Provider: domain.ProviderDeezer, ExternalID: "fake-" + strconv.FormatInt(r.next.Add(1), 10)}
}

func (r *recordedArtists) NewRecordedArtist(t *testing.T) ports.UnreleasedArtistKey {
	key := r.NewUnrecordedArtist(t)
	if err := r.Record(t.Context(), key, "Artist "+key.ExternalID, map[domain.Provider]string{domain.ProviderMusicBrainz: "mb"}); err != nil {
		t.Fatalf("Record: %v", err)
	}
	return key
}

func TestUnreleasedStore_KeepsTheStoreContract(t *testing.T) {
	contracttest.UnreleasedStoreContract(t, func(*testing.T) contracttest.UnreleasedStoreUnderTest {
		return &recordedArtists{UnreleasedStore: &memory.UnreleasedStore{}}
	})
}
