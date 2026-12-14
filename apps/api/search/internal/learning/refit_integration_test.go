package learning_test

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/wiring"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	privateWord = "zqprivate"
	seenTaps    = 20
	freshTaps   = 10
	cleanBudget = 10 * time.Second
)

var (
	errBusy   = errors.New("no spare capacity")
	errClosed = errors.New("lane closed")
	firstTap  = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
)

type fakeLane struct{}

func (fakeLane) Enter(ctx context.Context) context.Context { return ctx }

func (fakeLane) Refused(err error) bool {
	return errors.Is(err, errBusy) || errors.Is(err, errClosed)
}

func (fakeLane) Closed(err error) bool { return errors.Is(err, errClosed) }

type fakeProvider struct {
	name    domain.Provider
	answers func(index int) []domain.SearchResult
	mu      sync.Mutex
	calls   int
	failure func(call int) error
}

func (p *fakeProvider) Name() domain.Provider { return p.name }

func (p *fakeProvider) SupportedKinds() map[domain.ResultKind]bool {
	return map[domain.ResultKind]bool{domain.ResultKindTrack: true}
}

func (p *fakeProvider) Search(_ context.Context, query string, _ map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	p.mu.Lock()
	p.calls++
	call := p.calls
	p.mu.Unlock()
	if err := p.failureAt(call); err != nil {
		return nil, err
	}
	index, err := strconv.Atoi(strings.TrimPrefix(query, privateWord))
	if err != nil {
		return nil, fmt.Errorf("unexpected query: %w", err)
	}
	return p.answers(index), nil
}

func (p *fakeProvider) failureAt(call int) error {
	if p.failure == nil {
		return nil
	}
	return p.failure(call)
}

func (p *fakeProvider) callCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls
}

func queryOf(index int) string { return fmt.Sprintf("%s%d", privateWord, index) }

func rightResult(index int, provider domain.Provider) domain.SearchResult {
	return memory.NewResult(domain.ResultKindTrack, queryOf(index)+" right",
		memory.WithSubtitle("artist z"), memory.WithISRCCode(fmt.Sprintf("USAAA24%05d", index)),
		memory.WithSource(provider, fmt.Sprintf("%s-r-%d", provider, index), ""))
}

func wrongResult(index int, provider domain.Provider) domain.SearchResult {
	return memory.NewResult(domain.ResultKindTrack, queryOf(index)+" wrong",
		memory.WithSubtitle("artist a"), memory.WithISRCCode(fmt.Sprintf("USBBB24%05d", index)),
		memory.WithSource(provider, fmt.Sprintf("%s-w-%d", provider, index), ""))
}

func signatureOf(index int) string {
	return domain.ResultSignature(rightResult(index, domain.ProviderDeezer))
}

type listing int

const (
	rightFirst listing = iota
	wrongFirst
)

type answerOrder func(index int) (deezer, spotify listing)

func bothAgree(int) (listing, listing) { return rightFirst, rightFirst }

func listOf(index int, provider domain.Provider, order listing) []domain.SearchResult {
	right, wrong := rightResult(index, provider), wrongResult(index, provider)
	if order == rightFirst {
		return []domain.SearchResult{right, wrong}
	}
	return []domain.SearchResult{wrong, right}
}

func newProviders(order answerOrder) (*fakeProvider, *fakeProvider) {
	deezer := &fakeProvider{name: domain.ProviderDeezer, answers: func(i int) []domain.SearchResult {
		d, _ := order(i)
		return listOf(i, domain.ProviderDeezer, d)
	}}
	spotify := &fakeProvider{name: domain.ProviderSpotify, answers: func(i int) []domain.SearchResult {
		_, s := order(i)
		return listOf(i, domain.ProviderSpotify, s)
	}}
	return deezer, spotify
}

type refitRig struct {
	t        *testing.T
	pool     *pgxpool.Pool
	registry *persistence.PostgresModelRegistry
	facts    *persistence.PostgresFactsRepository
	deezer   *fakeProvider
	spotify  *fakeProvider
	logs     *bytes.Buffer
	sleeps   int
	refitter *learning.Refitter
}

func newRefitRig(t *testing.T, order answerOrder) *refitRig {
	t.Helper()
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	r := &refitRig{t: t, pool: pool, registry: persistence.NewPostgresModelRegistry(pool), logs: &bytes.Buffer{}}
	r.facts = persistence.NewPostgresFactsRepository(pool, clock.Now)
	r.clean()
	t.Cleanup(r.clean)
	r.deezer, r.spotify = newProviders(order)
	r.refitter = r.build()
	return r
}

func (r *refitRig) clean() {
	r.t.Helper()
	for _, sql := range []string{
		`DELETE FROM search_events WHERE event_type IN ('result_clicked', 'result_picked', 'search_ended')
			OR (event_type = 'search_performed' AND query_norm LIKE 'zqprivate%')`,
		`DELETE FROM search_model_live`,
		`DELETE FROM search_models`,
		`DELETE FROM search_item_facts WHERE provider = 'musicbrainz'`,
	} {
		ctx, cancel := background.Detach(r.t.Context(), cleanBudget)
		_, err := r.pool.Exec(ctx, sql)
		cancel()
		if err != nil {
			r.t.Fatalf("clean %q: %v", sql, err)
		}
	}
}

func (r *refitRig) build() *learning.Refitter {
	r.t.Helper()
	matcherDoc, err := wiring.EmbeddedMatcherDocument()
	if err != nil {
		r.t.Fatal(err)
	}
	matcher, err := wiring.EmbeddedMatcher()
	if err != nil {
		r.t.Fatal(err)
	}
	votesDoc, err := wiring.EmbeddedVotesDocument()
	if err != nil {
		r.t.Fatal(err)
	}
	votes, err := wiring.EmbeddedVotes()
	if err != nil {
		r.t.Fatal(err)
	}
	matcherOptions := learning.DefaultMatcherOptions()
	matcherOptions.Lambdas = []float64{1e-4, 1e-2}
	matcherOptions.Quantiles = []float64{0, 0.05, 0.5}
	votesOptions := learning.DefaultVotesOptions()
	votesOptions.Lambdas = []float64{1e-3, 1e-1}
	votesOptions.Drops = []float64{0, 0.3}
	events := persistence.NewPostgresEventStore(r.pool, clock.Now)
	refitter, err := learning.NewRefitter(learning.RefitDeps{
		Taps: events, Facts: r.facts, Recordings: r.facts, Registry: r.registry,
		Providers: []ports.SearchProvider{r.deezer, r.spotify},
		Lane:      fakeLane{},
		Embedded: learning.RefitEmbedded{
			Matcher: learning.MatcherLive{Document: matcherDoc, Matcher: matcher},
			Votes:   learning.VotesLive{Document: votesDoc, Votes: votes, Matcher: matcher},
		},
		Sleep:    func(context.Context, time.Duration) error { r.sleeps++; return nil },
		Logger:   slog.New(slog.NewTextHandler(r.logs, nil)),
		Settings: learning.RefitSettings{BusyPause: time.Second, BusyAttempts: 3, CallTimeout: time.Second},
		Matcher:  matcherOptions,
		Votes:    votesOptions,
	})
	if err != nil {
		r.t.Fatalf("NewRefitter: %v", err)
	}
	return refitter
}

func (r *refitRig) tap(index int) time.Time {
	r.t.Helper()
	at := firstTap.Add(time.Duration(index) * time.Minute)
	payload := fmt.Sprintf(`{"kind":"track","result_signature":%q,"position":0}`, signatureOf(index))
	_, err := r.pool.Exec(r.t.Context(),
		`INSERT INTO search_events (user_id, event_type, query_norm, search_id, payload, occurred_at)
		 VALUES ($1, 'result_clicked', $2, $3, $4::jsonb, $5)`,
		ids.Real(), queryOf(index), ids.Real(), payload, at)
	if err != nil {
		r.t.Fatalf("seed a tap: %v", err)
	}
	return at
}

func (r *refitRig) refusal(index int) {
	r.t.Helper()
	at := firstTap.Add(time.Duration(index) * time.Minute)
	searchID := ids.Real()
	shown := fmt.Sprintf(`{"shown_signatures":[%q,%q]}`, domain.ResultSignature(wrongResult(index, domain.ProviderDeezer)), signatureOf(index))
	inserts := []struct {
		kind, payload string
		at            time.Time
	}{
		{"search_performed", shown, at},
		{"search_ended", `{"refined_ms":4000,"no_pick":true}`, at.Add(5 * time.Second)},
	}
	for _, in := range inserts {
		_, err := r.pool.Exec(r.t.Context(),
			`INSERT INTO search_events (user_id, event_type, query_norm, search_id, payload, occurred_at)
			 VALUES ($1, $2, $3, $4, $5::jsonb, $6)`,
			ids.Real(), in.kind, queryOf(index), searchID, in.payload, in.at)
		if err != nil {
			r.t.Fatalf("seed a refusal: %v", err)
		}
	}
}

func (r *refitRig) seedTaps(from, to int) time.Time {
	r.t.Helper()
	var newest time.Time
	for i := from; i < to; i++ {
		newest = r.tap(i)
		r.seedRecordings(i)
	}
	return newest
}

func (r *refitRig) seedRecordings(index int) {
	r.t.Helper()
	observe := func(mbid, isrc string) domain.Observation {
		return domain.Observation{
			Ref:    domain.SourceRef{Provider: domain.ProviderMusicBrainz, ExternalID: domain.ProviderExternalID(mbid), Kind: domain.ResultKindTrack},
			Origin: domain.FactOriginDetail, Facts: domain.ItemFacts{ISRCs: []string{isrc}},
		}
	}
	err := r.facts.Observe(r.t.Context(), []domain.Observation{
		observe(fmt.Sprintf("mb-r-%d", index), rightResult(index, domain.ProviderDeezer).ISRC),
		observe(fmt.Sprintf("mb-w-%d", index), wrongResult(index, domain.ProviderDeezer).ISRC),
	})
	if err != nil {
		r.t.Fatalf("seed recordings: %v", err)
	}
}

func (r *refitRig) run() {
	r.t.Helper()
	if err := r.refitter.Run(r.t.Context()); err != nil {
		r.t.Fatalf("Run: %v", err)
	}
}

func (r *refitRig) versions(kind domain.ModelKind) []domain.ModelListing {
	r.t.Helper()
	listing, err := r.registry.List(r.t.Context(), kind, 50)
	if err != nil {
		r.t.Fatalf("List %s: %v", kind, err)
	}
	return listing
}

func (r *refitRig) live(kind domain.ModelKind) domain.ModelVersion {
	r.t.Helper()
	v, ok, err := r.registry.Live(r.t.Context(), kind)
	if err != nil || !ok {
		r.t.Fatalf("Live %s = ok %v, err %v", kind, ok, err)
	}
	return v
}

func (r *refitRig) providerCalls() int { return r.deezer.callCount() + r.spotify.callCount() }

func TestRefit_TapsInTheDatabaseLeadToAPublishedModelAfterABaselineAnchorsTheCutoff(t *testing.T) {
	r := newRefitRig(t, bothAgree)
	seen := r.seedTaps(0, seenTaps)

	r.run()

	for _, kind := range []domain.ModelKind{domain.ModelKindSameItem, domain.ModelKindVotes} {
		versions := r.versions(kind)
		if len(versions) != 1 || versions[0].CreatedBy != "refit" || !strings.HasPrefix(versions[0].Reason, "baseline") {
			t.Fatalf("%s versions after the first run = %+v, want one baseline published by refit", kind, versions)
		}
	}
	if r.providerCalls() != 0 {
		t.Errorf("the baseline asked providers %d times, want none: it needs no capture", r.providerCalls())
	}
	var baseline votesmodel.Document
	baseline, _, err := votesmodel.Parse(r.live(domain.ModelKindVotes).Document)
	if err != nil || !baseline.TrainedThrough.Equal(seen) {
		t.Fatalf("baseline cutoff = %v (err %v), want the newest tap %v", baseline.TrainedThrough, err, seen)
	}

	newest := r.seedTaps(seenTaps, seenTaps+freshTaps)
	r.run()

	r.requireAdopted(domain.ModelKindVotes, newest)
	r.requireAdopted(domain.ModelKindSameItem, newest)
	if r.providerCalls() == 0 {
		t.Error("the refit asked no provider, so it trained on nothing it captured")
	}
	r.requireNothingPrivateLogged()
}

func (r *refitRig) requireAdopted(kind domain.ModelKind, newest time.Time) {
	r.t.Helper()
	versions := r.versions(kind)
	if len(versions) != 2 || !versions[0].Live || versions[0].CreatedBy != "refit" || !strings.HasPrefix(versions[0].Reason, "adopted") {
		r.t.Fatalf("%s versions = %+v, want an adopted refit on top of the baseline\nlogs:\n%s", kind, versions, r.logs.String())
	}
	through := r.cutoffOf(kind)
	if !through.Equal(newest) {
		r.t.Errorf("%s trained through %v, want the newest tap %v", kind, through, newest)
	}
}

func (r *refitRig) cutoffOf(kind domain.ModelKind) time.Time {
	r.t.Helper()
	raw := r.live(kind).Document
	cutoffs := map[domain.ModelKind]func([]byte) (time.Time, error){
		domain.ModelKindVotes: func(raw []byte) (time.Time, error) {
			doc, _, err := votesmodel.Parse(raw)
			if err != nil {
				return time.Time{}, fmt.Errorf("parse votes: %w", err)
			}
			return doc.TrainedThrough, nil
		},
		domain.ModelKindSameItem: func(raw []byte) (time.Time, error) {
			doc, _, err := matchermodel.Parse(raw)
			if err != nil {
				return time.Time{}, fmt.Errorf("parse matcher: %w", err)
			}
			return doc.TrainedThrough, nil
		},
	}
	through, err := cutoffs[kind](raw)
	if err != nil {
		r.t.Fatal(err)
	}
	return through
}

func (r *refitRig) requireNothingPrivateLogged() {
	r.t.Helper()
	logged := r.logs.String()
	if !strings.Contains(logged, "search.refit: run finished") {
		r.t.Errorf("no run summary was logged:\n%s", logged)
	}
	for _, secret := range []string{privateWord, "artist z", "artist a"} {
		if strings.Contains(logged, secret) {
			r.t.Errorf("the log holds %q, a query or title:\n%s", secret, logged)
		}
	}
}

func TestRefit_ARefinedSearchWithNoPickIsCapturedAsARefusalAndKeptOutOfTheLog(t *testing.T) {
	r := newRefitRig(t, bothAgree)
	r.seedTaps(0, seenTaps)
	r.run()
	r.seedTaps(seenTaps, seenTaps+freshTaps)
	for index := seenTaps + freshTaps; index < seenTaps+freshTaps+4; index++ {
		r.refusal(index)
	}

	r.run()

	if !strings.Contains(r.logs.String(), "captured_refusals=4") {
		t.Errorf("the four refused results were not captured:\n%s", r.logs.String())
	}
	if len(r.versions(domain.ModelKindVotes)) != 2 {
		t.Errorf("votes versions = %+v, want the baseline and an adopted refit\nlogs:\n%s", r.versions(domain.ModelKindVotes), r.logs.String())
	}
	r.requireNothingPrivateLogged()
}

func TestRefit_ARepeatRunDoesNothing(t *testing.T) {
	r := newRefitRig(t, bothAgree)
	r.seedTaps(0, seenTaps)
	r.run()
	r.seedTaps(seenTaps, seenTaps+freshTaps)
	r.run()
	calls := r.providerCalls()
	before := map[domain.ModelKind]int{}
	for _, kind := range []domain.ModelKind{domain.ModelKindSameItem, domain.ModelKindVotes} {
		before[kind] = len(r.versions(kind))
	}

	r.run()

	if r.providerCalls() != calls {
		t.Errorf("a repeat run asked providers %d more times, want none", r.providerCalls()-calls)
	}
	for kind, count := range before {
		if got := len(r.versions(kind)); got != count {
			t.Errorf("%s has %d versions after a repeat run, want the %d it had", kind, got, count)
		}
	}
}

func TestRefit_WithNoTapsNothingIsPublishedOrAsked(t *testing.T) {
	r := newRefitRig(t, bothAgree)

	r.run()

	if r.providerCalls() != 0 || len(r.versions(domain.ModelKindVotes)) != 0 || len(r.versions(domain.ModelKindSameItem)) != 0 {
		t.Errorf("a run with no taps asked %d providers and published votes %v", r.providerCalls(), r.versions(domain.ModelKindVotes))
	}
}

func TestRefit_ACandidateWorseOnTheNewTapsIsNotPublished(t *testing.T) {
	order := func(index int) (listing, listing) {
		if index < seenTaps {
			return rightFirst, wrongFirst
		}
		return wrongFirst, rightFirst
	}
	r := newRefitRig(t, order)
	seen := r.seedTaps(0, seenTaps)
	r.publishLive(domain.ModelKindVotes, r.spotifyFavouringVotes(seen))
	r.publishLive(domain.ModelKindSameItem, r.matcherThrough(seen))
	r.seedTaps(seenTaps, seenTaps+freshTaps)
	before := r.versions(domain.ModelKindVotes)

	r.run()

	after := r.versions(domain.ModelKindVotes)
	if len(after) != len(before) || !after[0].Live {
		t.Errorf("votes versions = %+v, want only the one that was live: the refit favours deezer and the new taps favour spotify\nlogs:\n%s", after, r.logs.String())
	}
	if !strings.Contains(r.logs.String(), "worse than the live model") {
		t.Errorf("the summary does not name the refusal:\n%s", r.logs.String())
	}
	if r.providerCalls() == 0 {
		t.Error("the run captured nothing, so it did not reach the gate")
	}
}

func (r *refitRig) spotifyFavouringVotes(through time.Time) []byte {
	r.t.Helper()
	doc, err := wiring.EmbeddedVotesDocument()
	if err != nil {
		r.t.Fatal(err)
	}
	for i, name := range domain.VoteFeatureNames() {
		doc.Weights[i] = 0
		if name == "rank:spotify" {
			doc.Weights[i] = 5
		}
	}
	doc.TrainedThrough = through
	raw, err := votesmodel.Encode(doc)
	if err != nil {
		r.t.Fatal(err)
	}
	return raw
}

func (r *refitRig) matcherThrough(through time.Time) []byte {
	r.t.Helper()
	doc, err := wiring.EmbeddedMatcherDocument()
	if err != nil {
		r.t.Fatal(err)
	}
	doc.TrainedThrough = through
	raw, err := matchermodel.Encode(doc)
	if err != nil {
		r.t.Fatal(err)
	}
	return raw
}

func (r *refitRig) publishLive(kind domain.ModelKind, document []byte) {
	r.t.Helper()
	if _, err := r.registry.Publish(r.t.Context(), kind, document, "live-data", "test", "the model that was live"); err != nil {
		r.t.Fatalf("Publish: %v", err)
	}
}

func TestRefit_AClosedLanePublishesNothing(t *testing.T) {
	r := newRefitRig(t, bothAgree)
	seen := r.seedTaps(0, seenTaps)
	r.publishLive(domain.ModelKindVotes, r.spotifyFavouringVotes(seen))
	r.publishLive(domain.ModelKindSameItem, r.matcherThrough(seen))
	r.seedTaps(seenTaps, seenTaps+freshTaps)
	r.spotify.failure = func(call int) error {
		if call > 3 {
			return fmt.Errorf("spotify: %w", errClosed)
		}
		return nil
	}

	r.run()

	for _, kind := range []domain.ModelKind{domain.ModelKindSameItem, domain.ModelKindVotes} {
		if versions := r.versions(kind); len(versions) != 1 {
			t.Errorf("%s has %d versions after a run whose lane closed, want only the one that was live", kind, len(versions))
		}
	}
	if !strings.Contains(r.logs.String(), "stopped_by_closed_lane=true") {
		t.Errorf("the summary does not say the lane closed:\n%s", r.logs.String())
	}
	callsAtStop := r.spotify.callCount()
	if callsAtStop > 4 {
		t.Errorf("spotify was asked %d times, want the run to stop at the closing call", callsAtStop)
	}
}

func TestRefit_ABusyLaneIsRetriedAfterAPauseAndNeverPublishesAPartialCapture(t *testing.T) {
	r := newRefitRig(t, bothAgree)
	seen := r.seedTaps(0, seenTaps)
	r.publishLive(domain.ModelKindVotes, r.spotifyFavouringVotes(seen))
	r.publishLive(domain.ModelKindSameItem, r.matcherThrough(seen))
	r.seedTaps(seenTaps, seenTaps+freshTaps)
	r.spotify.failure = func(call int) error {
		if call == 1 {
			return fmt.Errorf("spotify: %w", errBusy)
		}
		return nil
	}

	r.run()

	if r.sleeps != 1 {
		t.Errorf("slept %d times, want one pause after the busy answer", r.sleeps)
	}
	if !strings.Contains(r.logs.String(), "captured="+strconv.Itoa(seenTaps+freshTaps)) {
		t.Errorf("the busy tap was not captured after the retry:\n%s", r.logs.String())
	}
}

func TestRefit_ATapWhoseProviderStaysBusyIsSkippedNotCapturedPartially(t *testing.T) {
	r := newRefitRig(t, bothAgree)
	seen := r.seedTaps(0, seenTaps)
	r.publishLive(domain.ModelKindVotes, r.spotifyFavouringVotes(seen))
	r.publishLive(domain.ModelKindSameItem, r.matcherThrough(seen))
	r.seedTaps(seenTaps, seenTaps+freshTaps)
	r.spotify.failure = func(call int) error {
		if call <= 3 {
			return fmt.Errorf("spotify: %w", errBusy)
		}
		return nil
	}

	r.run()

	if !strings.Contains(r.logs.String(), "skipped=1") {
		t.Errorf("the tap that stayed busy was not skipped:\n%s", r.logs.String())
	}
}
