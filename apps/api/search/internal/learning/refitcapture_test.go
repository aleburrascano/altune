package learning_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"altune/api/search/internal/ports"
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
)

var (
	errBusy   = errors.New("no spare capacity")
	errClosed = errors.New("lane closed")
)

type fakeLane struct{}

func (fakeLane) Enter(ctx context.Context) context.Context { return ctx }

func (fakeLane) Refused(err error) bool { return errors.Is(err, errBusy) || errors.Is(err, errClosed) }

func (fakeLane) Closed(err error) bool { return errors.Is(err, errClosed) }

type fakeProvider struct {
	name    domain.Provider
	order   answerOrder
	mu      sync.Mutex
	calls   int
	failure func(call int) error
	artists []domain.SearchResult
}

func (p *fakeProvider) Name() domain.Provider { return p.name }

func (p *fakeProvider) SupportedKinds() map[domain.ResultKind]bool {
	return map[domain.ResultKind]bool{domain.ResultKindTrack: true}
}

func (p *fakeProvider) Search(_ context.Context, query string, _ map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	if err := p.fail(); err != nil {
		return nil, err
	}
	index, err := strconv.Atoi(strings.TrimPrefix(query, privateWord))
	if err != nil {
		return nil, fmt.Errorf("unexpected query: %w", err)
	}
	d, s := p.order(index)
	answer := listOf(index, p.name, s)
	if p.name == domain.ProviderDeezer {
		answer = listOf(index, p.name, d)
	}
	answer = append(answer, p.artists...)
	return answer, nil
}

func (p *fakeProvider) fail() error {
	p.mu.Lock()
	p.calls++
	call := p.calls
	p.mu.Unlock()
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

type fakeTaps struct{ signals domain.Signals }

func (f fakeTaps) Signals(context.Context) (domain.Signals, error) { return f.signals, nil }

type noFacts struct{}

func (noFacts) FactsFor(context.Context, []domain.SourceRef) (map[domain.SourceRef]domain.ItemFacts, error) {
	return map[domain.SourceRef]domain.ItemFacts{}, nil
}

type fakeLister struct {
	mu      sync.Mutex
	calls   int
	partial bool
	err     error
}

func (l *fakeLister) ReleaseListings(_ context.Context, provider domain.Provider, externalID string, _ map[domain.Provider]string) ([]domain.ReleaseListing, bool, error) {
	l.mu.Lock()
	l.calls++
	l.mu.Unlock()
	if l.err != nil {
		return nil, true, l.err
	}
	release := memory.NewResult(domain.ResultKindAlbum, "First Light", memory.WithSource(provider, externalID+"-album", ""))
	return []domain.ReleaseListing{{Provider: provider, Releases: []domain.SearchResult{release}}}, l.partial, nil
}

type captureRig struct {
	t        *testing.T
	training *memory.TrainingStore
	deezer   *fakeProvider
	spotify  *fakeProvider
	lister   *fakeLister
	logs     *bytes.Buffer
	signals  domain.Signals
}

func newCaptureRig(t *testing.T) *captureRig {
	t.Helper()
	return &captureRig{
		t: t, training: &memory.TrainingStore{}, logs: &bytes.Buffer{}, lister: &fakeLister{},
		deezer:  &fakeProvider{name: domain.ProviderDeezer, order: bothAgree},
		spotify: &fakeProvider{name: domain.ProviderSpotify, order: bothAgree},
	}
}

func (r *captureRig) addTaps(from, to int) {
	for i := from; i < to; i++ {
		r.signals.Taps = append(r.signals.Taps, domain.Tap{
			SearchID: domain.SearchID(ids.Real().String()), QueryNorm: queryOf(i), Kind: "track",
			Signature: signatureOf(i), At: firstTap.Add(time.Duration(i) * time.Minute),
		})
	}
}

func (r *captureRig) addRefusals(from, to int) {
	for i := from; i < to; i++ {
		r.signals.Refusals = append(r.signals.Refusals, domain.Refusal{
			SearchID: domain.SearchID(ids.Real().String()), QueryNorm: queryOf(i),
			Signature: domain.ResultSignature(wrongResult(i, domain.ProviderDeezer)), At: firstTap.Add(time.Duration(i) * time.Minute),
		})
	}
}

func (r *captureRig) run() {
	r.t.Helper()
	collector, err := learning.NewCollector(learning.CaptureDeps{
		Taps: fakeTaps{r.signals}, Training: r.training, Facts: noFacts{},
		Providers: []ports.SearchProvider{r.deezer, r.spotify}, Lister: r.lister, Lane: fakeLane{},
		Logger: slog.New(slog.NewTextHandler(r.logs, nil)), CallTimeout: time.Second,
	})
	if err != nil {
		r.t.Fatalf("NewCollector: %v", err)
	}
	if err := collector.Run(r.t.Context()); err != nil {
		r.t.Fatalf("Run: %v", err)
	}
}

func (r *captureRig) stored() []domain.TrainingRecord {
	r.t.Helper()
	records, err := r.training.Records(r.t.Context())
	if err != nil {
		r.t.Fatal(err)
	}
	return records
}

func TestCollector_StoresEachNewTapAndRefusalWithItsRawAnswersAndPrecomputedRelevanceAndNoQuery(t *testing.T) {
	r := newCaptureRig(t)
	r.addTaps(0, 6)
	r.addRefusals(6, 8)

	r.run()

	records := r.stored()
	if len(records) != 8 {
		t.Fatalf("stored %d records, want 6 taps and 2 refusals", len(records))
	}
	for _, rec := range records {
		index, err := strconv.Atoi(strings.TrimPrefix(strings.SplitN(rec.Providers[0][0].Title, " ", 2)[0], privateWord))
		if err != nil {
			t.Fatalf("a record holds no answers: %v", err)
		}
		want := domain.RelevanceOf(queryOf(index), rec.Providers)
		if len(rec.Relevance) == 0 || len(rec.Relevance) != len(want) {
			t.Errorf("relevance of record %d = %v, want %v", index, rec.Relevance, want)
		}
		if rec.Group == "" || strings.Contains(rec.Group, privateWord) || rec.Group != domain.GroupOf(rec.Providers) {
			t.Errorf("group %q of record %d, want the opaque fingerprint of its answers", rec.Group, index)
		}
	}
	if !strings.Contains(r.logs.String(), "captured=8") || strings.Contains(r.logs.String(), privateWord) {
		t.Errorf("summary = %s, want captured=8 and no query", r.logs.String())
	}
}

func TestCollector_ARepeatRunAsksNoProviderAndStoresNothingNew(t *testing.T) {
	r := newCaptureRig(t)
	r.addTaps(0, 5)
	r.run()
	calls := r.deezer.callCount() + r.spotify.callCount()

	r.run()

	if got := r.deezer.callCount() + r.spotify.callCount(); got != calls {
		t.Errorf("a repeat run asked providers %d more times, want none", got-calls)
	}
	if len(r.stored()) != 5 {
		t.Errorf("stored %d records, want 5", len(r.stored()))
	}
}

func TestCollector_ASearchIsAskedOncePerQueryNotOncePerTap(t *testing.T) {
	r := newCaptureRig(t)
	r.addTaps(0, 1)
	again := r.signals.Taps[0]
	again.SearchID = domain.SearchID(ids.Real().String())
	r.signals.Taps = append(r.signals.Taps, again)

	r.run()

	if r.deezer.callCount() != 1 || len(r.stored()) != 2 {
		t.Errorf("deezer asked %d times for %d records, want 1 call for 2 taps of one query", r.deezer.callCount(), len(r.stored()))
	}
}

func TestCollector_AClosedLaneStopsTheRunAndKeepsWhatWasCaptured(t *testing.T) {
	r := newCaptureRig(t)
	r.addTaps(0, 6)
	r.spotify.failure = func(call int) error {
		if call > 3 {
			return fmt.Errorf("spotify: %w", errClosed)
		}
		return nil
	}

	r.run()

	if got := len(r.stored()); got != 3 {
		t.Errorf("stored %d records, want the 3 captured before the lane closed", got)
	}
	if !strings.Contains(r.logs.String(), "stopped_by_closed_lane=true") {
		t.Errorf("the summary does not say the lane closed:\n%s", r.logs.String())
	}
	if r.spotify.callCount() > 4 {
		t.Errorf("spotify was asked %d times, want the run to stop at the closing call", r.spotify.callCount())
	}
}

func TestCollector_AQueryTheLaneHasNoRoomForIsSkippedWholeAndCapturedByALaterRun(t *testing.T) {
	r := newCaptureRig(t)
	r.addTaps(0, 4)
	r.spotify.failure = func(call int) error {
		if call == 2 {
			return fmt.Errorf("spotify: %w", errBusy)
		}
		return nil
	}

	r.run()

	if len(r.stored()) != 3 || !strings.Contains(r.logs.String(), "skipped=1") {
		t.Fatalf("stored %d records, summary %s; want 3 stored and the busy query skipped whole", len(r.stored()), r.logs.String())
	}
	r.run()
	if len(r.stored()) != 4 {
		t.Errorf("stored %d records after the next run, want the skipped one captured", len(r.stored()))
	}
}

func TestCollector_AClosedLaneDuringThePageLoopStopsItAtTheFirstRefusal(t *testing.T) {
	r := newCaptureRig(t)
	first := memory.NewResult(domain.ResultKindArtist, "Ada Artist", memory.WithSource(domain.ProviderDeezer, "ada-1", ""))
	second := memory.NewResult(domain.ResultKindArtist, "Bo Artist", memory.WithSource(domain.ProviderDeezer, "bo-2", ""))
	third := memory.NewResult(domain.ResultKindArtist, "Cy Artist", memory.WithSource(domain.ProviderDeezer, "cy-3", ""))
	r.deezer.artists = []domain.SearchResult{first, second, third}
	for i, artist := range []domain.SearchResult{first, second, third} {
		r.signals.Taps = append(r.signals.Taps, domain.Tap{
			SearchID: domain.SearchID(ids.Real().String()), QueryNorm: queryOf(i), Kind: "artist",
			Signature: domain.ResultSignature(artist), At: firstTap.Add(time.Duration(i) * time.Minute),
		})
	}
	r.lister.err = fmt.Errorf("deezer: %w", errClosed)

	r.run()

	if r.lister.calls != 1 {
		t.Errorf("the lister was asked %d times after the lane closed, want 1: the loop must stop at the first refusal", r.lister.calls)
	}
	if !strings.Contains(r.logs.String(), "stopped_by_closed_lane=true") {
		t.Errorf("the summary does not say the lane closed:\n%s", r.logs.String())
	}
}

func TestCollector_TheSummaryCountsTapsThatCanNoLongerBeCaptured(t *testing.T) {
	r := newCaptureRig(t)
	r.addTaps(0, 2)
	r.signals.Lost = 7

	r.run()

	if !strings.Contains(r.logs.String(), "lost_before_capture=7") {
		t.Errorf("the summary lacks the lost count:\n%s", r.logs.String())
	}
}

func TestCollector_ATappedArtistGetsItsPageCapturedOnceAndAPartialPageIsRetried(t *testing.T) {
	r := newCaptureRig(t)
	artist := memory.NewResult(domain.ResultKindArtist, "Ada Artist", memory.WithSource(domain.ProviderDeezer, "ada-1", ""))
	r.deezer.artists = []domain.SearchResult{artist}
	r.signals.Taps = []domain.Tap{{
		SearchID: domain.SearchID(ids.Real().String()), QueryNorm: queryOf(0), Kind: "artist",
		Signature: domain.ResultSignature(artist), At: firstTap,
	}}
	r.lister.partial = true

	r.run()

	seeds, err := r.training.CapturedSeeds(r.t.Context())
	if err != nil || len(seeds) != 0 || r.lister.calls != 1 {
		t.Fatalf("seeds = %v (err %v) after %d listing calls, want none stored from a partial page", seeds, err, r.lister.calls)
	}
	r.lister.partial = false

	r.run()

	seeds, err = r.training.CapturedSeeds(r.t.Context())
	if err != nil || !seeds["deezer:ada-1"] || r.lister.calls != 2 {
		t.Fatalf("seeds = %v (err %v) after %d listing calls, want the page stored on the retry", seeds, err, r.lister.calls)
	}

	r.run()

	if r.lister.calls != 2 {
		t.Errorf("a stored page was asked for again: %d listing calls, want 2", r.lister.calls)
	}
	if !strings.Contains(r.logs.String(), "pages=1") {
		t.Errorf("the summary does not count the page:\n%s", r.logs.String())
	}
}
