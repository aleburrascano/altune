package searchreplay

import (
	"altune/api/search"
	"altune/api/shared/clock"
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"text/tabwriter"
	"time"
)

const (
	firstLineBytes = 64 << 10
	maxLineBytes   = 16 << 20
	captureLimit   = 50
)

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
}

type Answerer interface {
	ProviderAnswers(ctx context.Context, query *search.SearchQuery) [][]search.SearchResult
}

type Pacing struct {
	Gap   time.Duration
	Sleep clock.Sleeper
}

func Capture(ctx context.Context, answerer Answerer, pacing Pacing, in io.Reader, out io.Writer) (int, error) {
	taps, err := readLines[Tap](in)
	if err != nil {
		return 0, err
	}
	enc := json.NewEncoder(out)
	kinds := search.ResultKindSet{search.ResultKindTrack: true, search.ResultKindAlbum: true, search.ResultKindArtist: true}
	for i, tap := range taps {
		if err := pacing.before(ctx, i); err != nil {
			return i, err
		}
		query, err := search.NewSearchQuery(tap.QueryNorm, kinds, captureLimit)
		if err != nil {
			return i, fmt.Errorf("query %q: %w", tap.QueryNorm, err)
		}
		record := Record{Tap: tap, Providers: answerer.ProviderAnswers(ctx, query)}
		if err := enc.Encode(record); err != nil {
			return i, fmt.Errorf("write record: %w", err)
		}
	}
	return len(taps), nil
}

func (p Pacing) before(ctx context.Context, index int) error {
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
	Without    []Score
}

func ScoreRecords(in io.Reader, served Ranker, others []Ranker) (Comparison, error) {
	records, err := readLines[Record](in)
	if err != nil {
		return Comparison{}, err
	}
	rankers := append([]Ranker{served}, others...)
	c := Comparison{Scores: make([]Score, len(rankers))}
	for i, r := range rankers {
		c.Scores[i] = Score{Name: r.Name, Taps: len(records)}
	}
	for _, rec := range records {
		positions := make([]int, len(rankers))
		for i, r := range rankers {
			ranked := r.Rank(rec.Providers, rec.QueryNorm)
			if i == 0 {
				c.Duplicates.observe(rec.QueryNorm, ranked)
			}
			positions[i] = positionOf(ranked, rec.Signature)
			c.Scores[i].add(positions[i])
		}
		if !allEqual(positions) {
			c.Disagree = append(c.Disagree, Disagreement{QueryNorm: rec.QueryNorm, Tapped: rec.Title + " — " + rec.Subtitle, Positions: positions})
		}
	}
	for i := range c.Scores {
		c.Scores[i].MRR /= float64(max(c.Scores[i].Taps, 1))
	}
	c.Without = scoreWithout(records, served)
	return c, nil
}

func Report(out io.Writer, c Comparison) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	writeScores(w, "ranking", c.Scores)
	_, _ = fmt.Fprintln(w, "\nsearch without each provider (as served)")
	writeScores(w, "providers", append([]Score{renamed(c.Scores[0], "all")}, c.Without...))
	d := c.Duplicates
	_, _ = fmt.Fprintf(w, "\nsame recording shown twice (as served, by ISRC or UPC): %d of %d queries in the top %d, %d in the top %d\n",
		d.InTop3, d.Queries, duplicateTop, d.InTop10, servedTop)
	for _, e := range d.Examples {
		_, _ = fmt.Fprintf(w, "%q\t#%d %s\t#%d %s\n", e.QueryNorm, e.AbovePos, e.Above, e.BelowPos, e.Below)
	}
	_, _ = fmt.Fprintf(w, "\nqueries where the rankings place the tapped result differently: %d\n", len(c.Disagree))
	for _, d := range c.Disagree {
		_, _ = fmt.Fprintf(w, "%q\t%s\t%v\n", d.QueryNorm, d.Tapped, d.Positions)
	}
	if err := w.Flush(); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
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

func positionOf(ranked []search.SearchResult, signature string) int {
	for i, r := range ranked {
		if search.ResultSignature(r) == signature {
			return i
		}
	}
	return -1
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
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, firstLineBytes), maxLineBytes)
	var out []T
	for line := 1; scanner.Scan(); line++ {
		if len(scanner.Bytes()) == 0 {
			continue
		}
		var v T
		if err := json.Unmarshal(scanner.Bytes(), &v); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		out = append(out, v)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	if len(out) == 0 {
		return nil, errNoTaps
	}
	return out, nil
}
