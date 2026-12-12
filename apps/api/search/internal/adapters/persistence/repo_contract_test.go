package persistence_test

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/contracttest"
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
