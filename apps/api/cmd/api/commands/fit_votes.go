package commands

import (
	"altune/api/search"
	"errors"
	"fmt"
	"io"
)

var errFitFlags = errors.New("search-fit-votes: -search and -out are required")

func RunSearchFitVotes(req search.VotesFitRequest, report, gateReport io.Writer) error {
	if req.SearchPath == "" || req.OutPath == "" {
		return errFitFlags
	}
	doc, err := search.EmbeddedVotesDocument()
	if err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	votes, err := search.EmbeddedVotes()
	if err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	matcher, err := search.EmbeddedMatcher()
	if err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	live := search.VotesLive{Document: doc, Votes: votes, Matcher: matcher}
	if err := search.FitVotes(req, live, report, gateReport); err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	return nil
}
