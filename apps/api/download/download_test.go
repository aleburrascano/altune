package download_test

import (
	"altune/api/download"
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/fakesources"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/savedlink"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/adapters/youtubemusic"
	"altune/api/download/internal/adapters/ytdlp"
	"altune/api/download/internal/adapters/ytmsearch"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/platform/outbound"
	"altune/api/platform/outbound/outboundtest"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/correlation"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/random"
	"altune/api/shared/requestuser"
	"altune/api/shared/timingtest"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-chi/chi/v5"
	goredis "github.com/redis/go-redis/v9"
)

func fixtureTiers() downloadtest.SourceOrder {
	return downloadtest.SourceOrder{
		First:    []downloadtest.AudioSource{downloadtest.NewArtTrackSource(downloadtest.Clip)},
		Fallback: []downloadtest.AudioSource{downloadtest.NewUploadSource(downloadtest.Clip)},
	}
}

type orphanSink struct{}

func (orphanSink) RecordOrphanedAudio(context.Context, core.OrphanedAudio) error { return nil }

type verdictSink struct{}

func (verdictSink) LockCheckedFile(ids.TrackId, core.AudioRef) database.Step {
	return database.StepOf(database.NoTxWork)
}

func (verdictSink) MirrorInPlaceVerdict(ids.TrackId, core.InPlaceRecord, core.Grade) database.Step {
	return database.StepOf(database.NoTxWork)
}

func newClient(_ string, policy outbound.Policy, transport http.RoundTripper) *http.Client {
	return &http.Client{Timeout: policy.Timeout, Transport: transport}
}

func offlineDeps(cfg download.Settings, sources downloadtest.SourceOrder) download.Deps {
	cfg.AcquisitionConcurrency = cmp.Or(cfg.AcquisitionConcurrency, 1)
	cfg.AcquisitionUpgradeRetryAfter = cmp.Or(cfg.AcquisitionUpgradeRetryAfter, time.Hour)
	cfg.AcquisitionDeezerPreviewTimeout = time.Second
	return download.Deps{
		Settings:          cfg,
		Transport:         outbound.DefaultTransport(),
		Database:          memory.NewDatabase(downloadtest.FixedNow),
		InPlaceVerdicts:   verdictSink{},
		Events:            events.NoopPublisher(),
		PipelineEvents:    downloadtest.NewPipelineEvents(),
		NewClient:         newClient,
		Library:           memory.NewLibrary(),
		AudioStore:        memory.NewAudioStore(),
		StoredAudio:       memory.NoopStoredAudioReader(),
		Orphans:           orphanSink{},
		RecordingResolver: download.NoopRecordingResolver(),
		RecordingLookup:   download.NoopRecordingLookup(),
		Rerecordings:      download.NoopRerecordingFinder(),
		Sources:           sources,
		Now:               downloadtest.FixedNow,
		Sleep:             downloadtest.InstantSleep,
		NewTimer:          clock.NewTimer,
		NewTimeout:        clock.NewTimeout,
		NewTicker:         clock.NewTicker,
		Random:            random.Real,
	}
}

func newOfflineModule(t *testing.T, cfg download.Settings, sources downloadtest.SourceOrder) *download.Module {
	t.Helper()
	return newModuleOn(t, offlineDeps(cfg, sources))
}

func knownTrack(t *testing.T, database ports.Database) ids.TrackId {
	t.Helper()
	tracks, ok := database.(interface{ AddTrack(id ids.TrackId) })
	if !ok {
		t.Fatalf("database = %T, want one that a test can tell of a track", database)
	}
	id := ids.NewTrackId()
	tracks.AddTrack(id)
	return id
}

func newModuleOn(t *testing.T, deps download.Deps) *download.Module {
	t.Helper()
	module, err := download.New(t.Context(), deps)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if module.Status(t.Context()).Workers == 0 {
		t.Fatal("New with sources and an audio store left acquisition off")
	}
	t.Cleanup(func() { module.Shutdown(timingtest.CleanupContext(t)) })
	return module
}

func TestNew_RefusesAMissingTransport(t *testing.T) {
	deps := offlineDeps(download.Settings{Env: "test", AcquisitionDownloadConcurrency: 1}, fixtureTiers())
	deps.Transport = nil

	module, err := download.New(t.Context(), deps)

	if err == nil || module != nil || !strings.Contains(err.Error(), "Transport") {
		t.Fatalf("New = %v, %v, want an error naming the missing transport and no module", module, err)
	}
}

func TestNew_RefusesAMissingCollaboratorInsteadOfPanickingLater(t *testing.T) {
	cases := map[string]func(*download.Deps){
		"events":        func(d *download.Deps) { d.Events = nil },
		"client":        func(d *download.Deps) { d.NewClient = nil },
		"library":       func(d *download.Deps) { d.Library = nil },
		"orphans":       func(d *download.Deps) { d.Orphans = nil },
		"stored":        func(d *download.Deps) { d.StoredAudio = nil },
		"resolver":      func(d *download.Deps) { d.RecordingResolver = nil },
		"lookup":        func(d *download.Deps) { d.RecordingLookup = nil },
		"rerecording":   func(d *download.Deps) { d.Rerecordings = nil },
		"clock":         func(d *download.Deps) { d.Now = nil },
		"sleeper":       func(d *download.Deps) { d.Sleep = nil },
		"timeout clock": func(d *download.Deps) { d.NewTimeout = nil },
		"timer":         func(d *download.Deps) { d.NewTimer = nil },
		"ticker":        func(d *download.Deps) { d.NewTicker = nil },
		"random":        func(d *download.Deps) { d.Random = nil },
	}
	for name, drop := range cases {
		t.Run(name, func(t *testing.T) {
			deps := offlineDeps(download.Settings{Env: "test", AcquisitionDownloadConcurrency: 1}, fixtureTiers())
			drop(&deps)

			if module, err := download.New(t.Context(), deps); err == nil || module != nil {
				t.Errorf("New = %v, %v, want a refusal", module, err)
			}
		})
	}
}

func TestNew_RefusesASettingThatWouldStopWorkSilently(t *testing.T) {
	cases := map[string]struct {
		unset func(*download.Settings)
		want  string
	}{
		"download workers":        {func(s *download.Settings) { s.AcquisitionConcurrency = 0 }, "at least one worker"},
		"wait before a new retry": {func(s *download.Settings) { s.AcquisitionUpgradeRetryAfter = 0 }, "positive wait"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			deps := offlineDeps(download.Settings{Env: "test", AcquisitionDownloadConcurrency: 1, AcquisitionUpgradeConcurrency: 1, AcquisitionUpgradeMaxTries: 1}, fixtureTiers())
			tc.unset(&deps.Settings)

			module, err := download.New(t.Context(), deps)

			if module != nil {
				module.Shutdown(timingtest.CleanupContext(t))
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("New = %v, want a refusal that says %q", err, tc.want)
			}
		})
	}
}

func TestNew_RefusesAMissingDatabaseOrVerdictsAndNamesIt(t *testing.T) {
	cases := map[string]struct {
		drop func(*download.Deps)
		want string
	}{
		"no database": {func(d *download.Deps) { d.Database = nil }, "Deps.Database"},
		"nil pool":    {func(d *download.Deps) { d.Database = download.NewDatabase(nil) }, "Deps.Database"},
		"no verdicts": {func(d *download.Deps) { d.InPlaceVerdicts = nil }, "Deps.InPlaceVerdicts"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			deps := offlineDeps(download.Settings{Env: "test", AcquisitionDownloadConcurrency: 1}, fixtureTiers())
			c.drop(&deps)

			module, err := download.New(t.Context(), deps)

			if err == nil || module != nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("New = %v, %v, want an error naming %s and no module", module, err, c.want)
			}
		})
	}
}

func TestNew_WithoutAnAudioStoreBuildsAModuleWithAcquisitionOff(t *testing.T) {
	deps := offlineDeps(download.Settings{Env: "test", AcquisitionDownloadConcurrency: 1}, fixtureTiers())
	deps.AudioStore = nil

	module, err := download.New(t.Context(), deps)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if outcome, err := module.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != download.ScheduleAccepted {
		t.Errorf("Schedule = %v, %v with acquisition off, want ScheduleAccepted so the track waits for a module that downloads", outcome, err)
	}
	if status := module.Status(t.Context()); !reflect.DeepEqual(status, download.Status{}) {
		t.Errorf("Status = %+v, want the zero status with acquisition off", status)
	}
	if plan, _ := module.PlanUpgrades(); plan != nil {
		t.Error("upgrade plan exists with acquisition off, want none")
	}
	if requeue, _ := module.RequeueUnqueued(); requeue != nil {
		t.Error("requeue job exists with acquisition off, want none")
	}
	module.Shutdown(t.Context())
	router := chi.NewRouter()
	module.MountRoutes(router)
	if len(router.Routes()) != 0 {
		t.Errorf("routes = %v, want none with acquisition off", router.Routes())
	}
}

func TestNew_AUsersQueueHasNoDepthLimitAndLeavesRoomForOthers(t *testing.T) {
	const concurrency = 2
	const burst = concurrency*4 + 5
	deps := offlineDeps(download.Settings{AcquisitionDownloadConcurrency: 1, AcquisitionConcurrency: concurrency}, fixtureTiers())
	s := newModuleOn(t, deps)

	userA := ids.NewUserId(ids.Real())
	for i := 0; i < burst; i++ {
		if outcome, err := s.Schedule(t.Context(), userA, knownTrack(t, deps.Database)); err != nil || outcome != download.ScheduleAccepted {
			t.Fatalf("schedule %d of %d for one user: err = %v, %v, want ScheduleAccepted", i+1, burst, outcome, err)
		}
	}
	if outcome, err := s.Schedule(t.Context(), ids.NewUserId(ids.Real()), knownTrack(t, deps.Database)); err != nil || outcome != download.ScheduleAccepted {
		t.Fatalf("schedule for second principal: err = %v, %v, want ScheduleAccepted", outcome, err)
	}
}

func TestNew_AcquisitionPausedStartsPaused(t *testing.T) {
	s := newOfflineModule(t, download.Settings{AcquisitionDownloadConcurrency: 1, AcquisitionPaused: true}, fixtureTiers())

	if !s.Status(t.Context()).Paused {
		t.Fatal("Status().Paused = false straight out of New, want true so no worker claims before the startup switches apply")
	}
}

func TestNew_ReportsFingerprintingReadyOnlyWithAnAcoustIDKey(t *testing.T) {
	binDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(binDir, "fpcalc"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write fpcalc stub: %v", err)
	}
	tests := []struct {
		name string
		key  string
		want bool
	}{
		{name: "no key", key: "", want: false},
		{name: "a key", key: "acoustid-test-key", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newOfflineModule(t, download.Settings{AcquisitionDownloadConcurrency: 1, FFmpegLocation: binDir, AcoustIDAPIKey: tt.key}, fixtureTiers())

			if got := s.Status(t.Context()).Verification.Fpcalc; got != tt.want {
				t.Errorf("Status().Verification.Fpcalc = %v with fpcalc installed and AcoustID key %q, want %v", got, tt.key, tt.want)
			}
		})
	}
}

func liveSources(t *testing.T, cfg download.Settings) downloadtest.SourceOrder {
	t.Helper()
	cfg.AcquisitionFileHostPageTimeout = time.Second
	sources, err := download.LiveSources(t.Context(), download.SourceDeps{Settings: cfg, Transport: outbound.DefaultTransport(), NewClient: newClient, Now: downloadtest.FixedNow, Sleep: downloadtest.InstantSleep})
	if err != nil {
		t.Fatalf("LiveSources: %v", err)
	}
	return sources
}

func TestLiveSources_EachSourceFollowsItsSwitch(t *testing.T) {
	tests := []struct {
		name        string
		ytMusic     bool
		ytDlp       bool
		wantYtMusic bool
		wantYtDlp   bool
	}{
		{name: "both enabled (preserves current behavior)", ytMusic: true, ytDlp: true, wantYtMusic: true, wantYtDlp: true},
		{name: "ytmusic disabled", ytMusic: false, ytDlp: true, wantYtMusic: false, wantYtDlp: true},
		{name: "ytdlp disabled", ytMusic: true, ytDlp: false, wantYtMusic: true, wantYtDlp: false},
		{name: "both disabled", ytMusic: false, ytDlp: false, wantYtMusic: false, wantYtDlp: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sources := liveSources(t, download.Settings{YtMusicEnabled: tt.ytMusic, YtDLPEnabled: tt.ytDlp})
			names := sourceNames(sources.All())

			if got := containsSource(names, youtubemusic.SourceName); got != tt.wantYtMusic {
				t.Errorf("ytmusic present = %v, want %v (sources=%v)", got, tt.wantYtMusic, names)
			}
			if got := containsSource(names, ytdlp.SourceName); got != tt.wantYtDlp {
				t.Errorf("ytdlp present = %v, want %v (sources=%v)", got, tt.wantYtDlp, names)
			}
		})
	}
}

func TestLiveSources_WithEverySourceSwitchedOffTheCatalogLinkIsNotAddedAlone(t *testing.T) {
	tiers := liveSources(t, download.Settings{})

	if names := sourceNames(tiers.All()); len(names) != 0 {
		t.Errorf("sources = %v with YTMUSIC_ENABLED and YTDLP_ENABLED off, want none", names)
	}
}

func TestLiveSources_YouTubeMusicSearchRunsFirstAndYtDlpIsTheFallback(t *testing.T) {
	tiers := liveSources(t, download.Settings{YtMusicEnabled: true, YtDLPEnabled: true})

	first, fallback := sourceNames(tiers.First), sourceNames(tiers.Fallback)
	if !containsSource(first, youtubemusic.SourceName) || !containsSource(first, ytmsearch.SourceName) {
		t.Errorf("first tier = %v, want the catalog id and the songs search", first)
	}
	if len(fallback) != 1 || fallback[0] != ytdlp.SourceName {
		t.Errorf("fallback = %v, want only ytdlp", fallback)
	}
}

func TestLiveSources_TheSongsSearchOutranksTheCatalogLinkForTheSameVideo(t *testing.T) {
	tiers := liveSources(t, download.Settings{YtMusicEnabled: true, YtDLPEnabled: true})
	first := sourceNames(tiers.First)

	if len(first) != 3 || first[0] != savedlink.SourceName || first[1] != ytmsearch.SourceName || first[2] != youtubemusic.SourceName {
		t.Errorf("first tier = %v, want [%s %s %s]: duplicates keep the earlier source, and only the songs search carries the video's own length",
			first, savedlink.SourceName, ytmsearch.SourceName, youtubemusic.SourceName)
	}
}

func writeStubYtDlp(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "yt-dlp"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write the stub yt-dlp: %v", err)
	}
}

func TestNew_ReportsWhetherYtDlpIsInstalled(t *testing.T) {
	for _, tt := range []struct {
		name      string
		installed bool
	}{
		{name: "no binary on PATH", installed: false},
		{name: "a runnable yt-dlp on PATH", installed: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			bin := t.TempDir()
			if tt.installed {
				writeStubYtDlp(t, bin)
			}
			t.Setenv("PATH", bin)

			tiers := liveSources(t, download.Settings{YtDLPEnabled: true})
			if names := sourceNames(tiers.All()); !containsSource(names, ytdlp.SourceName) {
				t.Errorf("sources %v, want the yt-dlp source wired whether or not the binary is found", names)
			}
			s := newOfflineModule(t, download.Settings{AcquisitionDownloadConcurrency: 1}, tiers)

			if got := s.Status(t.Context()).Verification.Downloader; got != tt.installed {
				t.Errorf("Status().Verification.YtDlp = %v, want %v", got, tt.installed)
			}
		})
	}
}

func TestYouTubeDownloader_PassesTheConfiguredRemoteComponentsToYtDlp(t *testing.T) {
	bin := t.TempDir()
	argv := filepath.Join(t.TempDir(), "argv.txt")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argv + "\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "yt-dlp"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	dbtest.PrependPath(t, bin)

	_, _ = download.NewYouTubeDownloader(download.Settings{YtDLPJSRuntime: "node", YtDLPRemoteComponents: "ejs:npm"}, downloadtest.FixedNow, downloadtest.InstantSleep).Download(t.Context(), "https://youtube.com/watch?v=1", t.TempDir())

	raw, err := os.ReadFile(argv)
	if err != nil {
		t.Fatalf("the fake yt-dlp never ran: %v", err)
	}
	if !strings.Contains(string(raw), "--remote-components\nejs:npm\n") {
		t.Errorf("yt-dlp argv = %q, want --remote-components ejs:npm from the configuration", raw)
	}
}

type firstSignInError struct {
	Environment string `json:"environment"`
	Run         string `json:"run"`
}

func botCheckedJar(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "yt-dlp"), []byte("#!/bin/sh\necho \"ERROR: [youtube] x: Sign in to confirm you're not a bot.\" >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	dbtest.PrependPath(t, bin)
	jar := filepath.Join(t.TempDir(), "cookies.txt")
	if err := os.WriteFile(jar, []byte("# Netscape HTTP Cookie File\n.youtube.com\tTRUE\t/\tTRUE\t1999999999\tLOGIN_INFO\tl\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return jar
}

func readFirstSignInError(t *testing.T, jar string) *firstSignInError {
	t.Helper()
	raw, err := os.ReadFile(jar + ".session.json")
	if err != nil {
		t.Fatalf("session file next to the configured jar: %v", err)
	}
	var session struct {
		FirstSignInError *firstSignInError `json:"first_signin_failure"`
	}
	if err := json.Unmarshal(raw, &session); err != nil {
		t.Fatalf("session file %q: %v", raw, err)
	}
	return session.FirstSignInError
}

func TestYouTubeDownloader_RecordsADownloadsBotCheckUnderTheConfiguredEnvironment(t *testing.T) {
	jar := botCheckedJar(t)

	_, err := download.NewYouTubeDownloader(download.Settings{YtDLPCookieFile: jar, Env: "production"}, downloadtest.FixedNow, downloadtest.InstantSleep).Download(t.Context(), "https://youtube.com/watch?v=1", t.TempDir())

	if err == nil {
		t.Fatal("Download() = nil, want the bot check's failure")
	}
	if f := readFirstSignInError(t, jar); f == nil || f.Environment != "production" || f.Run != "download" {
		t.Errorf("first sign-in failure = %+v, want the download's, recorded under environment production", f)
	}
}

func TestCheckSources_RecordsAJarsFirstBotCheckUnderTheConfiguredEnvironment(t *testing.T) {
	jar := botCheckedJar(t)
	cfg := download.Settings{AcquisitionDownloadConcurrency: 1, YtDLPEnabled: true, YtDLPCookieFile: jar, Env: "staging"}
	module := newOfflineModule(t, cfg, liveSources(t, cfg))

	_ = module.CheckSources(t.Context())

	if f := readFirstSignInError(t, jar); f == nil || f.Environment != "staging" || f.Run != "canary" {
		t.Errorf("first sign-in failure = %+v, want the canary's, recorded under environment staging", f)
	}
}

type recordingTransport struct {
	urls []string
}

func (r *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r.urls = append(r.urls, req.URL.String())
	body := "https://b.imgur.gg/abcde12345-song.mp3"
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     http.Header{},
		Request:    req,
	}, nil
}

func TestLiveSources_TheSavedLinkReadsFileHostPagesThroughTheInjectedTransport(t *testing.T) {
	transport := &recordingTransport{}
	tiers, err := download.LiveSources(t.Context(), download.SourceDeps{Settings: download.Settings{YtMusicEnabled: true, AcquisitionFileHostPageTimeout: time.Second}, Transport: transport, NewClient: newClient, Now: downloadtest.FixedNow, Sleep: downloadtest.InstantSleep})
	if err != nil {
		t.Fatalf("LiveSources: %v", err)
	}
	link := tiers.First[0]
	if link.Name() != savedlink.SourceName {
		t.Fatalf("first source = %s, want the saved link", link.Name())
	}

	candidates, err := link.Find(t.Context(), downloadtest.FindRequest{
		Title:          "Song",
		CatalogSources: []core.CatalogSource{{Provider: "imgurgg", ExternalID: "abcde12345"}},
	})
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if len(transport.urls) != 1 || transport.urls[0] != "https://imgur.gg/f/abcde12345" {
		t.Errorf("requests through the injected transport = %v, want the one file host page", transport.urls)
	}
	if len(candidates) != 1 || candidates[0].URL != "https://b.imgur.gg/abcde12345-song.mp3" {
		t.Errorf("candidates = %+v, want the file found on the page", candidates)
	}
}

func sourceNames(sources []downloadtest.AudioSource) []core.SourceName {
	names := make([]core.SourceName, 0, len(sources))
	for _, s := range sources {
		names = append(names, s.Name())
	}
	return names
}

func containsSource(list []core.SourceName, want core.SourceName) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func TestCanaryYTMClient_BoundsEveryCall(t *testing.T) {
	var asked []time.Duration
	recording := func(name string, policy outbound.Policy, transport http.RoundTripper) *http.Client {
		asked = append(asked, policy.Timeout)
		return newClient(name, policy, transport)
	}

	cfg := download.Settings{YtMusicEnabled: true, AcquisitionFileHostPageTimeout: time.Second}
	if _, err := download.LiveSources(t.Context(), download.SourceDeps{Settings: cfg, Transport: outbound.DefaultTransport(), NewClient: recording, Now: downloadtest.FixedNow, Sleep: downloadtest.InstantSleep}); err != nil {
		t.Fatalf("LiveSources without redis: %v", err)
	}

	if len(asked) == 0 {
		t.Fatal("LiveSources built no InnerTube client with ytmusic enabled")
	}
	for _, timeout := range asked {
		if timeout <= 0 {
			t.Errorf("client asked with timeout %s, want a positive bound on every InnerTube call", timeout)
		}
	}
	unbounded := func(_ string, _ outbound.Policy, transport http.RoundTripper) *http.Client {
		return &http.Client{Transport: transport}
	}
	if _, err := download.LiveSources(t.Context(), download.SourceDeps{Settings: cfg, Transport: outbound.DefaultTransport(), NewClient: unbounded, Now: downloadtest.FixedNow, Sleep: downloadtest.InstantSleep}); err == nil {
		t.Error("LiveSources accepted an InnerTube client without a timeout, want a refusal")
	}
}

func TestLiveSources_RefusesABudgetSettingThatPacesNothingInsteadOfRunningWithoutTheBudget(t *testing.T) {
	redis := goredis.NewClient(&goredis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = redis.Close() })
	settings := download.Settings{YtMusicEnabled: true, AcquisitionFileHostPageTimeout: time.Second, YtmInnerTubeMinInterval: 0, YtmInnerTubeCooldown: time.Hour}

	sources, err := download.LiveSources(t.Context(), download.SourceDeps{Settings: settings, Redis: redis, Transport: outbound.DefaultTransport(), NewClient: newClient, Now: downloadtest.FixedNow, Sleep: downloadtest.InstantSleep})

	if err == nil {
		t.Fatalf("LiveSources with redis and a zero InnerTube interval built %d sources, want a refusal so no instance calls YouTube Music outside the shared budget", len(sources.First))
	}
}

func TestCanaryYTMClient_ACooldownAnotherInstanceRecordedInRedisHoldsItsSearches(t *testing.T) {
	redis := goredis.NewClient(&goredis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = redis.Close() })
	otherInstance, err := outbound.NewYouTubeMusicBudget(redis, outbound.YouTubeMusicBudgetSettings{MinInterval: time.Millisecond, Cooldown: time.Hour}, clock.Now, clock.Sleep)
	if err != nil {
		t.Fatalf("budget for the other instance: %v", err)
	}
	if err := otherInstance.CoolDown(t.Context()); err != nil {
		t.Fatalf("record the cooldown: %v", err)
	}
	sources, err := download.LiveSources(t.Context(), download.SourceDeps{Settings: download.Settings{YtMusicEnabled: true, AcquisitionFileHostPageTimeout: time.Second, YtmInnerTubeMinInterval: time.Millisecond, YtmInnerTubeCooldown: time.Hour}, Redis: redis, Transport: outbound.DefaultTransport(), NewClient: newClient, Now: clock.Now, Sleep: clock.Sleep})
	if err != nil {
		t.Fatalf("LiveSources with redis: %v", err)
	}
	search := sourceNamed(t, sources, ytmsearch.SourceName)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err = search.Find(ctx, downloadtest.FindRequest{Title: "fixture", Artist: "query"})

	if !errors.Is(err, outboundtest.ErrYouTubeMusicBudgetRefused) {
		t.Errorf("Find during a shared cooldown: err = %v, want %v before any request leaves", err, outboundtest.ErrYouTubeMusicBudgetRefused)
	}
}

func sourceNamed(t *testing.T, sources downloadtest.SourceOrder, name core.SourceName) downloadtest.AudioSource {
	t.Helper()
	for _, s := range sources.All() {
		if s.Name() == name {
			return s
		}
	}
	t.Fatalf("no %s source in %v", name, sourceNames(sources.All()))
	return nil
}

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("no network in this test")
}

var darkSourceName = regexp.MustCompile(`(\w+) \("`)

func checkedSources(t *testing.T, cfg download.Settings) string {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "yt-dlp"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatalf("write the stub yt-dlp: %v", err)
	}
	return checkedSourcesOnPath(t, cfg, bin)
}

func checkedSourcesWithoutYtDlp(t *testing.T, cfg download.Settings) string {
	t.Helper()
	return checkedSourcesOnPath(t, cfg, t.TempDir())
}

func checkedSourcesOnPath(t *testing.T, cfg download.Settings, bin string) string {
	t.Helper()
	t.Setenv("PATH", bin)
	cfg.AcquisitionFileHostPageTimeout = time.Second
	sources, err := download.LiveSources(t.Context(), download.SourceDeps{Settings: cfg, Transport: failingTransport{}, NewClient: newClient, Now: downloadtest.FixedNow, Sleep: downloadtest.InstantSleep})
	if err != nil {
		t.Fatalf("LiveSources: %v", err)
	}
	deps := offlineDeps(cfg, sources)
	deps.AudioStore = nil
	deps.Transport = failingTransport{}
	module, err := download.New(t.Context(), deps)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	err = module.CheckSources(t.Context())
	if err == nil {
		return ""
	}
	var names []string
	for _, m := range darkSourceName.FindAllStringSubmatch(err.Error(), -1) {
		names = append(names, m[1])
	}
	return strings.Join(names, ",")
}

func TestChecks_OnlyProbeEnabledSources(t *testing.T) {
	tests := []struct {
		ytMusic, ytDlp bool
		want           string
	}{
		{true, true, "youtube,ytmusic,soundcloud,ytmsearch"},
		{false, true, "youtube,soundcloud"},
		{true, false, "ytmusic,ytmsearch"},
		{false, false, ""},
	}
	for _, tt := range tests {
		got := checkedSources(t, download.Settings{Env: "test", YtMusicEnabled: tt.ytMusic, YtDLPEnabled: tt.ytDlp})
		if got != tt.want {
			t.Errorf("checks(ytMusic=%v, ytDlp=%v) = %q, want %q", tt.ytMusic, tt.ytDlp, got, tt.want)
		}
	}
}

func TestChecks_ProbeInnerTubeWithoutYtDlp(t *testing.T) {
	if got := checkedSourcesWithoutYtDlp(t, download.Settings{Env: "test", YtMusicEnabled: true, YtDLPEnabled: true}); got != "ytmsearch" {
		t.Errorf("checks with yt-dlp not installed = %q, want only ytmsearch", got)
	}
	if got := checkedSourcesWithoutYtDlp(t, download.Settings{Env: "test", YtDLPEnabled: true}); got != "" {
		t.Errorf("checks with ytmusic disabled and yt-dlp not installed = %q, want none", got)
	}
}

type signedOutAt time.Time

func (s signedOutAt) SignedOutSince(context.Context) (time.Time, bool) { return time.Time(s), true }

func TestNew_TakesItsSourceChecksAndSignInReadingFromTheSourcesAndBuildsNoClientOfItsOwn(t *testing.T) {
	var built []string
	since := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	deps := offlineDeps(download.Settings{Env: "test", YtMusicEnabled: true, YtDLPEnabled: true}, downloadtest.SourceOrder{SignIn: signedOutAt(since)})
	deps.AudioStore = nil
	deps.NewClient = func(name string, policy outbound.Policy, transport http.RoundTripper) *http.Client {
		built = append(built, name)
		return newClient(name, policy, transport)
	}

	module, err := download.New(t.Context(), deps)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if module.HasSourceChecks() {
		t.Error("HasSourceChecks = true with sources that hand over no check, want false: New builds no canary of its own")
	}
	if len(built) != 0 {
		t.Errorf("New built clients %v, want none: the InnerTube client belongs to LiveSources", built)
	}
	if got, signedOut := module.YouTubeSignedOutSince(t.Context()); !signedOut || !got.Equal(since) {
		t.Errorf("YouTubeSignedOutSince = (%v, %v), want (%v, true) read from the sources", got, signedOut, since)
	}
}

func TestModule_ReportsSourceChecksOnlyWhenOneExists(t *testing.T) {
	for _, tt := range []struct {
		ytMusic bool
		want    bool
	}{{true, true}, {false, false}} {
		cfg := download.Settings{Env: "test", YtMusicEnabled: tt.ytMusic}
		deps := offlineDeps(cfg, liveSources(t, cfg))
		deps.AudioStore = nil

		module, err := download.New(t.Context(), deps)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		if got := module.HasSourceChecks(); got != tt.want {
			t.Errorf("HasSourceChecks with ytmusic=%v = %v, want %v", tt.ytMusic, got, tt.want)
		}
	}
}

type journey struct {
	module  *download.Module
	library *memory.Library
	audio   *memory.AudioStore
	user    ids.UserId

	database ports.Database
}

func newJourney(t *testing.T, cfg download.Settings) *journey {
	t.Helper()
	return newJourneyOn(t, memory.NewDatabase(downloadtest.FixedNow), cfg)
}

func newJourneyOn(t *testing.T, db ports.Database, cfg download.Settings) *journey {
	t.Helper()
	cfg.AcquisitionDownloadConcurrency = 1
	j := &journey{library: memory.NewLibrary(), audio: memory.NewAudioStore(), user: ids.NewUserId(ids.Real())}
	deps := offlineDeps(cfg, fixtureTiers())
	deps.Library, deps.AudioStore, deps.Database = j.library, j.audio, db
	j.start(t, deps)
	return j
}

type readsTrackStatuses interface {
	ReadStatusesFrom(ledger *memory.Ledger)
}

func (j *journey) start(t *testing.T, deps download.Deps) {
	t.Helper()
	if queues, ok := deps.Database.(readsTrackStatuses); ok {
		queues.ReadStatusesFrom(j.library.Ledger)
	}
	module, err := download.New(t.Context(), deps)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { module.Shutdown(timingtest.CleanupContext(t)) })
	j.module, j.database = module, deps.Database
}

func (j *journey) addTrack(track memory.LedgerTrack) ids.TrackId {
	j.library.Seed(track)
	if database, inMemory := j.database.(interface{ AddTrack(id ids.TrackId) }); inMemory {
		database.AddTrack(track.ID)
	}
	return track.ID
}

func (j *journey) seed(status core.TrackStatus) ids.TrackId {
	track := memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: j.user, Title: "Fixture Song", Artist: "Fixture Artist",
		CatalogDuration: music.KnownTrackLength(212), Status: status,
	}}
	return j.addTrack(track)
}

func (j *journey) awaitReady(t *testing.T, id ids.TrackId, what string) memory.LedgerTrack {
	t.Helper()
	synctest.Wait()
	got, _ := j.library.Track(id)
	if got.Status != core.TrackReady {
		t.Fatalf("waited for %s: track is %s, want ready", what, got.Status)
	}
	return got
}

func TestJourney_ASavedTrackIsFetchedVerifiedStoredAndMarkedReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := newJourney(t, download.Settings{Env: "test"})
		id := j.seed(core.TrackPending)

		if outcome, err := j.module.Schedule(t.Context(), j.user, id); err != nil || outcome != download.ScheduleAccepted {
			t.Fatalf("Schedule: %v, %v", outcome, err)
		}

		got := j.awaitReady(t, id, "the saved track to become ready")
		if got.AudioRef == nil || got.AudioSourceURL == nil || *got.AudioSourceURL != downloadtest.ArtTrackURL {
			t.Fatalf("ready track audio = %v from %v, want a stored file from the first-tier art track %s", got.AudioRef, got.AudioSourceURL, downloadtest.ArtTrackURL)
		}
		if stored, err := j.audio.Exists(t.Context(), *got.AudioRef); err != nil || !stored {
			t.Errorf("audio store has %s = %v, %v, want the file the track points at", *got.AudioRef, stored, err)
		}
		if evidence := j.evidenceOf(t, id); !got.Streamable || evidence.Grade == "" {
			t.Errorf("ready track streamable = %v, evidence = %+v, want a streamable track with its evidence", got.Streamable, evidence)
		}
	})
}

func (j *journey) post(t *testing.T, id ids.TrackId, action string) int {
	t.Helper()
	return j.answer(t, id, action).Code
}

func (j *journey) answer(t *testing.T, id ids.TrackId, action string) *httptest.ResponseRecorder {
	t.Helper()
	router := chi.NewRouter()
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(requestuser.ContextWithUserID(r.Context(), j.user)))
		})
	})
	j.module.MountRoutes(router)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/tracks/"+id.UUID().String()+"/"+action, nil))
	return rec
}

func TestJourney_AFailedTrackRetriedOverHTTPRunsAgainAndBecomesReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := newJourney(t, download.Settings{Env: "test"})
		id := j.seed(core.TrackFailed)

		if code := j.post(t, id, "retry"); code != http.StatusAccepted {
			t.Fatalf("POST retry = %d, want %d", code, http.StatusAccepted)
		}

		if got := j.awaitReady(t, id, "the retried track to become ready"); got.AudioRef == nil {
			t.Error("retried track is ready with no audio, want the fetched file")
		}
		if code := j.post(t, id, "retry"); code != http.StatusConflict {
			t.Errorf("a second POST retry on the ready track = %d, want %d: only a failed track is retried", code, http.StatusConflict)
		}
	})
}

const oldAudioRef = "fixture/old.mp3"

func (j *journey) seedReady(t *testing.T, grade core.Grade) ids.TrackId {
	t.Helper()
	graded := core.AcquisitionEvidence{Grade: grade, PipelineGeneration: 1}
	ref, source := core.AudioRef(oldAudioRef), "https://fixture.invalid/old.mp3"
	track := memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: j.user, Title: "Fixture Song", Artist: "Fixture Artist",
		CatalogDuration: music.KnownTrackLength(212), Status: core.TrackReady, Streamable: true,
		AudioRef: &ref, AudioSourceURL: &source, Evidence: core.StoredEvidence{Acquisition: graded},
	}, Confidence: 0.5}
	if err := j.database.AcquisitionEvidence().Stage(track.ID, graded).Run(t.Context(), nil); err != nil {
		t.Fatalf("store the graded evidence: %v", err)
	}
	old := filepath.Join(t.TempDir(), "old.mp3")
	if err := os.WriteFile(old, downloadtest.Clip, 0o600); err != nil {
		t.Fatalf("write the old file: %v", err)
	}
	if err := j.audio.Store(t.Context(), old, oldAudioRef); err != nil {
		t.Fatalf("store the old file: %v", err)
	}
	return j.addTrack(track)
}

func (j *journey) awaitNewFile(t *testing.T, id ids.TrackId, what string) memory.LedgerTrack {
	t.Helper()
	synctest.Wait()
	got, _ := j.library.Track(id)
	if got.AudioRef == nil || *got.AudioRef == oldAudioRef {
		t.Fatalf("waited for %s: track points at %v, want a new file", what, got.AudioRef)
	}
	return got
}

func TestJourney_AReadyTrackReacquiredOverHTTPGetsItsFileSwapped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := newJourney(t, download.Settings{Env: "test"})
		id := j.seedReady(t, core.GradeF)

		if code := j.post(t, id, "reacquire"); code != http.StatusAccepted {
			t.Fatalf("POST reacquire = %d, want %d", code, http.StatusAccepted)
		}

		got := j.awaitNewFile(t, id, "the reacquired track to point at a new file")
		if got.Status != core.TrackReady || got.AudioSourceURL == nil || *got.AudioSourceURL != downloadtest.ArtTrackURL {
			t.Errorf("reacquired track = %s from %v, want ready from %s", got.Status, got.AudioSourceURL, downloadtest.ArtTrackURL)
		}
		if stored, err := j.audio.Exists(t.Context(), *got.AudioRef); err != nil || !stored {
			t.Errorf("audio store has the new file %s = %v, %v, want it stored", *got.AudioRef, stored, err)
		}
	})
}

func upgradeStateOf(t *testing.T, db *memory.Database) *memory.UpgradeState {
	t.Helper()
	state, ok := db.Upgrades().(*memory.UpgradeState)
	if !ok {
		t.Fatalf("memory Database upgrades = %T, want *memory.UpgradeState", db.Upgrades())
	}
	return state
}

func TestJourney_TheUpgradePlanPicksAWeakFileAndTheUpgradeLaneReplacesItWithABetterOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		db := memory.NewDatabase(downloadtest.FixedNow)
		j := newJourneyOn(t, db, download.Settings{Env: "test", AcquisitionUpgradeConcurrency: 1, AcquisitionUpgradeMaxTries: 3, AcquisitionUpgradePerHour: 6})
		id := j.seedReady(t, core.GradeF)
		state := upgradeStateOf(t, db)
		if err := state.RecordInPlaceState(t.Context(), id, core.InPlaceRecord{Generation: core.PipelineGeneration, Basis: "fingerprint"}); err != nil {
			t.Fatalf("record the in-place check: %v", err)
		}
		state.PickCandidates([]core.UpgradeCandidate{{UserID: j.user, TrackID: id, Grade: string(core.GradeF)}}, nil)
		plan, every := j.module.PlanUpgrades()

		if err := plan(t.Context()); err != nil {
			t.Fatalf("plan: %v", err)
		}

		if every != 10*time.Minute {
			t.Errorf("Upgrade interval = %v with 6 upgrades an hour, want 10m", every)
		}
		got := j.awaitNewFile(t, id, "the upgrade lane to swap in a better file")
		if stored := j.evidenceOf(t, got.ID); !stored.Grade.Beats(core.GradeF) {
			t.Errorf("upgraded grade = %q, want one above F", stored.Grade)
		}
	})
}

func TestJourney_WithoutAnAcoustIDKeyANeverCheckedWeakFileIsUpgradedWithoutAnInPlaceCheck(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		db := memory.NewDatabase(downloadtest.FixedNow)
		j := newJourneyOn(t, db, download.Settings{Env: "development", AcquisitionUpgradeConcurrency: 1, AcquisitionUpgradeMaxTries: 3, AcquisitionUpgradePerHour: 6})
		id := j.seedReady(t, core.GradeF)
		upgradeStateOf(t, db).PickCandidates([]core.UpgradeCandidate{{UserID: j.user, TrackID: id, Grade: string(core.GradeF)}}, nil)
		plan, _ := j.module.PlanUpgrades()

		if err := plan(t.Context()); err != nil {
			t.Fatalf("plan: %v", err)
		}

		got := j.awaitNewFile(t, id, "the upgrade lane to swap in a better file with no in-place check")
		if stored := j.evidenceOf(t, got.ID); !stored.Grade.Beats(core.GradeF) {
			t.Errorf("upgraded grade = %q, want one above F", stored.Grade)
		}
	})
}

type libraryHoldingItsCommit struct {
	*memory.Library
	reached chan string
}

func (l libraryHoldingItsCommit) Complete(ctx context.Context, _ core.TrackClaim, c core.Completion, _ database.Step) error {
	l.reached <- string(c.AudioRef)
	<-ctx.Done()
	return ctx.Err()
}

type orphanQueue struct{ recorded chan core.OrphanedAudio }

func (q orphanQueue) RecordOrphanedAudio(_ context.Context, orphan core.OrphanedAudio) error {
	q.recorded <- orphan
	return nil
}

type databaseLosingTracks struct {
	*memory.Database
	queue *memory.Queue
}

func (db *databaseLosingTracks) DeleteBeforeTheCooldown(id ids.TrackId) {
	db.Cooldowns().(*memory.CooldownStore).DeleteTrack(id)
}

func (db *databaseLosingTracks) DeleteBeforeTheJob(id ids.TrackId) { db.queue.DeleteTrack(id) }

func (db *databaseLosingTracks) JobQueue(rules ports.RequeueRules) ports.QueueFactory {
	queueOf := db.Database.JobQueue(rules)
	return func(wake chan<- struct{}, now clock.Func) ports.DownloadQueue {
		db.queue = queueOf(wake, now).(*memory.Queue)
		return db.queue
	}
}

type heldJourney struct {
	*journey
	db      *databaseLosingTracks
	commits chan string
	sweep   orphanQueue
	clock   *clocktest.Manual
}

func newHeldJourney(t *testing.T) *heldJourney {
	t.Helper()
	h := &heldJourney{
		journey: &journey{library: memory.NewLibrary(), audio: memory.NewAudioStore(), user: ids.NewUserId(ids.Real())},
		commits: make(chan string, 1),
		sweep:   orphanQueue{recorded: make(chan core.OrphanedAudio, 2)},
		clock:   clocktest.NewManual(downloadtest.FixedNow()),
	}
	h.db = &databaseLosingTracks{Database: memory.NewDatabase(h.clock.Func())}
	deps := offlineDeps(download.Settings{Env: "test", AcquisitionDownloadConcurrency: 1, AcquisitionDrainBudgetSeconds: 1}, fixtureTiers())
	deps.Library, deps.AudioStore, deps.Orphans = libraryHoldingItsCommit{Library: h.library, reached: h.commits}, h.audio, h.sweep
	deps.Database, deps.Now, deps.NewTimer, deps.NewTicker = h.db, h.clock.Func(), h.clock.Timer(), h.clock.Ticker()
	h.start(t, deps)
	return h
}

func (h *heldJourney) holdAtCommit(t *testing.T, id ids.TrackId, action string) (storedRef string) {
	t.Helper()
	if code := h.post(t, id, action); code != http.StatusAccepted {
		t.Fatalf("POST %s = %d, want %d", action, code, http.StatusAccepted)
	}
	synctest.Wait()
	select {
	case storedRef = <-h.commits:
		return storedRef
	default:
		t.Fatal("the job never reached its commit")
		return ""
	}
}

const pastAnyLease = time.Hour

func (h *heldJourney) loseTheLease(t *testing.T) {
	t.Helper()
	h.clock.Advance(pastAnyLease)
	synctest.Wait()
	if recent := h.module.Status(t.Context()).Recent; len(recent) != 1 || recent[0].State != core.JobCancelled || recent[0].Reason != "lease_lost" {
		t.Errorf("ended jobs = %+v, want one cancelled as lease_lost", recent)
	}
}

func (h *heldJourney) assertKeptForTheSweep(t *testing.T, id ids.TrackId, storedRef core.AudioRef) {
	t.Helper()
	if kept, err := h.audio.Exists(t.Context(), storedRef); err != nil || !kept {
		t.Errorf("audio store has %s = %v, %v, want it kept: the new lease owner may be serving it", storedRef, kept, err)
	}
	if len(h.sweep.recorded) != 1 {
		t.Fatalf("queued %d orphans, want the stored audio queued once for the sweep", len(h.sweep.recorded))
	}
	want := core.OrphanedAudio{AudioRef: storedRef, UserId: h.user, TrackId: id}
	if got := <-h.sweep.recorded; got != want {
		t.Errorf("queued %+v, want %+v", got, want)
	}
}

func TestJourney_AJobWhoseLeaseRunsOutStopsAtItsCommitAndQueuesItsStoredAudioForTheSweep(t *testing.T) {
	for name, job := range map[string]struct {
		seed   func(t *testing.T, j *journey) ids.TrackId
		action string
	}{
		"acquire": {func(_ *testing.T, j *journey) ids.TrackId { return j.seed(core.TrackFailed) }, "retry"},
		"replace": {func(t *testing.T, j *journey) ids.TrackId { return j.seedReady(t, core.GradeF) }, "reacquire"},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := newHeldJourney(t)
				id := job.seed(t, h.journey)
				storedRef := h.holdAtCommit(t, id, job.action)
				before, _ := h.library.Track(id)

				h.loseTheLease(t)

				h.assertKeptForTheSweep(t, id, core.AudioRef(storedRef))
				if after, _ := h.library.Track(id); !reflect.DeepEqual(after, before) {
					t.Errorf("track = %+v, want it left as it was for the new owner: %+v", after, before)
				}
			})
		})
	}
}

type refusal struct {
	status     int
	code       string
	detail     string
	retryAfter string
}

func refusalIn(t *testing.T, rec *httptest.ResponseRecorder) refusal {
	t.Helper()
	var body struct {
		Code   string `json:"code"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode the refusal %q: %v", rec.Body, err)
	}
	return refusal{status: rec.Code, code: body.Code, detail: body.Detail, retryAfter: rec.Header().Get("Retry-After")}
}

type refusedRequest struct {
	refuse func(t *testing.T, h *heldJourney) (ids.TrackId, string)
	want   refusal
}

func retryHeldAtItsCommit(t *testing.T, h *heldJourney) ids.TrackId {
	t.Helper()
	id := h.seed(core.TrackFailed)
	h.holdAtCommit(t, id, "retry")
	return id
}

func reacquireHeldAtItsCommit(t *testing.T, h *heldJourney) ids.TrackId {
	t.Helper()
	id := h.seedReady(t, core.GradeF)
	h.holdAtCommit(t, id, "reacquire")
	return id
}

func (j *journey) settleAs(id ids.TrackId, status core.TrackStatus) {
	track, _ := j.library.Track(id)
	track.Status, track.Streamable = status, status == core.TrackReady
	j.library.Seed(track)
}

func refusedRequests() map[string]refusedRequest {
	inFlight := refusal{status: http.StatusConflict, code: "acquisition.job_in_flight", detail: "another acquisition for this track is already running, try again later"}
	coolingDown := refusal{status: http.StatusTooManyRequests, code: "acquisition.cooldown_active", detail: "cooldown active, try again later", retryAfter: "60"}
	notFound := refusal{status: http.StatusNotFound, code: "catalog.track_not_found", detail: "track not found"}
	return map[string]refusedRequest{
		"retry of a track that has not failed": {
			func(_ *testing.T, h *heldJourney) (ids.TrackId, string) { return h.seed(core.TrackPending), "retry" },
			refusal{status: http.StatusConflict, code: "acquisition.retry_not_failed", detail: "track is not in failed state"},
		},
		"reacquire of a track with no audio": {
			func(_ *testing.T, h *heldJourney) (ids.TrackId, string) {
				return h.seed(core.TrackPending), "reacquire"
			},
			refusal{status: http.StatusConflict, code: "acquisition.reacquire_not_ready", detail: "track has no audio to replace"},
		},
		"retry of a missing track":     {func(*testing.T, *heldJourney) (ids.TrackId, string) { return ids.NewTrackId(), "retry" }, notFound},
		"reacquire of a missing track": {func(*testing.T, *heldJourney) (ids.TrackId, string) { return ids.NewTrackId(), "reacquire" }, notFound},
		"retry of a track deleted before its cooldown is written": {func(_ *testing.T, h *heldJourney) (ids.TrackId, string) {
			id := h.seed(core.TrackFailed)
			h.db.DeleteBeforeTheCooldown(id)
			return id, "retry"
		}, notFound},
		"reacquire of a track deleted before its cooldown is written": {func(t *testing.T, h *heldJourney) (ids.TrackId, string) {
			id := h.seedReady(t, core.GradeF)
			h.db.DeleteBeforeTheCooldown(id)
			return id, "reacquire"
		}, notFound},
		"retry of a track deleted before its job is written": {func(_ *testing.T, h *heldJourney) (ids.TrackId, string) {
			id := h.seed(core.TrackFailed)
			h.db.DeleteBeforeTheJob(id)
			return id, "retry"
		}, notFound},
		"reacquire of a track deleted before its job is written": {func(t *testing.T, h *heldJourney) (ids.TrackId, string) {
			id := h.seedReady(t, core.GradeF)
			h.db.DeleteBeforeTheJob(id)
			return id, "reacquire"
		}, notFound},
		"second retry inside the cooldown": {func(t *testing.T, h *heldJourney) (ids.TrackId, string) {
			id := retryHeldAtItsCommit(t, h)
			h.settleAs(id, core.TrackFailed)
			return id, "retry"
		}, coolingDown},
		"second reacquire inside the cooldown": {func(t *testing.T, h *heldJourney) (ids.TrackId, string) {
			return reacquireHeldAtItsCommit(t, h), "reacquire"
		}, coolingDown},
		"reacquire while a retry runs": {func(t *testing.T, h *heldJourney) (ids.TrackId, string) {
			id := retryHeldAtItsCommit(t, h)
			h.settleAs(id, core.TrackReady)
			return id, "reacquire"
		}, inFlight},
		"retry while a reacquire runs": {func(t *testing.T, h *heldJourney) (ids.TrackId, string) {
			id := reacquireHeldAtItsCommit(t, h)
			h.settleAs(id, core.TrackFailed)
			return id, "retry"
		}, inFlight},
	}
}

func TestJourney_EachRefusedRequestKeepsItsStatusCodeTextAndRetryAfter(t *testing.T) {
	for name, request := range refusedRequests() {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := newHeldJourney(t)
				id, action := request.refuse(t, h)

				if got := refusalIn(t, h.answer(t, id, action)); got != request.want {
					t.Errorf("POST %s = %+v, want %+v", action, got, request.want)
				}
			})
		})
	}
}

func (j *journey) songOf(user ids.UserId, status core.TrackStatus, title string) ids.TrackId {
	return j.addTrack(memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: user, Title: title, Artist: "Ada Artist",
		CatalogDuration: music.KnownTrackLength(212), Status: status,
	}})
}

func (j *journey) queueFor(t *testing.T, user ids.UserId, title string) ids.TrackId {
	t.Helper()
	id := j.songOf(user, core.TrackPending, title)
	if outcome, err := j.module.Schedule(t.Context(), user, id); err != nil || outcome != download.ScheduleAccepted {
		t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
	}
	return id
}

type listedDownloads struct {
	Items   []map[string]string `json:"items"`
	HasMore bool                `json:"has_more"`
	Total   int                 `json:"total"`
}

func (j *journey) listedFor(t *testing.T, user ids.UserId) listedDownloads {
	t.Helper()
	router := chi.NewRouter()
	j.module.MountRoutes(router)
	rec := httptest.NewRecorder()
	ctx := requestuser.ContextWithUserID(t.Context(), user)
	router.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/downloads", nil))
	var list listedDownloads
	if err := json.Unmarshal(rec.Body.Bytes(), &list); rec.Code != http.StatusOK || err != nil {
		t.Fatalf("GET /downloads = %d %s (%v), want 200 and a list", rec.Code, rec.Body, err)
	}
	return list
}

func TestRunningDownloads_ASongBeingFetchedHasItsStageAndAQueuedOneHasNone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHeldJourney(t)
		fetched := h.songOf(h.user, core.TrackFailed, "First Light")
		h.holdAtCommit(t, fetched, "retry")
		queued := h.queueFor(t, h.user, "Second Light")

		got := h.listedFor(t, h.user)

		want := listedDownloads{Items: []map[string]string{
			{"track_id": fetched.UUID().String(), "title": "First Light", "artist": "Ada Artist", "stage": "update_track"},
			{"track_id": queued.UUID().String(), "title": "Second Light", "artist": "Ada Artist"},
		}, Total: 2}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("GET /downloads = %+v, want %+v", got, want)
		}
	})
}

func TestRunningDownloads_AnotherPersonsSongIsNotListed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHeldJourney(t)
		other := ids.NewUserId(ids.Real())
		h.holdAtCommit(t, h.songOf(h.user, core.TrackFailed, "First Light"), "retry")
		h.queueFor(t, other, "Not Yours")

		mine, theirs := h.listedFor(t, h.user), h.listedFor(t, other)

		if len(mine.Items) != 1 || mine.Items[0]["title"] != "First Light" {
			t.Errorf("my list = %+v, want only First Light", mine)
		}
		if len(theirs.Items) != 1 || theirs.Items[0]["title"] != "Not Yours" {
			t.Errorf("the other person's list = %+v, want only Not Yours", theirs)
		}
	})
}

func TestRunningDownloads_AFinishedSongLeavesAnEmptyList(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := newJourney(t, download.Settings{Env: "test"})
		id := j.queueFor(t, j.user, "First Light")
		j.awaitReady(t, id, "the song to finish")

		if got := j.listedFor(t, j.user); got.Items == nil || len(got.Items) != 0 || got.HasMore || got.Total != 0 {
			t.Errorf("GET /downloads = %+v, want an empty list", got)
		}
	})
}

func TestRunningDownloads_AnAlbumOf250SongsIsWholeAndTheListEndsAt500(t *testing.T) {
	for _, c := range []struct {
		songs, listed int
		hasMore       bool
	}{
		{songs: 250, listed: 250},
		{songs: 500, listed: 500},
		{songs: 501, listed: 500, hasMore: true},
	} {
		t.Run(fmt.Sprint(c.songs), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := newHeldJourney(t)
				h.holdAtCommit(t, h.songOf(h.user, core.TrackFailed, "First Light"), "retry")
				for range c.songs - 1 {
					h.queueFor(t, h.user, "Queued")
				}

				got := h.listedFor(t, h.user)

				if len(got.Items) != c.listed || got.HasMore != c.hasMore || got.Total != c.songs || got.Items[0]["title"] != "First Light" {
					t.Errorf("GET /downloads = %d songs of %d, more = %v, want %d of %d with the running one first and more = %v", len(got.Items), got.Total, got.HasMore, c.listed, c.songs, c.hasMore)
				}
			})
		})
	}
}

func assertBothRequestsRefusedTwice(t *testing.T, j *journey, want refusal) {
	t.Helper()
	for action, id := range map[string]ids.TrackId{"retry": j.seed(core.TrackFailed), "reacquire": j.seedReady(t, core.GradeF)} {
		first, second := refusalIn(t, j.answer(t, id, action)), refusalIn(t, j.answer(t, id, action))
		if first != want || second != want {
			t.Errorf("POST %s twice = %+v then %+v, want %+v both times: a refused request gives its cooldown back", action, first, second, want)
		}
	}
}

func TestJourney_APausedModuleRefusesWithItsOwnCodeAndKeepsTheCooldown(t *testing.T) {
	j := newJourney(t, download.Settings{Env: "test", AcquisitionPaused: true})

	assertBothRequestsRefusedTwice(t, j, refusal{status: http.StatusServiceUnavailable, code: "acquisition.paused", detail: "acquisition is paused, try again later"})
}

func TestJourney_AStoppingModuleRefusesWithItsOwnCodeAndKeepsTheCooldown(t *testing.T) {
	j := newJourney(t, download.Settings{Env: "test"})
	j.module.Shutdown(t.Context())

	assertBothRequestsRefusedTwice(t, j, refusal{status: http.StatusServiceUnavailable, code: "acquisition.shutting_down", detail: "acquisition is shutting down, try again later"})
}

type observedDatabase struct {
	*memory.Database
	unqueued   []core.UnqueuedTrack
	outcomes   *recordingPruner
	rejections *recordingPruner
	outbox     *prunedOutbox
}

type recordingPruner struct{ at []time.Time }

func (p *recordingPruner) Prune(_ context.Context, now time.Time) (int64, error) {
	p.at = append(p.at, now)
	return 1, nil
}

type prunedOutbox struct {
	*memory.EventOutbox
	pruned recordingPruner
}

func (o *prunedOutbox) Prune(ctx context.Context, now time.Time) (int64, error) {
	return o.pruned.Prune(ctx, now)
}

type foundUnqueued struct{ db *observedDatabase }

func (f foundUnqueued) FindUnqueued(context.Context, time.Time, int) ([]core.UnqueuedTrack, error) {
	return f.db.unqueued, nil
}

func newObservedDatabase() *observedDatabase {
	return &observedDatabase{
		Database:   memory.NewDatabase(downloadtest.FixedNow),
		outcomes:   &recordingPruner{},
		rejections: &recordingPruner{},
		outbox:     &prunedOutbox{EventOutbox: memory.NewEventOutbox()},
	}
}

func (db *observedDatabase) UnqueuedTracks() ports.UnqueuedTrackFinder {
	return foundUnqueued{db: db}
}

func (db *observedDatabase) Retention() (outcomes, rejections ports.RetentionPruner) {
	return db.outcomes, db.rejections
}

func (db *observedDatabase) EventOutbox() ports.EventOutbox { return db.outbox }

func TestModule_RelayPipelineEventsHandsStagedEventsToTheRecorderEveryTenSeconds(t *testing.T) {
	db := newObservedDatabase()
	recorder := downloadtest.NewPipelineEvents()
	deps := offlineDeps(download.Settings{Env: "test"}, downloadtest.SourceOrder{})
	deps.Database, deps.PipelineEvents = db, recorder
	module, err := download.New(t.Context(), deps)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	event := core.PipelineEvent{UserID: ids.NewUserId(ids.Real()), TrackID: ids.NewTrackId(), Name: core.PipelineGradeWritten, OccurredAt: downloadtest.FixedNow().Add(-time.Minute)}
	if err := db.outbox.Stage([]core.PipelineEvent{event}).Run(t.Context(), nil); err != nil {
		t.Fatalf("stage: %v", err)
	}
	run, every := module.RelayPipelineEvents()

	if err := run(t.Context()); err != nil {
		t.Fatalf("relay: %v", err)
	}

	if every != 10*time.Second {
		t.Errorf("relay interval = %v, want 10s", every)
	}
	if got := recorder.Events(); len(got) != 1 || got[0].EventID() != event.EventID() {
		t.Errorf("recorded events = %+v, want the staged event", got)
	}
}

func TestModule_RequeueUnqueuedSchedulesATrackWhoseAddDiedBeforeQueueingEveryMinute(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		db := newObservedDatabase()
		j := newJourneyOn(t, db, download.Settings{Env: "test"})
		id := j.seed(core.TrackPending)
		db.unqueued = []core.UnqueuedTrack{{TrackID: id, UserID: j.user}}
		run, every := j.module.RequeueUnqueued()

		if err := run(t.Context()); err != nil {
			t.Fatalf("requeue: %v", err)
		}

		if every != time.Minute {
			t.Errorf("requeue interval = %v, want 1m", every)
		}
		j.awaitReady(t, id, "the requeued track to be acquired")
	})
}

func TestModule_RequeueUnqueuedIsOffWithAcquisitionOff(t *testing.T) {
	deps := offlineDeps(download.Settings{Env: "test"}, fixtureTiers())
	deps.AudioStore = nil
	module, err := download.New(t.Context(), deps)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if run, every := module.RequeueUnqueued(); run != nil || every != 0 {
		t.Errorf("RequeueUnqueued = %v, %v with acquisition off, want no job", run != nil, every)
	}
}

func TestModule_PruneAcquisitionRowsPrunesOutcomesRejectionsAndSentEventsAtOneInstant(t *testing.T) {
	db := newObservedDatabase()
	deps := offlineDeps(download.Settings{Env: "test"}, downloadtest.SourceOrder{})
	deps.Database = db
	module, err := download.New(t.Context(), deps)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := module.PruneAcquisitionRows(t.Context()); err != nil {
		t.Fatalf("PruneAcquisitionRows: %v", err)
	}

	prunes := map[string][]time.Time{"outcomes": db.outcomes.at, "rejections": db.rejections.at, "sent events": db.outbox.pruned.at}
	for name, at := range prunes {
		if len(at) != 1 || !at[0].Equal(downloadtest.FixedNow()) {
			t.Errorf("%s pruned at %v, want once, at the module's own time %v", name, at, downloadtest.FixedNow())
		}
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

func TestNew_ShutdownWaitsTheConfiguredDrainBudgetThenCancelsTheJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hang := sourceThatHangs{started: make(chan struct{}, 1)}
		deps := offlineDeps(download.Settings{Env: "test", AcquisitionDownloadConcurrency: 1, AcquisitionDrainBudgetSeconds: 1}, downloadtest.SourceOrder{First: []downloadtest.AudioSource{hang}})
		module, err := download.New(t.Context(), deps)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		library, ok := deps.Library.(*memory.Library)
		if !ok {
			t.Fatalf("library = %T, want *memory.Library", deps.Library)
		}
		user, track := ids.NewUserId(ids.Real()), knownTrack(t, deps.Database)
		library.Seed(memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{ID: track, UserId: user, Title: "Hanging Song", Artist: "Fixture Artist", Status: core.TrackPending}})
		if outcome, err := module.Schedule(t.Context(), user, track); err != nil || outcome != download.ScheduleAccepted {
			t.Fatalf("Schedule: %v, %v", outcome, err)
		}
		<-hang.started
		start := clock.Now()

		module.Shutdown(timingtest.CancelAfter(t.Context(), t, 30*time.Second))

		if elapsed := clock.Now().Sub(start); elapsed != time.Second {
			t.Errorf("Shutdown returned after %s, want exactly the job's 1s drain budget and then its cancel", elapsed)
		}
	})
}

func TestModule_UpgradeRunsOncePerHourWhenTheRateIsUnset(t *testing.T) {
	module := newOfflineModule(t, download.Settings{Env: "test", AcquisitionDownloadConcurrency: 1, AcquisitionUpgradeConcurrency: 1, AcquisitionUpgradeMaxTries: 1}, fixtureTiers())

	plan, every := module.PlanUpgrades()

	if plan == nil || every != time.Hour {
		t.Errorf("Upgrade = plan %v, every %v, want a plan every hour", plan != nil, every)
	}
}

var findsCandidates = regexp.MustCompile(`(?m)^func \(.*\) Find\(.*core\.FindRequest\) \(\[\]core\.AudioCandidate, error\)|\bports\.AudioSource\s+=`)

func TestEveryAudioSourceRunsTheSharedContract(t *testing.T) {
	inFolder := map[string]string{}
	files, err := filepath.Glob("internal/adapters/*/*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		inFolder[filepath.Dir(file)] += string(source)
	}
	sources := 0
	for folder, source := range inFolder {
		if !findsCandidates.MatchString(source) {
			continue
		}
		sources++
		if !strings.Contains(source, "contracttest.AudioSourceContract(") {
			t.Errorf("%s finds candidates but never runs contracttest.AudioSourceContract: a candidate with no source key is dropped with only a warning", folder)
		}
	}
	if sources < 5 {
		t.Errorf("found %d source adapters, want at least the five there are: the pattern no longer matches them", sources)
	}
}

type heardEvents struct {
	mu           sync.Mutex
	heard        []events.Payload
	correlations []correlation.ID
}

func (h *heardEvents) Publish(ctx context.Context, _ ids.UserId, payload events.Payload) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.heard = append(h.heard, payload)
	h.correlations = append(h.correlations, logging.CorrelationIDFromContext(ctx))
}

func (h *heardEvents) allCarry(t *testing.T, corr correlation.ID) {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.correlations) == 0 {
		t.Fatal("the run told the user nothing, want its events")
	}
	for i, got := range h.correlations {
		if got != corr {
			t.Errorf("event %s carries correlation %q, want the request's %q", h.heard[i].EventType(), got, corr)
		}
	}
}

func (h *heardEvents) of(kind events.Payload) []events.Payload {
	h.mu.Lock()
	defer h.mu.Unlock()
	var got []events.Payload
	for _, payload := range h.heard {
		if payload.EventType() == kind.EventType() {
			got = append(got, payload)
		}
	}
	return got
}

func (h *heardEvents) failures() []string {
	var reasons []string
	for _, payload := range h.of(events.TrackAcquisitionFailed{}) {
		reasons = append(reasons, payload.(events.TrackAcquisitionFailed).Reason)
	}
	return reasons
}

type heldSource struct {
	downloadtest.AudioSource
	mu         sync.Mutex
	asked      []string
	findErrs   []error
	findHolds  map[string]<-chan time.Time
	fetchHolds map[string]<-chan time.Time
}

func newHeldSource() *heldSource {
	return &heldSource{AudioSource: downloadtest.NewArtTrackSource(downloadtest.Clip), findHolds: map[string]<-chan time.Time{}, fetchHolds: map[string]<-chan time.Time{}}
}

func outage() error {
	return &core.SourceUnavailableError{Source: fakesources.SourceName, Err: errors.New("HTTP Error 429: Too Many Requests")}
}

func (s *heldSource) failFinds(errs ...error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.findErrs = append(s.findErrs, errs...)
}

func (s *heldSource) holdFind(title string) (release func()) {
	held := make(chan time.Time)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.findHolds[title] = held
	return sync.OnceFunc(func() { close(held) })
}

func (s *heldSource) holdFetch(title string) (release func()) {
	held := make(chan time.Time)
	s.fetchUntil(title, held)
	return sync.OnceFunc(func() { close(held) })
}

func (s *heldSource) fetchUntil(title string, released <-chan time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fetchHolds[title] = released
}

func (s *heldSource) askedFor() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.asked)
}

func (s *heldSource) Find(ctx context.Context, req downloadtest.FindRequest) ([]downloadtest.AudioCandidate, error) {
	s.mu.Lock()
	s.asked = append(s.asked, req.Title)
	held := s.findHolds[req.Title]
	var err error
	if len(s.findErrs) > 0 {
		err, s.findErrs = s.findErrs[0], s.findErrs[1:]
	}
	s.mu.Unlock()
	if err := waitFor(ctx, held); err != nil {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return s.AudioSource.Find(ctx, req)
}

func (s *heldSource) Fetch(ctx context.Context, candidate downloadtest.AudioCandidate, outDir string) (downloadtest.FetchedAudio, error) {
	s.mu.Lock()
	held := s.fetchHolds[candidate.Title]
	s.mu.Unlock()
	if err := waitFor(ctx, held); err != nil {
		return downloadtest.FetchedAudio{}, err
	}
	return s.AudioSource.Fetch(ctx, candidate, outDir)
}

func waitFor(ctx context.Context, held <-chan time.Time) error {
	if held == nil {
		return nil
	}
	select {
	case <-held:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func only(source downloadtest.AudioSource) downloadtest.SourceOrder {
	return downloadtest.SourceOrder{First: []downloadtest.AudioSource{source}}
}

func nothingFound() downloadtest.SourceOrder {
	return only(&downloadtest.AnsweringSource{Source: "empty"})
}

type door struct {
	*journey
	db    *memory.Database
	heard *heardEvents
	shelf *audioShelf
	swept *sweptAudio
}

type sweptAudio struct {
	mu     sync.Mutex
	orphan []core.OrphanedAudio
}

func (s *sweptAudio) RecordOrphanedAudio(_ context.Context, orphan core.OrphanedAudio) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.orphan = append(s.orphan, orphan)
	return nil
}

func (s *sweptAudio) queued() []core.OrphanedAudio {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.orphan)
}

type audioShelf struct {
	*memory.AudioStore
	mu     sync.Mutex
	stored []core.AudioRef
}

func (s *audioShelf) Store(ctx context.Context, sourcePath string, audioRef core.AudioRef) error {
	s.mu.Lock()
	s.stored = append(s.stored, audioRef)
	s.mu.Unlock()
	if err := s.AudioStore.Store(ctx, sourcePath, audioRef); err != nil {
		return fmt.Errorf("store %s on the shelf: %w", audioRef, err)
	}
	return nil
}

func (s *audioShelf) held(t *testing.T) []core.AudioRef {
	t.Helper()
	s.mu.Lock()
	refs := append([]core.AudioRef{oldAudioRef}, s.stored...)
	s.mu.Unlock()
	var held []core.AudioRef
	for _, ref := range refs {
		if stored, err := s.Exists(t.Context(), ref); (err != nil || stored) && !slices.Contains(held, ref) {
			held = append(held, ref)
		}
	}
	return held
}

func newDoor(t *testing.T, cfg download.Settings, sources downloadtest.SourceOrder) *door {
	t.Helper()
	d := unopenedDoor()
	d.start(t, d.deps(cfg, sources))
	return d
}

func unopenedDoor() *door {
	audio := memory.NewAudioStore()
	return &door{
		journey: &journey{library: memory.NewLibrary(), audio: audio, user: ids.NewUserId(ids.Real())},
		db:      memory.NewDatabase(clock.Now),
		heard:   &heardEvents{},
		shelf:   &audioShelf{AudioStore: audio},
		swept:   &sweptAudio{},
	}
}

func (d *door) deps(cfg download.Settings, sources downloadtest.SourceOrder) download.Deps {
	cfg.Env = cmp.Or(cfg.Env, "test")
	cfg.AcquisitionDownloadConcurrency = cmp.Or(cfg.AcquisitionDownloadConcurrency, 1)
	deps := offlineDeps(cfg, sources)
	deps.Database, deps.Library, deps.AudioStore, deps.Events, deps.Orphans = d.db, d.library, d.shelf, d.heard, d.swept
	deps.Now, deps.Sleep, deps.NewTimer, deps.NewTicker, deps.NewTimeout = clock.Now, clock.Sleep, clock.NewTimer, clock.NewTicker, clock.NewTimeout
	deps.Random = random.Seeded(1)
	return deps
}

func (d *door) seedTitled(title string) ids.TrackId {
	return d.addTrack(memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: d.user, Title: title, Artist: "Fixture Artist",
		CatalogDuration: music.KnownTrackLength(212), Status: core.TrackPending,
	}})
}

func (d *door) schedule(t *testing.T, id ids.TrackId) {
	t.Helper()
	if outcome, err := d.module.Schedule(t.Context(), d.user, id); err != nil || outcome != download.ScheduleAccepted {
		t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
	}
}

func (d *door) track(t *testing.T, id ids.TrackId) memory.LedgerTrack {
	t.Helper()
	track, ok := d.library.Track(id)
	if !ok {
		t.Fatalf("track %s is gone from the library", id)
	}
	return track
}

func (d *door) wantWork(t *testing.T, running map[ids.TrackId]core.JobKind, queued int, when string) {
	t.Helper()
	status := d.module.Status(t.Context())
	active := map[ids.TrackId]core.JobKind{}
	for _, job := range status.ActiveJobs {
		active[job.TrackID] = job.Kind
	}
	if !reflect.DeepEqual(active, running) || status.InFlight != len(running) || status.QueueDepth != queued {
		t.Errorf("%s: running %v (InFlight %d) with %d queued, want running %v with %d queued", when, active, status.InFlight, status.QueueDepth, running, queued)
	}
}

func (d *door) ends(t *testing.T, id ids.TrackId) []download.JobRecord {
	t.Helper()
	var ends []download.JobRecord
	for _, record := range d.module.Status(t.Context()).Recent {
		if record.TrackID == id {
			ends = append(ends, record)
		}
	}
	slices.Reverse(ends)
	return ends
}

func (d *door) endedAs(t *testing.T, id ids.TrackId, want ...download.JobRecord) {
	t.Helper()
	ends := d.ends(t, id)
	got := make([]download.JobRecord, len(ends))
	for i, end := range ends {
		got[i] = download.JobRecord{State: end.State, Kind: end.Kind, Run: end.Run}
		if i < len(want) && want[i].Reason != "" {
			got[i].Reason = end.Reason
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ended jobs of the track = %+v, want %+v", got, want)
	}
}

func reasonCode(reason string) music.FailureCode {
	code, _ := music.SplitFailureReason(reason)
	return code
}

func (d *door) storedFiles(t *testing.T, refs ...core.AudioRef) []core.AudioRef {
	t.Helper()
	var kept []core.AudioRef
	for _, ref := range refs {
		if stored, err := d.audio.Exists(t.Context(), ref); err != nil || stored {
			kept = append(kept, ref)
		}
	}
	return kept
}

const afterEveryRetry = 24 * time.Hour

func TestJourney_AnAcquiredTrackTellsTheUserItStartedEachStageInOrderAndThatItCompleted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, fixtureTiers())
		id := d.seed(core.TrackPending)

		d.schedule(t, id)
		synctest.Wait()

		var told []string
		for _, payload := range d.heard.heard {
			switch event := payload.(type) {
			case events.TrackAcquisitionProgress:
				told = append(told, string(event.Stage))
			default:
				told = append(told, string(payload.EventType()))
			}
		}
		want := []string{
			"track_acquisition_started",
			string(events.StageSearch), string(events.StageSelect), string(events.StageDownload),
			string(events.StageTag), string(events.StageStore), string(events.StageUpdateTrack),
			"track_acquisition_completed",
		}
		if !slices.Equal(told, want) {
			t.Errorf("the user was told %v, want %v", told, want)
		}
	})
}

func TestJourney_AnAcquiredTrackStagesEachPipelineEventOnceWithItsCompletion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, fixtureTiers())
		id := d.seed(core.TrackPending)

		d.schedule(t, id)
		synctest.Wait()

		staged := d.library.StagedEvents()
		seen := map[core.PipelineEventID]bool{}
		for _, event := range staged {
			if event.TrackID != id || seen[event.EventID()] {
				t.Errorf("staged event %+v, want each event of this track once", event)
			}
			seen[event.EventID()] = true
		}
		if len(staged) == 0 {
			t.Error("no pipeline event was staged with the completion, want the acquire events")
		}
	})
}

func TestJourney_AnAcquiredTrackIsReportedAsASucceededJobWithTheFileItStored(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, fixtureTiers())
		id := d.seed(core.TrackPending)

		d.schedule(t, id)
		synctest.Wait()

		status := d.module.Status(t.Context())
		d.endedAs(t, id, download.JobRecord{State: core.JobSucceeded, Kind: core.JobKindAcquire, Run: 1})
		if status.Succeeded != 1 || status.Failed != 0 || status.InFlight != 0 {
			t.Errorf("status counts = %d succeeded, %d failed, %d in flight, want 1, 0, 0", status.Succeeded, status.Failed, status.InFlight)
		}
		if end := d.ends(t, id); len(end) == 1 && (end[0].ResolvedSource != downloadtest.ArtTrackURL || end[0].Stored.Bytes == 0) {
			t.Errorf("succeeded job reports source %q and %d stored bytes, want %s and the file's size", end[0].ResolvedSource, end[0].Stored.Bytes, downloadtest.ArtTrackURL)
		}
	})
}

func TestJourney_ATrackNoSourceFindsFailsAsNoMatchAndTheUserIsToldWhy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, nothingFound())
		id := d.seed(core.TrackPending)

		d.schedule(t, id)
		synctest.Wait()

		got := d.track(t, id)
		if got.Status != core.TrackFailed || reasonCode(got.FailureReason) != music.FailureNoMatchFound {
			t.Errorf("track = %s with reason %q, want failed as %s", got.Status, got.FailureReason, music.FailureNoMatchFound)
		}
		if told := d.heard.failures(); len(told) != 1 || told[0] != got.FailureReason {
			t.Errorf("the user was told of failures %q, want once, with the stored reason %q", told, got.FailureReason)
		}
		d.endedAs(t, id, download.JobRecord{State: core.JobFailed, Kind: core.JobKindAcquire, Run: 1})
	})
}

type libraryFailingTheTrackOnceItIsClaimed struct {
	download.TrackLibrary
	tracks *memory.Library
	once   sync.Once
}

func (l *libraryFailingTheTrackOnceItIsClaimed) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	l.once.Do(func() {
		track, _ := l.tracks.Track(id)
		track.Status, track.FailureReason, track.Version = core.TrackFailed, string(music.FailureAcquisitionRefused), track.Version+1
		l.tracks.Seed(track)
	})
	return errtest.SurfaceValue(l.TrackLibrary.Get(ctx, id, userId))
}

func TestJourney_ATrackTheLibraryFailsAfterItsJobIsClaimedRunsAgainFromPendingAndEndsWithThisRunsOutcome(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := unopenedDoor()
		deps := d.deps(download.Settings{}, nothingFound())
		deps.Library = &libraryFailingTheTrackOnceItIsClaimed{TrackLibrary: d.library, tracks: d.library}
		d.start(t, deps)
		id := d.seed(core.TrackPending)

		d.schedule(t, id)
		synctest.Wait()

		got := d.track(t, id)
		if got.Status != core.TrackFailed || reasonCode(got.FailureReason) != music.FailureNoMatchFound {
			t.Errorf("track = %s with reason %q, want failed as %s: the run that found the track failed after its claim set it pending and ran", got.Status, got.FailureReason, music.FailureNoMatchFound)
		}
		if told := d.heard.failures(); len(told) != 1 || told[0] != got.FailureReason {
			t.Errorf("the user was told of failures %q, want once, with this run's reason %q", told, got.FailureReason)
		}
		d.endedAs(t, id, download.JobRecord{State: core.JobFailed, Kind: core.JobKindAcquire, Run: 1})
	})
}

func TestJourney_AnOutageIsRetriedLaterWhileTheTrackStaysPendingAndTheUserIsToldNoFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		source.failFinds(outage())
		d := newDoor(t, download.Settings{}, only(source))
		id := d.seed(core.TrackPending)

		d.schedule(t, id)
		synctest.Wait()

		if got := d.track(t, id); got.Status != core.TrackPending || len(d.heard.failures()) != 0 {
			t.Errorf("after an outage the track is %s and the user was told %q, want pending and no failure", got.Status, d.heard.failures())
		}
		time.Sleep(afterEveryRetry)
		synctest.Wait()
		if got := d.track(t, id); got.Status != core.TrackReady {
			t.Errorf("after the retry the track is %s, want ready", got.Status)
		}
		d.endedAs(t, id,
			download.JobRecord{State: core.JobRetrying, Kind: core.JobKindAcquire, Run: 1},
			download.JobRecord{State: core.JobSucceeded, Kind: core.JobKindAcquire, Run: 2})
	})
}

func TestJourney_AnOutageOnEveryRunFailsTheTrackAsSourceUnavailableOnTheLastRunOnly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		source.failFinds(outage(), outage(), outage(), outage())
		d := newDoor(t, download.Settings{}, only(source))
		id := d.seed(core.TrackPending)

		d.schedule(t, id)
		for range 4 {
			synctest.Wait()
			time.Sleep(afterEveryRetry)
		}

		got := d.track(t, id)
		if got.Status != core.TrackFailed || reasonCode(got.FailureReason) != music.FailureSourceUnavailable {
			t.Errorf("track = %s with reason %q, want failed as %s", got.Status, got.FailureReason, music.FailureSourceUnavailable)
		}
		if asked := source.askedFor(); len(asked) != 3 {
			t.Errorf("the source was asked %d times, want three runs and no more", len(asked))
		}
		if told := d.heard.failures(); len(told) != 1 {
			t.Errorf("the user was told of failures %q, want only the last run's", told)
		}
	})
}

func TestJourney_ABrokenSearchFailsTheTrackAtOnceWithoutARetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		broken := &downloadtest.AnsweringSource{Source: "broken", FindErr: errors.New("yt-dlp search: output parsed to nothing")}
		d := newDoor(t, download.Settings{}, only(broken))
		id := d.seed(core.TrackPending)

		d.schedule(t, id)
		synctest.Wait()
		time.Sleep(afterEveryRetry)
		synctest.Wait()

		if got := d.track(t, id); got.Status != core.TrackFailed {
			t.Errorf("track = %s, want failed on its first run", got.Status)
		}
		if ends := d.ends(t, id); len(ends) != 1 || ends[0].State != core.JobFailed {
			t.Errorf("ended jobs = %+v, want one failed run and no retry", ends)
		}
	})
}

func (d *door) seedRejecting(rejected ...string) ids.TrackId {
	id := d.seed(core.TrackPending)
	var keys []core.SourceKey
	for _, url := range rejected {
		keys = append(keys, sourcekey.Of(url))
	}
	d.upgrades().Seed(id, core.UpgradeStateSnapshot{RejectedSourceKeys: keys})
	return id
}

func (d *door) upgrades() *memory.UpgradeState {
	return d.db.Upgrades().(*memory.UpgradeState)
}

func TestJourney_TheOnlyCandidateTheUserRejectedIsNeverDownloaded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, only(downloadtest.NewArtTrackSource(downloadtest.Clip)))
		id := d.seedRejecting(downloadtest.ArtTrackURL)

		d.schedule(t, id)
		synctest.Wait()

		if got := d.track(t, id); got.Status != core.TrackFailed {
			t.Errorf("track = %s, want failed rather than the rejected file", got.Status)
		}
		if len(d.shelf.held(t)) != 0 {
			t.Errorf("audio store holds %d files, want none", len(d.shelf.held(t)))
		}
	})
}

func TestJourney_ASourceTheUserRejectedIsPassedOverForTheNextOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, fixtureTiers())
		id := d.seedRejecting(downloadtest.ArtTrackURL)

		d.schedule(t, id)
		synctest.Wait()

		got := d.track(t, id)
		if got.Status != core.TrackReady || got.AudioSourceURL == nil || *got.AudioSourceURL != fakesources.UploadURL {
			t.Errorf("track = %s from %v, want ready from the upload %s", got.Status, got.AudioSourceURL, fakesources.UploadURL)
		}
	})
}

func TestJourney_AScheduleOfAReadyTrackWithItsFileRunsNoJobAndLeavesItUntouched(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		d := newDoor(t, download.Settings{}, only(source))
		id := d.seedReady(t, core.GradeF)
		before := d.track(t, id)

		d.schedule(t, id)
		synctest.Wait()

		if ends := d.ends(t, id); len(ends) != 0 {
			t.Errorf("the track's jobs ended as %+v, want no job run for a track that plays", ends)
		}
		if asked := source.askedFor(); len(asked) != 0 {
			t.Errorf("the source was asked for %v, want no search for a track that plays", asked)
		}
		if after := d.track(t, id); !reflect.DeepEqual(after, before) {
			t.Errorf("track = %+v, want it untouched: %+v", after, before)
		}
	})
}

func TestJourney_ATrackThePlayerFoundWithoutItsFileIsFetchedAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, fixtureTiers())
		id := d.seedReady(t, core.GradeF)
		if err := d.audio.Delete(t.Context(), oldAudioRef); err != nil {
			t.Fatalf("lose the stored file: %v", err)
		}
		d.markedFailedByThePlayer(id)

		d.schedule(t, id)
		synctest.Wait()

		got := d.track(t, id)
		if got.Status != core.TrackReady || got.AudioRef == nil || *got.AudioRef == oldAudioRef || len(d.storedFiles(t, *got.AudioRef)) != 1 {
			t.Errorf("track = %s on %v, want ready on a new file the store holds", got.Status, got.AudioRef)
		}
	})
}

func (j *journey) markedFailedByThePlayer(id ids.TrackId) {
	track, _ := j.library.Track(id)
	track.Status, track.AudioRef, track.Streamable, track.FailureReason = core.TrackFailed, nil, false, "audio file missing from storage"
	j.library.Seed(track)
}

func TestJourney_ATrackDeletedBeforeItsRunNeverRunsAndTheUserIsToldNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		releaseFirst := source.holdFind("First Song")
		d := newDoor(t, download.Settings{}, only(source))
		first, deleted := d.seedTitled("First Song"), d.seed(core.TrackPending)
		d.schedule(t, first)
		synctest.Wait()
		d.schedule(t, deleted)

		d.library.DeleteTrack(deleted)
		releaseFirst()
		synctest.Wait()

		if ended := d.ends(t, deleted); len(ended) != 0 {
			t.Errorf("ended jobs of the deleted track = %+v, want none: its job went with the track", ended)
		}
		if told := d.heard.failures(); len(told) != 0 {
			t.Errorf("the user was told of failures %q, want none for a deleted track", told)
		}
		if asked := source.askedFor(); slices.Contains(asked, "Fixture Song") {
			t.Errorf("the source was asked for %v, want no search for the deleted track", asked)
		}
	})
}

func TestJourney_ATrackDeletedDuringItsSearchEndsCancelledWithoutAFailure(t *testing.T) {
	for name, answer := range map[string]error{"no match": nil, "an outage": outage()} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				source := newHeldSource()
				if answer != nil {
					source.failFinds(answer)
				}
				release := source.holdFind("Fixture Song")
				d := newDoor(t, download.Settings{}, only(&noMatchAfter{heldSource: source, noMatch: answer == nil}))
				id := d.seed(core.TrackPending)
				d.schedule(t, id)
				synctest.Wait()

				d.library.DeleteTrack(id)
				release()
				synctest.Wait()
				time.Sleep(afterEveryRetry)
				synctest.Wait()

				d.endedAs(t, id, download.JobRecord{State: core.JobCancelled, Reason: "lease_lost", Kind: core.JobKindAcquire, Run: 1})
				if told := d.heard.failures(); len(told) != 0 {
					t.Errorf("the user was told of failures %q, want none for a deleted track", told)
				}
			})
		})
	}
}

type noMatchAfter struct {
	*heldSource
	noMatch bool
}

func (s *noMatchAfter) Find(ctx context.Context, req downloadtest.FindRequest) ([]downloadtest.AudioCandidate, error) {
	found, err := s.heldSource.Find(ctx, req)
	if s.noMatch && err == nil {
		return nil, nil
	}
	return found, err
}

func TestJourney_ATrackDeletedBeforeItsCommitEndsCancelledAndItsFileIsNotLeftServing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		release := source.holdFetch("Fixture Song")
		d := newDoor(t, download.Settings{}, only(source))
		id := d.seed(core.TrackPending)
		d.schedule(t, id)
		synctest.Wait()

		d.library.DeleteTrack(id)
		release()
		synctest.Wait()

		d.endedAs(t, id, download.JobRecord{State: core.JobCancelled, Reason: "lease_lost", Kind: core.JobKindAcquire, Run: 1})
		if told := d.heard.failures(); len(told) != 0 {
			t.Errorf("the user was told of failures %q, want none for a deleted track", told)
		}
		if held := d.shelf.held(t); len(held) != 0 {
			t.Errorf("audio store holds %v, want no file left for a deleted track", held)
		}
	})
}

func TestJourney_ATrackTheLibraryCannotWriteKeepsNoFileAndIsRetriedLaterWithoutAFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, fixtureTiers())
		id := d.seed(core.TrackPending)
		d.library.FailWrites(errors.New("connection reset"))

		d.schedule(t, id)
		synctest.Wait()

		if len(d.shelf.held(t)) != 0 {
			t.Errorf("audio store holds %d files, want the stored file rolled back", len(d.shelf.held(t)))
		}
		if got := d.track(t, id); got.Status != core.TrackPending || got.AudioRef != nil {
			t.Errorf("track = %s on %v, want it left pending with no file", got.Status, got.AudioRef)
		}
		d.endedAs(t, id, download.JobRecord{State: core.JobRetrying, Kind: core.JobKindAcquire, Run: 1})
		if told := d.heard.failures(); len(told) != 0 {
			t.Errorf("the user was told of failures %q, want none while the track waits for its next run", told)
		}

		d.library.FailWrites(nil)
		time.Sleep(afterEveryRetry)

		if got := d.track(t, id); got.Status != core.TrackReady || got.AudioRef == nil {
			t.Errorf("track = %s on %v once the library takes writes again, want ready on the fetched file", got.Status, got.AudioRef)
		}
		d.endedAs(t, id,
			download.JobRecord{State: core.JobRetrying, Kind: core.JobKindAcquire, Run: 1},
			download.JobRecord{State: core.JobSucceeded, Kind: core.JobKindAcquire, Run: 2})
	})
}

type libraryFailingAReadOnce struct {
	download.TrackLibrary
	mu     sync.Mutex
	passes int
	reads  int
}

func (l *libraryFailingAReadOnce) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	l.mu.Lock()
	l.reads++
	failing := l.reads == l.passes+1
	l.mu.Unlock()
	if failing {
		return nil, errors.New("connection reset")
	}
	return l.TrackLibrary.Get(ctx, id, userId)
}

type databaseKeepingItsQueue struct {
	*memory.Database
	mu    sync.Mutex
	queue ports.DownloadQueue
}

func (db *databaseKeepingItsQueue) JobQueue(rules ports.RequeueRules) ports.QueueFactory {
	open := db.Database.JobQueue(rules)
	return func(wake chan<- struct{}, now clock.Func) ports.DownloadQueue {
		db.mu.Lock()
		defer db.mu.Unlock()
		if db.queue == nil {
			db.queue = open(wake, now)
		}
		return db.queue
	}
}

type readEnd int

const (
	readPasses readEnd = iota
	readFaults
	readCutOff
)

type libraryReadingByScript struct {
	download.TrackLibrary
	mu     sync.Mutex
	script []readEnd
	reads  int
}

func (l *libraryReadingByScript) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	l.mu.Lock()
	end := readPasses
	if l.reads < len(l.script) {
		end = l.script[l.reads]
	}
	l.reads++
	l.mu.Unlock()
	switch end {
	case readCutOff:
		<-ctx.Done()
		return nil, fmt.Errorf("read cut off by the shutdown: %w", ctx.Err())
	case readFaults:
		return nil, errors.New("connection reset")
	case readPasses:
	}
	return l.TrackLibrary.Get(ctx, id, userId)
}

func (l *libraryReadingByScript) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.reads
}

type restartingDoor struct {
	*door
	db      *databaseKeepingItsQueue
	reads   *libraryReadingByScript
	sources downloadtest.SourceOrder
}

func newRestartingDoor(t *testing.T, sources downloadtest.SourceOrder, script ...readEnd) *restartingDoor {
	t.Helper()
	d := unopenedDoor()
	r := &restartingDoor{door: d, db: &databaseKeepingItsQueue{Database: d.db}, reads: &libraryReadingByScript{TrackLibrary: d.library, script: script}, sources: sources}
	r.open(t)
	return r
}

func (r *restartingDoor) open(t *testing.T) {
	t.Helper()
	deps := r.deps(download.Settings{AcquisitionDrainBudgetSeconds: 1}, r.sources)
	deps.Database, deps.Library = r.db, r.reads
	r.start(t, deps)
}

func (r *restartingDoor) restart(t *testing.T) {
	t.Helper()
	r.module.Shutdown(t.Context())
	r.open(t)
}

func TestJourney_TwoRestartsAndOneLibraryFaultDoNotRefuseATrack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newRestartingDoor(t, fixtureTiers(), readCutOff, readCutOff, readFaults)
		id := d.seed(core.TrackPending)
		d.schedule(t, id)
		for range 2 {
			time.Sleep(time.Minute)
			d.restart(t)
		}

		time.Sleep(afterEveryRetry)

		if got := d.reads.count(); got != 5 {
			t.Errorf("the track was read %d times, want 5: two runs cut off by restarts, one library fault, and a run that finished, which reads it to load and to write", got)
		}
		if got := d.track(t, id); got.Status != core.TrackReady {
			t.Errorf("track = %s (%q), want ready: two restarts and one library fault are not three faults in a row", got.Status, got.FailureReason)
		}
		if told := d.heard.failures(); len(told) != 0 {
			t.Errorf("the user was told of failures %q, want none", told)
		}
	})
}

func TestJourney_ARestartBetweenLibraryFaultsKeepsThemInARow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newRestartingDoor(t, fixtureTiers(), readFaults, readCutOff, readFaults, readFaults)
		id := d.seed(core.TrackPending)
		d.schedule(t, id)
		time.Sleep(time.Minute)
		d.restart(t)

		time.Sleep(afterEveryRetry)

		if got := d.reads.count(); got != 4 {
			t.Errorf("the track was read %d times, want 4: one read a run, and the third fault, on run 4, is the last", got)
		}
		if got := d.track(t, id); got.Status != core.TrackFailed || got.FailureReason != string(music.FailureAcquisitionRefused) {
			t.Errorf("track = %s (%q), want failed as %q: a restart says nothing about the library, so the faults stay in a row", got.Status, got.FailureReason, music.FailureAcquisitionRefused)
		}
	})
}

func TestJourney_ASourceOutageBetweenLibraryFaultsEndsTheirRow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		source.failFinds(outage())
		d := newRestartingDoor(t, only(source), readFaults, readPasses, readPasses, readFaults, readFaults)
		id := d.seed(core.TrackPending)

		d.schedule(t, id)
		time.Sleep(afterEveryRetry)

		if got := d.reads.count(); got != 7 {
			t.Errorf("the track was read %d times, want 7: a fault, an outage that reads it to load and to check it is still there, two faults, and a run that finished, which reads it to load and to write", got)
		}
		if got := d.track(t, id); got.Status != core.TrackReady {
			t.Errorf("track = %s (%q), want ready: the run that read the track and met an outage ended the row of faults", got.Status, got.FailureReason)
		}
		if told := d.heard.failures(); len(told) != 0 {
			t.Errorf("the user was told of failures %q, want none", told)
		}
	})
}

func TestJourney_ATrackTheLibraryCannotReadIsRetriedLaterWithoutAFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := unopenedDoor()
		deps := d.deps(download.Settings{}, fixtureTiers())
		deps.Library = &libraryFailingAReadOnce{TrackLibrary: d.library}
		d.start(t, deps)
		id := d.seed(core.TrackPending)
		logs := logging.CaptureJSON(t, slog.LevelInfo)

		d.schedule(t, id)
		synctest.Wait()

		released := downloadtest.FindLogRecord(t, logs, "background acquisition released: the library could not read or write the track")
		if released["level"] != slog.LevelWarn.String() {
			t.Errorf("release logged at %v, want %v so an operator sees the library failing", released["level"], slog.LevelWarn)
		}
		if strings.Contains(logs.String(), `"level":"ERROR"`) {
			t.Errorf("logs = %s, want no error line for a run that will be retried", logs.String())
		}

		if got := d.track(t, id); got.Status != core.TrackPending {
			t.Errorf("track = %s, want it left pending until its next run", got.Status)
		}
		d.endedAs(t, id, download.JobRecord{State: core.JobRetrying, Kind: core.JobKindAcquire, Run: 1})
		if ends := d.ends(t, id); len(ends) == 1 && strings.Count(ends[0].Reason, "get track") != 1 {
			t.Errorf("retry reason = %q, want the failed read named once", ends[0].Reason)
		}
		if told := d.heard.failures(); len(told) != 0 {
			t.Errorf("the user was told of failures %q, want none while the track waits for its next run", told)
		}

		time.Sleep(afterEveryRetry)

		if got := d.track(t, id); got.Status != core.TrackReady {
			t.Errorf("track = %s once the library reads again, want ready", got.Status)
		}
		d.endedAs(t, id,
			download.JobRecord{State: core.JobRetrying, Kind: core.JobKindAcquire, Run: 1},
			download.JobRecord{State: core.JobSucceeded, Kind: core.JobKindAcquire, Run: 2})
	})
}

func TestJourney_AReacquireWhoseTrackTheLibraryCannotReadKeepsTheOldFileAndIsRetriedLater(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := unopenedDoor()
		deps := d.deps(download.Settings{}, fixtureTiers())
		deps.Library = &libraryFailingAReadOnce{TrackLibrary: d.library, passes: 1}
		d.start(t, deps)
		id := d.seedReady(t, core.GradeF)

		if code := d.post(t, id, "reacquire"); code != http.StatusAccepted {
			t.Fatalf("POST reacquire = %d, want %d", code, http.StatusAccepted)
		}
		synctest.Wait()

		if got := d.track(t, id); got.Status != core.TrackReady || *got.AudioRef != oldAudioRef {
			t.Errorf("track = %s on %v, want ready on the old file until its next run", got.Status, *got.AudioRef)
		}
		d.endedAs(t, id, download.JobRecord{State: core.JobRetrying, Kind: core.JobKindReplace, Run: 1})
		if told := d.heard.failures(); len(told) != 0 {
			t.Errorf("the user was told of failures %q, want none while the reacquire waits for its next run", told)
		}

		time.Sleep(afterEveryRetry)

		if got := d.track(t, id); got.Status != core.TrackReady || *got.AudioRef == oldAudioRef {
			t.Errorf("track = %s on %v once the library reads again, want ready on a new file", got.Status, *got.AudioRef)
		}
		d.endedAs(t, id,
			download.JobRecord{State: core.JobRetrying, Kind: core.JobKindReplace, Run: 1},
			download.JobRecord{State: core.JobSucceeded, Kind: core.JobKindReplace, Run: 2})
	})
}

type libraryThatCannotRead struct {
	download.TrackLibrary
	mu     sync.Mutex
	passes int
	reads  int
}

func (l *libraryThatCannotRead) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	l.mu.Lock()
	l.reads++
	passing := l.reads <= l.passes
	l.mu.Unlock()
	if passing {
		return l.TrackLibrary.Get(ctx, id, userId)
	}
	return nil, errors.New("connection reset")
}

func (l *libraryThatCannotRead) Fail(context.Context, core.TrackClaim, string) error {
	return errors.New("get track: connection reset")
}

func (l *libraryThatCannotRead) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.reads
}

func TestJourney_ATrackTheLibraryNeverReadsIsRefusedAfterItsLastRunOnceTheRefusalIsWritten(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := unopenedDoor()
		reads := &libraryThatCannotRead{TrackLibrary: d.library}
		deps := d.deps(download.Settings{}, fixtureTiers())
		deps.Library = reads
		d.start(t, deps)
		id := d.seed(core.TrackPending)
		d.library.FailWrites(errors.New("connection reset"))
		logs := logging.CaptureJSON(t, slog.LevelInfo)
		const gaveUpLine = `"msg":"background acquisition gave up after its last run"`

		d.schedule(t, id)
		time.Sleep(afterThreePanickedRuns)

		if n := strings.Count(logs.String(), gaveUpLine); n != 0 {
			t.Errorf("logged giving up %d times, want none while the refusal is not written", n)
		}

		if got := reads.count(); got != 3 {
			t.Errorf("the track was read by %d runs, want 3 before a refusal the library could not write sends it to wait", got)
		}
		if got := d.track(t, id); got.Status != core.TrackPending {
			t.Errorf("track = %s, want it left pending while its refusal cannot be written", got.Status)
		}
		if told := d.heard.failures(); len(told) != 0 {
			t.Errorf("the user was told of failures %q, want none while the refusal is not written", told)
		}
		retrying := download.JobRecord{State: core.JobRetrying, Kind: core.JobKindAcquire}
		gaveUp := download.JobRecord{State: core.JobFailed, Kind: core.JobKindAcquire}
		d.endedAs(t, id, runOf(retrying, 1), runOf(retrying, 2), runOf(retrying, 3))

		d.library.FailWrites(nil)
		time.Sleep(afterEveryRetry)

		if got := d.track(t, id); got.Status != core.TrackFailed || got.FailureReason != string(music.FailureAcquisitionRefused) {
			t.Errorf("track = %s (%q) once the library takes writes again, want failed as %q", got.Status, got.FailureReason, music.FailureAcquisitionRefused)
		}
		if told := d.heard.failures(); !slices.Equal(told, []string{string(music.FailureAcquisitionRefused)}) {
			t.Errorf("the user was told of failures %q, want the refusal once", told)
		}
		d.endedAs(t, id, runOf(retrying, 1), runOf(retrying, 2), runOf(retrying, 3), runOf(gaveUp, 4))
		if n := strings.Count(logs.String(), gaveUpLine); n != 1 {
			t.Errorf("logged giving up %d times, want once, for the run whose refusal was written", n)
		}
	})
}

func TestJourney_AReacquireOfAReadyTrackTheLibraryNeverReadsGivesUpAfterItsLastRunAndLeavesItReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := unopenedDoor()
		deps := d.deps(download.Settings{}, fixtureTiers())
		deps.Library = &libraryThatCannotRead{TrackLibrary: d.library, passes: 1}
		d.start(t, deps)
		id := d.seedReady(t, core.GradeF)
		logs := logging.CaptureJSON(t, slog.LevelInfo)

		if code := d.post(t, id, "reacquire"); code != http.StatusAccepted {
			t.Fatalf("POST reacquire = %d, want %d", code, http.StatusAccepted)
		}
		time.Sleep(afterEveryRetry)

		if got := d.track(t, id); got.Status != core.TrackReady || *got.AudioRef != oldAudioRef {
			t.Errorf("track = %s on %v, want ready on the old file", got.Status, *got.AudioRef)
		}
		retrying := download.JobRecord{State: core.JobRetrying, Kind: core.JobKindReplace}
		d.endedAs(t, id, runOf(retrying, 1), runOf(retrying, 2), download.JobRecord{State: core.JobFailed, Kind: core.JobKindReplace, Run: 3})
		gaveUp := downloadtest.FindLogRecord(t, logs, "background acquisition gave up after its last run and left the track as it was: the track is not pending")
		if gaveUp["level"] != slog.LevelError.String() {
			t.Errorf("give-up logged at %v, want %v", gaveUp["level"], slog.LevelError)
		}
		if strings.Contains(logs.String(), `"msg":"background acquisition gave up after its last run"`) {
			t.Errorf("logs = %s, want no claim that the track was refused: nothing was written", logs.String())
		}
	})
}

type libraryDeletingTheTrackItRefuses struct {
	libraryThatCannotRead
	deleteTrack func(ids.TrackId)
}

func (l *libraryDeletingTheTrackItRefuses) Refuse(ctx context.Context, claim core.TrackClaim) error {
	l.deleteTrack(claim.TrackID)
	if err := l.TrackLibrary.Refuse(ctx, claim); err != nil {
		return fmt.Errorf("refuse a track deleted under the claim: %w", err)
	}
	return nil
}

func TestJourney_ARunWhoseRefusalFindsItsTrackDeletedIsRecordedAsLeaseLostNotAsGivenUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := unopenedDoor()
		library := &libraryDeletingTheTrackItRefuses{libraryThatCannotRead: libraryThatCannotRead{TrackLibrary: d.library}, deleteTrack: d.library.DeleteTrack}
		deps := d.deps(download.Settings{}, fixtureTiers())
		deps.Library = library
		d.start(t, deps)
		id := d.seed(core.TrackPending)
		logs := logging.CaptureJSON(t, slog.LevelInfo)

		d.schedule(t, id)
		time.Sleep(afterEveryRetry)

		retrying := download.JobRecord{State: core.JobRetrying, Kind: core.JobKindAcquire}
		lost := download.JobRecord{State: core.JobCancelled, Kind: core.JobKindAcquire, Reason: "lease_lost"}
		d.endedAs(t, id, runOf(retrying, 1), runOf(retrying, 2), runOf(lost, 3))
		if n := strings.Count(logs.String(), "background acquisition gave up"); n != 0 {
			t.Errorf("logged giving up %d times, want none: the refusal found the track gone, so nothing was given up", n)
		}
		if told := d.heard.failures(); len(told) != 0 {
			t.Errorf("the user was told of failures %q, want none for a track deleted under the run", told)
		}
	})
}

type libraryPanickingOnReads struct {
	download.TrackLibrary
	mu         sync.Mutex
	reads      int
	panics     int
	failsPanic bool
}

func (l *libraryPanickingOnReads) Refuse(ctx context.Context, claim core.TrackClaim) error {
	l.mu.Lock()
	panicking := l.failsPanic
	l.mu.Unlock()
	if panicking {
		panic("library write broke")
	}
	return l.TrackLibrary.Refuse(ctx, claim)
}

func (l *libraryPanickingOnReads) panicOnFail(panics bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.failsPanic = panics
}

func (l *libraryPanickingOnReads) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	l.mu.Lock()
	l.reads++
	panicking := l.reads <= l.panics
	l.mu.Unlock()
	if panicking {
		panic("library read broke")
	}
	return l.TrackLibrary.Get(ctx, id, userId)
}

func (l *libraryPanickingOnReads) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.reads
}

const afterThreePanickedRuns = 5 * time.Minute

func TestJourney_ATrackWhoseRunsKeepPanickingIsRefusedOnlyOnceTheLibraryCanWriteTheRefusal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := unopenedDoor()
		reads := &libraryPanickingOnReads{TrackLibrary: d.library, panics: 10}
		deps := d.deps(download.Settings{}, fixtureTiers())
		deps.Library = reads
		d.start(t, deps)
		id := d.seed(core.TrackPending)
		d.library.FailWrites(errors.New("connection reset"))

		d.schedule(t, id)
		time.Sleep(afterThreePanickedRuns)

		if got := reads.count(); got != 3 {
			t.Errorf("the track was read by %d runs, want 3 before a refusal the library could not write sends it to wait", got)
		}
		if got := d.track(t, id); got.Status != core.TrackPending {
			t.Errorf("track = %s, want it left pending while its refusal cannot be written", got.Status)
		}
		if told := d.heard.failures(); len(told) != 0 {
			t.Errorf("the user was told of failures %q, want none while the refusal is not written", told)
		}
		released := download.JobRecord{State: core.JobRetrying, Kind: core.JobKindAcquire, Reason: "panic"}
		panicked := download.JobRecord{State: core.JobFailed, Kind: core.JobKindAcquire, Reason: "panic"}
		d.endedAs(t, id, runOf(released, 1), runOf(released, 2), runOf(released, 3))

		d.library.FailWrites(nil)
		time.Sleep(afterEveryRetry)

		if got := d.track(t, id); got.Status != core.TrackFailed || got.FailureReason != string(music.FailureAcquisitionRefused) {
			t.Errorf("track = %s (%q) once the library takes writes again, want failed as %q", got.Status, got.FailureReason, music.FailureAcquisitionRefused)
		}
		if told := d.heard.failures(); !slices.Equal(told, []string{string(music.FailureAcquisitionRefused)}) {
			t.Errorf("the user was told of failures %q, want the refusal once", told)
		}
		d.endedAs(t, id, runOf(released, 1), runOf(released, 2), runOf(released, 3), runOf(panicked, 4))
	})
}

func TestJourney_ATrackWhoseRefusalPanicsAfterItsRunsPanickedIsRefusedOnlyOnceTheRefusalIsWritten(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := unopenedDoor()
		library := &libraryPanickingOnReads{TrackLibrary: d.library, panics: 10}
		library.panicOnFail(true)
		deps := d.deps(download.Settings{}, fixtureTiers())
		deps.Library = library
		d.start(t, deps)
		id := d.seed(core.TrackPending)

		d.schedule(t, id)
		time.Sleep(afterThreePanickedRuns)

		if got := library.count(); got != 3 {
			t.Errorf("the track was read by %d runs, want 3 before a refusal that panicked sends it to wait", got)
		}
		if got := d.track(t, id); got.Status != core.TrackPending {
			t.Errorf("track = %s, want it left pending while its refusal panics", got.Status)
		}
		if told := d.heard.failures(); len(told) != 0 {
			t.Errorf("the user was told of failures %q, want none while the refusal is not written", told)
		}
		released := download.JobRecord{State: core.JobRetrying, Kind: core.JobKindAcquire, Reason: "panic"}
		panicked := download.JobRecord{State: core.JobFailed, Kind: core.JobKindAcquire, Reason: "panic"}
		d.endedAs(t, id, runOf(released, 1), runOf(released, 2), runOf(released, 3))

		library.panicOnFail(false)
		time.Sleep(afterEveryRetry)

		if got := d.track(t, id); got.Status != core.TrackFailed || got.FailureReason != string(music.FailureAcquisitionRefused) {
			t.Errorf("track = %s (%q) once the refusal no longer panics, want failed as %q", got.Status, got.FailureReason, music.FailureAcquisitionRefused)
		}
		if told := d.heard.failures(); !slices.Equal(told, []string{string(music.FailureAcquisitionRefused)}) {
			t.Errorf("the user was told of failures %q, want the refusal once", told)
		}
		d.endedAs(t, id, runOf(released, 1), runOf(released, 2), runOf(released, 3), runOf(panicked, 4))
	})
}

func runOf(record download.JobRecord, run int) download.JobRecord {
	record.Run = run
	return record
}

func TestJourney_ASecondScheduleWhileTheTrackRunsIsAcceptedAndRunsNothingMoreOnceTheTrackIsReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		release := source.holdFind("Fixture Song")
		d := newDoor(t, download.Settings{}, only(source))
		id := d.seed(core.TrackPending)
		d.schedule(t, id)
		synctest.Wait()

		d.schedule(t, id)
		release()
		synctest.Wait()

		if got := d.track(t, id); got.Status != core.TrackReady {
			t.Errorf("track = %s, want ready", got.Status)
		}
		if asked := source.askedFor(); len(asked) != 1 {
			t.Errorf("the source was asked %v, want one search for the two schedules", asked)
		}
		d.endedAs(t, id, download.JobRecord{State: core.JobSucceeded, Kind: core.JobKindAcquire, Run: 1})
	})
}

func TestJourney_ABurstStartsATrackOnEveryIdleWorkerAtOnceAndTheRestWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		d := newDoor(t, download.Settings{AcquisitionConcurrency: 4}, only(source))
		var releases []func()
		var tracks []ids.TrackId
		for _, title := range []string{"One", "Two", "Three", "Four", "Five"} {
			releases = append(releases, source.holdFind(title))
			tracks = append(tracks, d.seedTitled(title))
		}
		synctest.Wait()

		for _, id := range tracks {
			d.schedule(t, id)
		}
		synctest.Wait()

		status := d.module.Status(t.Context())
		if len(source.askedFor()) != 4 || status.InFlight != 4 || status.QueueDepth != 1 {
			t.Errorf("searches %v, %d in flight and a queue of %d, want four running at once and one waiting", source.askedFor(), status.InFlight, status.QueueDepth)
		}
		for _, release := range releases {
			release()
		}
		synctest.Wait()
		for _, id := range tracks {
			if got := d.track(t, id); got.Status != core.TrackReady {
				t.Errorf("track %s = %s, want every waiting track to run once a worker frees", got.Title, got.Status)
			}
		}
	})
}

func TestJourney_APausedModuleAcceptsNoTrackAndRunsNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		d := newDoor(t, download.Settings{AcquisitionPaused: true}, only(source))
		id := d.seed(core.TrackPending)

		outcome, err := d.module.Schedule(t.Context(), d.user, id)
		synctest.Wait()

		if err != nil || outcome != download.SchedulePaused {
			t.Errorf("Schedule = %v, %v, want SchedulePaused", outcome, err)
		}
		if asked := source.askedFor(); len(asked) != 0 || d.track(t, id).Status != core.TrackPending {
			t.Errorf("searches %v and track %s, want no search and the track left pending", asked, d.track(t, id).Status)
		}
	})
}

func TestJourney_AStoppedModuleRefusesNewTracksRunsNothingAndCountsTheRefusals(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		d := newDoor(t, download.Settings{}, only(source))
		id := d.seed(core.TrackPending)
		d.module.Shutdown(t.Context())

		outcome, err := d.module.Schedule(t.Context(), d.user, id)
		synctest.Wait()

		if err != nil || outcome != download.ScheduleShuttingDown {
			t.Errorf("Schedule = %v, %v, want ScheduleShuttingDown", outcome, err)
		}
		if status := d.module.Status(t.Context()); status.Rejected != 1 || len(source.askedFor()) != 0 {
			t.Errorf("status counts %d refusals and the source was asked %v, want one refusal and no search", status.Rejected, source.askedFor())
		}
	})
}

func TestJourney_ShutdownLetsARunningTrackFinishWithinItsDrainBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		d := newDoor(t, download.Settings{AcquisitionDrainBudgetSeconds: 60}, only(source))
		id := d.seed(core.TrackPending)
		fetched, _ := clock.NewTimer(20 * time.Second)
		source.fetchUntil("Fixture Song", fetched)
		start := clock.Now()
		d.schedule(t, id)
		synctest.Wait()

		d.module.Shutdown(t.Context())

		if waited := clock.Now().Sub(start); waited != 20*time.Second {
			t.Errorf("Shutdown returned after %s, want once the running fetch ended, 20s later", waited)
		}
		if got := d.track(t, id); got.Status != core.TrackReady {
			t.Errorf("track = %s, want the running job left to finish and the track ready", got.Status)
		}
	})
}

func TestJourney_ShutdownPastTheDrainBudgetLeavesTheTrackPendingWithoutAFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		source.holdFind("Fixture Song")
		d := newDoor(t, download.Settings{AcquisitionDrainBudgetSeconds: 1}, only(source))
		id := d.seed(core.TrackPending)
		d.schedule(t, id)
		synctest.Wait()

		d.module.Shutdown(t.Context())
		synctest.Wait()

		if got := d.track(t, id); got.Status != core.TrackPending || len(d.heard.failures()) != 0 {
			t.Errorf("track = %s and the user was told %q, want it pending for the next start and no failure", got.Status, d.heard.failures())
		}
		d.endedAs(t, id, download.JobRecord{State: core.JobCancelled, Reason: "shutdown", Kind: core.JobKindAcquire, Run: 1})
	})
}

type databaseWithOutcomes struct {
	*memory.Database
	outcomes *memory.OutcomeRepo
}

func (db databaseWithOutcomes) Outcomes() ports.OutcomeRecorder { return db.outcomes }

func (db databaseWithOutcomes) AddTrack(id ids.TrackId) {
	db.Database.AddTrack(id)
	db.outcomes.AddTrack(id)
}

func newDoorRecordingOutcomes(t *testing.T, cfg download.Settings, sources downloadtest.SourceOrder) (*door, *memory.OutcomeRepo) {
	t.Helper()
	d := unopenedDoor()
	outcomes := memory.NewOutcomeRepo(clock.Now)
	deps := d.deps(cfg, sources)
	deps.Database = databaseWithOutcomes{Database: d.db, outcomes: outcomes}
	d.start(t, deps)
	return d, outcomes
}

type fetchBrokenFor struct {
	downloadtest.AudioSource
	title string
}

func (s fetchBrokenFor) Fetch(ctx context.Context, candidate downloadtest.AudioCandidate, outDir string) (downloadtest.FetchedAudio, error) {
	if candidate.Title == s.title {
		return downloadtest.FetchedAudio{}, errors.New("fetch failed")
	}
	return s.AudioSource.Fetch(ctx, candidate, outDir)
}

func TestJourney_EveryFinishedJobRecordsOneOutcomeNamingTheSourceHostOnlyWhenAFileWasKept(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := fetchBrokenFor{AudioSource: downloadtest.NewArtTrackSource(downloadtest.Clip), title: "Broken Song"}
		d, outcomes := newDoorRecordingOutcomes(t, download.Settings{}, only(source))
		failed, kept := d.seedTitled("Broken Song"), d.seed(core.TrackPending)

		d.schedule(t, failed)
		synctest.Wait()
		d.schedule(t, kept)
		synctest.Wait()

		type outcome struct {
			state download.JobRecord
			host  string
		}
		for id, want := range map[ids.TrackId]outcome{
			failed: {download.JobRecord{State: core.JobFailed, Kind: core.JobKindAcquire, Run: 1}, ""},
			kept:   {download.JobRecord{State: core.JobSucceeded, Kind: core.JobKindAcquire, Run: 1}, "fixture.invalid"},
		} {
			recorded := outcomes.Recorded(id)
			if len(recorded) != 1 {
				t.Errorf("recorded %d outcomes for a track, want one", len(recorded))
				continue
			}
			got := outcome{download.JobRecord{State: recorded[0].Outcome, Kind: recorded[0].Kind, Run: recorded[0].Run}, recorded[0].SourceHost}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("recorded outcome %+v, want %+v", got, want)
			}
		}
	})
}

func TestJourney_AFailingOutcomeStoreChangesNothingForTheTrack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d, outcomes := newDoorRecordingOutcomes(t, download.Settings{}, fixtureTiers())
		outcomes.FailWith(errors.New("outcome table is gone"))
		id := d.seed(core.TrackPending)

		d.schedule(t, id)
		synctest.Wait()

		if got := d.track(t, id); got.Status != core.TrackReady {
			t.Errorf("track = %s, want ready whatever the outcome store says", got.Status)
		}
		d.endedAs(t, id, download.JobRecord{State: core.JobSucceeded, Kind: core.JobKindAcquire, Run: 1})
	})
}

func TestJourney_ARetryTheLibraryCannotMarkPendingIsAnsweredWithAnErrorAndQueuesNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, fixtureTiers())
		id := d.seed(core.TrackFailed)
		d.library.FailWrites(errors.New("connection reset"))

		code := d.post(t, id, "retry")
		d.library.FailWrites(nil)
		time.Sleep(afterEveryRetry)

		if code != http.StatusInternalServerError {
			t.Errorf("POST retry = %d, want %d so the user sees the retry was not taken", code, http.StatusInternalServerError)
		}
		if got := d.track(t, id); got.Status != core.TrackFailed {
			t.Errorf("track = %s, want it left failed for the user to retry again", got.Status)
		}
		if ends := d.ends(t, id); len(ends) != 0 {
			t.Errorf("ended jobs = %+v, want none for a retry that was not queued", ends)
		}
	})
}

func TestJourney_ARetryIsAdmittedAgainOnceItsMinuteHasPassed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, nothingFound())
		id := d.seed(core.TrackFailed)
		if code := d.post(t, id, "retry"); code != http.StatusAccepted {
			t.Fatalf("first POST retry = %d, want %d", code, http.StatusAccepted)
		}
		synctest.Wait()

		inside := refusalIn(t, d.answer(t, id, "retry"))
		time.Sleep(time.Minute)
		after := d.post(t, id, "retry")

		if inside.status != http.StatusTooManyRequests || after != http.StatusAccepted {
			t.Errorf("POST retry inside the minute = %d, after it = %d, want %d then %d", inside.status, after, http.StatusTooManyRequests, http.StatusAccepted)
		}
	})
}

func TestJourney_RetryAndReacquireCooldownsAreSeparate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, fixtureTiers())
		id := d.seed(core.TrackFailed)
		if code := d.post(t, id, "retry"); code != http.StatusAccepted {
			t.Fatalf("POST retry = %d, want %d", code, http.StatusAccepted)
		}
		synctest.Wait()

		code := d.post(t, id, "reacquire")

		if code != http.StatusAccepted {
			t.Errorf("POST reacquire right after a retry = %d, want %d: the two cooldowns are separate", code, http.StatusAccepted)
		}
	})
}

func TestJourney_AReacquireThatFindsNothingKeepsTheOldFileAndTellsTheUserTheReplaceFailed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, nothingFound())
		id := d.seedReady(t, core.GradeF)
		before := d.track(t, id)

		if code := d.post(t, id, "reacquire"); code != http.StatusAccepted {
			t.Fatalf("POST reacquire = %d, want %d", code, http.StatusAccepted)
		}
		synctest.Wait()

		after := d.track(t, id)
		if after.Status != core.TrackReady || *after.AudioRef != oldAudioRef || len(d.storedFiles(t, oldAudioRef)) != 1 {
			t.Errorf("track = %s on %v, want still ready on the old file, which the store keeps", after.Status, *after.AudioRef)
		}
		if replace, acquire := d.heard.of(events.TrackReplaceFailed{}), d.heard.failures(); len(replace) != 1 || len(acquire) != 0 {
			t.Errorf("the user was told %d replace failures and acquire failures %q, want one replace failure only", len(replace), acquire)
		}
		_ = before
	})
}

func TestJourney_AReacquireNeverFetchesTheFileItReplaces(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, fixtureTiers())
		id := d.seedReady(t, core.GradeF)
		track := d.track(t, id)
		current := downloadtest.ArtTrackURL
		track.AudioSourceURL = &current
		d.library.Seed(track)

		if code := d.post(t, id, "reacquire"); code != http.StatusAccepted {
			t.Fatalf("POST reacquire = %d, want %d", code, http.StatusAccepted)
		}
		synctest.Wait()

		got := d.track(t, id)
		if got.AudioSourceURL == nil || *got.AudioSourceURL != fakesources.UploadURL {
			t.Errorf("reacquired from %v, want the other source %s, never the current one", got.AudioSourceURL, fakesources.UploadURL)
		}
	})
}

func TestJourney_AReacquireKeepsTheOldFileAndHandsItToTheSweepForAfterTheGrace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{AcquisitionSupersededAudioGrace: 10 * time.Minute}, fixtureTiers())
		id := d.seedReady(t, core.GradeF)
		swapped := clock.Now()

		if code := d.post(t, id, "reacquire"); code != http.StatusAccepted {
			t.Fatalf("POST reacquire = %d, want %d", code, http.StatusAccepted)
		}
		synctest.Wait()

		want := []core.OrphanedAudio{{AudioRef: oldAudioRef, UserId: d.user, TrackId: id, NotBefore: swapped.Add(10 * time.Minute)}}
		if got := d.swept.queued(); !reflect.DeepEqual(got, want) {
			t.Errorf("handed to the sweep %+v, want %+v", got, want)
		}
		if kept := d.storedFiles(t, oldAudioRef); len(kept) != 1 {
			t.Error("the old file is gone at once, want it kept for listeners until the sweep")
		}
	})
}

func TestJourney_AReacquireWhoseCommitFailsKeepsTheOldFileAndLeavesNoNewOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, fixtureTiers())
		id := d.seedReady(t, core.GradeF)
		if code := d.post(t, id, "reacquire"); code != http.StatusAccepted {
			t.Fatalf("POST reacquire = %d, want %d", code, http.StatusAccepted)
		}
		d.library.FailWrites(errors.New("connection reset"))
		synctest.Wait()

		if got := d.track(t, id); got.Status != core.TrackReady || *got.AudioRef != oldAudioRef || len(d.shelf.held(t)) != 1 {
			t.Errorf("track = %s on %v with %d stored files, want ready on the old file, the only one stored", got.Status, *got.AudioRef, len(d.shelf.held(t)))
		}
	})
}

func (d *door) pickForUpgrade(t *testing.T, id ids.TrackId, grade core.Grade) {
	t.Helper()
	d.upgrades().PickCandidates([]core.UpgradeCandidate{{UserID: d.user, TrackID: id, Grade: string(grade)}}, nil)
	plan, _ := d.module.PlanUpgrades()
	if err := plan(t.Context()); err != nil {
		t.Fatalf("plan: %v", err)
	}
}

func upgradesOn() download.Settings {
	return download.Settings{AcquisitionUpgradeConcurrency: 1, AcquisitionUpgradeMaxTries: 3, AcquisitionUpgradePerHour: 6}
}

func (j *journey) evidenceOf(t *testing.T, id ids.TrackId) core.AcquisitionEvidence {
	t.Helper()
	evidence, err := j.database.AcquisitionEvidence().Evidence(t.Context(), id)
	if err != nil {
		t.Fatalf("read the evidence of %s: %v", id, err)
	}
	return evidence
}

func TestJourney_AnUpgradeSwapsInABetterFileWithoutTellingTheUser(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, upgradesOn(), fixtureTiers())
		id := d.seedReady(t, core.GradeF)

		d.pickForUpgrade(t, id, core.GradeF)
		synctest.Wait()

		got := d.track(t, id)
		if *got.AudioRef == oldAudioRef || !d.evidenceOf(t, got.ID).Grade.Beats(core.GradeF) {
			t.Errorf("track on %s graded %q, want a new file graded above F", *got.AudioRef, d.evidenceOf(t, got.ID).Grade)
		}
		if len(d.heard.heard) != 0 {
			t.Errorf("the user was told %+v, want nothing: an upgrade is silent", d.heard.heard)
		}
		d.endedAs(t, id, download.JobRecord{State: core.JobSucceeded, Kind: core.JobKindUpgrade, Run: 1})
	})
}

func TestJourney_AnUpgradeThatFindsNothingBetterKeepsTheOldFileAndRejectsTheTriedSource(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, upgradesOn(), fixtureTiers())
		id := d.seedReady(t, core.GradeB)
		before := d.track(t, id)

		d.pickForUpgrade(t, id, core.GradeB)
		synctest.Wait()

		if after := d.track(t, id); *after.AudioRef != oldAudioRef || len(d.storedFiles(t, oldAudioRef)) != 1 {
			t.Errorf("track on %s, want it kept on the old file %s, which stays stored", *after.AudioRef, *before.AudioRef)
		}
		d.endedAs(t, id, download.JobRecord{State: core.JobKept, Kind: core.JobKindUpgrade, Run: 1})
		state, err := d.upgrades().State(t.Context(), id)
		if err != nil || !slices.Contains(state.RejectedSourceKeys, sourcekey.Of(downloadtest.ArtTrackURL)) {
			t.Errorf("rejected sources = %v, %v, want the tried %s so the next upgrade passes it over", state.RejectedSourceKeys, err, downloadtest.ArtTrackURL)
		}
	})
}

func TestJourney_AGradeATrackIsNeverReplacedByAnUpgrade(t *testing.T) {
	for _, grade := range []core.Grade{core.GradeA, core.GradeAUser} {
		t.Run(string(grade), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				source := newHeldSource()
				d := newDoor(t, upgradesOn(), only(source))
				id := d.seedReady(t, grade)

				d.pickForUpgrade(t, id, grade)
				synctest.Wait()

				if after := d.track(t, id); *after.AudioRef != oldAudioRef || len(source.askedFor()) != 0 {
					t.Errorf("track on %s after searches %v, want the %s file kept and no search", *after.AudioRef, source.askedFor(), grade)
				}
			})
		})
	}
}

func TestJourney_AUserReacquireTakesOverARunningUpgradeWhichNeverCommits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		releaseUpgrade := source.holdFetch("Fixture Song")
		d, outcomes := newDoorRecordingOutcomes(t, upgradesOn(), only(source))
		id := d.seedReady(t, core.GradeF)
		d.pickForUpgrade(t, id, core.GradeF)
		synctest.Wait()

		releaseReplace := source.holdFetch("Fixture Song")
		code := d.post(t, id, "reacquire")
		synctest.Wait()
		releaseUpgrade()
		synctest.Wait()
		d.wantWork(t, map[ids.TrackId]core.JobKind{id: core.JobKindReplace}, 0, "after the upgrade ended")
		releaseReplace()
		synctest.Wait()

		if code != http.StatusAccepted {
			t.Fatalf("POST reacquire during an upgrade = %d, want %d: the user's replace takes over", code, http.StatusAccepted)
		}
		d.wantWork(t, map[ids.TrackId]core.JobKind{}, 0, "after both jobs ended")
		want := map[core.JobKind]download.JobRecord{
			core.JobKindUpgrade: {State: core.JobCancelled, Reason: "lease_lost", Kind: core.JobKindUpgrade, Run: 1},
			core.JobKindReplace: {State: core.JobSucceeded, Kind: core.JobKindReplace, Run: 1},
		}
		ended := map[core.JobKind]download.JobRecord{}
		for _, end := range d.ends(t, id) {
			ended[end.Kind] = download.JobRecord{State: end.State, Reason: end.Reason, Kind: end.Kind, Run: end.Run}
		}
		if !reflect.DeepEqual(ended, want) {
			t.Errorf("ended jobs by kind = %+v, want each job's own end: %+v", ended, want)
		}
		rows := map[core.JobKind]download.JobRecord{}
		for _, row := range outcomes.Recorded(id) {
			rows[row.Kind] = download.JobRecord{State: row.Outcome, Reason: row.Reason, Kind: row.Kind, Run: row.Run}
		}
		if !reflect.DeepEqual(rows, want) {
			t.Errorf("outcome rows by kind = %+v, want one row per job with its own kind and run: %+v", rows, want)
		}
		if got := d.track(t, id); got.Status != core.TrackReady || *got.AudioRef == oldAudioRef {
			t.Errorf("track = %s on %s, want ready on the replace's new file", got.Status, *got.AudioRef)
		}
	})
}

func TestJourney_AReplaceThatTookOverAnUpgradeWaitsForAFreeWorkerAndThenRuns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newHeldSource()
		releaseBlocker := source.holdFind("Blocker")
		releaseUpgrade := source.holdFetch("Fixture Song")
		cfg := upgradesOn()
		cfg.AcquisitionConcurrency, cfg.AcquisitionDownloadConcurrency = 1, 3
		d := newDoor(t, cfg, only(source))
		blocker := d.seedTitled("Blocker")
		id := d.seedReady(t, core.GradeF)
		d.schedule(t, blocker)
		synctest.Wait()
		d.pickForUpgrade(t, id, core.GradeF)
		synctest.Wait()

		if code := d.post(t, id, "reacquire"); code != http.StatusAccepted {
			t.Fatalf("POST reacquire during an upgrade = %d, want %d", code, http.StatusAccepted)
		}
		releaseUpgrade()
		synctest.Wait()
		d.wantWork(t, map[ids.TrackId]core.JobKind{blocker: core.JobKindAcquire}, 1, "after the upgrade ended with the only worker busy")
		releaseBlocker()
		synctest.Wait()

		d.wantWork(t, map[ids.TrackId]core.JobKind{}, 0, "after the blocker and the replace ended")
		d.endedAs(t, id,
			download.JobRecord{State: core.JobCancelled, Reason: "lease_lost", Kind: core.JobKindUpgrade, Run: 1},
			download.JobRecord{State: core.JobSucceeded, Kind: core.JobKindReplace, Run: 1})
	})
}

func bothFirst() downloadtest.SourceOrder {
	return downloadtest.SourceOrder{First: []downloadtest.AudioSource{downloadtest.NewArtTrackSource(downloadtest.Clip), downloadtest.NewUploadSource(downloadtest.Clip)}}
}

func (d *door) priorRejection(id ids.TrackId, url string, expectedSeconds float64) {
	rejections := d.db.Rejections().(*memory.RejectionRepo)
	rejections.Seed(id, core.PriorRejection{SourceKey: sourcekey.Of(url), Basis: &core.RejectionBasis{ExpectedSeconds: expectedSeconds}})
}

func TestJourney_ASourceRejectedBeforeIsSkippedOnlyWhileItsBasisStillHolds(t *testing.T) {
	cases := map[string]struct {
		rejectedAt float64
		sources    downloadtest.SourceOrder
		wantFrom   string
	}{
		"the same length, with another source to try": {212, bothFirst(), fakesources.UploadURL},
		"another length": {180, bothFirst(), downloadtest.ArtTrackURL},
		"the same length, but the only candidate": {212, only(downloadtest.NewArtTrackSource(downloadtest.Clip)), downloadtest.ArtTrackURL},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				d := newDoor(t, download.Settings{}, tc.sources)
				id := d.seed(core.TrackPending)
				d.priorRejection(id, downloadtest.ArtTrackURL, tc.rejectedAt)

				d.schedule(t, id)
				synctest.Wait()

				if got := d.track(t, id); got.Status != core.TrackReady || got.AudioSourceURL == nil || *got.AudioSourceURL != tc.wantFrom {
					t.Errorf("track = %s from %v, want ready from %s", got.Status, got.AudioSourceURL, tc.wantFrom)
				}
			})
		})
	}
}

func TestJourney_AFailingRejectionStoreNeverChangesTheOutcome(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newDoor(t, download.Settings{}, fixtureTiers())
		id := d.seed(core.TrackPending)
		rejections := d.db.Rejections().(*memory.RejectionRepo)
		rejections.FailActive(errors.New("rejection table is gone"))
		rejections.FailRecord(errors.New("rejection table is gone"))

		d.schedule(t, id)
		synctest.Wait()

		if got := d.track(t, id); got.Status != core.TrackReady || got.AudioSourceURL == nil || *got.AudioSourceURL != downloadtest.ArtTrackURL {
			t.Errorf("track = %s from %v, want ready from %s whatever the rejection store says", got.Status, got.AudioSourceURL, downloadtest.ArtTrackURL)
		}
	})
}

type shortFileSource struct{ downloadtest.AudioSource }

func (s shortFileSource) Fetch(ctx context.Context, candidate downloadtest.AudioCandidate, outDir string) (downloadtest.FetchedAudio, error) {
	candidate.Duration = music.TrackLength{}
	return s.AudioSource.Fetch(ctx, candidate, outDir)
}

func TestJourney_AFileOfTheWrongLengthIsRememberedWithItsBasisAndTheNextSourceIsTaken(t *testing.T) {
	if ffprobe, _ := downloadtest.FfprobeAvailable(""); !ffprobe {
		t.Skip("ffprobe not installed, so the short file's length is never measured")
	}
	synctest.Test(t, func(t *testing.T) {
		short := shortFileSource{AudioSource: downloadtest.NewArtTrackSource(downloadtest.Clip)}
		d := newDoor(t, download.Settings{}, downloadtest.SourceOrder{First: []downloadtest.AudioSource{short}, Fallback: []downloadtest.AudioSource{downloadtest.NewUploadSource(downloadtest.Clip)}})
		id := d.seed(core.TrackPending)

		d.schedule(t, id)
		synctest.Wait()

		recorded := d.db.Rejections().(*memory.RejectionRepo).Recorded()
		want := core.RejectionBasis{ExpectedSeconds: 212}
		if len(recorded) != 1 || recorded[0].SourceKey != sourcekey.Of(downloadtest.ArtTrackURL) || recorded[0].Basis != want {
			t.Errorf("remembered rejections = %+v, want the short file's source once, judged on %+v", recorded, want)
		}
		if got := d.track(t, id); got.AudioSourceURL == nil || *got.AudioSourceURL != fakesources.UploadURL {
			t.Errorf("track = %s from %v, want ready from the upload instead", got.Status, got.AudioSourceURL)
		}
	})
}

type pinnedResolver struct{}

func (pinnedResolver) Resolve(_ context.Context, q music.RecordingIdentity) (core.ResolvedRecording, error) {
	mbid := core.MBID(q.RecordingMBID)
	return core.ResolvedRecording{MBID: mbid, MBIDs: []core.MBID{mbid}}, nil
}

type foundRerecording struct {
	mu    sync.Mutex
	label core.TrackLabel
	asked []core.RerecordingQuery
}

func (f *foundRerecording) FindRerecording(_ context.Context, q core.RerecordingQuery) (core.TrackLabel, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked = append(f.asked, q)
	return f.label, true, nil
}

func (f *foundRerecording) queries() []core.RerecordingQuery {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.asked)
}

const (
	originalMBID    core.MBID = "4f1b8c2e-5d3a-4e6b-9c7d-0a1b2c3d4e5f"
	rerecordingMBID core.MBID = "25d68187-ee71-4f06-9e58-0b49d66bf8a8"
)

func rerecordedLabel() core.TrackLabel {
	return core.TrackLabel{MBID: rerecordingMBID, Title: "Fixture Song (classic version)", Album: "Fixture Song", Year: 2025, Duration: music.KnownTrackLength(194)}
}

type onlyARerecordingFits struct {
	downloadtest.AudioSource
	originalFits bool
}

func (s onlyARerecordingFits) Find(ctx context.Context, req downloadtest.FindRequest) ([]downloadtest.AudioCandidate, error) {
	if req.Title == rerecordedLabel().Title || s.originalFits {
		return s.AudioSource.Find(ctx, req)
	}
	return []downloadtest.AudioCandidate{downloadtest.Candidate("https://fixture.invalid/live.mp3",
		downloadtest.WithTitle(req.Title), downloadtest.WithChannel("Fan Uploads"), downloadtest.WithDuration(292))}, nil
}

func (d *door) seedWithRecording(mbid core.MBID) ids.TrackId {
	pinned := mbid
	return d.addTrack(memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: d.user, Title: "Fixture Song", Artist: "Fixture Artist",
		CatalogDuration: music.KnownTrackLength(195), CatalogMBID: &pinned, Status: core.TrackPending,
	}})
}

func newDoorFindingRerecordings(t *testing.T, originalFits bool) (*door, *foundRerecording) {
	t.Helper()
	finder := &foundRerecording{label: rerecordedLabel()}
	d := unopenedDoor()
	deps := d.deps(download.Settings{}, only(onlyARerecordingFits{AudioSource: downloadtest.NewArtTrackSource(downloadtest.Clip), originalFits: originalFits}))
	deps.RecordingResolver, deps.Rerecordings = pinnedResolver{}, finder
	d.start(t, deps)
	return d, finder
}

func TestJourney_WithNoFittingOriginalTheOfficialRerecordingIsTakenAndLabelledAsIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d, finder := newDoorFindingRerecordings(t, false)
		id := d.seedWithRecording(originalMBID)

		d.schedule(t, id)
		synctest.Wait()

		got := d.track(t, id)
		if got.Status != core.TrackReady || got.Title != rerecordedLabel().Title || got.CatalogMBID == nil || *got.CatalogMBID != rerecordingMBID {
			t.Errorf("track = %s titled %q on recording %v, want ready and labelled as the rerecording %s", got.Status, got.Title, got.CatalogMBID, rerecordingMBID)
		}
		if asked := finder.queries(); len(asked) != 1 || asked[0].OriginalMBID != originalMBID {
			t.Errorf("rerecordings asked for %+v, want once, for the original %s", asked, originalMBID)
		}
	})
}

func TestJourney_AFittingOriginalNeverAsksForARerecording(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d, finder := newDoorFindingRerecordings(t, true)
		id := d.seedWithRecording(originalMBID)

		d.schedule(t, id)
		synctest.Wait()

		got := d.track(t, id)
		if got.Status != core.TrackReady || got.Title != "Fixture Song" || *got.CatalogMBID != originalMBID {
			t.Errorf("track = %s titled %q on recording %v, want ready and still the original", got.Status, got.Title, *got.CatalogMBID)
		}
		if asked := finder.queries(); len(asked) != 0 {
			t.Errorf("rerecordings asked for %+v, want none once the original fits", asked)
		}
	})
}

func TestJourney_AnUpgradeGivesUpAfterItsMaximumTriesAndKeepsTheOldFile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := upgradesOn()
		cfg.AcquisitionUpgradeMaxTries = 2
		d := newDoor(t, cfg, fixtureTiers())
		id := d.seedReady(t, core.GradeB)

		d.pickForUpgrade(t, id, core.GradeB)
		synctest.Wait()
		afterOne := d.upgrades().GaveUp()
		d.pickForUpgrade(t, id, core.GradeB)
		synctest.Wait()

		if afterTwo := d.upgrades().GaveUp(); len(afterOne) != 0 || len(afterTwo) != 1 {
			t.Errorf("give-ups after one try = %q, after two = %q, want none, then one", afterOne, afterTwo)
		}
		if got := d.track(t, id); *got.AudioRef != oldAudioRef {
			t.Errorf("track on %s, want the old file kept to the end", *got.AudioRef)
		}
	})
}

func (d *door) postCorrelated(t *testing.T, id ids.TrackId, action string, corr correlation.ID) int {
	t.Helper()
	router := chi.NewRouter()
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := logging.ContextWithCorrelationID(requestuser.ContextWithUserID(r.Context(), d.user), corr)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	d.module.MountRoutes(router)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/tracks/"+id.UUID().String()+"/"+action, nil))
	return rec.Code
}

func TestJourney_EveryEventOfARequestedRunCarriesTheRequestsCorrelationID(t *testing.T) {
	for _, run := range []struct {
		action string
		seed   func(t *testing.T, d *door) ids.TrackId
	}{
		{"retry", func(_ *testing.T, d *door) ids.TrackId { return d.seed(core.TrackFailed) }},
		{"reacquire", func(t *testing.T, d *door) ids.TrackId { return d.seedReady(t, core.GradeF) }},
	} {
		t.Run(run.action, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				d := newDoor(t, download.Settings{}, fixtureTiers())
				id := run.seed(t, d)
				corr := correlation.New()

				if code := d.postCorrelated(t, id, run.action, corr); code != http.StatusAccepted {
					t.Fatalf("POST %s = %d, want %d", run.action, code, http.StatusAccepted)
				}
				synctest.Wait()

				d.heard.allCarry(t, corr)
			})
		})
	}
}
