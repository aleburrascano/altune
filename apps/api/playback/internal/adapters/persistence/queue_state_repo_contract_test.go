package persistence_test

import (
	"altune/api/playback/internal/contracttest"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"testing"
	"time"
)

func TestPostgresQueueStateRepo_KeepsTheRepositoryContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	contracttest.QueueStateRepositoryContract(t, func(t *testing.T) contracttest.QueueStateSubject {
		return contracttest.QueueStateSubject{
			Repo: newQueueStateRepo(t, pool, silentQueueStateMetrics{}, clock.Now),
			Now:  clock.Now,
			AgeErasure: func(t *testing.T, user ids.UserId, by time.Duration) {
				t.Helper()
				if _, err := pool.Exec(t.Context(),
					`UPDATE playback_queue_state SET erased_at = erased_at - $2::bigint * interval '1 microsecond', updated_at = updated_at - $2::bigint * interval '1 microsecond' WHERE user_id = $1`,
					user.UUID(), by.Microseconds()); err != nil {
					t.Fatalf("age the erasure: %v", err)
				}
			},
			Forget: func(t *testing.T, user ids.UserId) {
				t.Helper()
				if _, err := pool.Exec(timingtest.CleanupContext(t), `DELETE FROM playback_queue_state WHERE user_id = $1`, user.UUID()); err != nil {
					t.Errorf("remove the test row: %v", err)
				}
			},
		}
	})
}
