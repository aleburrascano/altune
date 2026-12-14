package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
	"bytes"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

type Ranker struct {
	Name   string
	Rank   func(perProvider [][]domain.SearchResult, queryNorm string) []domain.SearchResult
	Stored func(perProvider [][]domain.SearchResult, relevance domain.Relevance) []domain.SearchResult
}

func (k Ranker) rankRecord(rec capture.Record, groups [][]domain.SearchResult) []domain.SearchResult {
	if rec.Relevance != nil && k.Stored != nil {
		return k.Stored(groups, rec.Relevance)
	}
	return k.Rank(groups, rec.QueryNorm)
}

type Score struct {
	Name  string
	Taps  int
	AtOne int
	Found int
	MRR   float64
}

type Disagreement struct {
	QueryNorm string
	Tapped    string
	Positions []int
}

type Comparison struct {
	Scores     []Score
	Disagree   []Disagreement
	Duplicates Duplicates
	Oracle     Duplicates
	WithFacts  *Score
	Without    []Score

	DuplicatesWithFacts  Duplicates
	OracleWithFacts      Duplicates
	FalseMerges          FalseMerges
	FalseMergesWithFacts FalseMerges
}

func ScoreSearchReplay(in io.Reader, out io.Writer, recordingsPath string, opt service.RankOptions) error {
	recordings, err := readRecordingsFile(recordingsPath)
	if err != nil {
		return err
	}
	served := Ranker{Name: "as served", Rank: func(perProvider [][]domain.SearchResult, queryNorm string) []domain.SearchResult {
		return service.RankAsServed(perProvider, queryNorm, opt)
	}}
	providerOrder := Ranker{Name: "provider order", Rank: func(perProvider [][]domain.SearchResult, _ string) []domain.SearchResult {
		return service.RankByProviderOrder(perProvider, opt.Matcher)
	}}
	comparison, err := ScoreRecordsAgainst(in, served, []Ranker{providerOrder}, recordings)
	if err != nil {
		return err
	}
	return Report(out, comparison)
}

func readRecordingsFile(path string) (domain.RecordingIndex, error) {
	if path == "" {
		return domain.RecordingIndex{}, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("open the recordings file: %w", err)
	}
	index, err := capture.ReadRecordings(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("read the recordings file: %w", err)
	}
	return index, nil
}

func ScoreRecords(in io.Reader, served Ranker, others []Ranker) (Comparison, error) {
	return ScoreRecordsAgainst(in, served, others, nil)
}

func ScoreRecordsAgainst(in io.Reader, served Ranker, others []Ranker, recordings domain.RecordingIndex) (Comparison, error) {
	records, err := capture.ReadRecords(in)
	if err != nil {
		return Comparison{}, fmt.Errorf("read the capture: %w", err)
	}
	c := CompareAgainst(records, served, others, recordings)
	c.Without = ScoreWithout(records, served)
	return c, nil
}

func CompareAgainst(records []capture.Record, served Ranker, others []Ranker, recordings domain.RecordingIndex) Comparison {
	rankers := append([]Ranker{served}, others...)
	c := Comparison{Scores: make([]Score, len(rankers))}
	for i, r := range rankers {
		c.Scores[i] = Score{Name: r.Name, Taps: len(records)}
	}
	if hasFacts(records) {
		c.WithFacts = &Score{Name: served.Name + " (with facts)", Taps: len(records)}
	}
	for _, rec := range records {
		tap := resolveTap(rec)
		truth := WithFacts(rec.Providers, rec.Facts)
		positions := make([]int, len(rankers))
		for i, r := range rankers {
			ranked := r.rankRecord(rec, rec.Providers)
			if i == 0 {
				c.Duplicates.observe(rec.QueryNorm, ranked, globalID)
				c.Oracle.observe(rec.QueryNorm, ranked, OracleKey)
				c.FalseMerges.observe(rec.QueryNorm, ranked, truth, recordings)
			}
			positions[i] = tap.positionIn(ranked)
			c.Scores[i].add(positions[i])
		}
		if c.WithFacts != nil {
			ranked := served.rankRecord(rec, WithFacts(rec.Providers, rec.Facts))
			c.WithFacts.add(tap.positionIn(ranked))
			c.DuplicatesWithFacts.observe(rec.QueryNorm, ranked, globalID)
			c.OracleWithFacts.observe(rec.QueryNorm, ranked, OracleKey)
			c.FalseMergesWithFacts.observe(rec.QueryNorm, ranked, truth, recordings)
		}
		if !allEqual(positions) {
			c.Disagree = append(c.Disagree, Disagreement{QueryNorm: rec.QueryNorm, Tapped: rec.Title + " — " + rec.Subtitle, Positions: positions})
		}
	}
	for i := range c.Scores {
		c.Scores[i].MRR /= float64(max(c.Scores[i].Taps, 1))
	}
	if c.WithFacts != nil {
		c.WithFacts.MRR /= float64(max(c.WithFacts.Taps, 1))
	}
	return c
}

func Report(out io.Writer, c Comparison) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	scores := c.Scores
	if c.WithFacts != nil {
		scores = append([]Score{c.Scores[0], *c.WithFacts}, c.Scores[1:]...)
		scores[0].Name += " (no facts)"
	}
	writeScores(w, "ranking", scores)
	_, _ = fmt.Fprintln(w, "\nsearch without each provider (as served)")
	writeScores(w, "providers", append([]Score{renamed(c.Scores[0], "all")}, c.Without...))
	c.writeDuplicateCounts(w)
	_, _ = fmt.Fprintf(w, "\nqueries where the rankings place the tapped result differently: %d\n", len(c.Disagree))
	for _, d := range c.Disagree {
		_, _ = fmt.Fprintf(w, "%q\t%s\t%v\n", d.QueryNorm, d.Tapped, d.Positions)
	}
	if err := w.Flush(); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

func (c Comparison) writeDuplicateCounts(w io.Writer) {
	if c.WithFacts == nil {
		writeDuplicates(w, "", c.Duplicates, c.Oracle)
		writeFalseMerges(w, "", c.FalseMerges)
		return
	}
	writeDuplicates(w, " (no facts)", c.Duplicates, c.Oracle)
	writeFalseMerges(w, " (no facts)", c.FalseMerges)
	writeDuplicates(w, " (with facts)", c.DuplicatesWithFacts, c.OracleWithFacts)
	writeFalseMerges(w, " (with facts)", c.FalseMergesWithFacts)
}

func writeDuplicates(w io.Writer, label string, d, o Duplicates) {
	_, _ = fmt.Fprintf(w, "\nsame recording shown twice (as served%s, by ISRC or UPC): %d of %d queries in the top %d, %d in the top %d\n",
		label, d.InTop3, d.Queries, duplicateTop, d.InTop10, servedTop)
	writeExamples(w, d.Examples)
	_, _ = fmt.Fprintf(w, "\nevaluation oracle, not a merge rule (as served%s, same title with punctuation and case ignored and the same lead credit): %d of %d queries in the top %d, %d in the top %d\n",
		label, o.InTop3, o.Queries, duplicateTop, o.InTop10, servedTop)
	writeExamples(w, o.Examples)
}

func writeExamples(w io.Writer, examples []Duplicate) {
	for _, e := range examples {
		_, _ = fmt.Fprintf(w, "%q\t#%d %s\t#%d %s\n", e.QueryNorm, e.AbovePos, e.Above, e.BelowPos, e.Below)
	}
}

func writeScores(w io.Writer, first string, scores []Score) {
	_, _ = fmt.Fprintf(w, "%s\ttapped result at #1\tfound at all\tMRR\n", first)
	for _, s := range scores {
		_, _ = fmt.Fprintf(w, "%s\t%d of %d (%.0f%%)\t%d\t%.3f\n", s.Name, s.AtOne, s.Taps, percent(s.AtOne, s.Taps), s.Found, s.MRR)
	}
}

func renamed(s Score, name string) Score {
	s.Name = name
	return s
}

func percent(part, whole int) float64 {
	return 100 * float64(part) / float64(max(whole, 1))
}

func (s *Score) add(pos int) {
	if pos < 0 {
		return
	}
	s.Found++
	s.MRR += 1 / float64(pos+1)
	if pos == 0 {
		s.AtOne++
	}
}

func allEqual(xs []int) bool {
	for _, x := range xs[1:] {
		if x != xs[0] {
			return false
		}
	}
	return true
}
