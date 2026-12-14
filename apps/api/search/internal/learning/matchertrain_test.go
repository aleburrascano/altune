package learning_test

import (
	"altune/api/search"
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const queries = 12

func isrc(n int) string { return fmt.Sprintf("USRC1%07d", n) }

func result(t *testing.T, kind search.ResultKind, title, provider, id, isrcOrUPC string) search.SearchResult {
	t.Helper()
	idField := "UPC"
	if kind == search.ResultKindTrack {
		idField = "ISRC"
	}
	fields := map[string]any{
		"Kind": kind, "Title": title, "Subtitle": "Some Artist", idField: isrcOrUPC,
		"Sources": []map[string]string{{"Provider": provider, "ExternalID": id}},
	}
	raw, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	var r search.SearchResult
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func syntheticSearch(t *testing.T) []capture.Record {
	t.Helper()
	var records []capture.Record
	for q := range queries {
		var deezer, apple []search.SearchResult
		for k := range 4 {
			code := isrc(q*10 + k)
			title := fmt.Sprintf("love song %c%c", 'a'+rune(q), 'a'+rune(k))
			deezer = append(deezer, result(t, search.ResultKindTrack, title, "deezer", fmt.Sprintf("d%d-%d", q, k), code))
			apple = append(apple, result(t, search.ResultKindTrack, title+" (Remastered)", "applemusic", fmt.Sprintf("a%d-%d", q, k), code))
		}
		records = append(records, capture.Record{
			Tap:       capture.Tap{QueryNorm: fmt.Sprintf("love song %d", q), Signature: "sig", Title: "love song"},
			Providers: [][]search.SearchResult{deezer, apple},
		})
	}
	return records
}

func syntheticSearchKnownToMusicBrainz(t *testing.T) []capture.Record {
	t.Helper()
	records := syntheticSearch(t)
	for i, rec := range records {
		rec.Facts = map[string]capture.Fact{}
		for k, item := range rec.Providers[0] {
			rec.Facts[fmt.Sprintf("musicbrainz:rec-%d-%d", i, k)] = capture.Fact{ISRC: item.ISRC}
		}
		records[i] = rec
	}
	return records
}

func syntheticPages(t *testing.T) []capture.Page {
	t.Helper()
	var pages []capture.Page
	for p := range queries {
		upc := fmt.Sprintf("0060255761%04d", p)
		pages = append(pages, capture.Page{
			Seed: fmt.Sprintf("deezer:%d", p),
			Listings: []capture.Listing{
				{Provider: "deezer", Releases: []search.SearchResult{result(t, search.ResultKindAlbum, "Night Songs", "deezer", fmt.Sprintf("d%d", p), upc)}},
				{Provider: "applemusic", Releases: []search.SearchResult{result(t, search.ResultKindAlbum, "Night Songs (Deluxe)", "applemusic", fmt.Sprintf("a%d", p), upc)}},
			},
		})
	}
	return pages
}

func options() learning.MatcherOptions {
	opt := learning.DefaultMatcherOptions()
	opt.Folds = 3
	opt.Quantiles = []float64{0.1, 0.5, 0.9}
	opt.Lambdas = []float64{1e-4, 1e-2}
	opt.Votes, _ = search.EmbeddedVotes()
	return opt
}

func TestTrain_LearnsFromPairsThatMusicBrainzFactsConfirmDifferent(t *testing.T) {
	in := learning.MatcherInputs{Records: syntheticSearchKnownToMusicBrainz(t), Pages: syntheticPages(t), Hash: "h"}

	out, err := learning.FitMatcher(in, options())
	if err != nil {
		t.Fatalf("Train: %v", err)
	}
	st := out.Stats["search"]
	if st.Positives == 0 || st.ConfirmedNegatives == 0 {
		t.Fatalf("search stats = %+v, want positives and confirmed negatives from the facts", st)
	}
	if out.Document.TrainingDataHash != "h" || len(out.Document.Weights) != len(domain.PairFeatureNames()) {
		t.Errorf("document = %+v", out.Document)
	}
	if out.Held.AUC < 0.5 {
		t.Errorf("held-out AUC = %v, want the model to rank same pairs above different ones", out.Held.AUC)
	}
	if len(out.Table) == 0 || out.Chosen < 0 || !out.Table[out.Chosen].Passes {
		t.Errorf("table = %+v, chosen = %d", out.Table, out.Chosen)
	}
}

func TestTrain_LeavesOutPairsWithDifferentIDsThatMusicBrainzDoesNotKnow(t *testing.T) {
	in := learning.MatcherInputs{Records: syntheticSearch(t), Pages: syntheticPages(t)}

	_, err := learning.FitMatcher(in, options())

	if !errors.Is(err, learning.ErrNoNegatives) {
		t.Fatalf("Train err = %v, want ErrNoNegatives", err)
	}
}

func TestTrain_UnconfirmedNegativesTrainOnlyWhenAskedFor(t *testing.T) {
	in := learning.MatcherInputs{Records: syntheticSearch(t), Pages: syntheticPages(t)}
	opt := options()
	opt.UnconfirmedNegatives = true

	out, err := learning.FitMatcher(in, opt)
	if err != nil {
		t.Fatalf("Train: %v", err)
	}
	if out.Stats["search"].ConfirmedNegatives != 0 || out.Stats["search"].UnconfirmedNegatives == 0 || out.Samples <= out.Positive {
		t.Errorf("stats = %+v, samples = %d, positives = %d", out.Stats["search"], out.Samples, out.Positive)
	}
}

func TestTrain_CountsThePositivesTheTitleTokenStepWouldMiss(t *testing.T) {
	records := syntheticSearchKnownToMusicBrainz(t)
	records[0].Providers[1][0] = result(t, search.ResultKindTrack, "completely other words", "applemusic", "x", isrc(0))

	out, err := learning.FitMatcher(learning.MatcherInputs{Records: records, Pages: syntheticPages(t)}, options())
	if err != nil {
		t.Fatalf("Train: %v", err)
	}
	if got := out.Stats["search"].PositivesWithoutWord; got != 1 {
		t.Errorf("positives without a shared word = %d, want 1", got)
	}
}

func recordingsOfSyntheticSearch(t *testing.T) (domain.RecordingIndex, []capture.Record) {
	t.Helper()
	records := syntheticSearch(t)
	recordings := domain.RecordingIndex{}
	for q, rec := range records {
		for k, item := range rec.Providers[1] {
			other := isrc(5000 + q*10 + k)
			rec.Providers[1][k] = result(t, search.ResultKindTrack, item.Title, "applemusic", fmt.Sprintf("a%d-%d", q, k), other)
			recordings.Add(rec.Providers[0][k].ISRC, fmt.Sprintf("rec-%d-%d", q, k))
			recordings.Add(other, fmt.Sprintf("rec-%d-%d", q, k))
		}
	}
	return recordings, records
}

func TestTrain_ARecordingsFileGivesPositivesAcrossDifferentISRCsAndConfirmedNegatives(t *testing.T) {
	recordings, records := recordingsOfSyntheticSearch(t)
	in := learning.MatcherInputs{Records: records, Pages: syntheticPages(t), Recordings: recordings}

	out, err := learning.FitMatcher(in, options())
	if err != nil {
		t.Fatalf("Train: %v", err)
	}

	st := out.Stats["search"]
	if st.RecordingPositives == 0 || st.RecordingPositives != st.Positives || st.ConfirmedNegatives == 0 {
		t.Fatalf("search stats = %+v, want every positive a different-ISRC pair on one recording, and confirmed negatives", st)
	}
	chosen := out.Table[out.Chosen].Replay.Cost()
	for _, row := range out.Table {
		if row.Passes && row.Replay.Cost() < chosen {
			t.Errorf("cutoff %v costs %d, less than the chosen %d", row.Cutoff, row.Replay.Cost(), chosen)
		}
	}
}

func TestGateMatcherCandidate_RefusesAMatcherThatFoldsEveryPairBecauseFalseMergesRiseBeyondTheNoise(t *testing.T) {
	in, doc, model := trainedModel(t)
	opt := options()
	opt.Live = learning.MatcherLive{Document: doc, Matcher: model}

	g, err := learning.GateMatcherCandidate(in, opt, foldEverything(t))
	if err != nil {
		t.Fatal(err)
	}

	i := slices.IndexFunc(g.Verdicts, func(v learning.Verdict) bool { return v.Name == "false-merge queries" })
	if g.Adopt || i < 0 || g.Verdicts[i].Outcome != learning.Worse {
		t.Errorf("gate = %+v, want a refusal with false-merge queries worse", g)
	}
}

func TestTrain_RefitOnTheDataTheLiveModelWasFitOnIsNoChange(t *testing.T) {
	in, doc, model := trainedModel(t)
	opt := options()
	opt.Live = learning.MatcherLive{Document: doc, Matcher: model}

	out, err := learning.FitMatcher(in, opt)
	if err != nil {
		t.Fatalf("Train: %v", err)
	}

	if !out.Gate.NoChange || out.Gate.Adopt {
		t.Errorf("gate = %+v, want no change and no adoption", out.Gate)
	}
}

func TestTrain_AChosenCutoffIsOneThatIsNotWorseThanTheLiveModelWhenAnyIs(t *testing.T) {
	in, doc, model := trainedModel(t)
	opt := options()
	opt.Live = learning.MatcherLive{Document: doc, Matcher: model}
	opt.Lambdas = []float64{1e-2}

	out, err := learning.FitMatcher(in, opt)
	if err != nil {
		t.Fatalf("Train: %v", err)
	}

	anyPasses := slices.ContainsFunc(out.Table, func(r learning.CutoffRow) bool { return r.Passes })
	if anyPasses && !out.Table[out.Chosen].Passes {
		t.Errorf("chose cutoff %v that is worse than live although another passes: %+v", out.Table[out.Chosen].Cutoff, out.Table)
	}
}

func TestTrain_TheSameCapturesGiveTheSameModel(t *testing.T) {
	in := learning.MatcherInputs{Records: syntheticSearchKnownToMusicBrainz(t), Pages: syntheticPages(t)}

	first, err := learning.FitMatcher(in, options())
	if err != nil {
		t.Fatal(err)
	}
	second, err := learning.FitMatcher(in, options())
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(first.Document, second.Document) {
		t.Errorf("two runs differ:\n%+v\n%+v", first.Document, second.Document)
	}
}

func TestTrain_RefusesOptionsThatCannotCrossValidate(t *testing.T) {
	opt := options()
	opt.Folds = 1

	if _, err := learning.FitMatcher(learning.MatcherInputs{}, opt); !errors.Is(err, learning.ErrMatcherOptions) {
		t.Fatalf("Train err = %v, want ErrOptions", err)
	}
}

func writeLines[T any](t *testing.T, path string, rows []T) {
	t.Helper()
	var out []byte
	for _, r := range rows {
		line, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		out = append(append(out, line...), '\n')
	}
	if err := os.WriteFile(path, out, 0o600); err != nil {
		t.Fatal(err)
	}
}

func capturesOnDisk(t *testing.T) (dir, searchPath, discoPath string) {
	t.Helper()
	dir = t.TempDir()
	searchPath, discoPath = filepath.Join(dir, "s.jsonl"), filepath.Join(dir, "d.jsonl")
	writeLines(t, searchPath, syntheticSearchKnownToMusicBrainz(t))
	writeLines(t, discoPath, syntheticPages(t))
	return dir, searchPath, discoPath
}

func TestTrainMatcher_WritesAModelTheCodeParsesWhenTheGateAdoptsIt(t *testing.T) {
	dir, searchPath, discoPath := capturesOnDisk(t)
	req := learning.MatcherRequest{SearchPath: searchPath, DiscographyPath: discoPath, OutPath: filepath.Join(dir, "model.json"), Options: options()}

	var report, gate bytes.Buffer
	if err := learning.TrainMatcher(req, &report, &gate); err != nil {
		t.Fatalf("TrainMatcher: %v", err)
	}

	raw, err := os.ReadFile(req.OutPath)
	if err != nil {
		t.Fatalf("no model written: %v", err)
	}
	doc, _, err := matchermodel.Parse(raw)
	if err != nil {
		t.Fatalf("the written model does not parse: %v", err)
	}
	if doc.HeldOut.PairSource != matchermodel.CrossValidated || doc.HeldOut.ReplaySource != matchermodel.CrossValidated || doc.Gate.BootstrapDraws != learning.BootstrapDraws {
		t.Errorf("the model does not label its metrics and record its gate: %+v", doc)
	}
	if report.Len() == 0 || !strings.Contains(gate.String(), "adopted") {
		t.Errorf("report %d bytes, gate report %q", report.Len(), gate.String())
	}
}

func TestTrainMatcher_WritesNothingWhenTheCandidateIsTheLiveModel(t *testing.T) {
	dir, searchPath, discoPath := capturesOnDisk(t)
	in, doc, model := trainedModel(t)
	doc.TrainingDataHash = in.Hash
	opt := options()
	opt.Live = learning.MatcherLive{Document: doc, Matcher: model}
	req := learning.MatcherRequest{SearchPath: searchPath, DiscographyPath: discoPath, OutPath: filepath.Join(dir, "none.json"), Options: opt}

	var report, gate bytes.Buffer
	if err := learning.TrainMatcher(req, &report, &gate); err != nil {
		t.Fatalf("TrainMatcher: %v", err)
	}

	if _, err := os.Stat(req.OutPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a model was written although the gate refused it: %v", err)
	}
	if !strings.Contains(gate.String(), "no change") {
		t.Errorf("the gate report does not say so:\n%s", gate.String())
	}
}

func TestRun_ARecordingsFileThatCannotBeReadStopsTheRunBeforeAnyModelIsWritten(t *testing.T) {
	dir := t.TempDir()
	searchPath, discoPath, outPath := filepath.Join(dir, "s.jsonl"), filepath.Join(dir, "d.jsonl"), filepath.Join(dir, "model.json")
	writeLines(t, searchPath, syntheticSearchKnownToMusicBrainz(t))
	writeLines(t, discoPath, syntheticPages(t))
	req := learning.MatcherRequest{SearchPath: searchPath, DiscographyPath: discoPath, OutPath: outPath, RecordingsPath: filepath.Join(dir, "missing.jsonl"), Options: options()}

	if err := learning.TrainMatcher(req, io.Discard, io.Discard); err == nil {
		t.Fatal("Run succeeded with a recordings file that does not exist")
	}
	if _, err := os.Stat(outPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a model was written: %v", err)
	}
}
