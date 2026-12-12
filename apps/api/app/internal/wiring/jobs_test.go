package wiring_test

import (
	"altune/api/app/internal/jobs"
	"altune/api/app/internal/wiring"
	"altune/api/platform/leader"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/config"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

type assembledRun struct {
	assembly *wiring.Assembly
	logs     *logging.Capture
}

func assembleLogging(t *testing.T, cfg *config.Config) assembledRun {
	t.Helper()
	return assembleWith(t, cfg, refuseEgress{})
}

func assembleWith(t *testing.T, cfg *config.Config, transport http.RoundTripper) assembledRun {
	t.Helper()
	return assembleOn(t, cfg, unreachablePool(t), transport)
}

func assembleOn(t *testing.T, cfg *config.Config, pool *pgxpool.Pool, transport http.RoundTripper) assembledRun {
	t.Helper()
	logs := logging.CaptureText(t, slog.LevelInfo)
	ctx, cancel := context.WithCancel(t.Context())
	assembly, err := wiring.Assemble(ctx, cfg, wiring.Handles{Pool: pool, Transport: transport, Tracker: testTracker(t)})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		assembly.Shutdown(timingtest.CleanupContext(t))
	})
	return assembledRun{assembly: assembly, logs: logs}
}

func TestBackgroundJobs_TheAssemblyStartsTheHousekeepingJobsWithTheirOldLogLines(t *testing.T) {
	logged := assembleLogging(t, jwksConfig(t)).logs.String()

	for _, want := range []string{
		`level=INFO msg="orphaned audio reconcile started" interval=10m0s` + "\n",
		`level=INFO msg="deleted identity erasure started" interval=1h0m0s` + "\n",
		`level=INFO msg="discography event prune started" interval=24h0m0s` + "\n",
		`level=INFO msg="acquisition prune started" interval=24h0m0s` + "\n",
	} {
		if !strings.Contains(logged, want) {
			t.Errorf("want %q in\n%s", want, logged)
		}
	}
}

func emptyDatabasePool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	admin := dbtest.Pool(t)
	name := pgx.Identifier{"app_test_" + strings.ReplaceAll(ids.Real().String(), "-", "")}.Sanitize()
	if _, err := admin.Exec(t.Context(), "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create an empty database: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(timingtest.CleanupContext(t), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("drop the empty database: %v", err)
		}
	})
	poolCfg := admin.Config().Copy()
	poolCfg.ConnConfig.Database = strings.Trim(name, `"`)
	pool, err := pgxpool.NewWithConfig(t.Context(), poolCfg)
	if err != nil {
		t.Fatalf("connect to the empty database: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

var migrationStatementEnd = regexp.MustCompile(`;[ \t]*\r?\n`)

func migrationStatements(migration string) []string {
	var statements []string
	start := 0
	for _, end := range migrationStatementEnd.FindAllStringIndex(migration, -1) {
		if strings.Count(migration[start:end[0]], "$$")%2 == 1 {
			continue
		}
		statements = append(statements, migration[start:end[0]])
		start = end[1]
	}
	return append(statements, migration[start:])
}

func migratedDatabasePool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := emptyDatabasePool(t)
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", "*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("find the migrations: %v (found %d)", err, len(files))
	}
	conn, err := pool.Acquire(t.Context())
	if err != nil {
		t.Fatalf("acquire a connection: %v", err)
	}
	defer conn.Release()
	for _, file := range files {
		migration, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		for _, statement := range migrationStatements(string(migration)) {
			if strings.TrimSpace(statement) == "" {
				continue
			}
			if _, err := conn.Conn().PgConn().Exec(t.Context(), statement).ReadAll(); err != nil {
				t.Fatalf("apply %s: %v", file, err)
			}
		}
	}
	return pool
}

func TestBackgroundJobs_ALeaderJobThatFailsLogsItsFailureUnderItsName(t *testing.T) {
	run := assembleOn(t, jwksConfig(t), emptyDatabasePool(t), refuseEgress{})
	const want = `level=WARN msg="deleted identity erasure failed" error=`

	if !timingtest.Within(time.Minute, func() bool { return strings.Contains(run.logs.String(), want) }) {
		t.Fatalf("no %q within a minute of leading a database with no tables:\n%s", want, run.logs.String())
	}
}

func assembledJobStarted(t *testing.T, cfg *config.Config, name jobs.Name) bool {
	t.Helper()
	return strings.Contains(assembleLogging(t, cfg).logs.String(), `msg="`+string(name)+` started"`)
}

func TestSourceCanary_NoJobWhenEveryCanariedSourceIsDisabled(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.YtMusicEnabled, cfg.YtDLPEnabled = false, false

	if assembledJobStarted(t, cfg, jobs.AcquisitionSourceCanary) {
		t.Fatal("the source canary job was registered although every canaried source is disabled")
	}
}

func TestSourceCanary_RegisteredWhenYouTubeMusicIsEnabled(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.YtMusicEnabled = true

	if !assembledJobStarted(t, cfg, jobs.AcquisitionSourceCanary) {
		t.Fatal("the source canary job was not registered although YouTube Music, and so its InnerTube probe, is enabled")
	}
}

func TestSLOEval_RegistersTheEvaluationAndTheRouteOutcomeFlushWhenOn(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.SLOEval = "on"

	got, err := wiring.SLOJobsRegistered(t.Context(), cfg, unreachablePool(t))
	if err != nil {
		t.Fatalf("SLOJobsRegistered: %v", err)
	}
	slices.Sort(got)
	want := []string{string(jobs.RouteOutcomeFlush), string(jobs.SLOLive), string(jobs.SLORollup)}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("jobs registered with SLO_EVAL=on = %v, want %v", got, want)
	}
}

func TestSLOEval_RegistersNoJobWhenOff(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.SLOEval = "off"

	got, err := wiring.SLOJobsRegistered(t.Context(), cfg, unreachablePool(t))
	if err != nil {
		t.Fatalf("SLOJobsRegistered: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("jobs registered with SLO_EVAL=off = %v, want none", got)
	}
}

func TestAcquisitionUpgrade_StartsWithAnAcquisitionSource(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.YtMusicEnabled = true
	cfg.AcquisitionUpgradePerHour, cfg.AcquisitionUpgradeConcurrency = 30, 1

	if logged := assembleLogging(t, cfg).logs.String(); !strings.Contains(logged, `msg="acquisition upgrade started"`) {
		t.Errorf("the acquisition upgrade did not start although a source wires the scheduler:\n%s", logged)
	}
}

func TestAcquisitionUpgrade_NoSchedulerStartsNoUpgrade(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.AcquisitionUpgradePerHour = 30

	if logged := assembleLogging(t, cfg).logs.String(); strings.Contains(logged, "acquisition upgrade started") {
		t.Errorf("the acquisition upgrade started without a scheduler to upgrade through:\n%s", logged)
	}
}

const jobPassWait = time.Minute

type manualTickers struct {
	mu    sync.Mutex
	ticks []chan time.Time
}

func (m *manualTickers) newTicker(time.Duration) (<-chan time.Time, func()) {
	ch := make(chan time.Time, 1)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ticks = append(m.ticks, ch)
	return ch, func() {}
}

func (m *manualTickers) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.ticks)
}

func (m *manualTickers) fire() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ch := range m.ticks {
		select {
		case ch <- clock.Now():
		default:
		}
	}
}

type alwaysLeading struct{}

func (alwaysLeading) Start(context.Context) {}

func (alwaysLeading) Await(context.Context) bool { return true }

func (alwaysLeading) Shutdown(context.Context) {}

func (alwaysLeading) Counters() leader.Counters { return leader.Counters{} }

func (alwaysLeading) LeaderContext(parent context.Context) (context.Context, context.CancelFunc, bool) {
	return parent, func() {}, true
}

type jobRig struct {
	assembly *wiring.Assembly
	logs     *logging.Capture
	tickers  *manualTickers
	operator string
}

func (r *jobRig) handler() http.Handler { return r.assembly.Handler() }

func startJobRig(t *testing.T, f jwksFixture, pool *pgxpool.Pool, redis *goredis.Client, transport http.RoundTripper) *jobRig {
	t.Helper()
	logs := logging.CaptureText(t, slog.LevelInfo)
	ctx, cancel := context.WithCancel(t.Context())
	tickers := &manualTickers{}
	assembly, err := wiring.Assemble(ctx, f.cfg, wiring.Handles{
		Pool: pool, Redis: redis, Transport: transport, Tracker: testTracker(t),
		Election: alwaysLeading{}, NewTicker: tickers.newTicker,
	})
	if err != nil {
		cancel()
		t.Fatalf("Assemble: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		assembly.Shutdown(timingtest.CleanupContext(t))
	})
	return &jobRig{assembly: assembly, logs: logs, tickers: tickers, operator: signedToken(t, f.key, f.operator)}
}

func (r *jobRig) loopJobs() []jobs.Name {
	var names []jobs.Name
	for _, h := range r.assembly.Jobs().Health() {
		if h.Name != string(jobs.StreamRecovery) {
			names = append(names, jobs.Name(h.Name))
		}
	}
	return names
}

func (r *jobRig) awaitFirstPasses(t *testing.T) {
	t.Helper()
	want := len(r.loopJobs())
	timingtest.Until(t, jobPassWait, fmt.Sprintf("the first pass of all %d looping jobs", want), func() bool { return r.tickers.count() == want })
}

func (r *jobRig) passAgain(t *testing.T, names []jobs.Name) {
	t.Helper()
	before := map[jobs.Name]background.JobHealth{}
	for _, name := range names {
		before[name] = jobHealth(t, r.assembly, name)
	}
	r.tickers.fire()
	for _, name := range names {
		timingtest.Until(t, jobPassWait, fmt.Sprintf("a second pass of %q", name), func() bool {
			h := jobHealth(t, r.assembly, name)
			return h.LastSuccess.After(before[name].LastSuccess) || h.LastFailure.After(before[name].LastFailure)
		})
	}
}

func mustExec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func rowsAsText(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) string {
	t.Helper()
	rows, err := pool.Query(t.Context(), sql, args...)
	if err != nil {
		t.Fatalf("query %q: %v", sql, err)
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			t.Fatalf("read %q: %v", sql, err)
		}
		lines = append(lines, fmt.Sprint(values...))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read %q: %v", sql, err)
	}
	return strings.Join(lines, "; ")
}

func standUpIdentityStore(t *testing.T, pool *pgxpool.Pool, live ...ids.UserId) {
	t.Helper()
	mustExec(t, pool, `CREATE SCHEMA auth; CREATE TABLE auth.users (id UUID PRIMARY KEY);
		CREATE VIEW public.auth_user_ids AS SELECT id FROM auth.users`)
	for _, user := range live {
		mustExec(t, pool, `INSERT INTO auth.users (id) VALUES ($1)`, user.UUID())
	}
}

func readTestdata(t *testing.T, path ...string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(append([]string{"..", "..", "..", "download", "internal", "adapters", "ytmsearch", "testdata"}, path...)...))
	if err != nil {
		t.Fatalf("read the canned InnerTube answer: %v", err)
	}
	return string(raw)
}

const (
	deezerChartAnswer = `{"data":[{"id":1,"title":"Chart Song","name":"Chart Artist","rank":900,"nb_fan":50}]}`
	deezerEmptyAnswer = `{"data":[]}`

	geniusArtistID = 77
	geniusSongID   = 501

	geniusSearchAnswer = `{"response":{"hits":[{"result":{"id":501,"title":"Unreleased Demo","primary_artist":{"id":77,"name":"Seed Artist"}}}]}}`
	geniusSongsAnswer  = `{"response":{"songs":[{"id":501,"title":"Unreleased Demo","url":"https://genius.test/demo","primary_artist":{"id":77,"name":"Seed Artist"}}],"next_page":null}}`
	geniusDetailAnswer = `{"response":{"song":{"media":[{"provider":"youtube","url":"https://www.youtube.com/watch?v=abcdefghijk"}]}}}`
)

type cannedProviders struct {
	innerTubeSearch string
	innerTubeNext   string
	mu              sync.Mutex
	unanswered      []string
}

func newCannedProviders(t *testing.T) *cannedProviders {
	t.Helper()
	return &cannedProviders{
		innerTubeSearch: readTestdata(t, "search_lucki_2021_vibes.json"),
		innerTubeNext:   readTestdata(t, "next_88oFlVnMEsc.json"),
	}
}

func (c *cannedProviders) answer(req *http.Request) (string, bool) {
	path := req.URL.Path
	switch req.URL.Host {
	case "api.deezer.com":
		if strings.HasPrefix(path, "/chart/0/") {
			return deezerChartAnswer, true
		}
		return deezerEmptyAnswer, true
	case "api.genius.com":
		return geniusAnswer(path)
	case "music.youtube.com":
		if strings.HasSuffix(path, "/search") {
			return c.innerTubeSearch, true
		}
		if strings.HasSuffix(path, "/next") {
			return c.innerTubeNext, true
		}
	}
	return "", false
}

func geniusAnswer(path string) (string, bool) {
	switch {
	case path == "/search":
		return geniusSearchAnswer, true
	case path == fmt.Sprintf("/artists/%d/songs", geniusArtistID):
		return geniusSongsAnswer, true
	case path == fmt.Sprintf("/songs/%d", geniusSongID):
		return geniusDetailAnswer, true
	}
	return "", false
}

func (c *cannedProviders) RoundTrip(req *http.Request) (*http.Response, error) {
	body, ok := c.answer(req)
	if !ok {
		c.mu.Lock()
		c.unanswered = append(c.unanswered, req.Method+" "+req.URL.Host+req.URL.Path)
		c.mu.Unlock()
		return nil, fmt.Errorf("test transport: no canned answer for %s %s", req.Method, req.URL.Host+req.URL.Path)
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}, nil
}

type jobWorld struct {
	pool     *pgxpool.Pool
	redis    *goredis.Client
	fixture  jwksFixture
	musicDir string

	live, gone, orphanOwner, requeueOwner, upgradeOwner, recoverOwner ids.UserId

	recoverTrack, requeueTrack, upgradeTrack, relayTrack ids.TrackId
}

func newJobWorld(t *testing.T) *jobWorld {
	t.Helper()
	f := newJWKSFixture(t)
	cfg := f.cfg
	cfg.YtMusicEnabled, cfg.YtDLPEnabled = true, true
	cfg.BehavioralRankingEnabled = true
	cfg.SLOEval = "on"
	cfg.AcquisitionUpgradePerHour = 30
	cfg.AcquisitionUpgradeMaxTries = 3
	cfg.AcquisitionUpgradeVerifyPerHour = 60
	cfg.AcquisitionLowBitrateFloorKbps = 112
	cfg.AcquisitionUpgradeRetryAfter = time.Hour
	cfg.GeniusAccessToken = "genius-token"
	cfg.GeniusUnreleasedMaxPages = 1
	cfg.GeniusUnreleasedMaxDetails = 5
	cfg.GeniusUnreleasedDetailConcurrency = 1
	cfg.GeniusUnreleasedTTL = 24 * time.Hour
	cfg.GeniusUnreleasedEmptyTTL = time.Hour
	cfg.GeniusUnreleasedJobTimeout = time.Minute
	cfg.MusicDirTimeout = 30 * time.Second
	cfg.Env = "development"
	redis := goredis.NewClient(&goredis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = redis.Close() })
	w := &jobWorld{pool: migratedDatabasePool(t), redis: redis, fixture: f, musicDir: cfg.MusicDir}
	for _, owner := range []*ids.UserId{&w.live, &w.gone, &w.orphanOwner, &w.requeueOwner, &w.upgradeOwner, &w.recoverOwner} {
		*owner = ids.NewUserId(ids.Real())
	}
	w.recoverTrack, w.requeueTrack, w.upgradeTrack, w.relayTrack = ids.NewTrackId(), ids.NewTrackId(), ids.NewTrackId(), ids.NewTrackId()
	standUpIdentityStore(t, w.pool, w.live, w.orphanOwner, w.requeueOwner, w.upgradeOwner, w.recoverOwner)
	return w
}

func (w *jobWorld) writeAudio(t *testing.T, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(w.musicDir, name), []byte("audio"), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

func (w *jobWorld) audioFiles(t *testing.T) string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(w.musicDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		rel, relErr := filepath.Rel(w.musicDir, path)
		if relErr != nil {
			t.Fatalf("relative path of %s: %v", path, relErr)
		}
		files = append(files, rel)
		return nil
	})
	if err != nil {
		t.Fatalf("list the audio files: %v", err)
	}
	slices.Sort(files)
	return fmt.Sprint(files)
}

func (w *jobWorld) seedTrack(t *testing.T, id ids.TrackId, owner ids.UserId, status, audioRef, sourceURL, evidence string) {
	t.Helper()
	mustExec(t, w.pool, `INSERT INTO tracks
		(id, user_id, title, artist, dedup_key, acquisition_status, audio_ref, audio_source_url, acquisition_evidence, acquisition_started_at)
		VALUES ($1, $2, $3, 'Seed Artist', $3, $4, NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, '')::jsonb, now() - interval '1 hour')`,
		id.UUID(), owner.UUID(), "track-"+id.String(), status, audioRef, sourceURL, evidence)
}

func (w *jobWorld) seedSearchEvent(t *testing.T, owner ids.UserId, eventType, ago, payload string) {
	t.Helper()
	mustExec(t, w.pool, `INSERT INTO search_events (user_id, event_type, query_norm, payload, occurred_at)
		VALUES ($1, $2, 'seed query', $3::jsonb, now() - $4::interval)`, owner.UUID(), eventType, payload, ago)
}

func (w *jobWorld) seedClientEvent(t *testing.T, owner ids.UserId, ago, payload string) {
	t.Helper()
	mustExec(t, w.pool, `INSERT INTO client_events (user_id, event_type, payload, occurred_at)
		VALUES ($1, 'screen_view', $2::jsonb, now() - $3::interval)`, owner.UUID(), payload, ago)
}

type jobProof struct {
	seed   func(t *testing.T)
	state  func(t *testing.T) string
	act    func(t *testing.T)
	shows  []string
	hidden []string
}

func jobProofs(w *jobWorld, rig *jobRig) map[jobs.Name]jobProof {
	return map[jobs.Name]jobProof{
		jobs.OrphanedAudioReconcile:   {seed: w.seedOrphanedAudio, state: w.orphanedAudioState, shows: []string{"orphans=[]", "files=[orphan-kept.mp3 upgrade.mp3]"}},
		jobs.DiscographyEventPrune:    {seed: w.seedStaleEvents, state: w.staleEventsState, shows: []string{"search_events/prune-new=1", "client_events/prune-new=1", "open_client_events/prune-new=1", "telemetry_refusals/prune-new=1"}, hidden: []string{"prune-old"}},
		jobs.DeletedUserDataErasure:   {seed: w.seedDeletedIdentityRows, state: w.deletedIdentityState, shows: []string{"gone{" + erasedRows + "} live{" + keptRows + "}"}},
		jobs.AcquisitionPrune:         {seed: w.seedStaleAcquisitionRows, state: w.staleAcquisitionState, shows: []string{"outcomes=[prune-new]", "rejections=[prune-new]", "sent_events=[prune-new]"}},
		jobs.PipelineEventRelay:       {seed: w.seedUnsentPipelineEvent, state: w.relayedEventState, shows: []string{"relayed=1 sent=1 pending=0"}},
		jobs.AcquisitionRequeue:       {seed: w.seedUnqueuedTrack, state: w.unqueuedTrackState, shows: []string{"jobs=1"}},
		jobs.AcquisitionUpgrade:       {seed: w.seedUpgradableTrack, state: w.upgradableTrackState, shows: []string{"jobs=1"}},
		jobs.StreamRecovery:           {seed: w.seedMissingAudioTrack, act: w.recoverMissingAudio(rig), state: w.missingAudioState, shows: []string{"audio_ref=none", "jobs=1"}},
		jobs.UnreleasedRefresh:        {seed: w.seedDueUnreleasedArtist, state: w.unreleasedState, shows: []string{"song_count=1"}},
		jobs.SpellingHintsRefresh:     {state: w.vocabularyState, shows: []string{"discovery:vocab:v1:"}},
		jobs.BehavioralRankingRefresh: {seed: w.seedListeningSignals, state: behavioralState(rig), shows: []string{"signatures=1"}},
		jobs.AcquisitionSourceCanary:  {state: canaryState(rig), shows: []string{"ok=true"}, hidden: []string{"ok=false"}},
		jobs.AlertMonitor:             {seed: w.seedZeroResultSearches, state: alertState(rig), shows: []string{"coverage_zero_result fired=1"}},
		jobs.EvalMeter:                {state: evalState(rig), shows: []string{"ran=true"}},
		jobs.RouteOutcomeFlush:        {act: w.flushProbeOutcome(rig), state: w.flushedOutcomeState, shows: []string{"probe routes=1"}},
		jobs.TelemetryRefusalFlush:    {act: w.refuseOneEvent(rig), state: w.refusalState, shows: []string{"refusal rows=1"}},
		jobs.SLOLive:                  {state: w.sloState(rig), shows: []string{"evaluating=true live=true"}},
		jobs.SLORollup:                {seed: w.seedGoodSearch, state: w.sloState(rig), shows: []string{"rollup=true", "search-fanout-cost=1/1", "search-zero-results-rare=1/1"}},
	}
}

const (
	erasedRows = "search_events=0 client_events=0 search_history=0 search_favorites=0 queue_tracks=0"
	keptRows   = "search_events=1 client_events=1 search_history=1 search_favorites=1 queue_tracks=1"
)

func (w *jobWorld) seedOrphanedAudio(t *testing.T) {
	t.Helper()
	w.writeAudio(t, "orphan-unused.mp3")
	w.writeAudio(t, "orphan-kept.mp3")
	keptBy := ids.NewTrackId()
	w.seedTrack(t, keptBy, w.orphanOwner, "ready", "orphan-kept.mp3", "", `{"grade":"A_user"}`)
	for _, ref := range []string{"orphan-unused.mp3", "orphan-kept.mp3"} {
		mustExec(t, w.pool, `INSERT INTO orphaned_audio (audio_ref, user_id, track_id) VALUES ($1, $2, $3)`, ref, w.orphanOwner.UUID(), ids.NewTrackId().UUID())
	}
}

func (w *jobWorld) orphanedAudioState(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("orphans=[%s] files=%s", rowsAsText(t, w.pool, `SELECT audio_ref FROM orphaned_audio ORDER BY audio_ref`), w.audioFiles(t))
}

func (w *jobWorld) seedStaleEvents(t *testing.T) {
	t.Helper()
	w.seedSearchEvent(t, w.live, "results_shown", "100 days", `{"seed":"prune-old"}`)
	w.seedSearchEvent(t, w.live, "discography_observed", "400 days", `{"seed":"prune-old"}`)
	w.seedSearchEvent(t, w.live, "results_shown", "0 days", `{"seed":"prune-new"}`)
	w.seedClientEvent(t, w.live, "40 days", `{"seed":"prune-old"}`)
	w.seedClientEvent(t, w.live, "0 days", `{"seed":"prune-new"}`)
	w.seedStaleRefusals(t)
	for _, ago := range []struct{ age, seed string }{{"10 days", "prune-old"}, {"0 days", "prune-new"}} {
		mustExec(t, w.pool, `INSERT INTO open_client_events (event_type, event_id, payload, occurred_at, platform, app_version)
			VALUES ('screen_view', $1, jsonb_build_object('seed', $2::text), now() - $3::interval, 'web', '1.0.0')`, ids.Real(), ago.seed, ago.age)
	}
}

func (w *jobWorld) seedStaleRefusals(t *testing.T) {
	t.Helper()
	for _, ago := range []string{"40 days", "0 days"} {
		mustExec(t, w.pool, `INSERT INTO telemetry_refusals (hour, channel, platform, reason, count)
			VALUES (date_trunc('hour', now() - $1::interval), 'client_events', 'synthetic', 'invalid', 1)`, ago)
	}
}

func (w *jobWorld) staleEventsState(t *testing.T) string {
	t.Helper()
	return rowsAsText(t, w.pool, `SELECT tbl || '/' || seed || '=' || count(*) FROM (
			SELECT 'search_events' AS tbl, payload->>'seed' AS seed FROM search_events
			UNION ALL SELECT 'client_events', payload->>'seed' FROM client_events
			UNION ALL SELECT 'open_client_events', payload->>'seed' FROM open_client_events
			UNION ALL SELECT 'telemetry_refusals', CASE WHEN hour < now() - interval '31 days' THEN 'prune-old' ELSE 'prune-new' END
				FROM telemetry_refusals WHERE platform = 'synthetic'
		) rows WHERE seed LIKE 'prune-%' GROUP BY tbl, seed ORDER BY 1`)
}

func (w *jobWorld) seedDeletedIdentityRows(t *testing.T) {
	t.Helper()
	for _, owner := range []ids.UserId{w.gone, w.live} {
		w.seedSearchEvent(t, owner, "results_shown", "0 days", `{"seed":"erase"}`)
		w.seedClientEvent(t, owner, "0 days", `{"seed":"erase"}`)
		mustExec(t, w.pool, `INSERT INTO search_history (user_id, query, query_norm) VALUES ($1, 'Erase Me', 'erase me')`, owner.UUID())
		mustExec(t, w.pool, `INSERT INTO search_favorites (user_id, kind, entity_key, title) VALUES ($1, 'artist', 'erase', 'Erase')`, owner.UUID())
		mustExec(t, w.pool, `INSERT INTO playback_queue_state (user_id, track_ids, current_idx) VALUES ($1, ARRAY['t1'], 0)`, owner.UUID())
	}
}

func (w *jobWorld) deletedIdentityState(t *testing.T) string {
	t.Helper()
	describe := func(owner ids.UserId) string {
		count := func(sql string) int {
			var n int
			if err := w.pool.QueryRow(t.Context(), sql, owner.UUID()).Scan(&n); err != nil {
				t.Fatalf("count %q: %v", sql, err)
			}
			return n
		}
		return fmt.Sprintf("search_events=%d client_events=%d search_history=%d search_favorites=%d queue_tracks=%d",
			count(`SELECT count(*) FROM search_events WHERE user_id = $1 AND payload->>'seed' = 'erase'`),
			count(`SELECT count(*) FROM client_events WHERE user_id = $1 AND payload->>'seed' = 'erase'`),
			count(`SELECT count(*) FROM search_history WHERE user_id = $1`),
			count(`SELECT count(*) FROM search_favorites WHERE user_id = $1`),
			count(`SELECT COALESCE(sum(cardinality(track_ids)), 0) FROM playback_queue_state WHERE user_id = $1`))
	}
	return fmt.Sprintf("gone{%s} live{%s}", describe(w.gone), describe(w.live))
}

const relayProbeSubject = "relay-probe"

func (w *jobWorld) relayProbeEventID() string {
	return ids.Derived(w.relayTrack.String(), "grade_written", relayProbeSubject)
}

func (w *jobWorld) seedUnsentPipelineEvent(t *testing.T) {
	t.Helper()
	mustExec(t, w.pool, `INSERT INTO download_event_outbox (event_id, user_id, track_id, name, subject, correlation, fields, occurred_at, retry_at)
		VALUES ($1, $2, $3, 'grade_written', $4, '', '{"elapsed_ms": 1, "fingerprint_result": "match", "source_kind": "upload", "verified": false, "contradicted": false}', now(), now())`,
		w.relayProbeEventID(), w.live.UUID(), w.relayTrack.UUID(), relayProbeSubject)
}

func (w *jobWorld) relayedEventState(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("relayed=%s sent=%s pending=%s",
		rowsAsText(t, w.pool, `SELECT count(*) FROM client_events WHERE user_id = $1 AND event_id = $2`, w.live.UUID(), w.relayProbeEventID()),
		rowsAsText(t, w.pool, `SELECT count(*) FROM download_event_outbox WHERE track_id = $1 AND sent_at IS NOT NULL`, w.relayTrack.UUID()),
		rowsAsText(t, w.pool, `SELECT count(*) FROM download_event_outbox WHERE track_id = $1 AND sent_at IS NULL`, w.relayTrack.UUID()))
}

func (w *jobWorld) seedStaleAcquisitionRows(t *testing.T) {
	t.Helper()
	for _, row := range []struct{ age, seed string }{{"100 days", "prune-old"}, {"0 days", "prune-new"}} {
		mustExec(t, w.pool, `INSERT INTO download_event_outbox (event_id, user_id, track_id, name, subject, correlation, fields, occurred_at, retry_at, sent_at)
			VALUES ($1, $2, $3, 'grade_written', $4, '', '{}', now() - $5::interval, now() - $5::interval, now() - $5::interval)`,
			ids.Derived(row.seed), w.live.UUID(), ids.NewTrackId().UUID(), row.seed, row.age)
		mustExec(t, w.pool, `INSERT INTO download_outcomes (track_id, outcome, reason, elapsed_ms, completed_at)
			VALUES ($1, 'failed', '', 1, now() - $2::interval)`, row.seed, row.age)
		mustExec(t, w.pool, `INSERT INTO download_rejections (track_id, source_key, reason, rejected_at)
			VALUES ($1, 'source', 'seed', now() - $2::interval)`, row.seed, row.age)
	}
}

func (w *jobWorld) staleAcquisitionState(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("outcomes=[%s] rejections=[%s] sent_events=[%s]",
		rowsAsText(t, w.pool, `SELECT track_id FROM download_outcomes WHERE track_id LIKE 'prune-%' ORDER BY track_id`),
		rowsAsText(t, w.pool, `SELECT track_id FROM download_rejections WHERE track_id LIKE 'prune-%' ORDER BY track_id`),
		rowsAsText(t, w.pool, `SELECT subject FROM download_event_outbox WHERE subject LIKE 'prune-%' ORDER BY subject`))
}

func (w *jobWorld) seedUnqueuedTrack(t *testing.T) {
	t.Helper()
	w.seedTrack(t, w.requeueTrack, w.requeueOwner, "pending", "", "", "")
}

func (w *jobWorld) unqueuedTrackState(t *testing.T) string {
	t.Helper()
	return "jobs=" + rowsAsText(t, w.pool, `SELECT count(*) FROM download_jobs WHERE track_id = $1`, w.requeueTrack.UUID())
}

func (w *jobWorld) seedUpgradableTrack(t *testing.T) {
	t.Helper()
	w.writeAudio(t, "upgrade.mp3")
	w.seedTrack(t, w.upgradeTrack, w.upgradeOwner, "ready", "upgrade.mp3", "https://source.test/upgrade", `{"grade":"D"}`)
}

func (w *jobWorld) upgradableTrackState(t *testing.T) string {
	t.Helper()
	return "jobs=" + rowsAsText(t, w.pool, `SELECT count(*) FROM download_jobs WHERE track_id = $1`, w.upgradeTrack.UUID())
}

func (w *jobWorld) seedMissingAudioTrack(t *testing.T) {
	t.Helper()
	w.seedTrack(t, w.recoverTrack, w.recoverOwner, "ready", "recover-missing.mp3", "", `{"grade":"A_user"}`)
}

func (w *jobWorld) recoverMissingAudio(rig *jobRig) func(t *testing.T) {
	return func(t *testing.T) {
		t.Helper()
		token := signedToken(t, w.fixture.key, w.recoverOwner.UUID())
		code := postAs(t, rig.handler(), "/v1/tracks/"+w.recoverTrack.String()+"/audio/recover", token, "")
		if code != http.StatusAccepted {
			t.Fatalf("POST audio/recover = %d, want 202", code)
		}
	}
}

func (w *jobWorld) missingAudioState(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("track{audio_ref=%s} jobs=%s",
		rowsAsText(t, w.pool, `SELECT COALESCE(audio_ref, 'none') FROM tracks WHERE id = $1`, w.recoverTrack.UUID()),
		rowsAsText(t, w.pool, `SELECT count(*) FROM download_jobs WHERE track_id = $1`, w.recoverTrack.UUID()))
}

func (w *jobWorld) seedDueUnreleasedArtist(t *testing.T) {
	t.Helper()
	mustExec(t, w.pool, `INSERT INTO unreleased_artists (provider, external_id, name) VALUES ('deezer', '42', 'Seed Artist')`)
}

func (w *jobWorld) unreleasedState(t *testing.T) string {
	t.Helper()
	return rowsAsText(t, w.pool, `SELECT 'built=' || COALESCE(built_at::text, '') || ' complete=' || complete || ' song_count=' || song_count || ' songs=' ||
		(SELECT count(*) FROM unreleased_songs s WHERE s.provider = a.provider AND s.external_id = a.external_id)
		FROM unreleased_artists a WHERE provider = 'deezer' AND external_id = '42'`)
}

func (w *jobWorld) vocabularyState(t *testing.T) string {
	t.Helper()
	keys, err := w.redis.Keys(t.Context(), "discovery:vocab:v1:*").Result()
	if err != nil {
		t.Fatalf("list the vocabulary keys: %v", err)
	}
	slices.Sort(keys)
	var lines []string
	for _, key := range keys {
		lines = append(lines, key+"="+w.redisValue(t, key))
	}
	return strings.Join(lines, "\n")
}

func (w *jobWorld) redisValue(t *testing.T, key string) string {
	t.Helper()
	kind, err := w.redis.Type(t.Context(), key).Result()
	if err != nil {
		t.Fatalf("type of %s: %v", key, err)
	}
	var value any
	switch kind {
	case "string":
		value, err = w.redis.Get(t.Context(), key).Result()
	case "hash":
		value, err = w.redis.HGetAll(t.Context(), key).Result()
	case "set":
		var members []string
		members, err = w.redis.SMembers(t.Context(), key).Result()
		slices.Sort(members)
		value = members
	case "zset":
		value, err = w.redis.ZRangeWithScores(t.Context(), key, 0, -1).Result()
	default:
		t.Fatalf("vocabulary key %s has the unexpected type %s", key, kind)
	}
	if err != nil {
		t.Fatalf("read %s: %v", key, err)
	}
	return fmt.Sprint(value)
}

func (w *jobWorld) seedListeningSignals(t *testing.T) {
	t.Helper()
	w.seedSearchEvent(t, w.live, "search_performed", "10 seconds", `{"shown_signatures":["signature-a"],"seed":"listening"}`)
	w.seedSearchEvent(t, w.live, "play", "0 seconds", `{"result_signature":"signature-a","seed":"listening"}`)
}

var scoresRefreshed = regexp.MustCompile(`msg=discovery\.behavioral_scores_refreshed consumer=\S+ signatures=(\d+)`)

func behavioralState(rig *jobRig) func(t *testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		all := scoresRefreshed.FindAllStringSubmatch(rig.logs.String(), -1)
		if len(all) == 0 {
			return "no refresh logged"
		}
		return "signatures=" + all[len(all)-1][1]
	}
}

var canaryResult = regexp.MustCompile(`msg=acquisition\.source_canary source=(\S+) ok=(true|false)`)

func canaryState(rig *jobRig) func(t *testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		seen := map[string]bool{}
		for _, m := range canaryResult.FindAllStringSubmatch(rig.logs.String(), -1) {
			seen["source="+m[1]+" ok="+m[2]] = true
		}
		var lines []string
		for line := range seen {
			lines = append(lines, line)
		}
		slices.Sort(lines)
		return strings.Join(lines, "; ")
	}
}

func (w *jobWorld) seedZeroResultSearches(t *testing.T) {
	t.Helper()
	for range 26 {
		w.seedSearchEvent(t, w.live, "search_performed", "1 minute", `{"zero_result":true,"seed":"alert"}`)
	}
}

func alertState(rig *jobRig) func(t *testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		code, body := getAs(t, rig.handler(), "/observe/metrics/live", rig.operator)
		if code != http.StatusOK {
			t.Fatalf("GET /observe/metrics/live = %d: %s", code, body)
		}
		var live struct {
			AlertMonitor map[string]any `json:"alert_monitor"`
		}
		if err := json.Unmarshal(body, &live); err != nil {
			t.Fatalf("decode the live metrics: %v", err)
		}
		monitor := live.AlertMonitor
		for _, moment := range []string{"last_pass", "last_notify_ok_at", "last_notify_error_at"} {
			delete(monitor, moment)
		}
		encoded, err := json.Marshal(monitor)
		if err != nil {
			t.Fatalf("encode the alert monitor stats: %v", err)
		}
		return fmt.Sprintf("coverage_zero_result fired=%d monitor=%s", strings.Count(rig.logs.String(), "msg=alert.fired key=coverage_zero_result"), encoded)
	}
}

func evalState(rig *jobRig) func(t *testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		code, body := getAs(t, rig.handler(), "/observe/eval", rig.operator)
		if code != http.StatusOK {
			t.Fatalf("GET /observe/eval = %d: %s", code, body)
		}
		var status map[string]any
		if err := json.Unmarshal(body, &status); err != nil {
			t.Fatalf("decode the eval status: %v", err)
		}
		delete(status, "last_run")
		encoded, err := json.Marshal(status)
		if err != nil {
			t.Fatalf("encode the eval status: %v", err)
		}
		state, _ := status["state"].(string)
		return fmt.Sprintf("ran=%t status=%s", state == "ok" || state == "regression", encoded)
	}
}

const sloProofVersion = "slo-proof"

const flushProbePath = "/observe/metrics/live"

func (w *jobWorld) flushProbeOutcome(rig *jobRig) func(t *testing.T) {
	return func(t *testing.T) {
		t.Helper()
		if code, body := getAs(t, rig.handler(), flushProbePath, rig.operator); code != http.StatusOK {
			t.Fatalf("GET %s = %d: %s", flushProbePath, code, body)
		}
		rig.passAgain(t, []jobs.Name{jobs.RouteOutcomeFlush})
	}
}

func (w *jobWorld) flushedOutcomeState(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("probe routes=%s", rowsAsText(t, w.pool, `SELECT count(DISTINCT route)::text FROM route_outcomes WHERE route LIKE '%metrics/live%'`))
}

func (w *jobWorld) refuseOneEvent(rig *jobRig) func(t *testing.T) {
	return func(t *testing.T) {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/telemetry/events", strings.NewReader("{}"))
		req.RemoteAddr = "192.0.2.1:1234"
		req.Header.Set("X-Altune-Platform", "web")
		rec := httptest.NewRecorder()
		rig.handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("POST /v1/telemetry/events with no token = %d, want 401", rec.Code)
		}
		rig.passAgain(t, []jobs.Name{jobs.TelemetryRefusalFlush})
	}
}

func (w *jobWorld) refusalState(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("refusal rows=%s", rowsAsText(t, w.pool, `SELECT count(*)::text FROM telemetry_refusals
		WHERE channel = 'client_events' AND platform = 'web' AND reason = 'unauthorized'`))
}

func (w *jobWorld) seedGoodSearch(t *testing.T) {
	t.Helper()
	mustExec(t, w.pool, `INSERT INTO search_events (user_id, event_type, query_norm, payload, occurred_at, platform, app_version)
		VALUES ($1, 'results_shown', 'seed query', '{"provider_calls":1,"requests":1,"partial":false,"zero_results":false}'::jsonb, now() - interval '1 hour', 'ios', $2)`,
		w.upgradeOwner.UUID(), sloProofVersion)
}

func (w *jobWorld) sloState(rig *jobRig) func(t *testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		code, body := getAs(t, rig.handler(), "/observe/slos", rig.operator)
		if code != http.StatusOK {
			t.Fatalf("GET /observe/slos = %d: %s", code, body)
		}
		var report struct {
			Evaluating   bool  `json:"evaluating"`
			LastLiveMs   int64 `json:"last_live_ms"`
			LastRollupMs int64 `json:"last_rollup_ms"`
		}
		if err := json.Unmarshal(body, &report); err != nil {
			t.Fatalf("decode the slo report: %v", err)
		}
		return fmt.Sprintf("evaluating=%t live=%t rollup=%t daily=[%s]", report.Evaluating, report.LastLiveMs > 0, report.LastRollupMs > 0,
			rowsAsText(t, w.pool, `SELECT slo || '=' || good || '/' || total FROM slo_daily WHERE app_version = $1 ORDER BY 1`, sloProofVersion))
	}
}

func postAs(t *testing.T, h http.Handler, path, token, body string) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.RemoteAddr = "192.0.2.1:1234"
	req.Header.Set("Authorization", "Bearer "+token)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestBackgroundJobs_EveryRegisteredJobLeavesTheSameStateWhenRunTwice(t *testing.T) {
	w := newJobWorld(t)
	rig := &jobRig{}
	proofs := jobProofs(w, rig)
	for _, proof := range proofs {
		if proof.seed != nil {
			proof.seed(t)
		}
	}
	*rig = *startJobRig(t, w.fixture, w.pool, w.redis, newCannedProviders(t))
	if gaps := registryGaps(rig, proofs); len(gaps) > 0 {
		t.Fatal(strings.Join(gaps, "\n"))
	}
	rig.awaitFirstPasses(t)
	runActs(t, proofs)
	first := snapshotStates(t, proofs)
	for _, problem := range firstPassProblems(proofs, first) {
		t.Error(problem)
	}
	rig.passAgain(t, loopingNames(proofs))
	runActs(t, proofs)
	second := snapshotStates(t, proofs)
	for name, state := range first {
		if second[name] != state {
			t.Errorf("%q changed its end state on the second run:\nfirst:  %s\nsecond: %s", name, state, second[name])
		}
	}
	for _, name := range loopingNames(proofs) {
		if h := jobHealth(t, rig.assembly, name); h.Failures != 0 || h.LastSuccess.IsZero() {
			t.Errorf("%q health after two passes = %+v, want no failure and a recorded success", name, h)
		}
	}
}

func registryGaps(rig *jobRig, proofs map[jobs.Name]jobProof) []string {
	var gaps []string
	registered := map[jobs.Name]bool{}
	for _, h := range rig.assembly.Jobs().Health() {
		registered[jobs.Name(h.Name)] = true
		if _, ok := proofs[jobs.Name(h.Name)]; !ok {
			gaps = append(gaps, fmt.Sprintf("job %q is registered but has no row in the idempotency table", h.Name))
		}
	}
	for name := range proofs {
		if !registered[name] {
			gaps = append(gaps, fmt.Sprintf("the idempotency table has a row for %q, which no job registers", name))
		}
	}
	return gaps
}

func loopingNames(proofs map[jobs.Name]jobProof) []jobs.Name {
	var names []jobs.Name
	for name, proof := range proofs {
		if proof.act == nil {
			names = append(names, name)
		}
	}
	return names
}

func runActs(t *testing.T, proofs map[jobs.Name]jobProof) {
	t.Helper()
	for _, proof := range proofs {
		if proof.act != nil {
			proof.act(t)
		}
	}
}

func snapshotStates(t *testing.T, proofs map[jobs.Name]jobProof) map[jobs.Name]string {
	t.Helper()
	states := map[jobs.Name]string{}
	for name, proof := range proofs {
		states[name] = proof.state(t)
	}
	return states
}

func firstPassProblems(proofs map[jobs.Name]jobProof, states map[jobs.Name]string) []string {
	var problems []string
	for name, proof := range proofs {
		for _, want := range proof.shows {
			if !strings.Contains(states[name], want) {
				problems = append(problems, fmt.Sprintf("%q: after the first run the state is\n%s\nwant it to show %q", name, states[name], want))
			}
		}
		for _, unwanted := range proof.hidden {
			if strings.Contains(states[name], unwanted) {
				problems = append(problems, fmt.Sprintf("%q: after the first run the state is\n%s\nwant it without %q", name, states[name], unwanted))
			}
		}
	}
	return problems
}

func (w *jobWorld) recordEventsThroughTheRoutes(t *testing.T, rig *jobRig, owner ids.UserId) {
	t.Helper()
	token := signedToken(t, w.fixture.key, owner.UUID())
	telemetry := fmt.Sprintf(`{"type":"screen_view","event_id":%q,"correlation_id":%q,"client_occurred_at":"2026-01-02T03:04:05Z","payload":{}}`,
		ids.Real().String(), ids.Real().String())
	discovery := fmt.Sprintf(`{"type":"screen_view","event_id":%q}`, ids.Real().String())
	for path, body := range map[string]string{"/v1/telemetry/events": telemetry, "/v1/discovery/events": discovery} {
		if code := postAs(t, rig.handler(), path, token, body); code != http.StatusNoContent {
			t.Fatalf("POST %s as %s = %d, want 204", path, owner, code)
		}
	}
}

func (w *jobWorld) storedEventRows(t *testing.T, owner ids.UserId) string {
	t.Helper()
	return rowsAsText(t, w.pool, `SELECT 'client_events=' || (SELECT count(*) FROM client_events WHERE user_id = $1)
		|| ' search_events=' || (SELECT count(*) FROM search_events WHERE user_id = $1)`, owner.UUID())
}

func TestDeletedIdentityErasure_DeletingAnAccountPurgesItsClientAndSearchEvents(t *testing.T) {
	w := newJobWorld(t)
	mustExec(t, w.pool, `INSERT INTO auth.users (id) VALUES ($1)`, w.gone.UUID())
	rig := startJobRig(t, w.fixture, w.pool, w.redis, newCannedProviders(t))
	rig.awaitFirstPasses(t)
	w.recordEventsThroughTheRoutes(t, rig, w.gone)
	w.recordEventsThroughTheRoutes(t, rig, w.live)
	const recorded = "client_events=1 search_events=1"
	if got := w.storedEventRows(t, w.gone); got != recorded {
		t.Fatalf("the account to delete stored %q through the routes, want %q", got, recorded)
	}
	mustExec(t, w.pool, `DELETE FROM auth.users WHERE id = $1`, w.gone.UUID())

	rig.passAgain(t, []jobs.Name{jobs.DeletedUserDataErasure})

	if got := w.storedEventRows(t, w.gone); got != "client_events=0 search_events=0" {
		t.Errorf("the deleted account still has %q after the erasure job", got)
	}
	if got := w.storedEventRows(t, w.live); got != recorded {
		t.Errorf("the live account has %q after the erasure job, want %q untouched", got, recorded)
	}
}
