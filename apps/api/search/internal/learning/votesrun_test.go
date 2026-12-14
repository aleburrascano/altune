package learning_test

import (
	"altune/api/search"
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func votesResult(t *testing.T, title, artist, provider, id string) search.SearchResult {
	t.Helper()
	var r search.SearchResult
	raw := fmt.Sprintf(`{"Title":%q,"Subtitle":%q,"Sources":[{"Provider":%q,"ExternalID":%q}]}`, title, artist, provider, id)
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	r.Kind = search.ResultKindTrack
	return r
}

func votesCapture(t *testing.T, queries int) string {
	t.Helper()
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	for i := range queries {
		word := fmt.Sprintf("word%d", i)
		right := votesResult(t, word+" right", "artist z", "deezer", fmt.Sprintf("d-right-%d", i))
		wrong := votesResult(t, word+" wrong", "artist a", "deezer", fmt.Sprintf("d-wrong-%d", i))
		spotifyRight := votesResult(t, word+" right", "artist z", "spotify", fmt.Sprintf("s-right-%d", i))
		spotifyWrong := votesResult(t, word+" wrong", "artist a", "spotify", fmt.Sprintf("s-wrong-%d", i))
		rec := search.ReplayRecord{
			Tap: capture.Tap{
				QueryNorm: word, Title: right.Title, Subtitle: right.Subtitle,
				Kind: "track", Signature: domain.ResultSignature(right),
			},
			Providers: [][]search.SearchResult{{right, wrong}, {spotifyWrong, spotifyRight}},
		}
		if err := enc.Encode(rec); err != nil {
			t.Fatal(err)
		}
	}
	return out.String()
}

type votesRun struct {
	report bytes.Buffer
	gate   bytes.Buffer
}

func fitVotes(t *testing.T, req learning.VotesRequest, live learning.VotesLive) (*votesRun, error) {
	t.Helper()
	run := &votesRun{}
	if err := learning.FitVotes(req, live, &run.report, &run.gate); err != nil {
		return run, fmt.Errorf("fit the votes: %w", err)
	}
	return run, nil
}

func noLiveVotes(t *testing.T) learning.VotesLive {
	t.Helper()
	matcher, err := search.EmbeddedMatcher()
	if err != nil {
		t.Fatal(err)
	}
	return learning.VotesLive{Matcher: matcher}
}

func request(t *testing.T, queries int) learning.VotesRequest {
	t.Helper()
	dir := t.TempDir()
	in := filepath.Join(dir, "capture.jsonl")
	if err := os.WriteFile(in, []byte(votesCapture(t, queries)), 0o600); err != nil {
		t.Fatal(err)
	}
	opt := learning.DefaultVotesOptions()
	opt.Lambdas = []float64{0.001, 0.1}
	opt.Drops = []float64{0, 0.3}
	return learning.VotesRequest{SearchPath: in, OutPath: filepath.Join(dir, "votes.json"), Options: opt}
}

func fittedLive(t *testing.T, req learning.VotesRequest) learning.VotesLive {
	t.Helper()
	live := noLiveVotes(t)
	if _, err := fitVotes(t, req, live); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(req.OutPath)
	if err != nil {
		t.Fatal(err)
	}
	doc, votes, err := votesmodel.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(req.OutPath); err != nil {
		t.Fatal(err)
	}
	live.Document, live.Votes = doc, votes
	return live
}

func TestFitVotes_FitsWeightsThatPutTheTappedResultFirstAndWritesAFileTheServerParses(t *testing.T) {
	req := request(t, 10)

	run, err := fitVotes(t, req, noLiveVotes(t))
	if err != nil {
		t.Fatalf("FitVotes: %v\n%s", err, run.report.String())
	}

	raw, err := os.ReadFile(req.OutPath)
	if err != nil {
		t.Fatal(err)
	}
	doc, votes, err := votesmodel.Parse(raw)
	if err != nil || !votes.Ready() {
		t.Fatalf("Parse = %v, ready %v", err, votes.Ready())
	}
	deezer := doc.Weights[slices.Index(doc.Features, "rank:deezer")]
	spotify := doc.Weights[slices.Index(doc.Features, "rank:spotify")]
	if deezer <= spotify {
		t.Errorf("deezer weight %v, spotify weight %v, want the provider that listed the tapped result first to weigh more", deezer, spotify)
	}
	if doc.HeldOut.AtOne != 10 || doc.HeldOut.Taps != 10 || len(doc.TrainingDataHash) != 64 {
		t.Errorf("held-out = %+v, hash %q", doc.HeldOut, doc.TrainingDataHash)
	}
	if doc.HeldOut.Source != votesmodel.CrossValidated || doc.Gate.BootstrapDraws != learning.BootstrapDraws || doc.Gate.IntervalLevel != learning.IntervalLevel {
		t.Errorf("the document does not record its metric source and gate: %+v", doc)
	}
	if !strings.Contains(run.gate.String(), "adopted") {
		t.Errorf("the gate report does not say the candidate was adopted:\n%s", run.gate.String())
	}
}

func TestFitVotes_NeverPutsQueryOrTitleTextInTheModelOrEitherReport(t *testing.T) {
	req := request(t, 10)

	run, err := fitVotes(t, req, noLiveVotes(t))
	if err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(req.OutPath)
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"model": string(raw), "report": run.report.String(), "gate report": run.gate.String()} {
		if strings.Contains(text, "word") || strings.Contains(text, "artist") {
			t.Errorf("the %s holds query or title text:\n%s", name, text)
		}
	}
}

func TestFitVotes_RefitOnTheDataTheLiveModelWasFitOnIsNoChangeAndWritesNothing(t *testing.T) {
	req := request(t, 10)
	live := fittedLive(t, req)

	run, err := fitVotes(t, req, live)
	if err != nil {
		t.Fatalf("FitVotes: %v", err)
	}
	if _, statErr := os.Stat(req.OutPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("a votes file exists although nothing changed: %v", statErr)
	}
	if !strings.Contains(run.gate.String(), "no change") {
		t.Errorf("the gate report does not say there was no change:\n%s", run.gate.String())
	}
}

func deezerZeroed(t *testing.T, queries int) (learning.Gate, learning.Gate) {
	t.Helper()
	live := fittedLive(t, request(t, queries))
	weights := slices.Clone(live.Document.Weights)
	weights[slices.Index(live.Document.Features, "rank:deezer")] = 0
	candidate, err := domain.NewVotes(live.Document.Features, weights)
	if err != nil {
		t.Fatal(err)
	}
	records, err := capture.ReadRecords(strings.NewReader(votesCapture(t, queries)))
	if err != nil {
		t.Fatal(err)
	}
	gate := func() learning.Gate {
		g, err := learning.GateVotesCandidate(records, live, candidate, weights, domain.RecordingIndex{}, "hash")
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	return gate(), gate()
}

func TestGateVotesCandidate_RefusesAFitWhoseDeezerWeightIsZeroBecauseNumberOneFallsBeyondTheNoise(t *testing.T) {
	g, _ := deezerZeroed(t, 10)

	if g.Adopt {
		t.Fatalf("adopted a candidate that ranks the tapped result first on no query: %+v", g)
	}
	i := slices.IndexFunc(g.Verdicts, func(v learning.Verdict) bool { return v.Name == "without spotify #1" })
	if i < 0 || g.Verdicts[i].Outcome != learning.Worse {
		t.Errorf("verdicts = %+v, want without spotify #1 worse", g.Verdicts)
	}
	var out bytes.Buffer
	g.Write(&out)
	for _, want := range []string{"not adopted", "worse", "without spotify #1"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the gate report lacks %q:\n%s", want, out.String())
		}
	}
}

func TestGateVotesCandidate_TheGateGivesTheSameReportOnEveryRunOfTheSameData(t *testing.T) {
	first, second := deezerZeroed(t, 10)

	var a, b bytes.Buffer
	first.Write(&a)
	second.Write(&b)

	if a.String() != b.String() {
		t.Errorf("two runs differ:\n%s\n%s", a.String(), b.String())
	}
}

func TestFitVotes_RefusesOptionsThatCannotCrossValidateAndAnEmptyCapture(t *testing.T) {
	req := request(t, 10)
	req.Options.Folds = 1
	if _, err := fitVotes(t, req, noLiveVotes(t)); !errors.Is(err, learning.ErrVotesOptions) {
		t.Errorf("one fold: err = %v, want ErrVotesOptions", err)
	}

	req = request(t, 10)
	req.Options.Drops = []float64{1}
	if _, err := fitVotes(t, req, noLiveVotes(t)); !errors.Is(err, learning.ErrVotesOptions) {
		t.Errorf("a drop probability of 1: err = %v, want ErrVotesOptions", err)
	}

	req = request(t, 10)
	if err := os.WriteFile(req.SearchPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := fitVotes(t, req, noLiveVotes(t)); err == nil {
		t.Error("an empty capture: err = nil, want an error")
	}
}
