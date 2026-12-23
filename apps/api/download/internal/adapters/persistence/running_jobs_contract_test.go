package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/dbtest"
	"testing"
)

type contractPgxRunning struct {
	contractPgxJobQueue
	*persistence.PostgresRunningJobs
}

func TestPostgresRunningJobs_KeepsTheRunningJobsContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	contracttest.RunningJobsContract(t, func(*testing.T) contracttest.RunningJobsUnderTest {
		requeuer := &contractRequeuer{tracksRequeuer: tracksRequeuer{pool: pool}}
		return contractPgxRunning{
			contractPgxJobQueue: contractPgxJobQueue{PostgresJobQueue: persistence.MustNewPostgresJobQueue(pool, requeuer), pool: pool, requeuing: requeuer},
			PostgresRunningJobs: persistence.NewPostgresRunningJobs(pool),
		}
	})
}
