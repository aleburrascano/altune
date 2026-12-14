package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/domain"
	"altune/api/shared/ids"
	"strconv"
	"testing"
)

func newUser(*testing.T) ids.UserId { return ids.NewUserId(ids.Real()) }

type favoritesUnderContract struct{ *memory.FavoritesRepo }

func (favoritesUnderContract) NewUser(t *testing.T) ids.UserId { return newUser(t) }

func (f favoritesUnderContract) SeedFavorites(t *testing.T, user ids.UserId, count int) {
	t.Helper()
	for i := range count {
		key := "seed|" + strconv.Itoa(i)
		if _, err := f.Add(t.Context(), user, domain.Favorite{Kind: domain.ResultKindAlbum, Key: key, Title: key}); err != nil {
			t.Fatalf("seed favorite %d: %v", i, err)
		}
	}
}

func TestFavoritesRepo_KeepsTheRepoContract(t *testing.T) {
	contracttest.FavoritesRepoContract(t, func(*testing.T) contracttest.FavoritesRepoUnderTest {
		return favoritesUnderContract{&memory.FavoritesRepo{}}
	})
}

type historyUnderContract struct{ *memory.HistoryRepo }

func (historyUnderContract) NewUser(t *testing.T) ids.UserId { return newUser(t) }

func TestHistoryRepo_KeepsTheRepoContract(t *testing.T) {
	contracttest.HistoryRepoContract(t, func(*testing.T) contracttest.HistoryRepoUnderTest {
		return historyUnderContract{&memory.HistoryRepo{}}
	})
}

type factsUnderContract struct{ *memory.FactsRepo }

func (f factsUnderContract) RowsOf(_ *testing.T, ref domain.SourceRef) int { return f.Rows(ref) }

func TestFactsRepo_KeepsTheRepoContract(t *testing.T) {
	contracttest.FactsRepoContract(t, func(*testing.T) contracttest.FactsRepoUnderTest {
		return factsUnderContract{&memory.FactsRepo{}}
	})
}

func TestModelRegistry_KeepsTheRegistryContract(t *testing.T) {
	contracttest.ModelRegistryContract(t, func(*testing.T) contracttest.ModelRegistryUnderTest {
		return &memory.ModelRegistry{}
	})
}

type trainingUnderContract struct{ *memory.TrainingStore }

func (trainingUnderContract) NewSearch(*testing.T) domain.SearchID {
	return domain.SearchID(ids.Real().String())
}

func (s trainingUnderContract) EraseSearch(_ *testing.T, id domain.SearchID) { s.ForgetSearch(id) }

func TestTrainingStore_KeepsTheTrainingContract(t *testing.T) {
	contracttest.TrainingStoreContract(t, func(*testing.T) contracttest.TrainingStoreUnderTest {
		return trainingUnderContract{&memory.TrainingStore{}}
	})
}

type eventsUnderContract struct{ *memory.EventRepo }

func (eventsUnderContract) NewUser(t *testing.T) ids.UserId { return newUser(t) }

func TestEventRepo_KeepsTheRepoContract(t *testing.T) {
	contracttest.EventRepoContract(t, func(*testing.T) contracttest.EventRepoUnderTest {
		return eventsUnderContract{&memory.EventRepo{}}
	})
}
