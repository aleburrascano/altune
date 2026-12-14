package persistence_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func contractUser(t *testing.T, pool *pgxpool.Pool, tables ...string) ids.UserId {
	t.Helper()
	user := ids.NewUserId(ids.Real())
	t.Cleanup(func() {
		for _, table := range tables {
			_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM `+table+` WHERE user_id = $1`, user.UUID())
		}
	})
	return user
}

type favoritesUnderContract struct {
	*persistence.PostgresFavoritesRepository
	pool *pgxpool.Pool
}

func (f favoritesUnderContract) NewUser(t *testing.T) ids.UserId {
	return contractUser(t, f.pool, "search_favorites")
}

func (f favoritesUnderContract) SeedFavorites(t *testing.T, user ids.UserId, count int) {
	t.Helper()
	seedFavorites(t, f.pool, user, count)
}

func TestPostgresFavoritesRepository_KeepsTheRepoContract(t *testing.T) {
	pool := dbtest.Pool(t)
	contracttest.FavoritesRepoContract(t, func(*testing.T) contracttest.FavoritesRepoUnderTest {
		return favoritesUnderContract{persistence.NewPostgresFavoritesRepository(pool), pool}
	})
}

type historyUnderContract struct {
	*persistence.PostgresSearchHistoryRepository
	pool *pgxpool.Pool
}

func (h historyUnderContract) NewUser(t *testing.T) ids.UserId {
	return contractUser(t, h.pool, "search_history", "search_history_cleared")
}

func TestPostgresSearchHistoryRepository_KeepsTheRepoContract(t *testing.T) {
	pool := dbtest.Pool(t)
	contracttest.HistoryRepoContract(t, func(*testing.T) contracttest.HistoryRepoUnderTest {
		return historyUnderContract{persistence.NewPostgresSearchHistoryRepository(pool), pool}
	})
}

type factsUnderContract struct {
	*persistence.PostgresFactsRepository
	pool *pgxpool.Pool
}

func (f factsUnderContract) RowsOf(t *testing.T, ref domain.SourceRef) int {
	t.Helper()
	var rows int
	err := f.pool.QueryRow(t.Context(),
		`SELECT count(*) FROM search_item_facts WHERE provider = $1 AND external_id = $2 AND item_kind = $3`,
		ref.Provider.String(), string(ref.ExternalID), ref.Kind.String()).Scan(&rows)
	if err != nil {
		t.Fatalf("count fact rows: %v", err)
	}
	return rows
}

func TestPostgresFactsRepository_KeepsTheRepoContract(t *testing.T) {
	pool := dbtest.Pool(t)
	contracttest.FactsRepoContract(t, func(t *testing.T) contracttest.FactsRepoUnderTest {
		wipe := func() {
			_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM search_item_facts`)
		}
		wipe()
		t.Cleanup(wipe)
		return factsUnderContract{persistence.NewPostgresFactsRepository(pool, clock.Now), pool}
	})
}

type trainingUnderContract struct {
	*persistence.PostgresTrainingStore
	pool *pgxpool.Pool
}

func (s trainingUnderContract) NewSearch(t *testing.T) domain.SearchID {
	t.Helper()
	user := contractUser(t, s.pool, "search_events")
	id := domain.SearchID(ids.Real().String())
	event := domain.InteractionEvent{
		OccurredAt: clock.Now().UTC(), UserId: user, Type: domain.InteractionTypeSearchPerformed,
		SearchId: id, QueryNorm: "training contract " + string(id), Payload: memory.Payload(map[string]any{}),
	}
	if err := persistence.NewPostgresEventStore(s.pool, clock.Now).Append(t.Context(), event); err != nil {
		t.Fatalf("seed a search: %v", err)
	}
	return id
}

func (s trainingUnderContract) EraseSearch(t *testing.T, id domain.SearchID) {
	t.Helper()
	if _, err := s.pool.Exec(t.Context(), `UPDATE search_events SET query_norm = NULL WHERE search_id = $1::uuid`, string(id)); err != nil {
		t.Fatalf("erase a search: %v", err)
	}
}

func TestPostgresTrainingStore_KeepsTheTrainingContract(t *testing.T) {
	pool := dbtest.Pool(t)
	contracttest.TrainingStoreContract(t, func(t *testing.T) contracttest.TrainingStoreUnderTest {
		wipe := func() {
			ctx := timingtest.CleanupContext(t)
			_, _ = pool.Exec(ctx, `DELETE FROM search_training_records WHERE query_group = 'group-1'`)
			_, _ = pool.Exec(ctx, `DELETE FROM search_training_pages WHERE seed LIKE 'deezer:%' AND tapped_at >= '2099-01-01'`)
		}
		wipe()
		t.Cleanup(wipe)
		return trainingUnderContract{persistence.NewPostgresTrainingStore(pool), pool}
	})
}

func TestPostgresModelRegistry_KeepsTheRegistryContract(t *testing.T) {
	pool := dbtest.Pool(t)
	contracttest.ModelRegistryContract(t, func(t *testing.T) contracttest.ModelRegistryUnderTest {
		wipe := func() {
			ctx := timingtest.CleanupContext(t)
			_, _ = pool.Exec(ctx, `DELETE FROM search_model_live`)
			_, _ = pool.Exec(ctx, `DELETE FROM search_models WHERE created_by = 'contract-test'`)
		}
		wipe()
		t.Cleanup(wipe)
		return persistence.NewPostgresModelRegistry(pool)
	})
}

type eventsUnderContract struct {
	*persistence.PostgresEventStore
	pool *pgxpool.Pool
}

func (e eventsUnderContract) NewUser(t *testing.T) ids.UserId {
	return contractUser(t, e.pool, "search_events")
}

func TestPostgresEventStore_KeepsTheRepoContract(t *testing.T) {
	pool := dbtest.Pool(t)
	contracttest.EventRepoContract(t, func(*testing.T) contracttest.EventRepoUnderTest {
		return eventsUnderContract{persistence.NewPostgresEventStore(pool, clock.Now), pool}
	})
}
