package persistence_test

import (
	"altune/api/library/internal/adapters/persistence"
	"altune/api/library/internal/contracttest"
	"altune/api/library/internal/domain"
	"altune/api/library/librarytest"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

type cleaningTrackRepo struct {
	*persistence.PostgresTrackRepository
	t    *testing.T
	pool *pgxpool.Pool
}

func (r *cleaningTrackRepo) Add(ctx context.Context, track *domain.Track) (*domain.Track, bool, error) {
	cleanupTrack(ctx, r.t, r.pool, track.ID(), track.UserId())
	added, created, err := r.PostgresTrackRepository.Add(ctx, track)
	return added, created, errtest.Surface(err)
}

func TestPostgresTrackRepo_LibraryCapContract(t *testing.T) {
	pool := dbtest.Pool(t)
	contracttest.TrackRepositoryLibraryCapContract(t, func(t *testing.T, libraryCap int) contracttest.TrackRepositoryUnderTest {
		repo := persistence.NewCappedPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics(), libraryCap)
		return &cleaningTrackRepo{PostgresTrackRepository: repo, t: t, pool: pool}
	})
}

func TestPostgresTrackRepo_Contract(t *testing.T) {
	pool := dbtest.Pool(t)
	contracttest.TrackRepositoryContract(t, func(t *testing.T) contracttest.TrackRepositoryUnderTest {
		return &cleaningTrackRepo{PostgresTrackRepository: persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()), t: t, pool: pool}
	})
}
