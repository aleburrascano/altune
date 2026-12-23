package persistence_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"errors"
	"testing"

	sharedids "altune/api/shared/ids"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type committingEvidence struct {
	*persistence.PostgresAcquisitionEvidence
	pool *pgxpool.Pool
}

func (e committingEvidence) Commit(t *testing.T, work database.Step) error {
	t.Helper()
	return errtest.Surface(database.InTx(t.Context(), e.pool, func(tx pgx.Tx) error { return work.Run(t.Context(), tx) }))
}

func (e committingEvidence) NewTrack(t *testing.T) sharedids.TrackId {
	t.Helper()
	return insertTrackWithEvidence(t, e.pool, nil)
}

func TestPostgresAcquisitionEvidence_KeepsTheAcquisitionEvidenceContractWithNoTriggerToHelp(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, evidenceTableMigration)
	contracttest.AcquisitionEvidenceContract(t, func(*testing.T) contracttest.AcquisitionEvidenceUnderTest {
		return committingEvidence{persistence.NewPostgresAcquisitionEvidence(pool), pool}
	})
}

func TestPostgresAcquisitionEvidence_StagingForADeletedTrackFailsAsAMissingTrack(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, evidenceTableMigration)
	evidence := committingEvidence{persistence.NewPostgresAcquisitionEvidence(pool), pool}

	err := evidence.Commit(t, evidence.Stage(sharedids.TrackIdFromUUID(sharedids.Real()), storedEvidenceShapes()[0].want))

	if !errors.Is(err, core.ErrTrackMissing) {
		t.Errorf("stage for a track that is gone = %v, want ErrTrackMissing", err)
	}
}

func TestPostgresAcquisitionEvidence_AMismatchedUserUploadStaysFlaggedWhenALaterVerdictFindsNone(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, evidenceTableMigration)
	evidence := persistence.NewPostgresAcquisitionEvidence(pool)
	id := insertTrackWithEvidence(t, pool, nil)
	verdict := func(mismatch bool) {
		t.Helper()
		recorded, err := evidence.RecordInPlaceVerdict(t.Context(), id,
			core.InPlaceRecord{AudioRef: "ref", Verdict: "other_version", UserUploadMismatch: mismatch}, &memory.InPlaceVerdicts{})
		if err != nil || !recorded {
			t.Fatalf("RecordInPlaceVerdict = %v, %v, want it recorded", recorded, err)
		}
	}

	verdict(true)
	verdict(false)

	if !uploadMismatchOf(t, pool, id) {
		t.Error("user_upload_mismatch after a mismatch and a later verdict without one = false, want it kept, as library's JSON keeps it")
	}
}
