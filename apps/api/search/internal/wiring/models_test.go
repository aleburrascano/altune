package wiring_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/core"
	"altune/api/search/internal/shell"
	shellevent "altune/api/search/internal/shell/event"
	"altune/api/search/internal/wiring"
	"altune/api/shared/background"
	"altune/api/shared/telemetry"
	"altune/api/shared/timingtest"
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

var liveProviders = []core.Provider{core.ProviderDeezer, core.ProviderSpotify}

type loaderRig struct {
	registry *memory.ModelRegistry
	holder   *shell.ModelHolder
	loader   *wiring.ModelLoader
	logs     *bytes.Buffer
	embedded shell.Models
}

func newLoaderRig(t *testing.T) loaderRig {
	t.Helper()
	matcher, err := wiring.EmbeddedMatcher()
	if err != nil {
		t.Fatal(err)
	}
	votes, err := wiring.EmbeddedVotes()
	if err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	registry := &memory.ModelRegistry{}
	holder := shell.NewModelHolder(matcher, votes)
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	return loaderRig{registry, holder, wiring.NewModelLoader(registry, holder, liveProviders, logger), &logs, holder.Current()}
}

func (r loaderRig) publishMatcher(t *testing.T, cutoff float64) core.ModelID {
	t.Helper()
	doc, err := wiring.EmbeddedMatcherDocument()
	if err != nil {
		t.Fatal(err)
	}
	doc.Cutoff = cutoff
	raw, err := matchermodel.Encode(doc)
	if err != nil {
		t.Fatal(err)
	}
	return r.publish(t, core.ModelKindSameItem, raw)
}

func (r loaderRig) publishVotes(t *testing.T, mutate func(weights []float64)) core.ModelID {
	t.Helper()
	doc, err := wiring.EmbeddedVotesDocument()
	if err != nil {
		t.Fatal(err)
	}
	mutate(doc.Weights)
	raw, err := votesmodel.Encode(doc)
	if err != nil {
		t.Fatal(err)
	}
	return r.publish(t, core.ModelKindVotes, raw)
}

func (r loaderRig) publish(t *testing.T, kind core.ModelKind, raw []byte) core.ModelID {
	t.Helper()
	id, err := r.registry.Publish(t.Context(), kind, raw, "hash", "test", "test")
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	return id
}

func (r loaderRig) logged() string { return r.logs.String() }

func TestModelLoader_PicksTheRegistryModelOverTheEmbeddedOne(t *testing.T) {
	rig := newLoaderRig(t)
	id := rig.publishMatcher(t, 0.123)
	rig.publishVotes(t, func(w []float64) { w[0] += 1 })

	rig.loader.Sync(t.Context())

	got := rig.holder.Current()
	if got.Matcher.Cutoff() != 0.123 {
		t.Errorf("matcher cutoff = %v, want the registry model's 0.123", got.Matcher.Cutoff())
	}
	if got.Votes.Weights()[0] == rig.embedded.Votes.Weights()[0] {
		t.Error("votes are still the embedded ones")
	}
	if !strings.Contains(rig.logged(), `"kind":"sameitem"`) || !strings.Contains(rig.logged(), "registry model "+id.String()) {
		t.Errorf("log does not say the registry model %d was used:\n%s", id, rig.logged())
	}
}

func (r loaderRig) servesEmbedded() bool {
	got := r.holder.Current()
	return got.Matcher.Cutoff() == r.embedded.Matcher.Cutoff() && slices.Equal(got.Votes.Weights(), r.embedded.Votes.Weights())
}

func zeroTheSpotifyVote(weights []float64) {
	for i, name := range core.VoteFeatureNames() {
		if name == "rank:spotify" {
			weights[i] = 0
		}
	}
}

type fallbackCase struct {
	arrange func(t *testing.T, rig loaderRig)
	reason  string
}

func fallbackCases() map[string]fallbackCase {
	return map[string]fallbackCase{
		"no pointer": {func(*testing.T, loaderRig) {}, "no live pointer"},
		"registry down": {func(_ *testing.T, rig loaderRig) {
			rig.registry.Err = errors.New("connection refused")
		}, "registry read failed"},
		"document that does not parse": {func(t *testing.T, rig loaderRig) {
			rig.publish(t, core.ModelKindSameItem, []byte(`{"version":1,"surprise":true}`))
		}, "own acceptance"},
		"feature list that does not match the code": {func(t *testing.T, rig loaderRig) {
			rig.publish(t, core.ModelKindSameItem, []byte(`{"version":1,"features":["nope"],"weights":[1],"means":[0],"scales":[1],"bias":0,"cutoff":0.5,"training_data_hash":"h","held_out":{},"floors":{}}`))
		}, "own acceptance"},
		"votes without a weight for a live provider": {func(t *testing.T, rig loaderRig) {
			rig.publishVotes(t, zeroTheSpotifyVote)
		}, "own acceptance"},
	}
}

func TestModelLoader_FallsBackToEmbeddedAndSaysWhy(t *testing.T) {
	for name, tc := range fallbackCases() {
		t.Run(name, func(t *testing.T) {
			rig := newLoaderRig(t)
			tc.arrange(t, rig)

			rig.loader.Sync(t.Context())

			if !rig.servesEmbedded() {
				t.Error("the served models changed, want the embedded ones")
			}
			if !strings.Contains(rig.logged(), tc.reason) || !strings.Contains(rig.logged(), `"serving":"embedded"`) {
				t.Errorf("log should name %q and the embedded model:\n%s", tc.reason, rig.logged())
			}
		})
	}
}

func TestModelLoader_ReloadSwapsInAChangedModel(t *testing.T) {
	rig := newLoaderRig(t)
	rig.publishMatcher(t, 0.2)
	rig.loader.Sync(t.Context())

	second := rig.publishMatcher(t, 0.3)
	rig.loader.Sync(t.Context())

	if got := rig.holder.Current().Matcher.Cutoff(); got != 0.3 {
		t.Fatalf("cutoff = %v after the pointer moved to model %d, want 0.3", got, second)
	}
}

func TestModelLoader_ReloadFollowsARollback(t *testing.T) {
	rig := newLoaderRig(t)
	first := rig.publishMatcher(t, 0.2)
	rig.publishMatcher(t, 0.3)
	rig.loader.Sync(t.Context())

	if err := rig.registry.Point(t.Context(), core.ModelKindSameItem, first, "rollback"); err != nil {
		t.Fatal(err)
	}
	rig.loader.Sync(t.Context())

	if got := rig.holder.Current().Matcher.Cutoff(); got != 0.2 {
		t.Fatalf("cutoff = %v after a rollback, want 0.2", got)
	}
}

func TestModelLoader_ReloadKeepsTheGoodModelWhenTheNewOneIsBad(t *testing.T) {
	rig := newLoaderRig(t)
	rig.publishMatcher(t, 0.2)
	rig.loader.Sync(t.Context())

	rig.publish(t, core.ModelKindSameItem, []byte(`{"version":9}`))
	rig.loader.Sync(t.Context())
	rig.loader.Sync(t.Context())

	if got := rig.holder.Current().Matcher.Cutoff(); got != 0.2 {
		t.Fatalf("cutoff = %v, want the good model's 0.2 kept", got)
	}
	if n := strings.Count(rig.logged(), "own acceptance"); n != 1 {
		t.Errorf("the refusal was logged %d times, want once", n)
	}
}

func TestModelLoader_ABadLiveDocumentAtStartupFallsBackToTheNewestVersionThatPasses(t *testing.T) {
	rig := newLoaderRig(t)
	rig.publishMatcher(t, 0.2)
	good := rig.publishMatcher(t, 0.3)
	rig.publish(t, core.ModelKindSameItem, []byte(`{"version":9}`))

	rig.loader.Sync(t.Context())

	if got := rig.holder.Current().Matcher.Cutoff(); got != 0.3 {
		t.Fatalf("cutoff = %v, want 0.3 of the newest version that passes, not the embedded model's", got)
	}
	if !strings.Contains(rig.logged(), "version "+good.String()+" is served") {
		t.Errorf("the log does not name version %d:\n%s", good, rig.logged())
	}
}

func TestModelLoader_TheReloaderPicksUpAPublishAndStopsAtShutdown(t *testing.T) {
	rig := newLoaderRig(t)
	tracker, err := background.NewTracker(background.TrackerLimits{MaxInFlight: 1})
	if err != nil {
		t.Fatal(err)
	}
	shutdown := make(chan struct{})
	rig.loader.Start(t.Context(), tracker, shutdown, 5*time.Millisecond)

	rig.publishMatcher(t, 0.4)

	timingtest.Until(t, 5*time.Second, "the reloader to swap in the published model", func() bool {
		return rig.holder.Current().Matcher.Cutoff() == 0.4
	})
	close(shutdown)
	if !tracker.Drain(t.Context()) {
		t.Fatal("the reloader did not stop at shutdown")
	}
}

func TestModelLoader_ReloadKeepsTheModelWhenTheRegistryIsDown(t *testing.T) {
	rig := newLoaderRig(t)
	rig.publishMatcher(t, 0.2)
	rig.loader.Sync(t.Context())

	rig.registry.Err = errors.New("connection refused")
	rig.loader.Sync(t.Context())

	if got := rig.holder.Current().Matcher.Cutoff(); got != 0.2 {
		t.Fatalf("cutoff = %v, want 0.2 kept", got)
	}
}

type refusingTransport struct{}

func (refusingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("no network in this test")
}

func newModule(t *testing.T, rig loaderRig, replay bool) *wiring.Module {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	tracker := &background.Tracker{}
	t.Cleanup(func() { cancel(); tracker.Wait() })
	module, err := wiring.New(ctx, wiring.Deps{
		Shutdown:        ctx.Done(),
		Background:      tracker,
		Tracker:         memory.NewTracker(t),
		Logger:          slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)),
		Transport:       refusingTransport{},
		Registry:        rig.registry,
		Activity:        shellevent.NoopActivityFeed{},
		ClientEvents:    handler.NoClientEvents{},
		ProviderTimeout: 10 * time.Second,
		ChartTimeout:    15 * time.Second,
		CacheOps:        telemetry.NewRegistry().LabeledCounter("discovery_cache_ops"),
		RateLimits:      handler.DefaultDiscoveryRateLimits,
		Replay:          replay,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return module
}

func publishedRegistry(t *testing.T) (loaderRig, core.ModelID, core.ModelID) {
	t.Helper()
	rig := newLoaderRig(t)
	matcherID := rig.publishMatcher(t, 0.321)
	votesID := rig.publishVotes(t, func(w []float64) { w[0] += 1 })
	return rig, matcherID, votesID
}

func TestNew_ServesTheModelsTheRegistryPointsAt(t *testing.T) {
	rig, _, _ := publishedRegistry(t)

	served := wiring.ServedModels(newModule(t, rig, false))

	if served.Matcher.Cutoff() != 0.321 {
		t.Errorf("served matcher cutoff = %v, want the registry model's 0.321", served.Matcher.Cutoff())
	}
	if slices.Equal(served.Votes.Weights(), rig.embedded.Votes.Weights()) {
		t.Error("served votes are the embedded ones, want the registry's")
	}
}

func TestNew_RankingReplayWiringServesOnlyTheEmbeddedModels(t *testing.T) {
	rig, _, _ := publishedRegistry(t)

	served := wiring.ServedModels(newModule(t, rig, true))

	if served.Matcher.Cutoff() != rig.embedded.Matcher.Cutoff() || !slices.Equal(served.Votes.Weights(), rig.embedded.Votes.Weights()) {
		t.Errorf("replay wiring served cutoff %v and votes %v, want the embedded models whatever the registry points at", served.Matcher.Cutoff(), served.Votes.Weights())
	}
}

func TestNew_AfterARollbackItServesTheEarlierVersion(t *testing.T) {
	rig := newLoaderRig(t)
	first := rig.publishMatcher(t, 0.11)
	rig.publishMatcher(t, 0.22)
	if err := rig.registry.Point(t.Context(), core.ModelKindSameItem, first, "rollback"); err != nil {
		t.Fatal(err)
	}

	served := wiring.ServedModels(newModule(t, rig, false))

	if served.Matcher.Cutoff() != 0.11 {
		t.Errorf("served matcher cutoff = %v, want the rolled-back version's 0.11", served.Matcher.Cutoff())
	}
}
