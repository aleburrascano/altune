package persistence_test

import (
	"altune/go-api/internal/library/internal/adapters/persistence"
	"altune/go-api/internal/library/internal/contracttest"
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/internal/ports"
	"altune/go-api/internal/library/librarytest"
	"altune/go-api/internal/shared/dbtest"
	"altune/go-api/internal/shared/errtest"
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
