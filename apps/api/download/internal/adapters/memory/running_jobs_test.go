package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"testing"
	"time"
)

type contractRunning struct {
	contractQueue
	*memory.RunningJobs
}

func TestRunningJobs_KeepsTheRunningJobsContract(t *testing.T) {
	contracttest.RunningJobsContract(t, func(*testing.T) contracttest.RunningJobsUnderTest {
		c := &tickingClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
		ledger := memory.NewLedger()
		queue := memory.NewQueue(nil, c.Now)
		queue.ReadStatusesFrom(ledger)
		return contractRunning{
			contractQueue: contractQueue{Queue: queue, clock: c, ledger: ledger},
			RunningJobs:   memory.NewRunningJobs(func() []*memory.Queue { return []*memory.Queue{queue} }),
		}
	})
}
