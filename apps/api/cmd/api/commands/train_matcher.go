package commands

import (
	"altune/api/search"
	"errors"
	"fmt"
	"io"
)

func remeasureMatcher(req search.MatcherTrainRequest, live search.MatcherDocument, asked search.MatcherAsked, report io.Writer) error {
	model, err := search.EmbeddedMatcher()
	if err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	if err := search.RemeasureMatcher(req, live, model, asked.AcceptRegression, report); err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	return nil
}

var errTrainFlags = errors.New("search-train-matcher: -search, -discography and -out are required")

func RunSearchTrainMatcher(req search.MatcherTrainRequest, asked search.MatcherAsked, report io.Writer) error {
	if req.SearchPath == "" || req.DiscographyPath == "" || req.OutPath == "" {
		return errTrainFlags
	}
	live, err := search.EmbeddedMatcherDocument()
	if err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	votes, err := search.EmbeddedVotes()
	if err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	req.Options.Votes = votes
	if req.Remeasure {
		return remeasureMatcher(req, live, asked, report)
	}
	floors, accepted, err := search.ResolveMatcherFloors(live, asked)
	if err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	req.Options.Floors, req.Options.Accepted = floors, accepted
	if err := search.TrainMatcher(req, report); err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	return nil
}
