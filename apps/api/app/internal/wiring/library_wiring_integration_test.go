package wiring_test

import (
	"altune/api/app/internal/adapters/downloadfromlibrary"
	"altune/api/app/internal/adapters/downloadfrommonitoring"
	"altune/api/app/internal/adapters/downloadfromsearch"
	"altune/api/app/internal/wiring"
	"altune/api/download"
	"altune/api/download/downloadtest"
	"altune/api/library"
	"altune/api/library/librarytest"
	"altune/api/platform/monitoring"
	"altune/api/platform/monitoring/monitoringtest"
	"altune/api/platform/outbound"
	"altune/api/shared/clock"
	"altune/api/shared/config"
	"altune/api/shared/dbtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"altune/api/shared/random"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func fixtureTiers() downloadtest.SourceOrder {
	return downloadtest.SourceOrder{
		First:    []downloadtest.AudioSource{downloadtest.NewArtTrackSource(downloadtest.Clip)},
		Fallback: []downloadtest.AudioSource{downloadtest.NewUploadSource(downloadtest.Clip)},
	}
}

func acquisitionEventTap(t *testing.T) *monitoring.EventTap {
	t.Helper()
	return monitoringtest.MustNewEventTap(events.NewInProcessBus(t.Context(), clock.Now, filepath.Join(t.TempDir(), "event-id-floor")), clock.Now)
}

func recorderOver(t *testing.T, pool *pgxpool.Pool) download.PipelineEventRecorder {
	t.Helper()
	serverEvents, err := monitoring.NewServerEventRecorder(monitoring.NewPostgresClientEventStore(pool), clock.Now)
	if err != nil {
		t.Fatalf("monitoring.NewServerEventRecorder: %v", err)
	}
	return downloadfrommonitoring.NewPipelineEvents(serverEvents)
}

func downloadOnPostgres(t *testing.T, cfg *config.Config, pool *pgxpool.Pool, repo *library.PostgresTrackRepository, sources downloadtest.SourceOrder) *download.Module {
	t.Helper()
	return downloadRelayingTo(t, cfg, pool, repo, sources, recorderOver(t, pool))
}

func downloadRelayingTo(t *testing.T, cfg *config.Config, pool *pgxpool.Pool, repo *library.PostgresTrackRepository, sources downloadtest.SourceOrder, relayTo download.PipelineEventRecorder) *download.Module {
	t.Helper()
	cfg.AcquisitionDeezerPreviewTimeout = time.Second
	metrics := librarytest.DiscardDBCallMetrics()
	store := librarytest.NewFilesystemAudioStore(cfg.MusicDir, librarytest.DiscardFSCallMetrics())
	recording := downloadfromsearch.NoRecording()
	database := download.NewDatabase(pool)
	module, err := download.New(t.Context(), download.Deps{
		Settings:          wiring.DownloadSettings(cfg),
		Transport:         outbound.DefaultTransport(),
		Database:          database,
		Events:            acquisitionEventTap(t),
		PipelineEvents:    relayTo,
		NewClient:         outbound.MustNewClient,
		Library:           downloadfromlibrary.NewLibraryTracks(downloadfromlibrary.Deps{Store: repo, Now: clock.Now, IDs: ids.Real, Outbox: database.EventOutbox()}),
		InPlaceVerdicts:   downloadfromlibrary.NewInPlaceVerdicts(repo),
		AudioStore:        downloadfromlibrary.NewAudioWriter(store),
		StoredAudio:       downloadfromlibrary.NewStoredAudioReader(store),
		Orphans:           downloadfromlibrary.NewOrphanedAudioRecorder(library.NewPostgresOrphanedAudioRepository(pool, metrics)),
		RecordingResolver: recording.Resolver,
		RecordingLookup:   recording.Lookup,
		Rerecordings:      recording.Rerecordings,
		Sources:           sources,
		Now:               clock.Now,
		Sleep:             clock.Sleep,
		NewTimer:          clock.NewTimer,
		NewTimeout:        clock.NewTimeout,
		NewTicker:         clock.NewTicker,
		Random:            random.Real,
	})
	if err != nil {
		t.Fatalf("download.New: %v", err)
	}
	if module.Status(t.Context()).Workers == 0 {
		t.Fatal("download.New with sources and an audio store left acquisition off")
	}
	return module
}

func insertPendingTrack(t *testing.T, pool *pgxpool.Pool, repo *library.PostgresTrackRepository, title string, duration float64) (ids.UserId, *library.Track) {
	t.Helper()
	userID := ids.NewUserId(ids.Real())
	track := librarytest.Track(t, librarytest.WithUser(userID), librarytest.WithTitle(title), librarytest.WithArtist("Fixture Artist"), librarytest.WithAlbum(""))
	track.SetDuration(music.KnownTrackLength(duration))
	if _, _, err := repo.Add(t.Context(), track); err != nil {
		t.Fatalf("insert track: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM tracks WHERE id = $1`, track.ID().UUID())
	})
	return userID, track
}

func acquireThroughPostgres(t *testing.T) (library.Track, string, download.Verification) {
	t.Helper()
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	musicDir := t.TempDir()
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	userID, track := insertPendingTrack(t, pool, repo, "Fixture Song", 212)
	cfg := &config.Config{Env: "test", AcquisitionConcurrency: 1, AcquisitionUpgradeRetryAfter: time.Hour, AcquisitionDownloadConcurrency: 1, AcquisitionUpgradeConcurrency: 1, MusicDir: musicDir}
	scheduler := downloadOnPostgres(t, cfg, pool, repo, fixtureTiers())
	t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })

	mustSchedule(t)(scheduler.Schedule(t.Context(), userID, track.ID()))
	return awaitReady(t, repo, track, userID), musicDir, scheduler.Status(t.Context()).Verification
}

func awaitReady(t *testing.T, repo *library.PostgresTrackRepository, track *library.Track, userID ids.UserId) library.Track {
	t.Helper()
	var got *library.Track
	timingtest.Within(10*time.Second, func() bool {
		var err error
		got, err = repo.GetByID(t.Context(), track.ID(), userID)
		if err != nil {
			t.Fatalf("read track: %v", err)
		}
		return got.DownloadStatus() == music.AcquisitionReady
	})
	return *got
}

func assertReadyWithAudio(t *testing.T, track library.Track, musicDir string) {
	t.Helper()
	if track.DownloadStatus() != music.AcquisitionReady || track.AudioRef() == nil {
		t.Fatalf("status = %v audioRef = %v, want ready with a ref", track.DownloadStatus(), track.AudioRef())
	}
	stored, err := os.Stat(filepath.Join(musicDir, *track.AudioRef()))
	if err != nil || stored.Size() == 0 {
		t.Fatalf("stored audio %q: size %v err %v", *track.AudioRef(), stored, err)
	}
}

func mustSchedule(t *testing.T) func(download.ScheduleOutcome, error) {
	t.Helper()
	return func(outcome download.ScheduleOutcome, err error) {
		t.Helper()
		if err != nil || outcome != download.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
	}
}

func TestCatalogAcquisition_ZeroUpgradeWorkersBuildsNoUpgradeLaneInsteadOfPanicking(t *testing.T) {
	pool := unreachablePool(t)
	musicDir := t.TempDir()

	module := downloadOnPostgres(t, &config.Config{Env: "test", AcquisitionConcurrency: 1, AcquisitionUpgradeRetryAfter: time.Hour, AcquisitionDownloadConcurrency: 1, MusicDir: musicDir},
		pool, library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()), fixtureTiers())
	t.Cleanup(func() { module.Shutdown(timingtest.CleanupContext(t)) })

	if module.Status(t.Context()).Workers == 0 {
		t.Fatal("download.New left acquisition off")
	}
}

func TestCatalogAcquisition_TheFirstTierArtTrackIsTheStoredSource(t *testing.T) {
	track, musicDir, _ := acquireThroughPostgres(t)

	assertReadyWithAudio(t, track, musicDir)
	if track.AudioSourceURL() == nil || *track.AudioSourceURL() != downloadtest.ArtTrackURL {
		t.Fatalf("stored source = %v, want the resolved art track %q", track.AudioSourceURL(), downloadtest.ArtTrackURL)
	}
}

func TestCatalogAcquisition_FetchedAudioPassesTheProbeAndDecodeGates(t *testing.T) {
	if ffprobe, ffmpeg := downloadtest.FfprobeAvailable(dbtest.Getenv("FFMPEG_LOCATION")); !ffprobe || !ffmpeg {
		t.Skip("ffprobe/ffmpeg not installed")
	}

	track, musicDir, verification := acquireThroughPostgres(t)

	if !verification.Ffprobe || !verification.Ffmpeg {
		t.Errorf("verification = %+v, want the composed prober to report ffprobe and ffmpeg", verification)
	}
	assertReadyWithAudio(t, track, musicDir)
}

func countAcquisitionOutcomeRows(t *testing.T, pool *pgxpool.Pool, trackID string) int {
	t.Helper()
	var count int
	err := pool.QueryRow(t.Context(),
		`SELECT count(*) FROM download_outcomes WHERE track_uuid = $1::uuid`, trackID).Scan(&count)
	if err != nil {
		t.Fatalf("count download_outcomes: %v", err)
	}
	return count
}

func TestCatalogAcquisition_RecordsTheOutcomeThroughThePostgresStore(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	userID, track := insertPendingTrack(t, pool, repo, "Song", 0)
	cfg := &config.Config{Env: "test", AcquisitionConcurrency: 1, AcquisitionUpgradeRetryAfter: time.Hour, AcquisitionDownloadConcurrency: 1, AcquisitionUpgradeConcurrency: 1, MusicDir: t.TempDir()}
	scheduler := downloadOnPostgres(t, cfg, pool, repo, fixtureTiers())
	t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })

	mustSchedule(t)(scheduler.Schedule(t.Context(), userID, track.ID()))

	timingtest.Until(t, 5*time.Second, fmt.Sprintf("a download_outcomes row for track %s (download.New must record outcomes in the Postgres store)", track.ID()), func() bool {
		return countAcquisitionOutcomeRows(t, pool, track.ID().String()) == 1
	})
}

type serverEventRow struct {
	eventType     string
	platform      string
	eventID       string
	correlationID string
	payload       map[string]any
}

func serverEventRows(t *testing.T, pool *pgxpool.Pool, userID ids.UserId) map[string]serverEventRow {
	t.Helper()
	rows, err := pool.Query(t.Context(),
		`SELECT event_type, platform, event_id::text, correlation_id::text, payload FROM client_events WHERE user_id = $1`, userID.UUID())
	if err != nil {
		t.Fatalf("read client_events: %v", err)
	}
	defer rows.Close()
	out := map[string]serverEventRow{}
	for rows.Next() {
		var row serverEventRow
		var correlation *string
		if err := rows.Scan(&row.eventType, &row.platform, &row.eventID, &correlation, &row.payload); err != nil {
			t.Fatalf("scan client_events: %v", err)
		}
		if correlation != nil {
			row.correlationID = *correlation
		}
		out[row.eventType] = row
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate client_events: %v", err)
	}
	return out
}

func TestCatalogAcquisition_StoresTheServerPipelineEventsOfARealAcquisition(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	userID, track := insertPendingTrack(t, pool, repo, "Fixture Song", 212)
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM client_events WHERE user_id = $1`, userID.UUID())
	})
	cfg := &config.Config{Env: "test", AcquisitionConcurrency: 1, AcquisitionUpgradeRetryAfter: time.Hour, AcquisitionDownloadConcurrency: 1, AcquisitionUpgradeConcurrency: 1, MusicDir: t.TempDir()}
	module := downloadOnPostgres(t, cfg, pool, repo, fixtureTiers())
	scheduler := module
	t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })

	mustSchedule(t)(scheduler.Schedule(t.Context(), userID, track.ID()))
	awaitReady(t, repo, track, userID)
	relay, _ := module.RelayPipelineEvents()
	timingtest.Until(t, 5*time.Second, "the relayed server pipeline events in client_events", func() bool {
		if err := relay(t.Context()); err != nil {
			t.Fatalf("relay: %v", err)
		}
		return len(serverEventRows(t, pool, userID)) >= 3
	})

	rows := serverEventRows(t, pool, userID)
	for _, name := range []string{"grade_written", "length_measured", "source_format_written", "version_checked"} {
		row, ok := rows[name]
		if !ok {
			t.Errorf("no %s row among %v", name, rows)
			continue
		}
		if row.platform != "server" || row.eventID == "" {
			t.Errorf("%s row = platform %q event_id %q, want platform server and an event id", name, row.platform, row.eventID)
		}
		if _, ok := row.payload["elapsed_ms"]; !ok {
			t.Errorf("%s payload = %v, want elapsed_ms", name, row.payload)
		}
	}
	if got := rows["source_format_written"].payload["muxed_fallback"]; got != false {
		t.Errorf("source_format_written muxed_fallback = %v, want false", got)
	}
	for _, name := range []string{"track_below_floor", "upgrade_stored", "wrong_track_window_closed"} {
		if _, ok := rows[name]; ok {
			t.Errorf("%s stored for a first acquire above the floor", name)
		}
	}
}

type sourceWithNothing struct{}

func (sourceWithNothing) Name() downloadtest.SourceName { return "nothing" }

func (sourceWithNothing) Find(context.Context, downloadtest.FindRequest) ([]downloadtest.AudioCandidate, error) {
	return nil, nil
}

func (sourceWithNothing) Fetch(context.Context, downloadtest.AudioCandidate, string) (downloadtest.FetchedAudio, error) {
	return downloadtest.FetchedAudio{}, errors.New("nothing to fetch")
}

func insertReadyTrackGradedC(t *testing.T, pool *pgxpool.Pool, repo *library.PostgresTrackRepository) (ids.UserId, ids.TrackId) {
	t.Helper()
	userID, track := insertPendingTrack(t, pool, repo, "Song", 0)
	if _, err := pool.Exec(t.Context(), `
UPDATE tracks SET acquisition_status = 'ready', audio_ref = 'stored.mp3',
	audio_source_url = 'https://www.youtube.com/watch?v=storedvid01'
WHERE id = $1`, track.ID().UUID()); err != nil {
		t.Fatalf("mark ready: %v", err)
	}
	if _, err := pool.Exec(t.Context(), `
INSERT INTO download_acquisition_evidence (track_id, grade) VALUES ($1, 'C')
ON CONFLICT (track_id) DO UPDATE SET grade = EXCLUDED.grade`, track.ID().UUID()); err != nil {
		t.Fatalf("grade the track C: %v", err)
	}
	if _, err := pool.Exec(t.Context(),
		`INSERT INTO download_jobs (track_id) VALUES ($1) ON CONFLICT (track_id) DO UPDATE SET available_at = NULL`, track.ID().UUID()); err != nil {
		t.Fatalf("unschedule the finished job: %v", err)
	}
	if _, err := pool.Exec(t.Context(), `
INSERT INTO download_upgrade_state (track_id, in_place_generation) VALUES ($1, 2)
ON CONFLICT (track_id) DO UPDATE SET in_place_generation = EXCLUDED.in_place_generation`, track.ID().UUID()); err != nil {
		t.Fatalf("seed the upgrade state: %v", err)
	}
	return userID, track.ID()
}

type upgradeJobState struct {
	Kind         string
	Queued       bool
	Leased       bool
	Claims       int
	UpgradeTries int
}

func readUpgradeJobState(t *testing.T, pool *pgxpool.Pool, trackID ids.TrackId) upgradeJobState {
	t.Helper()
	var s upgradeJobState
	err := pool.QueryRow(t.Context(), `
SELECT j.job_kind, j.available_at IS NOT NULL, j.lease_until IS NOT NULL,
	j.run_attempts, COALESCE(s.upgrade_tries, 0)
FROM download_jobs j LEFT JOIN download_upgrade_state s ON s.track_id = j.track_id
WHERE j.track_id = $1`, trackID.UUID()).Scan(&s.Kind, &s.Queued, &s.Leased, &s.Claims, &s.UpgradeTries)
	if err != nil {
		t.Fatalf("read upgrade job state: %v", err)
	}
	return s
}

func TestCatalogAcquisition_AnUpgradeWorkerClaimsAndSettlesAnEnqueuedUpgrade(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	_, trackID := insertReadyTrackGradedC(t, pool, repo)
	cfg := &config.Config{Env: "test", AcquisitionConcurrency: 1, AcquisitionUpgradeRetryAfter: time.Hour, AcquisitionDownloadConcurrency: 1, MusicDir: t.TempDir(), AcquisitionUpgradeConcurrency: 1, AcquisitionUpgradeMaxTries: 3}
	scheduler := downloadOnPostgres(t, cfg, pool, repo, downloadtest.SourceOrder{First: []downloadtest.AudioSource{sourceWithNothing{}}})
	t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })

	if _, err := pool.Exec(t.Context(), `UPDATE download_jobs SET job_kind = 'upgrade', available_at = now() WHERE track_id = $1`, trackID.UUID()); err != nil {
		t.Fatalf("enqueue the upgrade job: %v", err)
	}
	if _, err := pool.Exec(t.Context(), `NOTIFY acquisition_jobs`); err != nil {
		t.Fatalf("wake the workers: %v", err)
	}

	want := upgradeJobState{Kind: "acquire", Queued: false, Leased: false, Claims: 1, UpgradeTries: 1}
	const settleWithin = 15 * time.Second
	var got upgradeJobState
	if !timingtest.Within(settleWithin, func() bool {
		got = readUpgradeJobState(t, pool, trackID)
		return got == want
	}) {
		t.Fatalf("upgrade job of track %s after %v = %+v, want %+v (claimed once through the upgrade lane, an attempt noted, the job settled off the queue)", trackID, settleWithin, got, want)
	}
}

type sourceThatHangs struct{ started chan struct{} }

func (sourceThatHangs) Name() downloadtest.SourceName { return "hangs" }

func (s sourceThatHangs) Find(ctx context.Context, _ downloadtest.FindRequest) ([]downloadtest.AudioCandidate, error) {
	select {
	case s.started <- struct{}{}:
	default:
	}
	<-ctx.Done()
	return nil, ctx.Err()
}

func (sourceThatHangs) Fetch(context.Context, downloadtest.AudioCandidate, string) (downloadtest.FetchedAudio, error) {
	return downloadtest.FetchedAudio{}, errors.New("nothing to fetch")
}

func TestCatalogAcquisition_ShutdownCancelsAJobThatOutlivesTheConfiguredDrainBudget(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	userID, track := insertPendingTrack(t, pool, repo, "Hanging Song", 0)
	hang := sourceThatHangs{started: make(chan struct{}, 1)}
	cfg := &config.Config{Env: "test", AcquisitionConcurrency: 1, AcquisitionUpgradeRetryAfter: time.Hour, AcquisitionDownloadConcurrency: 1, AcquisitionUpgradeConcurrency: 1, MusicDir: t.TempDir(), AcquisitionDrainBudgetSeconds: 1}
	scheduler := downloadOnPostgres(t, cfg, pool, repo, downloadtest.SourceOrder{First: []downloadtest.AudioSource{hang}})
	var shutdown sync.Once
	t.Cleanup(func() { shutdown.Do(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) }) })
	mustSchedule(t)(scheduler.Schedule(t.Context(), userID, track.ID()))
	select {
	case <-hang.started:
	case <-timingtest.After(10 * time.Second):
		t.Fatal("the scheduled job never reached the source within 10s")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	start := clock.Now()
	shutdown.Do(func() { scheduler.Shutdown(ctx) })
	elapsed := clock.Now().Sub(start)

	if elapsed < time.Second {
		t.Errorf("Shutdown returned after %s, want it to give the in-flight job its 1s drain budget first", elapsed)
	}
	if elapsed > 10*time.Second {
		t.Errorf("Shutdown returned after %s, want the job cancelled once the configured 1s drain budget ran out", elapsed)
	}
}
