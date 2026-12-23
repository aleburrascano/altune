package downloadfromlibrary_test

import (
	"altune/api/app/internal/adapters/downloadfromlibrary"
	"altune/api/download"
	"altune/api/download/downloadtest"
	"altune/api/library"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func insertUnqueuedTrack(t *testing.T, pool *pgxpool.Pool) *library.Track {
	t.Helper()
	track := librarytest.Track(t, librarytest.WithTitle("Blinding Lights"), librarytest.WithArtist("The Weeknd"), librarytest.WithAlbum("After Hours"))
	_, err := pool.Exec(t.Context(),
		`INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status)
		 VALUES ($1, $2, $3, $4, $5, $6, 'pending')`,
		track.ID().UUID(), track.UserId().UUID(), track.Title(), track.Artist(), track.Album(), ids.Real().String())
	if err != nil {
		t.Fatalf("insert track: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM tracks WHERE id = $1`, track.ID().UUID())
	})
	return track
}

func reclaimTrack(ctx context.Context, t *testing.T, pool *pgxpool.Pool, trackID library.TrackId) download.ClaimNumber {
	t.Helper()
	var attempts int
	if err := pool.QueryRow(ctx,
		`INSERT INTO download_jobs (track_id, attempts) VALUES ($1, 1)
		 ON CONFLICT (track_id) DO UPDATE SET attempts = download_jobs.attempts + 1 RETURNING attempts`,
		trackID.UUID()).Scan(&attempts); err != nil {
		t.Fatalf("reclaim: %v", err)
	}
	return download.ClaimNumber(attempts)
}

func rowState(t *testing.T, pool *pgxpool.Pool, trackID library.TrackId) (string, *string, *string) {
	t.Helper()
	var status string
	var audioRef, reason *string
	if err := pool.QueryRow(t.Context(),
		`SELECT acquisition_status, audio_ref, failure_reason FROM tracks WHERE id = $1`, trackID.UUID()).Scan(&status, &audioRef, &reason); err != nil {
		t.Fatalf("select row: %v", err)
	}
	return status, audioRef, reason
}

func outboxRows(ctx context.Context, t *testing.T, pool *pgxpool.Pool, trackID ids.TrackId) int {
	t.Helper()
	var rows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM download_event_outbox WHERE track_id = $1`, trackID.UUID()).Scan(&rows); err != nil {
		t.Fatalf("count outbox rows: %v", err)
	}
	return rows
}

func trackStatus(ctx context.Context, t *testing.T, pool *pgxpool.Pool, trackID ids.TrackId) (status string, audioRef *string) {
	t.Helper()
	if err := pool.QueryRow(ctx, `SELECT acquisition_status, audio_ref FROM tracks WHERE id = $1`, trackID.UUID()).Scan(&status, &audioRef); err != nil {
		t.Fatalf("select track: %v", err)
	}
	return status, audioRef
}

type failingStager struct{ err error }

func (s failingStager) Stage([]download.PipelineEvent) database.Step {
	return database.StepOf(func(context.Context, pgx.Tx) error { return s.err })
}

func TestTrackLedger_OnPostgresARolledBackCompletionLeavesNoOutboxRow(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	outbox := download.NewDatabase(pool).EventOutbox()
	track := insertUnqueuedTrack(t, pool)
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM download_event_outbox WHERE track_id = $1`, track.ID().UUID())
	})
	events := []download.PipelineEvent{{UserID: track.UserId(), TrackID: track.ID(), Name: "grade_written", Subject: "ref", OccurredAt: clock.Now()}}
	old := reclaimTrack(t.Context(), t, pool, track.ID())
	current := reclaimTrack(t.Context(), t, pool, track.ID())

	t.Run("a lost lease rolls the events back with the refused completion", func(t *testing.T) {
		err := downloadfromlibrary.NewLibraryTracks(downloadfromlibrary.Deps{Store: repo, Now: clock.Now, IDs: ids.Real, Outbox: outbox}).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: track.UserId(), Number: old}, download.Completion{AudioRef: "old-ref", Events: events}, noStep())
		if !errors.Is(err, download.ErrLeaseLost) {
			t.Fatalf("old owner Complete = %v, want ErrLeaseLost", err)
		}
		if got := outboxRows(t.Context(), t, pool, track.ID()); got != 0 {
			t.Errorf("outbox rows = %d after a refused completion, want 0", got)
		}
	})
	t.Run("a staging failure rolls the track update back with it", func(t *testing.T) {
		boom := errors.New("outbox unavailable")
		err := downloadfromlibrary.NewLibraryTracks(downloadfromlibrary.Deps{Store: repo, Now: clock.Now, IDs: ids.Real, Outbox: failingStager{err: boom}}).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: track.UserId(), Number: current}, download.Completion{AudioRef: "new-ref", Events: events}, noStep())
		if !errors.Is(err, boom) {
			t.Fatalf("Complete = %v, want the staging error", err)
		}
		if status, audioRef := trackStatus(t.Context(), t, pool, track.ID()); status != "pending" || audioRef != nil {
			t.Errorf("track = %q with audio %v, want it still pending: the update must not outlive its events", status, audioRef)
		}
	})
	t.Run("the owner's completion commits the outcome and its events together", func(t *testing.T) {
		if err := downloadfromlibrary.NewLibraryTracks(downloadfromlibrary.Deps{Store: repo, Now: clock.Now, IDs: ids.Real, Outbox: outbox}).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: track.UserId(), Number: current}, download.Completion{AudioRef: "new-ref", Events: events}, noStep()); err != nil {
			t.Fatalf("Complete: %v", err)
		}
		if got := outboxRows(t.Context(), t, pool, track.ID()); got != 1 {
			t.Errorf("outbox rows = %d, want 1", got)
		}
		if status, _ := trackStatus(t.Context(), t, pool, track.ID()); status != "ready" {
			t.Errorf("status = %q, want ready", status)
		}
	})
}

func TestTrackLedger_OnPostgresAReclaimedTrackRefusesTheOldOwnerAndAcceptsTheNew(t *testing.T) {
	pool := dbtest.Pool(t)
	ledger := newLibraryTracks(library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()))
	ctx := t.Context()
	track := insertUnqueuedTrack(t, pool)

	old := reclaimTrack(ctx, t, pool, track.ID())
	current := reclaimTrack(ctx, t, pool, track.ID())

	if err := ledger.Complete(ctx, download.TrackClaim{TrackID: track.ID(), UserID: track.UserId(), Number: old}, download.Completion{AudioRef: "old-owner-ref"}, noStep()); !errors.Is(err, download.ErrLeaseLost) {
		t.Fatalf("old owner Complete = %v, want ErrLeaseLost", err)
	}
	if err := ledger.Fail(ctx, download.TrackClaim{TrackID: track.ID(), UserID: track.UserId(), Number: old}, "boom"); !errors.Is(err, download.ErrLeaseLost) {
		t.Fatalf("old owner Fail = %v, want ErrLeaseLost", err)
	}
	status, audioRef, reason := rowState(t, pool, track.ID())
	if status != "pending" || audioRef != nil || reason != nil {
		t.Fatalf("row = %s %v %v, want pending with no audio_ref and no failure_reason", status, audioRef, reason)
	}

	if err := ledger.Complete(ctx, download.TrackClaim{TrackID: track.ID(), UserID: track.UserId(), Number: current}, download.Completion{AudioRef: "new-owner-ref"}, noStep()); err != nil {
		t.Fatalf("current owner Complete = %v, want nil", err)
	}
	status, audioRef, _ = rowState(t, pool, track.ID())
	if status != "ready" || audioRef == nil || *audioRef != "new-owner-ref" {
		t.Errorf("row = %s %v, want ready on new-owner-ref", status, audioRef)
	}
}

type claimDuringUpdateStore struct {
	*library.PostgresTrackRepository
	pool    *pgxpool.Pool
	t       *testing.T
	claimed bool
}

func (s *claimDuringUpdateStore) UpdateFenced(ctx context.Context, track *library.Track, guard library.WriteGuard, alongside database.TxWork) error {
	if !s.claimed {
		s.claimed = true
		reclaimTrack(ctx, s.t, s.pool, track.ID())
	}
	return errtest.Surface(s.PostgresTrackRepository.UpdateFenced(ctx, track, guard, alongside))
}

func TestTrackLedger_OnPostgresAClaimBetweenReadAndUpdateShutsOutTheWriter(t *testing.T) {
	pool := dbtest.Pool(t)
	track := insertUnqueuedTrack(t, pool)
	held := reclaimTrack(t.Context(), t, pool, track.ID())
	store := &claimDuringUpdateStore{PostgresTrackRepository: library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()), pool: pool, t: t}

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: track.UserId(), Number: held}, download.Completion{AudioRef: "old-owner-ref"}, noStep())

	if !errors.Is(err, download.ErrLeaseLost) {
		t.Fatalf("err = %v, want ErrLeaseLost from the write under an old claim", err)
	}
	status, audioRef, _ := rowState(t, pool, track.ID())
	if status != "pending" || audioRef != nil {
		t.Errorf("row = %s %v, want pending with no audio_ref", status, audioRef)
	}
}

type postgresLedger struct {
	*downloadfromlibrary.LibraryTracks
	store *library.PostgresTrackRepository
}

func (l postgresLedger) Complete(ctx context.Context, claim download.TrackClaim, c download.Completion) error {
	return errtest.Surface(l.LibraryTracks.Complete(ctx, claim, c, noStep()))
}

func (l postgresLedger) AddTrack(t *testing.T, snapshot download.TrackSnapshot) {
	t.Helper()
	track := librarytest.Track(t, librarytest.WithUser(snapshot.UserId), librarytest.WithTitle(snapshot.Title), librarytest.WithArtist(snapshot.Artist), librarytest.WithAlbum(snapshot.Album))
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) {
		s.ID = snapshot.ID
		s.DownloadStatus = snapshot.Status
		s.AudioRef = (*string)(snapshot.AudioRef)
		s.Duration = snapshot.StoredDuration
	})
	if _, created, err := l.store.Add(t.Context(), track); err != nil || !created {
		t.Fatalf("Add = created %v, %v; want the track stored", created, err)
	}
	t.Cleanup(func() {
		if _, _, err := l.store.Delete(timingtest.CleanupContext(t), track.ID(), track.UserId()); err != nil {
			t.Errorf("cleanup Delete = %v", err)
		}
	})
}

func TestTrackLedger_OnPostgresMeetsTheLedgerContract(t *testing.T) {
	store := library.NewPostgresTrackRepository(dbtest.Pool(t), librarytest.DiscardDBCallMetrics())
	downloadtest.LedgerContract(t, func(*testing.T) downloadtest.LedgerUnderTest {
		return postgresLedger{LibraryTracks: newLibraryTracks(store), store: store}
	})
}

const storedEvidenceBytes = `{"verdict":"hard","acoustid_score":0.93,"duration_delta_seconds":1.5,"channel":"Artist - Topic","qualifiers":["live"],"resolved":true,"source_title":"Song","isrc_source":"catalog","source_kind":"art_track","pipeline_generation":3,"grade":"A","source_format_id":"251","source_kbps":128,"completed_at":"2026-12-01T10:00:00.5Z"}`

func TestLibraryTracks_OnPostgresACompletionStoresTheEvidenceBytesStoredToday(t *testing.T) {
	pool := dbtest.Pool(t)
	ledger := newLibraryTracks(library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()))
	track := insertUnqueuedTrack(t, pool)
	claim := download.TrackClaim{TrackID: track.ID(), UserID: track.UserId(), Number: reclaimTrack(t.Context(), t, pool, track.ID())}

	if err := ledger.Complete(t.Context(), claim, download.Completion{AudioRef: "evidence-ref", Confidence: 0.9, Evidence: completedEvidence()}, noStep()); err != nil {
		t.Fatalf("Complete: %v", err)
	}

	var stored, want string
	if err := pool.QueryRow(t.Context(), `SELECT acquisition_evidence::text, $2::jsonb::text FROM tracks WHERE id = $1`, track.ID().UUID(), storedEvidenceBytes).Scan(&stored, &want); err != nil {
		t.Fatalf("read the stored evidence: %v", err)
	}
	if stored != want {
		t.Errorf("tracks.acquisition_evidence\n got %s\nwant %s", stored, want)
	}
}

func completedEvidence() *download.AcquisitionEvidence {
	delta := 1.5
	return &download.AcquisitionEvidence{
		Verdict: "hard", FingerprintScore: 0.93, DurationDeltaSeconds: &delta, Channel: "Artist - Topic", Qualifiers: []string{"live"},
		Resolved: true, SourceTitle: "Song", ISRCSource: "catalog", SourceKind: "art_track", PipelineGeneration: 3,
		Grade: "A", SourceFormatID: "251", SourceKbps: 128, CompletedAt: time.Date(2026, 12, 1, 10, 0, 0, 500_000_000, time.UTC),
	}
}

func TestLibraryTracks_OnPostgresACompletionWritesDownloadsEvidenceInTheTrackWriteWithNoTriggerToHelp(t *testing.T) {
	pool := dbtest.PoolMigratedThrough(t, "103_download_acquisition_evidence.sql")
	ledger := newLibraryTracks(library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()))
	evidence := download.NewDatabase(pool).AcquisitionEvidence()
	track := insertUnqueuedTrack(t, pool)
	claim := download.TrackClaim{TrackID: track.ID(), UserID: track.UserId(), Number: reclaimTrack(t.Context(), t, pool, track.ID())}
	completed := completedEvidence()

	err := ledger.Complete(t.Context(), claim, download.Completion{AudioRef: "evidence-ref", Confidence: 0.9, Evidence: completed}, evidence.Stage(track.ID(), *completed))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}

	got, err := evidence.Evidence(t.Context(), track.ID())
	if err != nil {
		t.Fatalf("read the evidence: %v", err)
	}
	if !reflect.DeepEqual(got, *completed) {
		t.Errorf("download_acquisition_evidence = %+v, want %+v", got, *completed)
	}
}

func TestLibraryTracks_OnPostgresAFailingAlongsideWriteRollsBackTheCompletion(t *testing.T) {
	pool := dbtest.Pool(t)
	ledger := newLibraryTracks(library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()))
	track := insertUnqueuedTrack(t, pool)
	claim := download.TrackClaim{TrackID: track.ID(), UserID: track.UserId(), Number: reclaimTrack(t.Context(), t, pool, track.ID())}
	boom := errors.New("evidence write failed")

	err := ledger.Complete(t.Context(), claim, download.Completion{AudioRef: "new-ref", Confidence: 0.9, Evidence: completedEvidence()},
		database.StepOf(func(context.Context, pgx.Tx) error { return boom }))

	if !errors.Is(err, boom) {
		t.Fatalf("Complete = %v, want the evidence write error", err)
	}
	if status, audioRef := trackStatus(t.Context(), t, pool, track.ID()); status != "pending" || audioRef != nil {
		t.Errorf("track = %q with audio %v, want it still pending: the track write must not outlive its evidence", status, audioRef)
	}
}
