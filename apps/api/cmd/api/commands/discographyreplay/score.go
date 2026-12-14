package discographyreplay

import (
	"altune/api/cmd/api/commands/jsonlines"
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/cmd/api/commands/titleoracle"
	"altune/api/search"
	"errors"
	"fmt"
	"io"
	"slices"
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
	FalseMerges      int
	FalseMergePages  int
	SplitPairExample []SplitPair
	WithFacts        *Result
}

func ReadPages(in io.Reader) ([]Page, error) {
	pages, err := jsonlines.Read[Page](in)
	if errors.Is(err, jsonlines.ErrEmpty) {
		return nil, errors.New("discography-replay: the input holds no pages")
	}
	if err != nil {
		return nil, fmt.Errorf("discography-replay: %w", err)
	}
	return pages, nil
}

func Score(in io.Reader, model search.Matcher) (Result, error) {
	pages, err := ReadPages(in)
	if err != nil {
		return Result{}, err
	}
	res := scorePages(pages, withoutFacts, model)
	if HasFacts(pages) {
		filled := scorePages(pages, withStoredFacts, model)
		res.WithFacts = &filled
	}
	return res, nil
}

type factUse int

const (
	withoutFacts factUse = iota
	withStoredFacts
)

func HasFacts(pages []Page) bool {
	return slices.ContainsFunc(pages, func(p Page) bool { return len(p.Facts) > 0 })
}

func Evaluate(pages []Page, model search.Matcher) Result {
	if HasFacts(pages) {
		return scorePages(pages, withStoredFacts, model)
	}
	return scorePages(pages, withoutFacts, model)
}

func scorePages(pages []Page, use factUse, model search.Matcher) Result {
	res := Result{Pages: len(pages)}
	for _, page := range pages {
		res.observe(page, use, model)
	}
	return res
}

func (r *Result) observe(page Page, use factUse, model search.Matcher) {
	groups := make([]search.ReleaseGroup, 0, len(page.Listings))
	listings := make([][]search.SearchResult, len(page.Listings))
	for i, l := range page.Listings {
		listings[i] = l.Releases
	}
	if use == withStoredFacts {
		listings = searchreplay.WithFacts(listings, page.Facts)
	}
	for _, releases := range listings {
		groups = append(groups, search.ReleaseGroup{Releases: releases, IDVerified: true})
	}
	merged := search.MergeReleases(groups, model)
	releases := make([]search.SearchResult, len(merged))
	for i, m := range merged {
		releases[i] = m.Result
	}
	r.observeFalseMerges(releases, listings)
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

func (r *Result) observeFalseMerges(merged []search.SearchResult, listings [][]search.SearchResult) {
	upcOf := map[string]string{}
	for _, releases := range listings {
		for _, release := range releases {
			for _, link := range release.Sources {
				upcOf[string(link.Provider)+":"+string(link.ExternalID)] = release.UPC
			}
		}
	}
	held := 0
	for _, m := range merged {
		if holdsTwoUPCsOfOneProvider(m, upcOf) {
			held++
		}
	}
	r.FalseMerges += held
	if held > 0 {
		r.FalseMergePages++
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

func (r Result) write(w io.Writer) {
	if r.WithFacts == nil {
		writeResult(w, "", r)
		return
	}
	writeResult(w, " (no facts)", r)
	_, _ = fmt.Fprintln(w)
	writeResult(w, " (with facts)", *r.WithFacts)
}

func writeResult(w io.Writer, label string, r Result) {
	_, _ = fmt.Fprintf(w, "artist pages%s\t%d\n", label, r.Pages)
	_, _ = fmt.Fprintf(w, "releases after the served merge%s\t%d\n", label, r.Releases)
	_, _ = fmt.Fprintf(w, "releases from a single provider%s\t%d\n", label, r.SingleProvider)
	_, _ = fmt.Fprintf(w, "split pairs%s (two merged releases that share a UPC or that the title oracle folds)\t%d\n", label, r.SplitPairs)
	_, _ = fmt.Fprintf(w, "false merges%s (a merged release that holds two releases of one provider with different UPCs)\t%d in %d pages\n", label, r.FalseMerges, r.FalseMergePages)
	_, _ = fmt.Fprintf(w, "  sharing a UPC\t%d\n", r.SharedUPCPairs)
	_, _ = fmt.Fprintf(w, "  folded by the title oracle (an evaluation oracle, not a merge rule)\t%d\n", r.OracleFoldPairs)
	for _, e := range r.SplitPairExample {
		_, _ = fmt.Fprintf(w, "%s\t%q and %q (%s)\n", e.Seed, e.A, e.B, e.Reason)
	}
}

func Report(out io.Writer, r Result) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	r.write(w)
	if err := w.Flush(); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}
