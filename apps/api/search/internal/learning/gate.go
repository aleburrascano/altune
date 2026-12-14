package learning

import (
	"altune/api/shared/random"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"text/tabwriter"
)

const (
	BootstrapDraws = 10000
	IntervalLevel  = 0.95
)

var ErrUnpaired = errors.New("gate: a measure's live and candidate values are not paired one to one")

type Outcome int

const (
	Noise Outcome = iota
	Worse
	Better
)

func (o Outcome) String() string {
	switch o {
	case Worse:
		return "worse"
	case Better:
		return "better"
	case Noise:
		return "within noise"
	}
	return "within noise"
}

type Measure struct {
	Name      string
	Lower     bool
	Mean      bool
	Live      []float64
	Candidate []float64
}

type Verdict struct {
	Name      string
	Live      float64
	Candidate float64
	Low       float64
	High      float64
	Outcome   Outcome
	Lower     bool
	Units     int
}

type Gate struct {
	Verdicts      []Verdict
	LiveSize      int
	CandidateSize int
	Window        int
	NoChange      bool
	Adopt         bool
	Reason        string
}

func NoChange() Gate {
	return Gate{NoChange: true, Reason: "no change: the candidate is the live model"}
}

func Decide(measures []Measure, hash string, liveSize, candidateSize int) (Gate, error) {
	return decide(measures, hash, Gate{LiveSize: liveSize, CandidateSize: candidateSize})
}

func DecideWindow(measures []Measure, hash string, window int) (Gate, error) {
	return decide(measures, hash, Gate{Window: window})
}

func decide(measures []Measure, hash string, g Gate) (Gate, error) {
	seed := seedOf(hash)
	for _, m := range measures {
		v, err := judge(m, seed)
		if err != nil {
			return Gate{}, err
		}
		g.Verdicts = append(g.Verdicts, v)
	}
	g.Adopt, g.Reason = g.verdict()
	return g, nil
}

func (g Gate) verdict() (bool, string) {
	var worse, better []string
	for _, v := range g.Verdicts {
		switch v.Outcome {
		case Worse:
			worse = append(worse, v.Name)
		case Better:
			better = append(better, v.Name)
		case Noise:
		}
	}
	switch {
	case len(worse) > 0:
		return false, "not adopted: worse than the live model beyond the noise on " + strings.Join(worse, ", ")
	case len(better) > 0:
		return true, "adopted: better beyond the noise on " + strings.Join(better, ", ") + " and worse on none"
	case g.Window > 0:
		return true, fmt.Sprintf("adopted: worse on none, scored on %d taps newer than the live model's training", g.Window)
	case g.CandidateSize > g.LiveSize:
		return true, fmt.Sprintf("adopted: worse on none, and trained on %d against the live model's %d", g.CandidateSize, g.LiveSize)
	default:
		return false, "not adopted: nothing is better beyond the noise and the training set is not larger"
	}
}

func (g Gate) NotWorse() bool {
	for _, v := range g.Verdicts {
		if v.Outcome == Worse {
			return false
		}
	}
	return true
}

func judge(m Measure, seed uint64) (Verdict, error) {
	if len(m.Live) != len(m.Candidate) {
		return Verdict{}, fmt.Errorf("%w: %s has %d live and %d candidate values", ErrUnpaired, m.Name, len(m.Live), len(m.Candidate))
	}
	diff := make([]float64, len(m.Live))
	for i := range diff {
		diff[i] = m.Candidate[i] - m.Live[i]
	}
	per := m.perUnit(len(diff))
	low, high := bootstrapInterval(diff, seed, per)
	v := Verdict{Name: m.Name, Lower: m.Lower, Units: len(diff), Low: low, High: high, Live: total(m.Live, per), Candidate: total(m.Candidate, per)}
	v.Outcome = outcomeOf(low, high, m.Lower)
	return v, nil
}

func (m Measure) perUnit(n int) float64 {
	if m.Mean && n > 0 {
		return float64(n)
	}
	return 1
}

func outcomeOf(low, high float64, lower bool) Outcome {
	switch {
	case high < 0 && lower, low > 0 && !lower:
		return Better
	case low > 0 && lower, high < 0 && !lower:
		return Worse
	default:
		return Noise
	}
}

func total(values []float64, per float64) float64 {
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / per
}

func bootstrapInterval(diff []float64, seed uint64, per float64) (float64, float64) {
	n := len(diff)
	if n == 0 {
		return 0, 0
	}
	unit := random.Seeded(seed)
	stats := make([]float64, BootstrapDraws)
	for b := range stats {
		sum := 0.0
		for range n {
			sum += diff[int(unit()*float64(n))]
		}
		stats[b] = sum / per
	}
	slices.Sort(stats)
	tail := int(math.Round(float64(BootstrapDraws) * (1 - IntervalLevel) / 2))
	return stats[tail], stats[BootstrapDraws-1-tail]
}

func seedOf(hash string) uint64 {
	sum := sha256.Sum256([]byte(hash))
	return binary.BigEndian.Uint64(sum[:8])
}

func (g Gate) Write(out io.Writer) {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if g.NoChange {
		_, _ = fmt.Fprintf(w, "gate\t%s\n", g.Reason)
		_ = w.Flush()
		return
	}
	_, _ = fmt.Fprintf(w, "gate: candidate against live on the same queries, paired bootstrap over queries, %d draws, %.0f%% percentile interval, seeded from the training data hash\n", BootstrapDraws, IntervalLevel*100)
	_, _ = fmt.Fprintln(w, "measure\tbetter when\tqueries\tlive\tcandidate\tinterval of candidate - live\tverdict")
	for _, v := range g.Verdicts {
		direction := "higher"
		if v.Lower {
			direction = "lower"
		}
		_, _ = fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%s\t[%s, %s]\t%s\n", v.Name, direction, v.Units, number(v.Live), number(v.Candidate), number(v.Low), number(v.High), v.Outcome)
	}
	_, _ = fmt.Fprintln(w, g.basis())
	_, _ = fmt.Fprintf(w, "verdict\t%s\n", g.Reason)
	_ = w.Flush()
}

func (g Gate) Widths() string {
	parts := make([]string, 0, len(g.Verdicts))
	for _, v := range g.Verdicts {
		parts = append(parts, fmt.Sprintf("%s over %d: %s", v.Name, v.Units, number(v.High-v.Low)))
	}
	return fmt.Sprintf("%d window taps; interval widths: %s", g.Window, strings.Join(parts, "; "))
}

func (g Gate) basis() string {
	if g.Window > 0 {
		return fmt.Sprintf("window\t\t%d taps newer than the live model's training, unseen by both models", g.Window)
	}
	return fmt.Sprintf("training set\t\t\tlive %d\tcandidate %d", g.LiveSize, g.CandidateSize)
}

func number(v float64) string {
	if v == math.Trunc(v) {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.4f", v)
}
