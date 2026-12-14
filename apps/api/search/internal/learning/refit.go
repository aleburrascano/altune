package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"time"
)

const refitAuthor = "refit"

var errRefitDeps = errors.New("refit: a collaborator or setting is missing")

type RefitSettings struct {
	BusyPause    time.Duration
	BusyAttempts int
	CallTimeout  time.Duration
}

type RefitEmbedded struct {
	Matcher MatcherLive
	Votes   VotesLive
}

type RefitDeps struct {
	Taps       ports.TapReader
	Facts      ports.FactsReader
	Recordings ports.RecordingsReader
	Registry   ports.ModelRegistry
	Providers  []ports.SearchProvider
	Lane       ports.RefitLane
	Embedded   RefitEmbedded
	Sleep      clock.Sleeper
	Logger     *slog.Logger
	Settings   RefitSettings
	Matcher    MatcherOptions
	Votes      VotesOptions
}

type Refitter struct {
	d RefitDeps
}

func NewRefitter(d RefitDeps) (*Refitter, error) {
	s := d.Settings
	missing := d.Taps == nil || d.Facts == nil || d.Recordings == nil || d.Registry == nil || d.Lane == nil ||
		d.Sleep == nil || d.Logger == nil || len(d.Providers) == 0 ||
		s.BusyAttempts < 1 || s.BusyPause <= 0 || s.CallTimeout <= 0
	if missing {
		return nil, errRefitDeps
	}
	return &Refitter{d: d}, nil
}

type plan int

const (
	planUnchanged plan = iota
	planNoNewTaps
	planBaseline
	planRefit
)

func (p plan) String() string {
	switch p {
	case planUnchanged:
		return "unchanged: the taps are the live model's training data"
	case planNoNewTaps:
		return "waiting: no tap is newer than the live model's training"
	case planBaseline:
		return "baseline: the live model has no training cutoff, so every tap so far counts as seen"
	case planRefit:
		return "refit"
	}
	return "unknown"
}

func planFor(through time.Time, liveHash, hash string, newest time.Time) plan {
	switch {
	case hash == liveHash:
		return planUnchanged
	case through.IsZero():
		return planBaseline
	case !newest.After(through):
		return planNoNewTaps
	default:
		return planRefit
	}
}

type refitData struct {
	records    []capture.Record
	refusals   []capture.Record
	recordings domain.RecordingIndex
	hash       string
	newest     time.Time
}

type step struct {
	verdict string
	kind    domain.ModelKind
	encoded []byte
	hash    string
	reason  string
}

func (s step) publishes() bool { return s.encoded != nil }

type summary struct {
	taps, captured, skipped int
	refusals                int
	capturedRefusals        int
	matcher, votes          string
	stopped                 bool
	published               []string
}

func (r *Refitter) Run(ctx context.Context) error {
	signals, err := r.d.Taps.Signals(ctx)
	if err != nil {
		return fmt.Errorf("read the taps: %w", err)
	}
	taps := signals.Taps
	sum := summary{taps: len(taps), refusals: len(signals.Refusals)}
	if len(taps) == 0 {
		r.report(ctx, sum)
		return nil
	}
	matcher, votes, err := modelSteps{r.d}.liveModels(ctx)
	if err != nil {
		return err
	}
	input := refitData{hash: signalsHash(signals), newest: newestOf(taps)}
	matcherPlan := planFor(matcher.Document.TrainedThrough, matcher.Document.TrainingDataHash, input.hash, input.newest)
	votesPlan := planFor(votes.Document.TrainedThrough, votes.Document.TrainingDataHash, input.hash, input.newest)
	sum.matcher, sum.votes = matcherPlan.String(), votesPlan.String()
	stopped, err := r.gather(ctx, []plan{matcherPlan, votesPlan}, signals, &input, &sum)
	if stopped || err != nil {
		sum.stopped = stopped
		r.report(ctx, sum)
		return err
	}
	steps := r.steps(matcherPlan, votesPlan, matcher, votes, input)
	for i, s := range steps {
		sum.set(i, s.verdict)
	}
	published, err := r.publish(ctx, steps)
	sum.published = published
	r.report(ctx, sum)
	return err
}

func (s *summary) set(index int, verdict string) {
	if index == 0 {
		s.matcher = verdict
		return
	}
	s.votes = verdict
}

func (r *Refitter) gather(ctx context.Context, plans []plan, signals domain.Signals, input *refitData, sum *summary) (bool, error) {
	if !slices.Contains(plans, planRefit) {
		return false, nil
	}
	capt := capturer{r.d}
	got, err := capt.collect(ctx, signals)
	sum.skipped = got.skipped
	if errors.Is(err, errLaneClosed) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("capture the tapped queries: %w", err)
	}
	if input.recordings, err = capt.enrich(ctx, got); err != nil {
		return false, err
	}
	input.records, input.refusals = got.taps, got.refusals
	sum.captured, sum.capturedRefusals = len(got.taps), len(got.refusals)
	input.hash = recordsHash(got.taps, got.refusals)
	return false, nil
}

func (r *Refitter) steps(matcherPlan, votesPlan plan, matcher MatcherLive, votes VotesLive, input refitData) []step {
	built := modelSteps{r.d}
	matcherStep := built.matcherStep(matcherPlan, matcher, votes, input)
	if matcherStep.publishes() && matcherPlan == planRefit {
		votes.Matcher = servedMatcherOf(matcherStep.encoded, votes.Matcher)
	}
	return []step{matcherStep, built.votesStep(votesPlan, votes, input)}
}

func (r *Refitter) publish(ctx context.Context, steps []step) ([]string, error) {
	var published []string
	var failures []error
	for _, s := range steps {
		if !s.publishes() {
			continue
		}
		id, err := r.d.Registry.Publish(ctx, s.kind, s.encoded, s.hash, refitAuthor, s.reason)
		if err != nil {
			failures = append(failures, fmt.Errorf("publish the %s model: %w", s.kind, err))
			continue
		}
		published = append(published, string(s.kind)+" "+id.String())
	}
	return published, errors.Join(failures...)
}

func (r *Refitter) report(ctx context.Context, s summary) {
	r.d.Logger.InfoContext(ctx, "search.refit: run finished",
		"taps", s.taps, "captured", s.captured, "refusals", s.refusals, "captured_refusals", s.capturedRefusals, "skipped", s.skipped,
		"sameitem", s.matcher, "votes", s.votes, "stopped_by_closed_lane", s.stopped, "published", slices.Clone(s.published))
}

func newestOf(taps []domain.Tap) time.Time {
	var newest time.Time
	for _, t := range taps {
		if t.At.After(newest) {
			newest = t.At
		}
	}
	return newest
}

func signalsHash(signals domain.Signals) string {
	keys := make([]string, 0, len(signals.Taps)+len(signals.Refusals))
	for _, t := range signals.Taps {
		keys = append(keys, keyOf("tap", string(t.SearchID), t.Signature, t.At))
	}
	for _, f := range signals.Refusals {
		keys = append(keys, keyOf("refusal", string(f.SearchID), f.Signature, f.At))
	}
	return hashOf(keys)
}

func recordsHash(taps, refusals []capture.Record) string {
	keys := make([]string, 0, len(taps)+len(refusals))
	for _, rec := range taps {
		keys = append(keys, keyOf("tap", rec.SearchID, rec.Signature, rec.TappedAt))
	}
	for _, rec := range refusals {
		keys = append(keys, keyOf("refusal", rec.SearchID, rec.Signature, rec.TappedAt))
	}
	return hashOf(keys)
}

func keyOf(kind, searchID, signature string, at time.Time) string {
	return kind + "|" + searchID + "|" + signature + "|" + strconv.FormatInt(at.UnixNano(), 10)
}

func hashOf(keys []string) string {
	slices.Sort(keys)
	sum := sha256.New()
	_, _ = sum.Write([]byte("refit-v2"))
	for _, key := range keys {
		_, _ = sum.Write([]byte{0})
		_, _ = sum.Write([]byte(key))
	}
	return hex.EncodeToString(sum.Sum(nil))
}
