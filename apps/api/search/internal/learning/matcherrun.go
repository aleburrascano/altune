package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/domain"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"sort"
	"text/tabwriter"
)

const modelFileMode = 0o644

type MatcherRequest struct {
	SearchPath      string
	DiscographyPath string
	OutPath         string
	RecordingsPath  string
	Remeasure       bool
	Options         MatcherOptions
}

func TrainMatcher(req MatcherRequest, report io.Writer) error {
	in, err := loadMatcherInputs(req)
	if err != nil {
		return err
	}
	outcome, err := FitMatcher(in, req.Options)
	writeMatcherReport(report, outcome, req.Options)
	if err != nil {
		return err
	}
	return writeModel(req.OutPath, outcome.Document, report)
}

func writeModel(path string, doc matchermodel.Document, report io.Writer) error {
	encoded, err := matchermodel.Encode(doc)
	if err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	if _, _, err := matchermodel.Parse(encoded); err != nil {
		return fmt.Errorf("search-train-matcher: the model it would write does not parse: %w", err)
	}
	if err := os.WriteFile(path, encoded, modelFileMode); err != nil {
		return fmt.Errorf("search-train-matcher: write the model: %w", err)
	}
	_, _ = fmt.Fprintf(report, "\nwrote %s\n", path)
	return nil
}

func loadMatcherInputs(req MatcherRequest) (MatcherInputs, error) {
	searchRaw, err := os.ReadFile(req.SearchPath)
	if err != nil {
		return MatcherInputs{}, fmt.Errorf("search-train-matcher: read the search capture: %w", err)
	}
	discoRaw, err := os.ReadFile(req.DiscographyPath)
	if err != nil {
		return MatcherInputs{}, fmt.Errorf("search-train-matcher: read the discography capture: %w", err)
	}
	records, err := capture.ReadRecords(bytes.NewReader(searchRaw))
	if err != nil {
		return MatcherInputs{}, fmt.Errorf("search-train-matcher: %w", err)
	}
	pages, err := capture.ReadPages(bytes.NewReader(discoRaw))
	if err != nil {
		return MatcherInputs{}, fmt.Errorf("search-train-matcher: %w", err)
	}
	sum := sha256.New()
	_, _ = sum.Write(searchRaw)
	_, _ = sum.Write(discoRaw)
	recordings, err := loadMatcherRecordings(req.RecordingsPath, sum)
	if err != nil {
		return MatcherInputs{}, err
	}
	return MatcherInputs{Records: records, Pages: pages, Hash: hex.EncodeToString(sum.Sum(nil)), Recordings: recordings}, nil
}

func loadMatcherRecordings(path string, sum io.Writer) (domain.RecordingIndex, error) {
	if path == "" {
		return domain.RecordingIndex{}, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("search-train-matcher: read the recordings file: %w", err)
	}
	_, _ = sum.Write(raw)
	index, err := capture.ReadRecordings(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("search-train-matcher: %w", err)
	}
	return index, nil
}

func writeMatcherReport(out io.Writer, o MatcherOutcome, opt MatcherOptions) {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "labeled pairs by source (pairs share a normalized title token)")
	_, _ = fmt.Fprintln(w, "source\tgroups\titems with an id\tpositive pairs\tof which different ids on one recording\tpositives the token step misses\tconfirmed negatives\tunconfirmed negatives")
	names := make([]string, 0, len(o.Stats))
	for name := range o.Stats {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		st := o.Stats[name]
		_, _ = fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d (%.2f%%)\t%d\t%d\n", name, st.Groups, st.Items, st.Positives,
			st.RecordingPositives, st.PositivesWithoutWord, percent(st.PositivesWithoutWord, st.Positives), st.ConfirmedNegatives, st.UnconfirmedNegatives)
	}
	_, _ = fmt.Fprintf(w, "\ntraining pairs\t%d (%d positive)\tunconfirmed negatives used as unlabeled\t%t\n", o.Samples, o.Positive, opt.UnconfirmedNegatives)
	if len(o.Table) > 0 {
		writeMatcherTable(w, o, opt)
	}
	_ = w.Flush()
}

func writeMatcherTable(w io.Writer, o MatcherOutcome, opt MatcherOptions) {
	h := o.Held
	_, _ = fmt.Fprintf(w, "\nheld-out pairs (%d-fold, grouped)\tpositives %d\tnegatives %d\tlog loss %.4f\tAUC %.4f\tlambda %g\n",
		opt.Folds, h.Positives, h.Negatives, h.LogLoss, h.AUC, o.Lambda)
	_, _ = fmt.Fprintf(w, "\nfloors\t#1 >= %d\tfound >= %d\tMRR >= %.3f\n", opt.Floors.AtOne, opt.Floors.Found, opt.Floors.MRR)
	if c := opt.Floors.Ceilings; c != nil {
		_, _ = fmt.Fprintf(w, "ceilings\toracle duplicates <= %d\tsplit pairs <= %d\tfalse merges <= %d\n", c.OracleDuplicates, c.SplitPairs, c.FalseMerges)
	}
	_, _ = fmt.Fprintf(w, "facts only (no model)\t#1 %d\tfound %d\tMRR %.3f\tsearch title-oracle duplicates top 10 %d\tsplit pairs %d\tfalse-merge queries %d\tfalse-merge releases %d (%d pages)\n",
		o.Baseline.AtOne, o.Baseline.Found, o.Baseline.MRR, o.Baseline.OracleTop10, o.Baseline.SplitPairs, o.Baseline.FalseMergeQueries, o.Baseline.FalseMergeReleases, o.Baseline.FalseMergePages)
	_, _ = fmt.Fprintln(w, "\nquantile of held-out positive scores\tcutoff\t#1\tfound\tMRR\toracle duplicates top 10\tsplit pairs\tduplicates\tfalse-merge queries\tfalse-merge releases (pages)\tduplicates + false merges\tfloors met\theld-out same pairs kept\theld-out different pairs merged")
	for i, row := range o.Table {
		mark := ""
		if i == o.Chosen {
			mark = "  <- chosen"
		}
		r := row.Replay
		_, _ = fmt.Fprintf(w, "%.3f\t%.6f\t%d\t%d\t%.3f\t%d\t%d\t%d\t%d\t%d (%d)\t%d\t%t\t%d of %d\t%d of %d%s\n", row.Quantile, row.Cutoff, r.AtOne, r.Found, r.MRR, r.OracleTop10, r.SplitPairs, r.Duplicates(), r.FalseMergeQueries, r.FalseMergeReleases, r.FalseMergePages, r.Cost(), row.Passes, row.Merged.PositivesKept, row.Merged.Positives, row.Merged.NegativesMerged, row.Merged.Negatives, mark)
	}
}
