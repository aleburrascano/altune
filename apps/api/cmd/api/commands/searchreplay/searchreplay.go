package searchreplay

import (
	"altune/api/cmd/api/commands/jsonlines"
	"altune/api/cmd/api/commands/titleoracle"
	"altune/api/search"
	"altune/api/shared/clock"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"text/tabwriter"
	"time"
)

const captureLimit = 50

var errNoTaps = errors.New("search-replay: the input holds no taps")

type Tap struct {
	SearchID  string `json:"search_id"`
	QueryNorm string `json:"query_norm"`
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Subtitle  string `json:"subtitle"`
	Signature string `json:"result_signature"`
	Position  int    `json:"position"`
}

type Record struct {
	Tap
	Providers [][]search.SearchResult `json:"providers"`
	Facts     map[string]Fact         `json:"facts,omitempty"`
}

func (r Record) TappedIn(ranked []search.SearchResult) []int {
	t := resolveTap(r)
	var at []int
	for i, res := range ranked {
		if t.matches(res) {
			at = append(at, i)
		}
	}
	return at
}

func (r *Record) Validate() error {
	if r.QueryNorm == "" || r.Signature == "" {
		return errors.New("not a search record: it has no query or result signature")
	}
	return nil
}

type Answerer interface {
	ProviderAnswers(ctx context.Context, query *search.SearchQuery) [][]search.SearchResult
}

type Pacing struct {
	Gap   time.Duration
	Sleep clock.Sleeper
	Stop  func() error
}

func (p Pacing) Stopped() error {
	if p.Stop == nil {
		return nil
	}
	if err := p.Stop(); err != nil {
		return fmt.Errorf("stop the run: %w", err)
	}
	return nil
}

func Capture(ctx context.Context, answerer Answerer, pacing Pacing, in io.Reader, out io.Writer) (int, error) {
	taps, err := readLines[Tap](in)
	if err != nil {
		return 0, err
	}
	enc := json.NewEncoder(out)
	kinds := search.ResultKindSet{search.ResultKindTrack: true, search.ResultKindAlbum: true, search.ResultKindArtist: true}
	for i, tap := range taps {
		if err := pacing.Before(ctx, i); err != nil {
			return i, err
		}
		query, err := search.NewSearchQuery(tap.QueryNorm, kinds, captureLimit)
		if err != nil {
			return i, fmt.Errorf("query %q: %w", tap.QueryNorm, err)
		}
		record := Record{Tap: tap, Providers: answerer.ProviderAnswers(ctx, query)}
		if err := pacing.Stopped(); err != nil {
			return i, err
		}
		if err := enc.Encode(record); err != nil {
			return i, fmt.Errorf("write record: %w", err)
		}
	}
	return len(taps), nil
}

func (p Pacing) Before(ctx context.Context, index int) error {
	if err := p.Stopped(); err != nil {
		return err
	}
	if index == 0 {
		return nil
	}
	if err := p.Sleep(ctx, p.Gap); err != nil {
		return fmt.Errorf("pace capture: %w", err)
	}
	return nil
}

type Ranker struct {
	Name string
	Rank func(perProvider [][]search.SearchResult, queryNorm string) []search.SearchResult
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

func ReadRecords(in io.Reader) ([]Record, error) {
	return readLines[Record](in)
}

func ScoreRecords(in io.Reader, served Ranker, others []Ranker) (Comparison, error) {
	return ScoreRecordsAgainst(in, served, others, nil)
}

func ScoreRecordsAgainst(in io.Reader, served Ranker, others []Ranker, recordings search.RecordingIndex) (Comparison, error) {
	records, err := ReadRecords(in)
	if err != nil {
		return Comparison{}, err
	}
	c := CompareAgainst(records, served, others, recordings)
	c.Without = ScoreWithout(records, served)
	return c, nil
}

func CompareAgainst(records []Record, served Ranker, others []Ranker, recordings search.RecordingIndex) Comparison {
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
			ranked := r.Rank(rec.Providers, rec.QueryNorm)
			if i == 0 {
				c.Duplicates.observe(rec.QueryNorm, ranked, globalID)
				c.Oracle.observe(rec.QueryNorm, ranked, titleoracle.Key)
				c.FalseMerges.observe(rec.QueryNorm, ranked, truth, recordings)
			}
			positions[i] = tap.positionIn(ranked)
			c.Scores[i].add(positions[i])
		}
		if c.WithFacts != nil {
			ranked := served.Rank(WithFacts(rec.Providers, rec.Facts), rec.QueryNorm)
			c.WithFacts.add(tap.positionIn(ranked))
			c.DuplicatesWithFacts.observe(rec.QueryNorm, ranked, globalID)
			c.OracleWithFacts.observe(rec.QueryNorm, ranked, titleoracle.Key)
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

func readLines[T any](in io.Reader) ([]T, error) {
	out, err := jsonlines.Read[T](in)
	if errors.Is(err, jsonlines.ErrEmpty) {
		return nil, errNoTaps
	}
	if err != nil {
		return nil, fmt.Errorf("search-replay: %w", err)
	}
	return out, nil
}
