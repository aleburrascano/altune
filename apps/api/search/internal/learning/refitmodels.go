package learning

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/domain"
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
	version, found, err := r.d.Registry.Live(ctx, domain.ModelKindSameItem)
	if err != nil {
		return MatcherLive{}, fmt.Errorf("read the live same-item model: %w", err)
	}
	if !found {
		return r.d.Embedded.Matcher, nil
	}
	doc, matcher, err := matchermodel.Parse(version.Document)
	if err != nil {
		return MatcherLive{}, fmt.Errorf("read the live same-item model %s: %w", version.ID, err)
	}
	return MatcherLive{Document: doc, Matcher: matcher}, nil
}

func (r modelSteps) liveVotes(ctx context.Context, matcher MatcherLive) (VotesLive, error) {
	version, found, err := r.d.Registry.Live(ctx, domain.ModelKindVotes)
	if err != nil {
		return VotesLive{}, fmt.Errorf("read the live votes: %w", err)
	}
	if !found {
		embedded := r.d.Embedded.Votes
		embedded.Matcher = matcher.Matcher
		return embedded, nil
	}
	doc, votes, err := votesmodel.Parse(version.Document)
	if err != nil {
		return VotesLive{}, fmt.Errorf("read the live votes %s: %w", version.ID, err)
	}
	return VotesLive{Document: doc, Votes: votes, Matcher: matcher.Matcher}, nil
}

func servedMatcherOf(encoded []byte, fallback domain.Matcher) domain.Matcher {
	_, matcher, err := matchermodel.Parse(encoded)
	if err != nil {
		return fallback
	}
	return matcher
}

func idle(kind domain.ModelKind, p plan) step {
	return step{kind: kind, verdict: p.String()}
}

func failed(kind domain.ModelKind, err error) step {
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
		out, err := RefitMatcher(input.records, live, input.recordings, opt, input.hash)
		if err != nil {
			return failed(domain.ModelKindSameItem, err)
		}
		if !out.Gate.Adopt {
			return step{kind: domain.ModelKindSameItem, verdict: out.Gate.Reason}
		}
		return encodeMatcher(out.Document, input.hash, out.Gate.Reason, out.Gate.Reason)
	case planUnchanged, planNoNewTaps:
		return idle(domain.ModelKindSameItem, p)
	}
	return idle(domain.ModelKindSameItem, p)
}

func encodeMatcher(doc matchermodel.Document, hash, reason, verdict string) step {
	encoded, err := matchermodel.Encode(doc)
	if err != nil {
		return failed(domain.ModelKindSameItem, err)
	}
	if _, _, err := matchermodel.Parse(encoded); err != nil {
		return failed(domain.ModelKindSameItem, err)
	}
	return step{kind: domain.ModelKindSameItem, encoded: encoded, hash: hash, reason: reason, verdict: verdict}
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
			return failed(domain.ModelKindVotes, err)
		}
		if !out.Gate.Adopt {
			return step{kind: domain.ModelKindVotes, verdict: out.Gate.Reason}
		}
		return encodeVotes(out.Document, input.hash, out.Gate.Reason, out.Gate.Reason)
	case planUnchanged, planNoNewTaps:
		return idle(domain.ModelKindVotes, p)
	}
	return idle(domain.ModelKindVotes, p)
}

func encodeVotes(doc votesmodel.Document, hash, reason, verdict string) step {
	encoded, err := votesmodel.Encode(doc)
	if err != nil {
		return failed(domain.ModelKindVotes, err)
	}
	if _, _, err := votesmodel.Parse(encoded); err != nil {
		return failed(domain.ModelKindVotes, err)
	}
	return step{kind: domain.ModelKindVotes, encoded: encoded, hash: hash, reason: reason, verdict: verdict}
}
