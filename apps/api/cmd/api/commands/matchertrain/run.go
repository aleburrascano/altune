package matchertrain

import (
	"altune/api/cmd/api/commands/discographyreplay"
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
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

type Request struct {
	SearchPath      string
	DiscographyPath string
	OutPath         string
	Options         Options
}

func Run(req Request, report io.Writer) error {
	in, err := load(req)
	if err != nil {
		return err
	}
	outcome, err := Train(in, req.Options)
	writeReport(report, outcome, req.Options)
	if err != nil {
		return err
	}
	encoded, err := search.EncodeMatcher(outcome.Document)
	if err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	if _, _, err := search.ParseMatcher(encoded); err != nil {
		return fmt.Errorf("search-train-matcher: the model it would write does not parse: %w", err)
	}
	if err := os.WriteFile(req.OutPath, encoded, modelFileMode); err != nil {
		return fmt.Errorf("search-train-matcher: write the model: %w", err)
	}
	_, _ = fmt.Fprintf(report, "\nwrote %s\n", req.OutPath)
	return nil
}

func load(req Request) (Inputs, error) {
	searchRaw, err := os.ReadFile(req.SearchPath)
	if err != nil {
		return Inputs{}, fmt.Errorf("search-train-matcher: read the search capture: %w", err)
	}
	discoRaw, err := os.ReadFile(req.DiscographyPath)
	if err != nil {
		return Inputs{}, fmt.Errorf("search-train-matcher: read the discography capture: %w", err)
	}
	records, err := searchreplay.ReadRecords(bytes.NewReader(searchRaw))
	if err != nil {
		return Inputs{}, fmt.Errorf("search-train-matcher: %w", err)
	}
	pages, err := discographyreplay.ReadPages(bytes.NewReader(discoRaw))
	if err != nil {
		return Inputs{}, fmt.Errorf("search-train-matcher: %w", err)
	}
	sum := sha256.New()
	_, _ = sum.Write(searchRaw)
	_, _ = sum.Write(discoRaw)
	return Inputs{Records: records, Pages: pages, Hash: hex.EncodeToString(sum.Sum(nil))}, nil
}

func writeReport(out io.Writer, o Outcome, opt Options) {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "labeled pairs by source (pairs share a normalized title token)")
	_, _ = fmt.Fprintln(w, "source\tgroups\titems with an id\tpositive pairs\tpositives the token step misses\tconfirmed negatives\tunconfirmed negatives")
	names := make([]string, 0, len(o.Stats))
	for name := range o.Stats {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		st := o.Stats[name]
		_, _ = fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d (%.2f%%)\t%d\t%d\n", name, st.Groups, st.Items, st.Positives,
			st.PositivesWithoutWord, percent(st.PositivesWithoutWord, st.Positives), st.ConfirmedNegatives, st.UnconfirmedNegatives)
	}
	_, _ = fmt.Fprintf(w, "\ntraining pairs\t%d (%d positive)\tunconfirmed negatives used as unlabeled\t%t\n", o.Samples, o.Positive, opt.UnconfirmedNegatives)
	if len(o.Table) > 0 {
		writeTable(w, o, opt)
	}
	_ = w.Flush()
}

func writeTable(w io.Writer, o Outcome, opt Options) {
	h := o.Held
	_, _ = fmt.Fprintf(w, "\nheld-out pairs (%d-fold, grouped)\tpositives %d\tnegatives %d\tlog loss %.4f\tAUC %.4f\tlambda %g\n",
		opt.Folds, h.Positives, h.Negatives, h.LogLoss, h.AUC, o.Lambda)
	_, _ = fmt.Fprintf(w, "\nfloors\t#1 >= %d\tfound >= %d\tMRR >= %.3f\n", opt.Floors.AtOne, opt.Floors.Found, opt.Floors.MRR)
	_, _ = fmt.Fprintf(w, "facts only (no model)\t#1 %d\tfound %d\tMRR %.3f\tsearch title-oracle duplicates top 10 %d\tsplit pairs %d\n",
		o.Baseline.AtOne, o.Baseline.Found, o.Baseline.MRR, o.Baseline.OracleTop10, o.Baseline.SplitPairs)
	_, _ = fmt.Fprintln(w, "\nquantile of held-out positive scores\tcutoff\t#1\tfound\tMRR\toracle duplicates top 10\tsplit pairs\tduplicates\tfloors met\theld-out same pairs kept\theld-out different pairs merged")
	for i, row := range o.Table {
		mark := ""
		if i == o.Chosen {
			mark = "  <- chosen"
		}
		r := row.Replay
		_, _ = fmt.Fprintf(w, "%.2f\t%.6f\t%d\t%d\t%.3f\t%d\t%d\t%d\t%t\t%d of %d\t%d of %d%s\n", row.Quantile, row.Cutoff, r.AtOne, r.Found, r.MRR, r.OracleTop10, r.SplitPairs, r.Duplicates(), row.Passes, row.Merged.PositivesKept, row.Merged.Positives, row.Merged.NegativesMerged, row.Merged.Negatives, mark)
	}
}

func percent(part, whole int) float64 {
	return 100 * float64(part) / float64(max(whole, 1))
}
