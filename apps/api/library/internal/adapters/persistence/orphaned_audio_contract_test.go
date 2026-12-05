package persistence_test

import (
	"altune/api/library/internal/adapters/persistence"
	"altune/api/library/internal/contracttest"
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"altune/api/library/librarytest"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

type cleaningOrphanQueue struct {
	*persistence.PostgresOrphanedAudioRepository
	t    *testing.T
	pool *pgxpool.Pool
}

func (q *cleaningOrphanQueue) RecordOrphanedAudio(ctx context.Context, orphan ports.OrphanedAudio) error {
	cleanupOrphan(ctx, q.t, q.pool, orphan.AudioRef)
	return errtest.Surface(q.PostgresOrphanedAudioRepository.RecordOrphanedAudio(ctx, orphan))
}

func TestPostgresOrphanedAudioRepo_Contract(t *testing.T) {
	pool := dbtest.Pool(t)
	contracttest.OrphanedAudioQueueContract(t, func(t *testing.T) (ports.OrphanedAudioQueue, func(*domain.Track)) {
		seed := func(track *domain.Track) {
			t.Helper()
			cleanupTrack(t.Context(), t, pool, track.ID(), track.UserId())
			if _, _, err := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()).Add(t.Context(), track); err != nil {
				t.Fatalf("Add: %v", err)
			}
		}
		return &cleaningOrphanQueue{PostgresOrphanedAudioRepository: persistence.NewPostgresOrphanedAudioRepository(pool, librarytest.DiscardDBCallMetrics()), t: t, pool: pool}, seed
	})
}
