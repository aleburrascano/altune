package wiring_test

import (
	"altune/go-api/internal/app/internal/wiring"
	"altune/go-api/internal/platform/outbound"
	"altune/go-api/internal/search"
	"altune/go-api/internal/shared/config"
	"altune/go-api/internal/shared/telemetry"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"
)

func TestDeps_CopiesEachConfigValueIntoItsOwnField(t *testing.T) {
	deps := wiring.SearchBaseDeps(t.Context(), distinctDiscoveryConfig(), outbound.DefaultTransport(), telemetry.NewRegistry())

	wantProviders := search.ProviderSettings{
		MusicBrainzUserAgent: "mb-agent",
		DiscogsToken:         "discogs-token",
		FanartTVAPIKey:       "fanart-key",
		GeniusAccessToken:    "genius-token",
		TheAudioDBAPIKey:     "theaudiodb-key",
		GoogleSheetsAPIKey:   "sheets-key",
		TrackerHubSheetID:    "hub-sheet",
	}
	if !reflect.DeepEqual(deps.Providers, wantProviders) {
		t.Errorf("providers =\n  %+v\nwant\n  %+v", deps.Providers, wantProviders)
	}
	wantSearch := search.SearchSettings{
		Deadline:         1 * time.Second,
		ExplorationRate:  0.25,
		ProviderCacheTTL: 2 * time.Minute,
	}
	if deps.Search != wantSearch {
		t.Errorf("search =\n  %+v\nwant\n  %+v", deps.Search, wantSearch)
	}
	wantUnreleased := search.UnreleasedSettings{Tuning: search.UnreleasedConfig{
		MaxPages: 4, MaxDetails: 5, DetailConcurrency: 6,
		TTL: 7 * time.Hour, EmptyTTL: 8 * time.Hour, Wait: 9 * time.Second, JobTimeout: 10 * time.Second,
	}}
	if deps.Unreleased != wantUnreleased {
		t.Errorf("unreleased =\n  %+v\nwant\n  %+v", deps.Unreleased, wantUnreleased)
	}
}

func TestDeps_EachConfigSwitchTurnsOnOnlyItsOwnSetting(t *testing.T) {
	tests := []struct {
		name           string
		turnOn         func(*config.Config)
		wantProviders  search.ProviderSettings
		wantSearch     search.SearchSettings
		wantUnreleased search.UnreleasedSettings
	}{
		{"TailDemotionEnabled", func(c *config.Config) { c.TailDemotionEnabled = true }, search.ProviderSettings{}, search.SearchSettings{TailDemotion: true}, search.UnreleasedSettings{}},
		{"CrossKindProminenceEnabled", func(c *config.Config) { c.CrossKindProminenceEnabled = true }, search.ProviderSettings{}, search.SearchSettings{CrossKindProminence: true}, search.UnreleasedSettings{}},
		{"ExplorationEnabled", func(c *config.Config) { c.ExplorationEnabled = true }, search.ProviderSettings{}, search.SearchSettings{Exploration: true}, search.UnreleasedSettings{}},
		{"BehavioralRankingEnabled", func(c *config.Config) { c.BehavioralRankingEnabled = true }, search.ProviderSettings{}, search.SearchSettings{BehavioralRanking: true}, search.UnreleasedSettings{}},
		{"UnreleasedSource=cache", func(c *config.Config) { c.UnreleasedSource = "cache" }, search.ProviderSettings{}, search.SearchSettings{}, search.UnreleasedSettings{ServeFromCache: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{}
			tt.turnOn(cfg)
			deps := wiring.SearchBaseDeps(t.Context(), cfg, outbound.DefaultTransport(), telemetry.NewRegistry())
			if !reflect.DeepEqual(deps.Providers, tt.wantProviders) || deps.Search != tt.wantSearch || deps.Unreleased != tt.wantUnreleased {
				t.Errorf("deps =\n  %+v\n  %+v\n  %+v\nwant\n  %+v\n  %+v\n  %+v",
					deps.Providers, deps.Search, deps.Unreleased, tt.wantProviders, tt.wantSearch, tt.wantUnreleased)
			}
		})
	}
}

func distinctDiscoveryConfig() *config.Config {
	return &config.Config{
		MusicBrainzUserAgent:              "mb-agent",
		DiscogsToken:                      "discogs-token",
		FanartTVAPIKey:                    "fanart-key",
		GeniusAccessToken:                 "genius-token",
		TheAudioDBAPIKey:                  "theaudiodb-key",
		GoogleSheetsAPIKey:                "sheets-key",
		TrackerHubSheetID:                 "hub-sheet",
		DiscoverySearchDeadline:           1 * time.Second,
		ExplorationRate:                   0.25,
		DiscoveryProviderCacheTTL:         2 * time.Minute,
		GeniusUnreleasedMaxPages:          4,
		GeniusUnreleasedMaxDetails:        5,
		GeniusUnreleasedDetailConcurrency: 6,
		GeniusUnreleasedTTL:               7 * time.Hour,
		GeniusUnreleasedEmptyTTL:          8 * time.Hour,
		GeniusUnreleasedWait:              9 * time.Second,
		GeniusUnreleasedJobTimeout:        10 * time.Second,
	}
}

type stubTransport struct{}

func (stubTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("stub transport")
}

func TestDeps_CarriesTheLifecycleTransportTimeoutsAndCacheCounters(t *testing.T) {
	ctx := t.Context()
	transport := stubTransport{}
	reg := telemetry.NewRegistry()

	deps := wiring.SearchBaseDeps(ctx, &config.Config{}, transport, reg)

	if deps.Shutdown != ctx.Done() || deps.Transport != transport {
		t.Error("deps do not carry the given lifecycle and transport")
	}
	if deps.ProviderTimeout != 10*time.Second || deps.ChartTimeout != 15*time.Second {
		t.Errorf("timeouts = %v, %v, want 10s and 15s", deps.ProviderTimeout, deps.ChartTimeout)
	}
	if deps.CacheOps == nil || deps.CacheOps != reg.LabeledCounter("discovery_cache_ops") {
		t.Error("deps do not count cache operations into the injected registry's discovery_cache_ops counter")
	}
	if again := wiring.SearchBaseDeps(ctx, &config.Config{}, transport, reg); again.CacheOps != deps.CacheOps {
		t.Error("a second build made a second cache counter instead of reusing the registry's")
	}
}

func TestClientEvents_FollowTheTelemetryExportSetting(t *testing.T) {
	if _, off := wiring.ClientEventSink(&config.Config{}).(search.NoClientEvents); !off {
		t.Error("no OTLP endpoint, yet discovery got client events to export")
	}
	if _, off := wiring.ClientEventSink(&config.Config{OTLPEndpoint: "https://otlp.example.com"}).(search.NoClientEvents); off {
		t.Error("an OTLP endpoint, yet discovery got no client events")
	}
}

func setNonZero(t *testing.T, field reflect.Value, name string) {
	t.Helper()
	setters := map[reflect.Kind]func(){
		reflect.String:  func() { field.SetString("x") },
		reflect.Bool:    func() { field.SetBool(true) },
		reflect.Int:     func() { field.SetInt(7) },
		reflect.Int64:   func() { field.SetInt(7) },
		reflect.Float64: func() { field.SetFloat(0.5) },
	}
	set, ok := setters[field.Kind()]
	if !ok {
		t.Fatalf("field %s has kind %s, teach setNonZero about it", name, field.Kind())
	}
	set()
}

func requireEverySettingCopied(t *testing.T, settingsType reflect.Type, build func(*config.Config) reflect.Value) {
	t.Helper()
	cfg := &config.Config{}
	cfgValue := reflect.ValueOf(cfg).Elem()
	for i := range settingsType.NumField() {
		name := settingsType.Field(i).Name
		source := cfgValue.FieldByName(name)
		if !source.IsValid() {
			t.Fatalf("Settings field %s has no config field of the same name", name)
		}
		setNonZero(t, source, name)
	}
	got := build(cfg)
	for i := range settingsType.NumField() {
		if got.Field(i).IsZero() {
			t.Errorf("Settings field %s stays zero when its config field is set, so app/internal/wiring/config.go does not copy it", settingsType.Field(i).Name)
		}
	}
}

func TestDownloadSettings_CopiesEveryField(t *testing.T) {
	requireEverySettingCopied(t, reflect.TypeOf(wiring.DownloadSettings(&config.Config{})), func(cfg *config.Config) reflect.Value {
		return reflect.ValueOf(wiring.DownloadSettings(cfg))
	})
}

func TestAudioStoreSettings_CopiesEveryField(t *testing.T) {
	requireEverySettingCopied(t, reflect.TypeOf(wiring.AudioStoreSettings(&config.Config{})), func(cfg *config.Config) reflect.Value {
		return reflect.ValueOf(wiring.AudioStoreSettings(cfg))
	})
}
