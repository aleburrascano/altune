package download_test

import (
	"altune/api/download"
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/savedlink"
	"altune/api/download/internal/adapters/youtubemusic"
	"altune/api/download/internal/adapters/ytdlp"
	"altune/api/download/internal/adapters/ytmsearch"
	"altune/api/download/internal/domain"
	"altune/api/platform/outbound"
	"altune/api/platform/outbound/outboundtest"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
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

func (orphanSink) RecordOrphanedAudio(context.Context, domain.OrphanedAudio) error { return nil }

type verdictSink struct{}

func (verdictSink) RecordInPlaceVerdict(context.Context, ids.TrackId, domain.InPlaceRecord) (bool, error) {
	return true, nil
}

func newClient(_ string, policy outbound.Policy, transport http.RoundTripper) *http.Client {
	return &http.Client{Timeout: policy.Timeout, Transport: transport}
}

func offlineDeps(cfg download.Settings, sources downloadtest.SourceOrder) download.Deps {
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
	}
}

func newOfflineModule(t *testing.T, cfg download.Settings, sources downloadtest.SourceOrder) *download.Module {
	t.Helper()
	module, err := download.New(t.Context(), offlineDeps(cfg, sources))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if !module.On() {
		t.Fatal("New with sources and an audio store left acquisition off")
	}
	t.Cleanup(func() { module.Scheduler().Shutdown(timingtest.CleanupContext(t)) })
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
		"events":      func(d *download.Deps) { d.Events = nil },
		"client":      func(d *download.Deps) { d.NewClient = nil },
		"library":     func(d *download.Deps) { d.Library = nil },
		"orphans":     func(d *download.Deps) { d.Orphans = nil },
		"stored":      func(d *download.Deps) { d.StoredAudio = nil },
		"resolver":    func(d *download.Deps) { d.RecordingResolver = nil },
		"lookup":      func(d *download.Deps) { d.RecordingLookup = nil },
		"rerecording": func(d *download.Deps) { d.Rerecordings = nil },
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

	if module.On() || module.Scheduler() != nil {
		t.Errorf("On = %v, Scheduler = %v, want acquisition off without an audio store", module.On(), module.Scheduler())
	}
	if plan, _ := module.Upgrade(); plan != nil {
		t.Error("Upgrade plan exists with acquisition off, want none")
	}
	router := chi.NewRouter()
	module.Routes().Bounded(router)
	module.Routes().LongLived(router)
	if len(router.Routes()) != 0 {
		t.Errorf("routes = %v, want none with acquisition off", router.Routes())
	}
}

func TestNew_OneUserMayQueuePastTheOldGlobalDepth(t *testing.T) {
	const concurrency = 2
	s := newOfflineModule(t, download.Settings{AcquisitionDownloadConcurrency: 1, AcquisitionConcurrency: concurrency}, fixtureTiers()).Scheduler()

	userA := ids.NewUserId(ids.Real())
	const pastOldGlobalDepth = concurrency*4 + 5
	for i := 0; i < pastOldGlobalDepth; i++ {
		if err := s.Schedule(t.Context(), userA, ids.NewTrackId(), ""); err != nil {
			t.Fatalf("schedule %d of %d for one user: err = %v, want nil (the queue has no depth limit)", i+1, pastOldGlobalDepth, err)
		}
	}
}

func TestNew_DoesNotCapAPrincipalsQueue(t *testing.T) {
	const concurrency = 2
	const principalCap = concurrency
	s := newOfflineModule(t, download.Settings{AcquisitionDownloadConcurrency: 1, AcquisitionConcurrency: concurrency}, fixtureTiers()).Scheduler()

	userA := ids.NewUserId(ids.Real())
	for i := 0; i < principalCap+2; i++ {
		if err := s.Schedule(t.Context(), userA, ids.NewTrackId(), ""); err != nil {
			t.Fatalf("schedule %d past userA's old share: err = %v, want nil (the cap no longer refuses)", i+1, err)
		}
	}
	if err := s.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId(), ""); err != nil {
		t.Fatalf("schedule for second principal: err = %v, want nil", err)
	}
}

func TestNew_AcquisitionPausedStartsPaused(t *testing.T) {
	s := newOfflineModule(t, download.Settings{AcquisitionDownloadConcurrency: 1, AcquisitionPaused: true}, fixtureTiers()).Scheduler()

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
			s := newOfflineModule(t, download.Settings{AcquisitionDownloadConcurrency: 1, FFmpegLocation: binDir, AcoustIDAPIKey: tt.key}, fixtureTiers()).Scheduler()

			if got := s.Status(t.Context()).Verification.Fpcalc; got != tt.want {
				t.Errorf("Status().Verification.Fpcalc = %v with fpcalc installed and AcoustID key %q, want %v", got, tt.key, tt.want)
			}
		})
	}
}

func liveSources(t *testing.T, cfg download.Settings) downloadtest.SourceOrder {
	t.Helper()
	cfg.AcquisitionFileHostPageTimeout = time.Second
	sources, err := download.LiveSources(t.Context(), cfg, nil, outbound.DefaultTransport(), newClient)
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
			s := newOfflineModule(t, download.Settings{AcquisitionDownloadConcurrency: 1}, tiers).Scheduler()

			if got := s.Status(t.Context()).Verification.YtDlp; got != tt.installed {
				t.Errorf("Status().Verification.YtDlp = %v, want %v", got, tt.installed)
			}
		})
	}
}

func TestYtDlpSearcher_PassesTheConfiguredRemoteComponentsToYtDlp(t *testing.T) {
	bin := t.TempDir()
	argv := filepath.Join(t.TempDir(), "argv.txt")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argv + "\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "yt-dlp"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	dbtest.PrependPath(t, bin)

	_, _ = download.YtDlpSearcher(download.Settings{YtDLPJSRuntime: "node", YtDLPRemoteComponents: "ejs:npm"}).Download(t.Context(), "https://youtube.com/watch?v=1", t.TempDir())

	raw, err := os.ReadFile(argv)
	if err != nil {
		t.Fatalf("the fake yt-dlp never ran: %v", err)
	}
	if !strings.Contains(string(raw), "--remote-components\nejs:npm\n") {
		t.Errorf("yt-dlp argv = %q, want --remote-components ejs:npm from the configuration", raw)
	}
}

type firstSignInFailure struct {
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

func readFirstSignInFailure(t *testing.T, jar string) *firstSignInFailure {
	t.Helper()
	raw, err := os.ReadFile(jar + ".session.json")
	if err != nil {
		t.Fatalf("session file next to the configured jar: %v", err)
	}
	var session struct {
		FirstSignInFailure *firstSignInFailure `json:"first_signin_failure"`
	}
	if err := json.Unmarshal(raw, &session); err != nil {
		t.Fatalf("session file %q: %v", raw, err)
	}
	return session.FirstSignInFailure
}

func TestYtDlpSearcher_RecordsADownloadsBotCheckUnderTheConfiguredEnvironment(t *testing.T) {
	jar := botCheckedJar(t)

	_, err := download.YtDlpSearcher(download.Settings{YtDLPCookieFile: jar, Env: "production"}).Download(t.Context(), "https://youtube.com/watch?v=1", t.TempDir())

	if err == nil {
		t.Fatal("Download() = nil, want the bot check's failure")
	}
	if f := readFirstSignInFailure(t, jar); f == nil || f.Environment != "production" || f.Run != "download" {
		t.Errorf("first sign-in failure = %+v, want the download's, recorded under environment production", f)
	}
}

func TestYtDlpSearcher_RecordsAJarsFirstBotCheckUnderTheConfiguredEnvironment(t *testing.T) {
	jar := botCheckedJar(t)
	searcher := download.YtDlpSearcher(download.Settings{YtDLPCookieFile: jar, Env: "staging"})

	_ = searcher.Canary(t.Context(), download.YouTubeCanary)

	if f := readFirstSignInFailure(t, jar); f == nil || f.Environment != "staging" || f.Run != "canary" {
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
	tiers, err := download.LiveSources(t.Context(), download.Settings{YtMusicEnabled: true, AcquisitionFileHostPageTimeout: time.Second}, nil, transport, newClient)
	if err != nil {
		t.Fatalf("LiveSources: %v", err)
	}
	link := tiers.First[0]
	if link.Name() != savedlink.SourceName {
		t.Fatalf("first source = %s, want the saved link", link.Name())
	}

	candidates, err := link.Find(t.Context(), downloadtest.FindRequest{
		Title:          "Song",
		CatalogSources: []domain.CatalogSource{{Provider: "imgurgg", ExternalID: "abcde12345"}},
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

func sourceNames(sources []downloadtest.AudioSource) []domain.SourceName {
	names := make([]domain.SourceName, 0, len(sources))
	for _, s := range sources {
		names = append(names, s.Name())
	}
	return names
}

func containsSource(list []domain.SourceName, want domain.SourceName) bool {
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
	if _, err := download.LiveSources(t.Context(), cfg, nil, outbound.DefaultTransport(), recording); err != nil {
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
	if _, err := download.LiveSources(t.Context(), cfg, nil, outbound.DefaultTransport(), unbounded); err == nil {
		t.Error("LiveSources accepted an InnerTube client without a timeout, want a refusal")
	}
}

func TestLiveSources_RefusesABudgetSettingThatPacesNothingInsteadOfRunningWithoutTheBudget(t *testing.T) {
	redis := goredis.NewClient(&goredis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = redis.Close() })
	settings := download.Settings{YtMusicEnabled: true, AcquisitionFileHostPageTimeout: time.Second, YtmInnerTubeMinInterval: 0, YtmInnerTubeCooldown: time.Hour}

	sources, err := download.LiveSources(t.Context(), settings, redis, outbound.DefaultTransport(), newClient)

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
	sources, err := download.LiveSources(t.Context(), download.Settings{YtMusicEnabled: true, AcquisitionFileHostPageTimeout: time.Second, YtmInnerTubeMinInterval: time.Millisecond, YtmInnerTubeCooldown: time.Hour}, redis, outbound.DefaultTransport(), newClient)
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

func sourceNamed(t *testing.T, sources downloadtest.SourceOrder, name domain.SourceName) downloadtest.AudioSource {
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
	deps := offlineDeps(cfg, downloadtest.SourceOrder{})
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

func TestModule_ReportsSourceChecksOnlyWhenOneExists(t *testing.T) {
	for _, tt := range []struct {
		ytMusic bool
		want    bool
	}{{true, true}, {false, false}} {
		deps := offlineDeps(download.Settings{Env: "test", YtMusicEnabled: tt.ytMusic}, downloadtest.SourceOrder{})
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
