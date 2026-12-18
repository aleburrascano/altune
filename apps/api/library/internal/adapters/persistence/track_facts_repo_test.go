package persistence_test

import (
	"altune/api/library/internal/adapters/persistence"
	"altune/api/library/internal/domain"
	"altune/api/library/librarytest"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"testing"
)

func TestPostgresTrackFactsRepo_ReadsTheLatestSucceededOutcome(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackFactsRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	trackId := seedTrackForDB(ctx, t, pool, ids.NewUserId(ids.Real()))
	key := trackId.UUID().String()

	if _, found, err := repo.LatestAcquisitionFacts(ctx, trackId); err != nil || found {
		t.Fatalf("a track with no outcome = (found %v, err %v), want none", found, err)
	}

	insert := `INSERT INTO download_outcomes (track_id, track_uuid, outcome, elapsed_ms, stage_ms, source_codec, source_kbps, target_seconds, measured_seconds, stored_bytes, completed_at)
		VALUES ($1::text, $1::text::uuid, $2, $3, $4::jsonb, $5, $6, $7, $8, $9, $10::timestamptz)`
	rows := []struct {
		outcome string
		elapsed int64
		stages  string
		codec   string
		at      string
	}{
		{"succeeded", 5000, `{"search": 100}`, "aac", "2026-12-01T10:00:00Z"},
		{"failed", 100, `{}`, "", "2026-12-02T10:00:00Z"},
		{"succeeded", 9000, `{"download.queue": 120, "search": 800}`, "opus", "2026-12-03T10:00:00Z"},
	}
	for _, row := range rows {
		if _, err := pool.Exec(ctx, insert, key, row.outcome, row.elapsed, row.stages, row.codec, 160, 215.0, 214.5, 5000000, row.at); err != nil {
			t.Fatalf("insert outcome: %v", err)
		}
	}

	facts, found, err := repo.LatestAcquisitionFacts(ctx, trackId)

	if err != nil || !found {
		t.Fatalf("LatestAcquisitionFacts = (found %v, err %v), want the newest succeeded outcome", found, err)
	}
	if facts.ElapsedMs != 9000 || facts.SourceCodec != "opus" || facts.SourceKbps != 160 || facts.TargetSeconds != 215 || facts.MeasuredSeconds != 214.5 || facts.StoredBytes != 5000000 {
		t.Errorf("facts = %+v, want the 9000 ms opus outcome", facts)
	}
	if queue, ok := facts.Stage(domain.StageQueue); !ok || queue != 120 {
		t.Errorf("queue stage = (%d, %v), want 120", queue, ok)
	}
}

func TestPostgresTrackFactsRepo_ReadsAnOutcomeTheOldVersionWroteWithNoTrackLink(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackFactsRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	trackId := seedTrackForDB(ctx, t, pool, ids.NewUserId(ids.Real()))
	other := seedTrackForDB(ctx, t, pool, ids.NewUserId(ids.Real()))
	insert := func(track ids.TrackId, linked bool, elapsed int, at string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `INSERT INTO download_outcomes (track_id, track_uuid, outcome, elapsed_ms, stage_ms, completed_at)
			VALUES ($1::text, CASE WHEN $2 THEN $1::text::uuid END, 'succeeded', $3, '{}', $4::timestamptz)`, track.String(), linked, elapsed, at); err != nil {
			t.Fatalf("insert outcome: %v", err)
		}
	}
	insert(trackId, true, 1000, "2026-12-01T10:00:00Z")
	insert(trackId, false, 2000, "2026-12-02T10:00:00Z")
	insert(other, false, 3000, "2026-12-03T10:00:00Z")

	facts, found, err := repo.LatestAcquisitionFacts(ctx, trackId)

	if err != nil || !found || facts.ElapsedMs != 2000 {
		t.Errorf("LatestAcquisitionFacts = (%d ms, found %v, err %v), want the track's newer unlinked outcome of 2000 ms", facts.ElapsedMs, found, err)
	}
}
