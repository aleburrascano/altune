package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/domain"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
	"time"
)

const votesFileMode = 0o644

type VotesRequest struct {
	SearchPath     string
	OutPath        string
	RecordingsPath string
	Options        VotesOptions
}

type VotesLive struct {
	Document votesmodel.Document
	Votes    domain.Votes
	Matcher  domain.Matcher
	Served   Served
}

type foldResult struct {
	choice choice
	replay VotesReplay
}

type outcome struct {
	folds     []foldResult
	held      VotesReplay
	final     choice
	finalRun  VotesReplay
	theta     []float64
	taps      int
	names     []string
	ordered   []capture.Record
	candidate []queryOutcome
	through   time.Time
}

func FitVotes(req VotesRequest, live VotesLive, report, gateReport io.Writer) error {
	records, recordings, hash, err := loadVotesInputs(req)
	if err != nil {
		return err
	}
	out, err := fitAll(records, nil, live.Matcher, recordings, req.Options)
	if err != nil {
		return err
	}
	gate, err := gateVotes(out, live, recordings, hash)
	if err != nil {
		return err
	}
	writeVotesReport(report, out, req.Options)
	gate.Write(gateReport)
	if !gate.Adopt {
		return nil
	}
	return writeVotes(req.OutPath, votesDocument(out, req.Options, hash), report)
}

func gateVotes(o outcome, live VotesLive, recordings domain.RecordingIndex, hash string) (Gate, error) {
	if slices.Equal(o.theta, live.Document.Weights) {
		return NoChange(), nil
	}
	liveOuts := queryOutcomes(o.ordered, servedRanker(live.Matcher, live.Votes), o.names, recordings)
	measures := append(searchMeasures(liveOuts, o.candidate), withoutMeasures(liveOuts, o.candidate, o.names)...)
	return Decide(measures, hash, live.Document.HeldOut.Taps, o.taps)
}

func writeVotes(path string, doc votesmodel.Document, report io.Writer) error {
	encoded, err := votesmodel.Encode(doc)
	if err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	if _, _, err := votesmodel.Parse(encoded); err != nil {
		return fmt.Errorf("search-fit-votes: the votes it would write do not parse: %w", err)
	}
	if err := os.WriteFile(path, encoded, votesFileMode); err != nil {
		return fmt.Errorf("search-fit-votes: write the votes: %w", err)
	}
	_, _ = fmt.Fprintf(report, "\nwrote %s\n", path)
	return nil
}

type trained struct {
	choice choice
	theta  []float64
	votes  domain.Votes
}

func trainVotes(taps []tap, opt VotesOptions, selectFolds int) (trained, error) {
	names := domain.VoteFeatureNames()
	c, err := choose(taps, opt, selectFolds, len(names))
	if err != nil {
		return trained{}, err
	}
	theta, err := fitVotes(weigh(taps, c.Drop, c.Refusal), len(names), c.Lambda)
	if err != nil {
		return trained{}, err
	}
	votes, err := domain.NewVotes(names, theta)
	if err != nil {
		return trained{}, fmt.Errorf("search-fit-votes: %w", err)
	}
	return trained{choice: c, theta: theta, votes: votes}, nil
}

func fitAll(records, refusals []capture.Record, matcher domain.Matcher, recordings domain.RecordingIndex, opt VotesOptions) (outcome, error) {
	if err := opt.validate(); err != nil {
		return outcome{}, err
	}
	taps := append(buildTaps(records, matcher), buildRefusals(refusals, matcher)...)
	cv := foldTaps(taps, opt.Folds)
	out := outcome{taps: len(records), names: providerNames(records), through: newestTap(records)}
	for held := range cv.k {
		trainTaps, _ := splitTaps(cv, taps, held)
		m, err := trainVotes(trainTaps, opt, opt.InnerFolds)
		if err != nil {
			return outcome{}, err
		}
		heldRecords := recordsIn(records, cv, held)
		outs := queryOutcomes(heldRecords, servedRanker(matcher, m.votes), out.names, recordings)
		out.folds = append(out.folds, foldResult{choice: m.choice, replay: summarizeVotes(outs, out.names)})
		out.ordered = append(out.ordered, heldRecords...)
		out.candidate = append(out.candidate, outs...)
	}
	out.held = summarizeVotes(out.candidate, out.names)
	m, err := trainVotes(taps, opt, opt.Folds)
	if err != nil {
		return outcome{}, err
	}
	out.final, out.theta = m.choice, m.theta
	out.finalRun = replayRecords(records, matcher, m.votes, recordings, out.names)
	return out, nil
}

func recordsIn(records []capture.Record, cv folding, fold int) []capture.Record {
	var out []capture.Record
	for _, rec := range records {
		if cv.of[rec.QueryNorm] == fold {
			out = append(out, rec)
		}
	}
	return out
}

func loadVotesInputs(req VotesRequest) ([]capture.Record, domain.RecordingIndex, string, error) {
	raw, err := os.ReadFile(req.SearchPath)
	if err != nil {
		return nil, nil, "", fmt.Errorf("search-fit-votes: read the search capture: %w", err)
	}
	records, err := capture.ReadRecords(bytes.NewReader(raw))
	if err != nil {
		return nil, nil, "", fmt.Errorf("search-fit-votes: %w", err)
	}
	sum := sha256.New()
	_, _ = sum.Write(raw)
	recordings, err := loadVotesRecordings(req.RecordingsPath, sum)
	if err != nil {
		return nil, nil, "", err
	}
	return records, recordings, hex.EncodeToString(sum.Sum(nil)), nil
}

func loadVotesRecordings(path string, sum io.Writer) (domain.RecordingIndex, error) {
	if path == "" {
		return domain.RecordingIndex{}, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("search-fit-votes: read the recordings file: %w", err)
	}
	_, _ = sum.Write(raw)
	index, err := capture.ReadRecordings(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("search-fit-votes: %w", err)
	}
	return index, nil
}

func votesDocument(o outcome, opt VotesOptions, hash string) votesmodel.Document {
	h := votesmodel.HeldOut{
		Source: votesmodel.CrossValidated,
		Folds:  opt.Folds, Lambda: o.final.Lambda, DropProbability: o.final.Drop, RefusalWeight: o.final.Refusal,
		Taps: o.held.Taps, AtOne: o.held.AtOne, Found: o.held.Found, MRR: o.held.MRR,
		OracleDuplicates: o.held.OracleDuplicates, FalseMergeQueries: o.held.FalseMergeQueries,
	}
	for _, w := range o.held.Without {
		h.WithoutProvider = append(h.WithoutProvider, votesmodel.Row{Name: strings.TrimPrefix(w.Name, "without "), AtOne: w.AtOne, Found: w.Found, MRR: w.MRR})
	}
	for _, f := range o.folds {
		h.FoldLambdas = append(h.FoldLambdas, f.choice.Lambda)
		h.FoldDrops = append(h.FoldDrops, f.choice.Drop)
	}
	return votesmodel.Document{
		Weights: o.theta, TrainingDataHash: hash, TrainedThrough: o.through, HeldOut: h,
		Gate: votesmodel.Gate{BootstrapDraws: BootstrapDraws, IntervalLevel: IntervalLevel},
	}
}

func writeVotesReport(out io.Writer, o outcome, opt VotesOptions) {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintf(w, "taps\t%d\tfolds\t%d (grouped by query)\tinner folds\t%d\n", o.taps, opt.Folds, opt.InnerFolds)
	_, _ = fmt.Fprintln(w, "\nfold\ttaps\tlambda\tdrop probability\t#1\tfound\tMRR\toracle duplicates top 10\tfalse-merge queries")
	for i, f := range o.folds {
		writeRow(w, fmt.Sprint(i+1), f.choice, f.replay)
	}
	writeRow(w, "held-out total", choice{Lambda: o.final.Lambda, Drop: o.final.Drop}, o.held)
	writeRow(w, "final model (chosen on all taps, replayed on them)", o.final, o.finalRun)
	_, _ = fmt.Fprintln(w, "\nwithout a provider\theld-out #1\theld-out found\theld-out MRR\tfinal #1\tfinal found\tfinal MRR")
	for i, row := range o.held.Without {
		name := strings.TrimPrefix(row.Name, "without ")
		fin := o.finalRun.Without[i]
		_, _ = fmt.Fprintf(w, "%s\t%d\t%d\t%.3f\t%d\t%d\t%.3f\n", name, row.AtOne, row.Found, row.MRR, fin.AtOne, fin.Found, fin.MRR)
	}
	_, _ = fmt.Fprintln(w, "\nweight of each feature in the final model\tweight")
	for i, name := range domain.VoteFeatureNames() {
		_, _ = fmt.Fprintf(w, "%s\t%.6f\n", name, o.theta[i])
	}
	_ = w.Flush()
}

func writeRow(w io.Writer, label string, c choice, r VotesReplay) {
	_, _ = fmt.Fprintf(w, "%s\t%d\t%g\t%g\t%d\t%d\t%.3f\t%d\t%d\n", label, r.Taps, c.Lambda, c.Drop, r.AtOne, r.Found, r.MRR, r.OracleDuplicates, r.FalseMergeQueries)
}
