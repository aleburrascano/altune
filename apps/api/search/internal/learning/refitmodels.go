package learning

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/core"
	"context"
	"errors"
	"fmt"
)

type modelSteps struct {
	d RefitDeps
}

const baselineReason = "baseline: the live model had no training cutoff, so every tap up to the newest counts as seen"

func (r modelSteps) liveModels(ctx context.Context) (MatcherLive, VotesLive, error) {
	matcher, err := r.liveMatcher(ctx)
	if err != nil {
		return MatcherLive{}, VotesLive{}, err
	}
	votes, err := r.liveVotes(ctx, matcher)
	if err != nil {
		return MatcherLive{}, VotesLive{}, err
	}
	return matcher, votes, nil
}

func (r modelSteps) liveMatcher(ctx context.Context) (MatcherLive, error) {
	served, err := ServedModel(ctx, r.d.Registry, r.d.Accept, core.ModelKindSameItem)
	if err != nil {
		return MatcherLive{}, err
	}
	if served.Embedded() {
		embedded := r.d.Embedded.Matcher
		embedded.Served = served
		return embedded, nil
	}
	doc, matcher, err := r.d.Accept.Matcher(served.Version.Document)
	if err != nil {
		return MatcherLive{}, fmt.Errorf("read the served same-item model %s: %w", served.Version.ID, err)
	}
	return MatcherLive{Document: doc, Matcher: matcher, Served: served}, nil
}

func (r modelSteps) liveVotes(ctx context.Context, matcher MatcherLive) (VotesLive, error) {
	served, err := ServedModel(ctx, r.d.Registry, r.d.Accept, core.ModelKindVotes)
	if err != nil {
		return VotesLive{}, err
	}
	if served.Embedded() {
		embedded := r.d.Embedded.Votes
		embedded.Matcher, embedded.Served = matcher.Matcher, served
		return embedded, nil
	}
	doc, votes, err := r.d.Accept.Votes(served.Version.Document)
	if err != nil {
		return VotesLive{}, fmt.Errorf("read the served votes %s: %w", served.Version.ID, err)
	}
	return VotesLive{Document: doc, Votes: votes, Matcher: matcher.Matcher, Served: served}, nil
}

func servedMatcherOf(encoded []byte, fallback core.Matcher) core.Matcher {
	_, matcher, err := matchermodel.Parse(encoded)
	if err != nil {
		return fallback
	}
	return matcher
}

func withGate(s step, g Gate) step {
	s.gate = g
	return s
}

func idle(kind core.ModelKind, p plan) step {
	return step{kind: kind, verdict: p.String()}
}

func failed(kind core.ModelKind, err error) step {
	if errors.Is(err, ErrNoNewTaps) || errors.Is(err, ErrNoSeenTaps) {
		return step{kind: kind, verdict: "waiting: " + err.Error()}
	}
	return step{kind: kind, verdict: "not refit: " + err.Error()}
}

func (r modelSteps) matcherStep(p plan, live MatcherLive, votes VotesLive, input refitData) step {
	switch p {
	case planBaseline:
		doc := live.Document
		doc.TrainedThrough = input.newest
		return encodeMatcher(doc, live.Document.TrainingDataHash, baselineReason, p.String())
	case planRefit:
		opt := r.d.Matcher
		opt.Votes = votes.Votes
		out, err := RefitMatcher(input.records, input.pages, live, input.recordings, opt, input.hash)
		if err != nil {
			return failed(core.ModelKindSameItem, err)
		}
		if !out.Gate.Adopt {
			return step{kind: core.ModelKindSameItem, verdict: out.Gate.Reason, gate: out.Gate}
		}
		return withGate(encodeMatcher(out.Document, input.hash, out.Gate.Reason, out.Gate.Reason), out.Gate)
	case planUnchanged, planNoNewTaps, planPinned:
		return idle(core.ModelKindSameItem, p)
	}
	return idle(core.ModelKindSameItem, p)
}

func encodeMatcher(doc matchermodel.Document, hash, reason, verdict string) step {
	encoded, err := matchermodel.Encode(doc)
	if err != nil {
		return failed(core.ModelKindSameItem, err)
	}
	if _, _, err := matchermodel.Parse(encoded); err != nil {
		return failed(core.ModelKindSameItem, err)
	}
	return step{kind: core.ModelKindSameItem, encoded: encoded, hash: hash, reason: reason, verdict: verdict}
}

func (r modelSteps) votesStep(p plan, live VotesLive, input refitData) step {
	switch p {
	case planBaseline:
		doc := live.Document
		doc.TrainedThrough = input.newest
		return encodeVotes(doc, live.Document.TrainingDataHash, baselineReason, p.String())
	case planRefit:
		out, err := RefitVotes(input.records, input.refusals, live, input.recordings, r.d.Votes, input.hash)
		if err != nil {
			return failed(core.ModelKindVotes, err)
		}
		if !out.Gate.Adopt {
			return step{kind: core.ModelKindVotes, verdict: out.Gate.Reason, gate: out.Gate}
		}
		return withGate(encodeVotes(out.Document, input.hash, out.Gate.Reason, out.Gate.Reason), out.Gate)
	case planUnchanged, planNoNewTaps, planPinned:
		return idle(core.ModelKindVotes, p)
	}
	return idle(core.ModelKindVotes, p)
}

func encodeVotes(doc votesmodel.Document, hash, reason, verdict string) step {
	encoded, err := votesmodel.Encode(doc)
	if err != nil {
		return failed(core.ModelKindVotes, err)
	}
	if _, _, err := votesmodel.Parse(encoded); err != nil {
		return failed(core.ModelKindVotes, err)
	}
	return step{kind: core.ModelKindVotes, encoded: encoded, hash: hash, reason: reason, verdict: verdict}
}
