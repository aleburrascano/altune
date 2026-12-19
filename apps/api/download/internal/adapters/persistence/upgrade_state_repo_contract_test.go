package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

type trackedUpgradeState struct {
	*persistence.PostgresUpgradeStore
	pool *pgxpool.Pool
}

func (s trackedUpgradeState) AddTrack(t *testing.T) ids.TrackId {
	t.Helper()
	return insertFailedTrackForUser(t, s.pool, ids.NewUserId(ids.Real()))
}

func (s trackedUpgradeState) DeleteTrack(t *testing.T, trackID ids.TrackId) {
	t.Helper()
	deleteTrack(t, s.pool, trackID)
}

func (s trackedUpgradeState) SeedEvidence(t *testing.T, trackID ids.TrackId, evidence json.RawMessage) {
	t.Helper()
	_, err := s.pool.Exec(t.Context(),
		`INSERT INTO download_upgrade_state AS s (track_id, evidence) VALUES ($1, $2)
		 ON CONFLICT (track_id) DO UPDATE SET evidence = EXCLUDED.evidence`,
		trackID.UUID(), []byte(evidence))
	if err != nil {
		t.Fatalf("seed upgrade evidence: %v", err)
	}
}

func TestPostgresUpgradeStore_KeepsTheUpgradeStateRepoContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	contracttest.UpgradeStateRepoContract(t, func(*testing.T) contracttest.UpgradeStateRepoUnderTest {
		return trackedUpgradeState{PostgresUpgradeStore: persistence.NewPostgresUpgradeStore(pool), pool: pool}
	})
}
