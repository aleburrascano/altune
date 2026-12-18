package memory_test

import (
	"altune/api/playback/internal/adapters/memory"
	"altune/api/playback/internal/contracttest"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"testing"
	"time"
)

func TestQueueStateRepo_KeepsTheRepositoryContract(t *testing.T) {
	contracttest.QueueStateRepositoryContract(t, func(*testing.T) contracttest.QueueStateSubject {
		at := clock.Now()
		now := func() time.Time { return at }
		return contracttest.QueueStateSubject{
			Repo:       memory.NewQueueStateRepo(now),
			Now:        now,
			AgeErasure: func(_ *testing.T, _ ids.UserId, by time.Duration) { at = at.Add(by) },
			Forget:     func(*testing.T, ids.UserId) {},
		}
	})
}
