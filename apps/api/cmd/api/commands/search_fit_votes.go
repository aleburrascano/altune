package commands

import (
	"altune/api/cmd/api/commands/votesfit"
	"altune/api/search"
	"errors"
	"fmt"
	"io"
)

var errFitFlags = errors.New("search-fit-votes: -search and -out are required")

func RunSearchFitVotes(req votesfit.Request, asked votesfit.Asked, report io.Writer) error {
	if req.SearchPath == "" || req.OutPath == "" {
		return errFitFlags
	}
	live, err := search.EmbeddedVotesDocument()
	if err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	floors, accepted, err := votesfit.ResolveFloors(live, asked)
	if err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	req.Options.Floors, req.Options.Accepted = floors, accepted
	if err := votesfit.Run(req, report); err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	return nil
}
