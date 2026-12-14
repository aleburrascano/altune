package commands

import (
	"altune/api/search"
	"errors"
	"fmt"
	"io"
)

var errFitFlags = errors.New("search-fit-votes: -search and -out are required")

func RunSearchFitVotes(req search.VotesFitRequest, asked search.VotesAsked, report io.Writer) error {
	if req.SearchPath == "" || req.OutPath == "" {
		return errFitFlags
	}
	live, err := search.EmbeddedVotesDocument()
	if err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	floors, accepted, err := search.ResolveVotesFloors(live, asked)
	if err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	req.Options.Floors, req.Options.Accepted = floors, accepted
	matcher, err := search.EmbeddedMatcher()
	if err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	if err := search.FitVotes(req, matcher, report); err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	return nil
}
