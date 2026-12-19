package download_test

import (
	"altune/api/download"
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/savedlink"
	"altune/api/download/internal/adapters/youtubemusic"
	"altune/api/download/internal/adapters/ytdlp"
	"altune/api/download/internal/adapters/ytmsearch"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/platform/outbound"
	"altune/api/platform/outbound/outboundtest"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/dbtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"altune/api/shared/random"
	"altune/api/shared/requestuser"
	"altune/api/shared/timingtest"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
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

func (verdictSink) RecordInPlaceVerdict(context.Context, ids.TrackId, core.InPlaceRecord) (bool, error) {
	return true, nil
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
		Database:          memory.NewDatabase(clock.Now),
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
		Now:               clock.Now,
		Sleep:             clock.Sleep,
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

func TestNew_OneUserMayQueuePastTheOldGlobalDepth(t *testing.T) {
	const concurrency = 2
	deps := offlineDeps(download.Settings{AcquisitionDownloadConcurrency: 1, AcquisitionConcurrency: concurrency}, fixtureTiers())
	s := newModuleOn(t, deps)

	userA := ids.NewUserId(ids.Real())
	const pastOldGlobalDepth = concurrency*4 + 5
	for i := 0; i < pastOldGlobalDepth; i++ {
		if outcome, err := s.Schedule(t.Context(), userA, knownTrack(t, deps.Database)); err != nil || outcome != download.ScheduleAccepted {
			t.Fatalf("schedule %d of %d for one user: err = %v, %v, want ScheduleAccepted (the queue has no depth limit)", i+1, pastOldGlobalDepth, outcome, err)
		}
	}
}

func TestNew_DoesNotCapAPrincipalsQueue(t *testing.T) {
	const concurrency = 2
	const principalCap = concurrency
	deps := offlineDeps(download.Settings{AcquisitionDownloadConcurrency: 1, AcquisitionConcurrency: concurrency}, fixtureTiers())
	s := newModuleOn(t, deps)

	userA := ids.NewUserId(ids.Real())
	for i := 0; i < principalCap+2; i++ {
		if outcome, err := s.Schedule(t.Context(), userA, knownTrack(t, deps.Database)); err != nil || outcome != download.ScheduleAccepted {
			t.Fatalf("schedule %d past userA's old share: err = %v, %v, want ScheduleAccepted (the cap no longer refuses)", i+1, outcome, err)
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
	sources, err := download.LiveSources(t.Context(), download.SourceDeps{Settings: cfg, Transport: outbound.DefaultTransport(), NewClient: newClient, Now: clock.Now, Sleep: clock.Sleep})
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

	_, _ = download.NewYouTubeDownloader(download.Settings{YtDLPJSRuntime: "node", YtDLPRemoteComponents: "ejs:npm"}, clock.Now, clock.Sleep).Download(t.Context(), "https://youtube.com/watch?v=1", t.TempDir())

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

	_, err := download.NewYouTubeDownloader(download.Settings{YtDLPCookieFile: jar, Env: "production"}, clock.Now, clock.Sleep).Download(t.Context(), "https://youtube.com/watch?v=1", t.TempDir())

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
	tiers, err := download.LiveSources(t.Context(), download.SourceDeps{Settings: download.Settings{YtMusicEnabled: true, AcquisitionFileHostPageTimeout: time.Second}, Transport: transport, NewClient: newClient, Now: clock.Now, Sleep: clock.Sleep})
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
	if _, err := download.LiveSources(t.Context(), download.SourceDeps{Settings: cfg, Transport: outbound.DefaultTransport(), NewClient: recording, Now: clock.Now, Sleep: clock.Sleep}); err != nil {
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
	if _, err := download.LiveSources(t.Context(), download.SourceDeps{Settings: cfg, Transport: outbound.DefaultTransport(), NewClient: unbounded, Now: clock.Now, Sleep: clock.Sleep}); err == nil {
		t.Error("LiveSources accepted an InnerTube client without a timeout, want a refusal")
	}
}

func TestLiveSources_RefusesABudgetSettingThatPacesNothingInsteadOfRunningWithoutTheBudget(t *testing.T) {
	redis := goredis.NewClient(&goredis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = redis.Close() })
	settings := download.Settings{YtMusicEnabled: true, AcquisitionFileHostPageTimeout: time.Second, YtmInnerTubeMinInterval: 0, YtmInnerTubeCooldown: time.Hour}

	sources, err := download.LiveSources(t.Context(), download.SourceDeps{Settings: settings, Redis: redis, Transport: outbound.DefaultTransport(), NewClient: newClient, Now: clock.Now, Sleep: clock.Sleep})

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
	sources, err := download.LiveSources(t.Context(), download.SourceDeps{Settings: cfg, Transport: failingTransport{}, NewClient: newClient, Now: clock.Now, Sleep: clock.Sleep})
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
	return newJourneyOn(t, memory.NewDatabase(clock.Now), cfg)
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

func (j *journey) start(t *testing.T, deps download.Deps) {
	t.Helper()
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
	var got memory.LedgerTrack
	timingtest.Until(t, 20*time.Second, what, func() bool {
		got, _ = j.library.Track(id)
		return got.Status == core.TrackReady
	})
	return got
}

func TestJourney_ASavedTrackIsFetchedVerifiedStoredAndMarkedReady(t *testing.T) {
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
	if !got.Streamable || len(got.Evidence) == 0 {
		t.Errorf("ready track streamable = %v, evidence = %s, want a streamable track with its evidence", got.Streamable, got.Evidence)
	}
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
}

const oldAudioRef = "fixture/old.mp3"

func (j *journey) seedReady(t *testing.T, grade core.Grade) ids.TrackId {
	t.Helper()
	graded, err := evidence.NewCodec().Encode(core.AcquisitionEvidence{Grade: grade, PipelineGeneration: 1})
	if err != nil {
		t.Fatalf("encode evidence: %v", err)
	}
	ref, source := core.AudioRef(oldAudioRef), "https://fixture.invalid/old.mp3"
	track := memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: j.user, Title: "Fixture Song", Artist: "Fixture Artist",
		CatalogDuration: music.KnownTrackLength(212), Status: core.TrackReady, Streamable: true,
		AudioRef: &ref, AudioSourceURL: &source, Evidence: graded,
	}, Confidence: 0.5}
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
	var got memory.LedgerTrack
	timingtest.Until(t, 20*time.Second, what, func() bool {
		got, _ = j.library.Track(id)
		return got.AudioRef != nil && *got.AudioRef != oldAudioRef
	})
	return got
}

func TestJourney_AReadyTrackReacquiredOverHTTPGetsItsFileSwapped(t *testing.T) {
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
	db := memory.NewDatabase(clock.Now)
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
	stored, err := evidence.NewCodec().Decode(got.Evidence)
	if err != nil || !stored.Grade.Beats(core.GradeF) {
		t.Errorf("upgraded grade = %q, %v, want one above F", stored.Grade, err)
	}
}

func TestJourney_WithoutAnAcoustIDKeyANeverCheckedWeakFileIsUpgradedWithoutAnInPlaceCheck(t *testing.T) {
	db := memory.NewDatabase(clock.Now)
	j := newJourneyOn(t, db, download.Settings{Env: "development", AcquisitionUpgradeConcurrency: 1, AcquisitionUpgradeMaxTries: 3, AcquisitionUpgradePerHour: 6})
	id := j.seedReady(t, core.GradeF)
	upgradeStateOf(t, db).PickCandidates([]core.UpgradeCandidate{{UserID: j.user, TrackID: id, Grade: string(core.GradeF)}}, nil)
	plan, _ := j.module.PlanUpgrades()

	if err := plan(t.Context()); err != nil {
		t.Fatalf("plan: %v", err)
	}

	got := j.awaitNewFile(t, id, "the upgrade lane to swap in a better file with no in-place check")
	stored, err := evidence.NewCodec().Decode(got.Evidence)
	if err != nil || !stored.Grade.Beats(core.GradeF) {
		t.Errorf("upgraded grade = %q, %v, want one above F", stored.Grade, err)
	}
}

type libraryHoldingItsCommit struct {
	*memory.Library
	reached chan string
}

func (l libraryHoldingItsCommit) Complete(ctx context.Context, _ core.TrackClaim, c core.Completion) error {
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
		clock:   clocktest.NewManual(clock.Now()),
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
	select {
	case storedRef = <-h.commits:
		return storedRef
	case <-timingtest.After(20 * time.Second):
		t.Fatal("the job never reached its commit within 20s")
		return ""
	}
}

const pastAnyLease = time.Hour

func (h *heldJourney) loseTheLease(t *testing.T) {
	t.Helper()
	h.clock.Advance(pastAnyLease)
	timingtest.Until(t, 10*time.Second, "the failed heartbeat to end the job", func() bool { return h.module.Status(t.Context()).InFlight == 0 })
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
			h := newHeldJourney(t)
			id, action := request.refuse(t, h)

			if got := refusalIn(t, h.answer(t, id, action)); got != request.want {
				t.Errorf("POST %s = %+v, want %+v", action, got, request.want)
			}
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
		Database:   memory.NewDatabase(clock.Now),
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
	event := core.PipelineEvent{UserID: ids.NewUserId(ids.Real()), TrackID: ids.NewTrackId(), Name: core.PipelineGradeWritten, OccurredAt: clock.Now().Add(-time.Minute)}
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
	before := clock.Now()

	if err := module.PruneAcquisitionRows(t.Context()); err != nil {
		t.Fatalf("PruneAcquisitionRows: %v", err)
	}

	prunes := map[string][]time.Time{"outcomes": db.outcomes.at, "rejections": db.rejections.at, "sent events": db.outbox.pruned.at}
	for name, at := range prunes {
		if len(at) != 1 || at[0].Before(before) || at[0] != db.outcomes.at[0] {
			t.Errorf("%s pruned at %v, want once, at the same instant as the others, no earlier than %v", name, at, before)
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
	select {
	case <-hang.started:
	case <-timingtest.After(10 * time.Second):
		t.Fatal("the scheduled job never reached the source within 10s")
	}
	start := clock.Now()

	module.Shutdown(timingtest.CancelAfter(t.Context(), t, 30*time.Second))

	if elapsed := clock.Now().Sub(start); elapsed < time.Second || elapsed > 10*time.Second {
		t.Errorf("Shutdown returned after %s, want the job's 1s drain budget and then its cancel", elapsed)
	}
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
