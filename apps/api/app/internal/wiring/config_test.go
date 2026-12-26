package wiring_test

import (
	"altune/api/app/internal/wiring"
	"altune/api/platform/outbound"
	"altune/api/search"
	"altune/api/shared/config"
	"altune/api/shared/telemetry"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"
)

func TestDeps_CopiesEachConfigValueIntoItsOwnField(t *testing.T) {
	cfg := &config.Config{
		MusicBrainzUserAgent:    "mb-agent",
		MusicBrainzToken:        "mb-token",
		GeniusAccessToken:       "genius-token",
		GoogleSheetsAPIKey:      "sheets-key",
		TrackerHubSheetID:       "hub-sheet",
		SearchStoreReadTimeout:  1 * time.Second,
		SearchStoreWriteTimeout: 2 * time.Second,
	}

	deps := wiring.SearchBaseDeps(cfg, outbound.DefaultTransport(), telemetry.NewRegistry())

	wantProviders := search.ProviderSettings{
		MusicBrainzUserAgent: "mb-agent",
		MusicBrainzToken:     "mb-token",
		GeniusAccessToken:    "genius-token",
		GoogleSheetsAPIKey:   "sheets-key",
		TrackerHubSheetID:    "hub-sheet",
	}
	if !reflect.DeepEqual(deps.Providers, wantProviders) {
		t.Errorf("providers =\n  %+v\nwant\n  %+v", deps.Providers, wantProviders)
	}
	if want := (search.SearchSettings{StoreRead: 1 * time.Second, StoreWrite: 2 * time.Second}); deps.Search != want {
		t.Errorf("search =\n  %+v\nwant\n  %+v", deps.Search, want)
	}
}

type stubTransport struct{}

func (stubTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("stub transport")
}

func TestDeps_CarriesTheTransportTimeoutAndCacheCounter(t *testing.T) {
	transport := stubTransport{}
	reg := telemetry.NewRegistry()

	deps := wiring.SearchBaseDeps(&config.Config{}, transport, reg)

	if deps.Transport != transport || deps.ProviderTimeout != 10*time.Second {
		t.Errorf("deps carry transport %v and timeout %v, want the given transport and 10s", deps.Transport, deps.ProviderTimeout)
	}
	if deps.CacheOps == nil || deps.CacheOps != reg.LabeledCounter("discovery_cache_ops") {
		t.Error("deps do not count cache operations into the injected registry's discovery_cache_ops counter")
	}
	if again := wiring.SearchBaseDeps(&config.Config{}, transport, reg); again.CacheOps != deps.CacheOps {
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
