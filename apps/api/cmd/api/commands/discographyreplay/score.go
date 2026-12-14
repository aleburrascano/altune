package discographyreplay

import (
	"altune/api/cmd/api/commands/jsonlines"
	"altune/api/cmd/api/commands/titleoracle"
	"altune/api/search"
	"errors"
	"fmt"
	"io"
	"text/tabwriter"
)

const exampleLimit = 5

type SplitPair struct {
	Seed   string
	A      string
	B      string
	Reason string
}

type Result struct {
	Pages            int
	Releases         int
	SingleProvider   int
	SharedUPCPairs   int
	OracleFoldPairs  int
	SplitPairs       int
	SplitPairExample []SplitPair
}

func Score(in io.Reader) (Result, error) {
	pages, err := jsonlines.Read[Page](in)
	if errors.Is(err, jsonlines.ErrEmpty) {
		return Result{}, errors.New("discography-replay: the input holds no pages")
	}
	if err != nil {
		return Result{}, fmt.Errorf("discography-replay: %w", err)
	}
	res := Result{Pages: len(pages)}
	for _, page := range pages {
		res.observe(page)
	}
	return res, nil
}

func (r *Result) observe(page Page) {
	groups := make([]search.ReleaseGroup, 0, len(page.Listings))
	for _, l := range page.Listings {
		groups = append(groups, search.ReleaseGroup{Releases: l.Releases, IDVerified: true})
	}
	merged := search.MergeReleases(groups)
	r.Releases += len(merged)
	for _, m := range merged {
		if len(m.Providers) == 1 {
			r.SingleProvider++
		}
	}
	for i := range merged {
		for j := i + 1; j < len(merged); j++ {
			r.observePair(page.Seed, merged[i].Result, merged[j].Result)
		}
	}
}

func (r *Result) observePair(seed string, a, b search.SearchResult) {
	upc := a.UPC != "" && a.UPC == b.UPC
	key := titleoracle.Key(a)
	oracle := key != "" && key == titleoracle.Key(b)
	if !upc && !oracle {
		return
	}
	reason := "title oracle"
	if upc {
		r.SharedUPCPairs++
		reason = "shared UPC"
	}
	if oracle {
		r.OracleFoldPairs++
	}
	r.SplitPairs++
	if len(r.SplitPairExample) < exampleLimit {
		r.SplitPairExample = append(r.SplitPairExample, SplitPair{Seed: seed, A: a.Title, B: b.Title, Reason: reason})
	}
}

func Report(out io.Writer, r Result) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintf(w, "artist pages\t%d\n", r.Pages)
	_, _ = fmt.Fprintf(w, "releases after the served merge\t%d\n", r.Releases)
	_, _ = fmt.Fprintf(w, "releases from a single provider\t%d\n", r.SingleProvider)
	_, _ = fmt.Fprintf(w, "split pairs (two merged releases that share a UPC or that the title oracle folds)\t%d\n", r.SplitPairs)
	_, _ = fmt.Fprintf(w, "  sharing a UPC\t%d\n", r.SharedUPCPairs)
	_, _ = fmt.Fprintf(w, "  folded by the title oracle (an evaluation oracle, not a merge rule)\t%d\n", r.OracleFoldPairs)
	for _, e := range r.SplitPairExample {
		_, _ = fmt.Fprintf(w, "%s\t%q and %q (%s)\n", e.Seed, e.A, e.B, e.Reason)
	}
	if err := w.Flush(); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}
