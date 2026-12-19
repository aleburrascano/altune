package learning_test

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/core"
	"altune/api/search/internal/learning"
	"altune/api/search/internal/wiring"
	"altune/api/shared/ids"
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
)

const (
	privateWord = "zqprivate"
	seenTaps    = 20
	freshTaps   = 10
)

var firstTap = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

func queryOf(index int) string { return fmt.Sprintf("%s%d", privateWord, index) }

func rightResult(index int, provider core.Provider) core.SearchResult {
	return memory.NewResult(core.ResultKindTrack, queryOf(index)+" right",
		memory.WithSubtitle("artist z"), memory.WithISRCCode(fmt.Sprintf("USAAA24%05d", index)),
		memory.WithSource(provider, fmt.Sprintf("%s-r-%d", provider, index), ""))
}

func wrongResult(index int, provider core.Provider) core.SearchResult {
	return memory.NewResult(core.ResultKindTrack, queryOf(index)+" wrong",
		memory.WithSubtitle("artist a"), memory.WithISRCCode(fmt.Sprintf("USBBB24%05d", index)),
		memory.WithSource(provider, fmt.Sprintf("%s-w-%d", provider, index), ""))
}

func signatureOf(index int) string {
	return core.ResultSignature(rightResult(index, core.ProviderDeezer))
}

type listing int

const (
	rightFirst listing = iota
	wrongFirst
)

type answerOrder func(index int) (deezer, spotify listing)

func bothAgree(int) (listing, listing) { return rightFirst, rightFirst }

func listOf(index int, provider core.Provider, order listing) []core.SearchResult {
	right, wrong := rightResult(index, provider), wrongResult(index, provider)
	if order == rightFirst {
		return []core.SearchResult{right, wrong}
	}
	return []core.SearchResult{wrong, right}
}

func answersOf(order answerOrder, index int) [][]core.SearchResult {
	d, s := order(index)
	return [][]core.SearchResult{listOf(index, core.ProviderDeezer, d), listOf(index, core.ProviderSpotify, s)}
}

type fakeRecordings struct{}

func (fakeRecordings) RecordingsOfISRCs(_ context.Context, isrcs []string) (core.RecordingIndex, error) {
	index := core.RecordingIndex{}
	for _, isrc := range isrcs {
		index.Add(isrc, "mb-"+isrc)
	}
	return index, nil
}

func serverAcceptance() learning.Acceptance {
	return wiring.ServerAcceptance([]core.Provider{core.ProviderDeezer, core.ProviderSpotify})
}

type refitRig struct {
	t        *testing.T
	training *memory.TrainingStore
	registry *memory.ModelRegistry
	logs     *bytes.Buffer
	order    answerOrder
	refitter *learning.Refitter
}

func newRefitRig(t *testing.T, order answerOrder) *refitRig {
	t.Helper()
	r := &refitRig{t: t, training: &memory.TrainingStore{}, registry: &memory.ModelRegistry{}, logs: &bytes.Buffer{}, order: order}
	matcherDoc, err := wiring.EmbeddedMatcherDocument()
	if err != nil {
		t.Fatal(err)
	}
	matcher, err := wiring.EmbeddedMatcher()
	if err != nil {
		t.Fatal(err)
	}
	votesDoc, err := wiring.EmbeddedVotesDocument()
	if err != nil {
		t.Fatal(err)
	}
	votes, err := wiring.EmbeddedVotes()
	if err != nil {
		t.Fatal(err)
	}
	matcherOptions := learning.DefaultMatcherOptions()
	matcherOptions.Lambdas = []float64{1e-4, 1e-2}
	matcherOptions.Quantiles = []float64{0, 0.05, 0.5}
	votesOptions := learning.DefaultVotesOptions()
	votesOptions.Lambdas = []float64{1e-3, 1e-1}
	votesOptions.Drops = []float64{0, 0.3}
	r.refitter, err = learning.NewRefitter(learning.RefitDeps{
		Training: r.training, Recordings: fakeRecordings{}, Registry: r.registry, Accept: serverAcceptance(),
		Embedded: learning.RefitEmbedded{
			Matcher: learning.MatcherLive{Document: matcherDoc, Matcher: matcher},
			Votes:   learning.VotesLive{Document: votesDoc, Votes: votes, Matcher: matcher},
		},
		Logger:  slog.New(slog.NewTextHandler(r.logs, nil)),
		Matcher: matcherOptions,
		Votes:   votesOptions,
	})
	if err != nil {
		t.Fatalf("NewRefitter: %v", err)
	}
	return r
}

func (r *refitRig) record(index int, label core.TrainingLabel) core.TrainingRecord {
	groups := answersOf(r.order, index)
	signature := signatureOf(index)
	if label == core.TrainingLabelRefusal {
		signature = core.ResultSignature(wrongResult(index, core.ProviderDeezer))
	}
	return core.TrainingRecord{
		SearchID: core.SearchID(ids.Real().String()), Label: label, Kind: "track", Signature: signature,
		At:    firstTap.Add(time.Duration(index) * time.Minute),
		Group: fmt.Sprintf("group-%d", index), Providers: groups, Relevance: core.RelevanceOf(queryOf(index), groups),
	}
}

func (r *refitRig) seedTaps(from, to int) time.Time {
	r.t.Helper()
	var records []core.TrainingRecord
	for i := from; i < to; i++ {
		records = append(records, r.record(i, core.TrainingLabelTap))
	}
	if err := r.training.AddRecords(r.t.Context(), records); err != nil {
		r.t.Fatalf("seed taps: %v", err)
	}
	return records[len(records)-1].At
}

func (r *refitRig) seedRefusals(from, to int) {
	r.t.Helper()
	var records []core.TrainingRecord
	for i := from; i < to; i++ {
		records = append(records, r.record(i, core.TrainingLabelRefusal))
	}
	if err := r.training.AddRecords(r.t.Context(), records); err != nil {
		r.t.Fatalf("seed refusals: %v", err)
	}
}

func (r *refitRig) run() {
	r.t.Helper()
	if err := r.refitter.Run(r.t.Context()); err != nil {
		r.t.Fatalf("Run: %v\nlogs:\n%s", err, r.logs.String())
	}
}

func (r *refitRig) versions(kind core.ModelKind) []core.ModelListing {
	r.t.Helper()
	listing, err := r.registry.List(r.t.Context(), kind, 50)
	if err != nil {
		r.t.Fatalf("List %s: %v", kind, err)
	}
	return listing
}

func (r *refitRig) live(kind core.ModelKind) core.ModelVersion {
	r.t.Helper()
	v, ok, err := r.registry.Live(r.t.Context(), kind)
	if err != nil || !ok {
		r.t.Fatalf("Live %s = ok %v, err %v", kind, ok, err)
	}
	return v
}

func (r *refitRig) cutoffOf(kind core.ModelKind) time.Time {
	r.t.Helper()
	raw := r.live(kind).Document
	accept := serverAcceptance()
	votesDoc, _, votesErr := accept.Votes(raw)
	matcherDoc, _, matcherErr := accept.Matcher(raw)
	switch {
	case kind == core.ModelKindVotes && votesErr == nil:
		return votesDoc.TrainedThrough
	case kind == core.ModelKindSameItem && matcherErr == nil:
		return matcherDoc.TrainedThrough
	}
	r.t.Fatalf("the live %s document is not accepted: votes %v, same-item %v", kind, votesErr, matcherErr)
	return time.Time{}
}

func (r *refitRig) requireAdopted(kind core.ModelKind, newest time.Time) {
	r.t.Helper()
	versions := r.versions(kind)
	if len(versions) != 2 || !versions[0].Live || versions[0].CreatedBy != "refit" || !strings.HasPrefix(versions[0].Reason, "adopted") {
		r.t.Fatalf("%s versions = %+v, want an adopted refit on top of the baseline\nlogs:\n%s", kind, versions, r.logs.String())
	}
	if through := r.cutoffOf(kind); !through.Equal(newest) {
		r.t.Errorf("%s trained through %v, want the newest tap %v", kind, through, newest)
	}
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

func (r *refitRig) spotifyFavouringVotes(through time.Time) []byte {
	r.t.Helper()
	doc, err := wiring.EmbeddedVotesDocument()
	if err != nil {
		r.t.Fatal(err)
	}
	for i, name := range core.VoteFeatureNames() {
		doc.Weights[i] = 0
		if strings.HasPrefix(name, "rank:") {
			doc.Weights[i] = 0.001
		}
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

func (r *refitRig) publishLive(kind core.ModelKind, document []byte) core.ModelID {
	r.t.Helper()
	id, err := r.registry.Publish(r.t.Context(), kind, document, "live-data", "test", "the model that was live")
	if err != nil {
		r.t.Fatalf("Publish: %v", err)
	}
	return id
}

func TestRefit_StoredTrainingRecordsLeadToAPublishedModelAfterABaselineAnchorsTheCutoff(t *testing.T) {
	r := newRefitRig(t, bothAgree)
	seen := r.seedTaps(0, seenTaps)

	r.run()

	for _, kind := range []core.ModelKind{core.ModelKindSameItem, core.ModelKindVotes} {
		versions := r.versions(kind)
		if len(versions) != 1 || versions[0].CreatedBy != "refit" || !strings.HasPrefix(versions[0].Reason, "baseline") {
			t.Fatalf("%s versions after the first run = %+v, want one baseline published by refit", kind, versions)
		}
		if through := r.cutoffOf(kind); !through.Equal(seen) {
			t.Fatalf("%s baseline cutoff = %v, want the newest tap %v", kind, through, seen)
		}
	}

	newest := r.seedTaps(seenTaps, seenTaps+freshTaps)
	r.run()

	r.requireAdopted(core.ModelKindVotes, newest)
	r.requireAdopted(core.ModelKindSameItem, newest)
	r.requireNothingPrivateLogged()
}

func TestRefit_TheSummaryNamesTheWindowAndEachMeasuresIntervalWidth(t *testing.T) {
	r := newRefitRig(t, bothAgree)
	r.seedTaps(0, seenTaps)
	r.run()
	r.seedTaps(seenTaps, seenTaps+freshTaps)

	r.run()

	logged := r.logs.String()
	for _, want := range []string{"gates=", "window taps", "interval widths", "#1 over", "MRR over"} {
		if !strings.Contains(logged, want) {
			t.Errorf("the summary lacks %q:\n%s", want, logged)
		}
	}
}

func TestRefit_StoredArtistPagesAreScoredByBothMatchersAndTheirMeasuresJoinTheGate(t *testing.T) {
	r := newRefitRig(t, bothAgree)
	r.seedTaps(0, seenTaps)
	r.run()
	r.seedTaps(seenTaps, seenTaps+freshTaps)
	release := func(provider core.Provider, id string) core.SearchResult {
		return memory.NewResult(core.ResultKindAlbum, "First Light", memory.WithSubtitle("Some Artist"),
			memory.WithUPC("036000291452"), memory.WithSource(provider, id, ""))
	}
	page := core.TrainingPage{
		Seed: "deezer:1", At: firstTap,
		Listings: []core.ReleaseListing{
			{Provider: core.ProviderDeezer, Releases: []core.SearchResult{release(core.ProviderDeezer, "d1")}},
			{Provider: core.ProviderSpotify, Releases: []core.SearchResult{release(core.ProviderSpotify, "s1")}},
		},
	}
	if err := r.training.AddPages(r.t.Context(), []core.TrainingPage{page}); err != nil {
		t.Fatal(err)
	}

	r.run()

	logged := r.logs.String()
	for _, want := range []string{"pages=1", "split pairs over 1", "false-merge releases over 1"} {
		if !strings.Contains(logged, want) {
			t.Errorf("the summary lacks %q:\n%s", want, logged)
		}
	}
}

func TestRefit_StoredRefusalsAreReadAsARefusalSignal(t *testing.T) {
	r := newRefitRig(t, bothAgree)
	r.seedTaps(0, seenTaps)
	r.run()
	r.seedTaps(seenTaps, seenTaps+freshTaps)
	r.seedRefusals(seenTaps+freshTaps, seenTaps+freshTaps+4)

	r.run()

	if !strings.Contains(r.logs.String(), "refusals=4") {
		t.Errorf("the four stored refusals were not read:\n%s", r.logs.String())
	}
	if len(r.versions(core.ModelKindVotes)) != 2 {
		t.Errorf("votes versions = %+v, want the baseline and an adopted refit\nlogs:\n%s", r.versions(core.ModelKindVotes), r.logs.String())
	}
	r.requireNothingPrivateLogged()
}

func TestRefit_ARepeatRunDoesNothing(t *testing.T) {
	r := newRefitRig(t, bothAgree)
	r.seedTaps(0, seenTaps)
	r.run()
	r.seedTaps(seenTaps, seenTaps+freshTaps)
	r.run()
	before := map[core.ModelKind]int{}
	for _, kind := range []core.ModelKind{core.ModelKindSameItem, core.ModelKindVotes} {
		before[kind] = len(r.versions(kind))
	}

	r.run()

	for kind, count := range before {
		if got := len(r.versions(kind)); got != count {
			t.Errorf("%s has %d versions after a repeat run, want the %d it had", kind, got, count)
		}
	}
}

func TestRefit_WithNoRecordsNothingIsPublished(t *testing.T) {
	r := newRefitRig(t, bothAgree)

	r.run()

	if len(r.versions(core.ModelKindVotes)) != 0 || len(r.versions(core.ModelKindSameItem)) != 0 {
		t.Errorf("a run with no records published votes %v", r.versions(core.ModelKindVotes))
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
	r.publishLive(core.ModelKindVotes, r.spotifyFavouringVotes(seen))
	r.publishLive(core.ModelKindSameItem, r.matcherThrough(seen))
	r.seedTaps(seenTaps, seenTaps+freshTaps)
	before := r.versions(core.ModelKindVotes)

	r.run()

	after := r.versions(core.ModelKindVotes)
	if len(after) != len(before) || !after[0].Live {
		t.Errorf("votes versions = %+v, want only the one that was live: the refit favours deezer and the new taps favour spotify\nlogs:\n%s", after, r.logs.String())
	}
	if !strings.Contains(r.logs.String(), "worse than the live model") {
		t.Errorf("the summary does not name the refusal:\n%s", r.logs.String())
	}
}

func TestRefit_APinnedKindIsNotRefitUntilItIsUnpinned(t *testing.T) {
	r := newRefitRig(t, bothAgree)
	seen := r.seedTaps(0, seenTaps)
	votes := r.publishLive(core.ModelKindVotes, r.spotifyFavouringVotes(seen))
	r.publishLive(core.ModelKindSameItem, r.matcherThrough(seen))
	if err := r.registry.Point(r.t.Context(), core.ModelKindVotes, votes, "rolled back by hand"); err != nil {
		t.Fatal(err)
	}
	r.seedTaps(seenTaps, seenTaps+freshTaps)

	r.run()

	if got := len(r.versions(core.ModelKindVotes)); got != 1 {
		t.Fatalf("votes has %d versions after a run while pinned, want the one the operator pinned", got)
	}
	if !strings.Contains(r.logs.String(), "pinned") {
		t.Errorf("the summary does not say the kind is pinned:\n%s", r.logs.String())
	}
	if err := r.registry.Unpin(r.t.Context(), core.ModelKindVotes, "refit may run"); err != nil {
		t.Fatal(err)
	}

	r.run()

	if got := len(r.versions(core.ModelKindVotes)); got != 2 {
		t.Errorf("votes has %d versions after the unpinned run, want a refit published\nlogs:\n%s", got, r.logs.String())
	}
}

func TestRefit_ALiveDocumentTheServerRefusesIsComparedAgainstTheNewestVersionItAccepts(t *testing.T) {
	r := newRefitRig(t, bothAgree)
	seen := r.seedTaps(0, seenTaps)
	good := r.publishLive(core.ModelKindVotes, r.spotifyFavouringVotes(seen))
	r.publishLive(core.ModelKindSameItem, r.matcherThrough(seen))
	r.publishLive(core.ModelKindVotes, []byte(`{"version":1}`))
	r.seedTaps(seenTaps, seenTaps+freshTaps)

	r.run()

	if !strings.Contains(r.logs.String(), "version "+good.String()+" is served") {
		t.Errorf("the summary does not name the version compared against:\n%s", r.logs.String())
	}
	if got := len(r.versions(core.ModelKindVotes)); got != 3 {
		t.Errorf("votes has %d versions, want the refit published on top of the refused live one\nlogs:\n%s", got, r.logs.String())
	}
}
