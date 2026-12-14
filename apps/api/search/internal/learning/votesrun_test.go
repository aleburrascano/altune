package learning_test

import (
	"altune/api/search"
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/learning"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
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
		right := votesResult(t, word+" right", "artist a", "deezer", fmt.Sprintf("d-right-%d", i))
		wrong := votesResult(t, word+" wrong", "artist b", "deezer", fmt.Sprintf("d-wrong-%d", i))
		spotifyRight := votesResult(t, word+" right", "artist a", "spotify", fmt.Sprintf("s-right-%d", i))
		spotifyWrong := votesResult(t, word+" wrong", "artist b", "spotify", fmt.Sprintf("s-wrong-%d", i))
		rec := capture.Record{
			Tap: capture.Tap{
				QueryNorm: word, Title: right.Title, Subtitle: right.Subtitle,
				Kind: "track", Signature: search.ResultSignature(right),
			},
			Providers: [][]search.SearchResult{{right, wrong}, {spotifyWrong, spotifyRight}},
		}
		if err := enc.Encode(rec); err != nil {
			t.Fatal(err)
		}
	}
	return out.String()
}

func fitVotes(t *testing.T, req learning.VotesRequest, report io.Writer) error {
	t.Helper()
	matcher, err := search.EmbeddedMatcher()
	if err != nil {
		t.Fatal(err)
	}
	if err := learning.FitVotes(req, matcher, report); err != nil {
		return fmt.Errorf("fit the votes: %w", err)
	}
	return nil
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
	opt.Floors = learning.VotesFloors{
		AtOne: queries, MRR: 1, OracleDuplicates: queries, FalseMergeQueries: queries,
		Without: map[string]learning.VotesWithoutFloor{"deezer": {AtOne: 0, MRR: 0}, "spotify": {AtOne: 0, MRR: 0}},
	}
	return learning.VotesRequest{SearchPath: in, OutPath: filepath.Join(dir, "votes.json"), Options: opt}
}

func TestRun_FitsWeightsThatPutTheTappedResultFirstAndWritesAFileTheServerParses(t *testing.T) {
	req := request(t, 10)
	var report bytes.Buffer

	if err := fitVotes(t, req, &report); err != nil {
		t.Fatalf("Run: %v\n%s", err, report.String())
	}

	raw, err := os.ReadFile(req.OutPath)
	if err != nil {
		t.Fatal(err)
	}
	doc, votes, err := votesmodel.Parse(raw)
	if err != nil || !votes.Ready() {
		t.Fatalf("ParseVotes = %v, ready %v", err, votes.Ready())
	}
	deezer := doc.Weights[slices.Index(doc.Features, "rank:deezer")]
	spotify := doc.Weights[slices.Index(doc.Features, "rank:spotify")]
	if deezer <= spotify {
		t.Errorf("deezer weight %v, spotify weight %v, want the provider that listed the tapped result first to weigh more", deezer, spotify)
	}
	if doc.HeldOut.AtOne != 10 || doc.HeldOut.Taps != 10 || len(doc.TrainingDataHash) != 64 {
		t.Errorf("held-out = %+v, hash %q", doc.HeldOut, doc.TrainingDataHash)
	}
	if bytes.Contains(raw, []byte("word")) || bytes.Contains(raw, []byte("artist")) {
		t.Errorf("the votes file holds query or title text:\n%s", raw)
	}
}

func TestRun_WritesNothingWhenAGateFails(t *testing.T) {
	tests := map[string]func(*learning.VotesFloors){
		"#1 floor above what is reachable": func(f *learning.VotesFloors) { f.AtOne = 11 },
		"a without row below its floor":    func(f *learning.VotesFloors) { f.Without["spotify"] = learning.VotesWithoutFloor{AtOne: 11} },
		"no floor for a provider's row":    func(f *learning.VotesFloors) { delete(f.Without, "spotify") },
	}
	for name, tighten := range tests {
		t.Run(name, func(t *testing.T) {
			req := request(t, 10)
			tighten(&req.Options.Floors)
			var report bytes.Buffer

			err := fitVotes(t, req, &report)

			if !errors.Is(err, learning.ErrVotesGates) {
				t.Fatalf("Run err = %v, want ErrGates\n%s", err, report.String())
			}
			if _, statErr := os.Stat(req.OutPath); !errors.Is(statErr, os.ErrNotExist) {
				t.Errorf("a votes file exists after a failed gate: %v", statErr)
			}
			if !bytes.Contains(report.Bytes(), []byte("GATE FAILED")) {
				t.Errorf("the report does not name the failed gate:\n%s", report.String())
			}
		})
	}
}

func TestRun_RefusesOptionsThatCannotCrossValidateAndAnEmptyCapture(t *testing.T) {
	req := request(t, 10)
	req.Options.Folds = 1
	if err := fitVotes(t, req, &bytes.Buffer{}); !errors.Is(err, learning.ErrVotesOptions) {
		t.Errorf("one fold: err = %v, want ErrOptions", err)
	}

	req = request(t, 10)
	req.Options.Drops = []float64{1}
	if err := fitVotes(t, req, &bytes.Buffer{}); !errors.Is(err, learning.ErrVotesOptions) {
		t.Errorf("a drop probability of 1: err = %v, want ErrOptions", err)
	}

	req = request(t, 10)
	if err := os.WriteFile(req.SearchPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := fitVotes(t, req, &bytes.Buffer{}); err == nil {
		t.Error("an empty capture: err = nil, want an error")
	}
}
