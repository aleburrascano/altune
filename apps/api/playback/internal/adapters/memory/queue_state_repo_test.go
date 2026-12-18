package memory_test

import (
	"altune/api/playback/internal/adapters/memory"
	"altune/api/playback/internal/contracttest"
	"altune/api/playback/internal/domain"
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

func TestDeletedIdentityRepo_KeepsTheListerContract(t *testing.T) {
	contracttest.DeletedUserDataListerContract(t, func(*testing.T) contracttest.DeletedUserDataSubject {
		queues := memory.NewQueueStateRepo(clock.Now)
		identities := memory.NewDeletedIdentityRepo(queues)
		return contracttest.DeletedUserDataSubject{
			Lister:     identities,
			StoreQueue: func(_ *testing.T, owner ids.UserId) { queues.Seed(domain.EmptyQueueState(owner, clock.Now())) },
			Register:   func(_ *testing.T, owner ids.UserId) { identities.Register(owner) },
		}
	})
}
