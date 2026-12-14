package commands

import (
	"altune/api/cmd/api/commands/matchertrain"
	"altune/api/search"
	"errors"
	"fmt"
	"io"
)

func remeasureMatcher(req matchertrain.Request, live search.MatcherDocument, asked matchertrain.Asked, report io.Writer) error {
	model, err := search.EmbeddedMatcher()
	if err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	if err := matchertrain.RunRemeasure(req, live, model, asked.AcceptRegression, report); err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	return nil
}

var errTrainFlags = errors.New("search-train-matcher: -search, -discography and -out are required")

func RunSearchTrainMatcher(req matchertrain.Request, asked matchertrain.Asked, report io.Writer) error {
	if req.SearchPath == "" || req.DiscographyPath == "" || req.OutPath == "" {
		return errTrainFlags
	}
	live, err := search.EmbeddedMatcherDocument()
	if err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	if req.Remeasure {
		return remeasureMatcher(req, live, asked, report)
	}
	floors, accepted, err := matchertrain.ResolveFloors(live, asked)
	if err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	req.Options.Floors, req.Options.Accepted = floors, accepted
	if err := matchertrain.Run(req, report); err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	return nil
}
