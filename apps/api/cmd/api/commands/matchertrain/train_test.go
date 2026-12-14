package matchertrain_test

import (
	"altune/api/cmd/api/commands/discographyreplay"
	"altune/api/cmd/api/commands/matchertrain"
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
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

func syntheticSearch(t *testing.T) []searchreplay.Record {
	t.Helper()
	var records []searchreplay.Record
	for q := range queries {
		var deezer, apple []search.SearchResult
		for k := range 4 {
			code := isrc(q*10 + k)
			title := fmt.Sprintf("love song %c%c", 'a'+rune(q), 'a'+rune(k))
			deezer = append(deezer, result(t, search.ResultKindTrack, title, "deezer", fmt.Sprintf("d%d-%d", q, k), code))
			apple = append(apple, result(t, search.ResultKindTrack, title+" (Remastered)", "applemusic", fmt.Sprintf("a%d-%d", q, k), code))
		}
		records = append(records, searchreplay.Record{
			Tap:       searchreplay.Tap{QueryNorm: fmt.Sprintf("love song %d", q), Signature: "sig", Title: "love song"},
			Providers: [][]search.SearchResult{deezer, apple},
		})
	}
	return records
}

func syntheticSearchKnownToMusicBrainz(t *testing.T) []searchreplay.Record {
	t.Helper()
	records := syntheticSearch(t)
	for i, rec := range records {
		rec.Facts = map[string]searchreplay.Fact{}
		for k, item := range rec.Providers[0] {
			rec.Facts[fmt.Sprintf("musicbrainz:rec-%d-%d", i, k)] = searchreplay.Fact{ISRC: item.ISRC}
		}
		records[i] = rec
	}
	return records
}

func syntheticPages(t *testing.T) []discographyreplay.Page {
	t.Helper()
	var pages []discographyreplay.Page
	for p := range queries {
		upc := fmt.Sprintf("0060255761%04d", p)
		pages = append(pages, discographyreplay.Page{
			Seed: fmt.Sprintf("deezer:%d", p),
			Listings: []discographyreplay.Listing{
				{Provider: "deezer", Releases: []search.SearchResult{result(t, search.ResultKindAlbum, "Night Songs", "deezer", fmt.Sprintf("d%d", p), upc)}},
				{Provider: "applemusic", Releases: []search.SearchResult{result(t, search.ResultKindAlbum, "Night Songs (Deluxe)", "applemusic", fmt.Sprintf("a%d", p), upc)}},
			},
		})
	}
	return pages
}

func options() matchertrain.Options {
	opt := matchertrain.DefaultOptions()
	opt.Folds = 3
	opt.Quantiles = []float64{0.1, 0.5, 0.9}
	opt.Lambdas = []float64{1e-4, 1e-2}
	return opt
}

func TestTrain_LearnsFromPairsThatMusicBrainzFactsConfirmDifferent(t *testing.T) {
	in := matchertrain.Inputs{Records: syntheticSearchKnownToMusicBrainz(t), Pages: syntheticPages(t), Hash: "h"}

	out, err := matchertrain.Train(in, options())
	if err != nil {
		t.Fatalf("Train: %v", err)
	}
	st := out.Stats["search"]
	if st.Positives == 0 || st.ConfirmedNegatives == 0 {
		t.Fatalf("search stats = %+v, want positives and confirmed negatives from the facts", st)
	}
	if out.Document.TrainingDataHash != "h" || len(out.Document.Weights) != len(search.PairFeatureNames()) {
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
	in := matchertrain.Inputs{Records: syntheticSearch(t), Pages: syntheticPages(t)}

	_, err := matchertrain.Train(in, options())

	if !errors.Is(err, matchertrain.ErrNoNegatives) {
		t.Fatalf("Train err = %v, want ErrNoNegatives", err)
	}
}

func TestTrain_UnconfirmedNegativesTrainOnlyWhenAskedFor(t *testing.T) {
	in := matchertrain.Inputs{Records: syntheticSearch(t), Pages: syntheticPages(t)}
	opt := options()
	opt.UnconfirmedNegatives = true

	out, err := matchertrain.Train(in, opt)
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

	out, err := matchertrain.Train(matchertrain.Inputs{Records: records, Pages: syntheticPages(t)}, options())
	if err != nil {
		t.Fatalf("Train: %v", err)
	}
	if got := out.Stats["search"].PositivesWithoutWord; got != 1 {
		t.Errorf("positives without a shared word = %d, want 1", got)
	}
}

func recordingsOfSyntheticSearch(t *testing.T) (search.RecordingIndex, []searchreplay.Record) {
	t.Helper()
	records := syntheticSearch(t)
	recordings := search.RecordingIndex{}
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
	in := matchertrain.Inputs{Records: records, Pages: syntheticPages(t), Recordings: recordings}

	out, err := matchertrain.Train(in, options())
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

func TestTrain_AFloorNoCutoffMeetsRefusesToProduceAModel(t *testing.T) {
	in := matchertrain.Inputs{Records: syntheticSearchKnownToMusicBrainz(t), Pages: syntheticPages(t)}
	opt := options()
	opt.Floors = matchertrain.Floors{AtOne: 1_000_000}

	out, err := matchertrain.Train(in, opt)

	if !errors.Is(err, matchertrain.ErrNoCutoff) {
		t.Fatalf("Train err = %v, want ErrNoCutoff", err)
	}
	if len(out.Table) == 0 {
		t.Error("the refusal carries no per-cutoff table to read")
	}
}

func TestTrain_TheSameCapturesGiveTheSameModel(t *testing.T) {
	in := matchertrain.Inputs{Records: syntheticSearchKnownToMusicBrainz(t), Pages: syntheticPages(t)}

	first, err := matchertrain.Train(in, options())
	if err != nil {
		t.Fatal(err)
	}
	second, err := matchertrain.Train(in, options())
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

	if _, err := matchertrain.Train(matchertrain.Inputs{}, opt); !errors.Is(err, matchertrain.ErrOptions) {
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

func TestRun_WritesAModelTheCodeParsesAndWritesNothingWhenNoCutoffPasses(t *testing.T) {
	dir := t.TempDir()
	searchPath, discoPath, outPath := filepath.Join(dir, "s.jsonl"), filepath.Join(dir, "d.jsonl"), filepath.Join(dir, "model.json")
	writeLines(t, searchPath, syntheticSearchKnownToMusicBrainz(t))
	writeLines(t, discoPath, syntheticPages(t))
	req := matchertrain.Request{SearchPath: searchPath, DiscographyPath: discoPath, OutPath: outPath, Options: options()}

	var report fakeWriter
	if err := matchertrain.Run(req, &report); err != nil {
		t.Fatalf("Run: %v", err)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("no model written: %v", err)
	}
	if _, _, err := search.ParseMatcher(raw); err != nil {
		t.Errorf("the written model does not parse: %v", err)
	}
	if report.len() == 0 {
		t.Error("the run printed no report")
	}

	failing := req
	failing.OutPath = filepath.Join(dir, "none.json")
	failing.Options.Floors = matchertrain.Floors{AtOne: 1_000_000}
	if err := matchertrain.Run(failing, &report); !errors.Is(err, matchertrain.ErrNoCutoff) {
		t.Fatalf("Run err = %v, want ErrNoCutoff", err)
	}
	if _, err := os.Stat(failing.OutPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a model was written although no cutoff passed: %v", err)
	}
}

func TestRun_ARecordingsFileThatCannotBeReadStopsTheRunBeforeAnyModelIsWritten(t *testing.T) {
	dir := t.TempDir()
	searchPath, discoPath, outPath := filepath.Join(dir, "s.jsonl"), filepath.Join(dir, "d.jsonl"), filepath.Join(dir, "model.json")
	writeLines(t, searchPath, syntheticSearchKnownToMusicBrainz(t))
	writeLines(t, discoPath, syntheticPages(t))
	req := matchertrain.Request{SearchPath: searchPath, DiscographyPath: discoPath, OutPath: outPath, RecordingsPath: filepath.Join(dir, "missing.jsonl"), Options: options()}

	if err := matchertrain.Run(req, &fakeWriter{}); err == nil {
		t.Fatal("Run succeeded with a recordings file that does not exist")
	}
	if _, err := os.Stat(outPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a model was written: %v", err)
	}
}

type fakeWriter struct{ n int }

func (w *fakeWriter) Write(p []byte) (int, error) { w.n += len(p); return len(p), nil }

func (w *fakeWriter) len() int { return w.n }
