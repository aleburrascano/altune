package votesfit

import (
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
)

const votesFileMode = 0o644

type Request struct {
	SearchPath     string
	OutPath        string
	RecordingsPath string
	Options        Options
}

type foldResult struct {
	choice choice
	replay Replay
}

type outcome struct {
	folds    []foldResult
	held     Replay
	final    choice
	finalRun Replay
	theta    []float64
	taps     int
}

func Run(req Request, report io.Writer) error {
	records, recordings, hash, err := load(req)
	if err != nil {
		return err
	}
	matcher, err := search.EmbeddedMatcher()
	if err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	out, err := fitAll(records, matcher, recordings, req.Options)
	if err != nil {
		return err
	}
	failures := append(req.Options.Floors.failures("held-out folds", out.held), req.Options.Floors.failures("final model", out.finalRun)...)
	writeReport(report, out, req.Options, failures)
	if len(failures) > 0 {
		return ErrGates
	}
	doc := document(out, req.Options, hash)
	encoded, err := search.EncodeVotes(doc)
	if err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	if _, _, err := search.ParseVotes(encoded); err != nil {
		return fmt.Errorf("search-fit-votes: the votes it would write do not parse: %w", err)
	}
	if err := os.WriteFile(req.OutPath, encoded, votesFileMode); err != nil {
		return fmt.Errorf("search-fit-votes: write the votes: %w", err)
	}
	_, _ = fmt.Fprintf(report, "\nwrote %s\n", req.OutPath)
	return nil
}

type trained struct {
	choice choice
	theta  []float64
	votes  search.Votes
}

func train(taps []tap, opt Options, selectFolds int) (trained, error) {
	names := search.VoteFeatureNames()
	c, err := choose(taps, opt, selectFolds, len(names))
	if err != nil {
		return trained{}, err
	}
	theta, err := fit(weigh(taps, c.Drop), len(names), c.Lambda)
	if err != nil {
		return trained{}, err
	}
	votes, err := search.NewVotes(names, theta)
	if err != nil {
		return trained{}, fmt.Errorf("search-fit-votes: %w", err)
	}
	return trained{choice: c, theta: theta, votes: votes}, nil
}

func fitAll(records []searchreplay.Record, matcher search.Matcher, recordings search.RecordingIndex, opt Options) (outcome, error) {
	if err := opt.validate(); err != nil {
		return outcome{}, err
	}
	taps := buildTaps(records, matcher)
	cv := foldGroups(taps, opt.Folds)
	out := outcome{taps: len(taps)}
	for held := range cv.k {
		trainTaps, _ := cv.split(taps, held)
		m, err := train(trainTaps, opt, opt.InnerFolds)
		if err != nil {
			return outcome{}, err
		}
		r := replayRecords(recordsIn(records, cv, held), matcher, m.votes, recordings)
		out.folds = append(out.folds, foldResult{choice: m.choice, replay: r})
		out.held = out.held.add(r)
	}
	m, err := train(taps, opt, opt.Folds)
	if err != nil {
		return outcome{}, err
	}
	out.final, out.theta = m.choice, m.theta
	out.finalRun = replayRecords(records, matcher, m.votes, recordings)
	return out, nil
}

func recordsIn(records []searchreplay.Record, cv folding, fold int) []searchreplay.Record {
	var out []searchreplay.Record
	for _, rec := range records {
		if cv.of[rec.QueryNorm] == fold {
			out = append(out, rec)
		}
	}
	return out
}

func load(req Request) ([]searchreplay.Record, search.RecordingIndex, string, error) {
	raw, err := os.ReadFile(req.SearchPath)
	if err != nil {
		return nil, nil, "", fmt.Errorf("search-fit-votes: read the search capture: %w", err)
	}
	records, err := searchreplay.ReadRecords(bytes.NewReader(raw))
	if err != nil {
		return nil, nil, "", fmt.Errorf("search-fit-votes: %w", err)
	}
	sum := sha256.New()
	_, _ = sum.Write(raw)
	recordings, err := loadRecordings(req.RecordingsPath, sum)
	if err != nil {
		return nil, nil, "", err
	}
	return records, recordings, hex.EncodeToString(sum.Sum(nil)), nil
}

func loadRecordings(path string, sum io.Writer) (search.RecordingIndex, error) {
	if path == "" {
		return search.RecordingIndex{}, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("search-fit-votes: read the recordings file: %w", err)
	}
	_, _ = sum.Write(raw)
	index, err := searchreplay.ReadRecordings(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("search-fit-votes: %w", err)
	}
	return index, nil
}

func document(o outcome, opt Options, hash string) search.VotesDocument {
	h := search.VotesHeldOut{
		Folds: opt.Folds, Lambda: o.final.Lambda, DropProbability: o.final.Drop,
		Taps: o.held.Taps, AtOne: o.held.AtOne, Found: o.held.Found, MRR: o.held.MRR,
		OracleDuplicates: o.held.OracleDuplicates, FalseMergeQueries: o.held.FalseMergeQueries,
	}
	for _, w := range o.held.Without {
		h.WithoutProvider = append(h.WithoutProvider, search.VotesRow{Name: strings.TrimPrefix(w.Name, "without "), AtOne: w.AtOne, Found: w.Found, MRR: w.MRR})
	}
	for _, f := range o.folds {
		h.FoldLambdas = append(h.FoldLambdas, f.choice.Lambda)
		h.FoldDrops = append(h.FoldDrops, f.choice.Drop)
	}
	return search.VotesDocument{Weights: o.theta, TrainingDataHash: hash, HeldOut: h}
}

func writeReport(out io.Writer, o outcome, opt Options, failures []string) {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintf(w, "taps\t%d\tfolds\t%d (grouped by query)\tinner folds\t%d\n", o.taps, opt.Folds, opt.InnerFolds)
	_, _ = fmt.Fprintln(w, "\nfold\ttaps\tlambda\tdrop probability\t#1\tfound\tMRR\toracle duplicates top 10\tfalse-merge queries")
	for i, f := range o.folds {
		writeRow(w, fmt.Sprint(i+1), f.choice, f.replay)
	}
	writeRow(w, "held-out total", choice{Lambda: o.final.Lambda, Drop: o.final.Drop}, o.held)
	writeRow(w, "final model (chosen on all taps, replayed on them)", o.final, o.finalRun)
	f := opt.Floors
	_, _ = fmt.Fprintf(w, "\nfloors\t\t\t\t#1 >= %d\t\tMRR >= %.3f\toracle duplicates <= %d\tfalse-merge queries <= %d\n", f.AtOne, f.MRR, f.OracleDuplicates, f.FalseMergeQueries)
	_, _ = fmt.Fprintln(w, "\nwithout a provider\theld-out #1\theld-out found\theld-out MRR\tfinal #1\tfinal found\tfinal MRR\tfloor #1\tfloor MRR")
	for i, row := range o.held.Without {
		name := strings.TrimPrefix(row.Name, "without ")
		fin := o.finalRun.Without[i]
		fl := f.Without[name]
		_, _ = fmt.Fprintf(w, "%s\t%d\t%d\t%.3f\t%d\t%d\t%.3f\t%d\t%.3f\n", name, row.AtOne, row.Found, row.MRR, fin.AtOne, fin.Found, fin.MRR, fl.AtOne, fl.MRR)
	}
	_, _ = fmt.Fprintln(w, "\nweight of each feature in the final model\tweight")
	for i, name := range search.VoteFeatureNames() {
		_, _ = fmt.Fprintf(w, "%s\t%.6f\n", name, o.theta[i])
	}
	for _, msg := range failures {
		_, _ = fmt.Fprintf(w, "\nGATE FAILED\t%s\n", msg)
	}
	_ = w.Flush()
}

func writeRow(w io.Writer, label string, c choice, r Replay) {
	_, _ = fmt.Fprintf(w, "%s\t%d\t%g\t%g\t%d\t%d\t%.3f\t%d\t%d\n", label, r.Taps, c.Lambda, c.Drop, r.AtOne, r.Found, r.MRR, r.OracleDuplicates, r.FalseMergeQueries)
}
