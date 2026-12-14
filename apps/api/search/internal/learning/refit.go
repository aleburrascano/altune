package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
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

var errRefitDeps = errors.New("refit: a collaborator is missing")

type RefitEmbedded struct {
	Matcher MatcherLive
	Votes   VotesLive
}

type RefitDeps struct {
	Training   ports.TrainingStore
	Recordings ports.RecordingsReader
	Registry   ports.ModelRegistry
	Accept     Acceptance
	Embedded   RefitEmbedded
	Logger     *slog.Logger
	Matcher    MatcherOptions
	Votes      VotesOptions
}

type Refitter struct {
	d RefitDeps
}

func NewRefitter(d RefitDeps) (*Refitter, error) {
	if d.Training == nil || d.Recordings == nil || d.Registry == nil || d.Accept == nil || d.Logger == nil {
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
	planPinned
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
	case planPinned:
		return "pinned: an operator pinned this kind, so it is not refit until `api search-models -unpin`"
	}
	return "unknown"
}

func planFor(served Served, through time.Time, liveHash, hash string, newest time.Time) plan {
	switch {
	case served.Pinned:
		return planPinned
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
	pages      []capture.Page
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
	gate    Gate
}

func (s step) publishes() bool { return s.encoded != nil }

type summary struct {
	taps, refusals, pages int
	matcher, votes        string
	notes                 []string
	gates                 []string
	published             []string
}

func (r *Refitter) Run(ctx context.Context) error {
	stored, err := r.d.Training.Records(ctx)
	if err != nil {
		return fmt.Errorf("read the training records: %w", err)
	}
	taps, refusals := splitLabels(stored)
	sum := summary{taps: len(taps), refusals: len(refusals)}
	if len(taps) == 0 {
		r.report(ctx, sum)
		return nil
	}
	models := modelSteps{r.d}
	matcher, votes, err := models.liveModels(ctx)
	if err != nil {
		return err
	}
	sum.notes = []string{matcher.Served.Note, votes.Served.Note}
	input := refitData{records: taps, refusals: refusals, hash: recordsHash(taps, refusals), newest: newestTap(taps)}
	matcherPlan := planFor(matcher.Served, matcher.Document.TrainedThrough, matcher.Document.TrainingDataHash, input.hash, input.newest)
	votesPlan := planFor(votes.Served, votes.Document.TrainedThrough, votes.Document.TrainingDataHash, input.hash, input.newest)
	sum.matcher, sum.votes = matcherPlan.String(), votesPlan.String()
	if err := r.load(ctx, &input, []plan{matcherPlan, votesPlan}); err != nil {
		return err
	}
	sum.pages = len(input.pages)
	steps := r.steps(matcherPlan, votesPlan, matcher, votes, input)
	for i, s := range steps {
		sum.set(i, s)
	}
	published, err := r.publish(ctx, steps)
	sum.published = published
	r.report(ctx, sum)
	return err
}

func splitLabels(stored []domain.TrainingRecord) (taps, refusals []capture.Record) {
	for _, rec := range stored {
		converted := recordOf(rec)
		if rec.Label == domain.TrainingLabelRefusal {
			refusals = append(refusals, converted)
			continue
		}
		taps = append(taps, converted)
	}
	return taps, refusals
}

func (s *summary) set(index int, built step) {
	verdict := built.verdict
	if len(built.gate.Verdicts) > 0 {
		s.gates = append(s.gates, string(built.kind)+": "+built.gate.Widths())
	}
	if index == 0 {
		s.matcher = verdict
		return
	}
	s.votes = verdict
}

func (r *Refitter) load(ctx context.Context, input *refitData, plans []plan) error {
	if !slices.Contains(plans, planRefit) {
		return nil
	}
	stored, err := r.d.Training.Pages(ctx)
	if err != nil {
		return fmt.Errorf("read the training pages: %w", err)
	}
	input.pages = pagesOf(stored)
	input.recordings, err = r.recordings(ctx, input.records, input.refusals)
	return err
}

func (r *Refitter) recordings(ctx context.Context, taps, refusals []capture.Record) (domain.RecordingIndex, error) {
	isrcs := map[string]bool{}
	for _, set := range [][]capture.Record{taps, refusals} {
		for _, rec := range set {
			collectISRCs(rec, isrcs)
		}
	}
	return readRecordings(ctx, r.d.Recordings, isrcs)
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
		"taps", s.taps, "refusals", s.refusals, "pages", s.pages,
		"sameitem", s.matcher, "votes", s.votes, "served_notes", slices.DeleteFunc(slices.Clone(s.notes), func(n string) bool { return n == "" }),
		"gates", slices.Clone(s.gates), "published", slices.Clone(s.published))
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
	_, _ = sum.Write([]byte("refit-v3"))
	for _, key := range keys {
		_, _ = sum.Write([]byte{0})
		_, _ = sum.Write([]byte(key))
	}
	return hex.EncodeToString(sum.Sum(nil))
}
