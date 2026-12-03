package persistence_test

import (
	"altune/go-api/internal/library/internal/adapters/persistence"
	"altune/go-api/internal/library/internal/contracttest"
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/librarytest"
	"altune/go-api/internal/shared/dbtest"
	"altune/go-api/internal/shared/errtest"
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

type cleaningLensRepo struct {
	*persistence.PostgresCatalogTrackRepository
	t    *testing.T
	pool *pgxpool.Pool
}

func (r *cleaningLensRepo) Add(ctx context.Context, track *domain.Track) (*domain.Track, bool, error) {
	cleanupTrack(ctx, r.t, r.pool, track.ID(), track.UserId())
	added, created, err := r.PostgresCatalogTrackRepository.Add(ctx, track)
	return added, created, errtest.Surface(err)
}

func TestPostgresLibraryLensRepo_Contract(t *testing.T) {
	pool := dbtest.Pool(t)
	contracttest.LibraryLensContract(t, func(t *testing.T) contracttest.LibraryLensUnderTest {
		return &cleaningLensRepo{PostgresCatalogTrackRepository: persistence.NewPostgresCatalogTrackRepository(pool, librarytest.DiscardDBCallMetrics()), t: t, pool: pool}
	})
}
