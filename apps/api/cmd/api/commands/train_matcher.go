package commands

import (
	"altune/api/search"
	"errors"
	"fmt"
	"io"
)

var errTrainFlags = errors.New("search-train-matcher: -search, -discography and -out are required")

func RunSearchTrainMatcher(req search.MatcherTrainRequest, report, gateReport io.Writer) error {
	if req.SearchPath == "" || req.DiscographyPath == "" || req.OutPath == "" {
		return errTrainFlags
	}
	doc, err := search.EmbeddedMatcherDocument()
	if err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	model, err := search.EmbeddedMatcher()
	if err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	votes, err := search.EmbeddedVotes()
	if err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	req.Options.Votes = votes
	req.Options.Live = search.MatcherLive{Document: doc, Matcher: model}
	return trainOrRemeasure(req, report, gateReport)
}

func trainOrRemeasure(req search.MatcherTrainRequest, report, gateReport io.Writer) error {
	run := func() error { return search.TrainMatcher(req, report, gateReport) }
	if req.Remeasure {
		run = func() error { return search.RemeasureMatcher(req, report) }
	}
	if err := run(); err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	return nil
}
