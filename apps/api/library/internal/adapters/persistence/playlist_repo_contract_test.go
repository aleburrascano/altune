package persistence_test

import (
	"altune/api/library/internal/adapters/persistence"
	"altune/api/library/internal/contracttest"
	"altune/api/library/internal/domain"
	"altune/api/library/librarytest"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

type cleaningPlaylistRepo struct {
	*persistence.PostgresPlaylistRepository
	t    *testing.T
	pool *pgxpool.Pool
}

func (r *cleaningPlaylistRepo) Create(ctx context.Context, playlist *domain.Playlist) error {
	cleanupPlaylist(ctx, r.t, r.pool, playlist.ID, playlist.UserId)
	return errtest.Surface(r.PostgresPlaylistRepository.Create(ctx, playlist))
}

func (r *cleaningPlaylistRepo) SeedTrack(t *testing.T, userId ids.UserId) domain.TrackId {
	return seedTrackForDB(t.Context(), t, r.pool, userId)
}

func TestPostgresPlaylistRepo_Contract(t *testing.T) {
	pool := dbtest.Pool(t)
	contracttest.PlaylistRepositoryContract(t, func(t *testing.T) contracttest.PlaylistRepositoryUnderTest {
		return &cleaningPlaylistRepo{PostgresPlaylistRepository: persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics()), t: t, pool: pool}
	})
}
