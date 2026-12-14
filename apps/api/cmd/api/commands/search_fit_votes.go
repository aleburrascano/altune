package commands

import (
	"altune/api/cmd/api/commands/votesfit"
	"errors"
	"fmt"
	"io"
)

var errFitFlags = errors.New("search-fit-votes: -search, -out, -min-at-one, -min-mrr, -max-oracle-duplicates, -max-false-merge-queries and one -min-without for each provider are required")

func RunSearchFitVotes(req votesfit.Request, report io.Writer) error {
	f := req.Options.Floors
	if req.SearchPath == "" || req.OutPath == "" || f.AtOne <= 0 || f.MRR <= 0 || f.OracleDuplicates <= 0 || f.FalseMergeQueries <= 0 || len(f.Without) == 0 {
		return errFitFlags
	}
	if err := votesfit.Run(req, report); err != nil {
		return fmt.Errorf("search-fit-votes: %w", err)
	}
	return nil
}
